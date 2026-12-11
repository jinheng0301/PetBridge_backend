# 小屋通知回复与表情 + 通知中心 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task（用户规矩：本会话内亲自实现，不派实现者子代理；最后一个审阅者可以）. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 小屋通知下可以点表情、可以回复（全屋公开、只翻译不润色），再加一个跨小屋的通知中心（铃铛 + 列表，逐条已读）。

**Architecture:** 回复是带 `parent_id` 的 `scope='room'` 消息，走现有发送、翻译、审核管线，并照常同步进前端本地 drift 库，由前端按 `parent_id` 分组。表情单独放在 `notice_reactions` 表里，按需批量拉取，配合瞬时 WS 事件更新。通知中心在 `PushDispatcher` 里、推送入队之前写 `inbox_items`，用个人 WS 事件 `inbox.new` 实时提醒。

**Tech Stack:** Go 1.26、gin、pgx v5、goose；Flutter、Riverpod、drift、go_router。

**Spec:** `docs/superpowers/specs/2026-12-10-notice-replies-inbox-design.md`

## Global Constraints

- **不提交**：所有改动留在工作区，用户审阅后再按语义拆成几个提交，推到 `jinheng` 的 main。下文没有 commit 步骤。
- 在 main 检出里直接做，不开 worktree。
- 后端集成测试用 `dbtest.Reset(t)`，跑 `go test -p 1 ./...`；跑之前确认 Memurai 已启动。单元测试跑 `go test -short ./...`。
- 迁移编号 `0012`；OpenAPI 升到 `0.11.0`。
- 表情固定 6 个，存库用短名：`thumbs_up 👍`、`heart ❤️`、`joy 😂`、`wow 😮`、`sad 😢`、`pray 🙏`。
- 回复限额：每人每小屋每本地日 30 条，常量 `replyDailyLimit = 30`，`details.reason = "reply_daily"`。回复不计入 `noticeDailyLimit`（10）。
- 回复只有一层；回复只能是 `kind=text`；回复不润色。
- 通知中心保留 30 天（按 `updated_at` 算）；`excerpt` 截断 60 个字符（rune）。
- inbox kind：`notice_new`、`notice_reply`、`notice_reaction`、`member_joined`、`kicked`、`dissolved`、`code_void`、`checkin_nudge`、`member_leaving`、`member_returned`。私信不写入。
- 新推送 kind `notice_reply`：走 `message`/`member_joined` 的同房间合并窗口，并计入每天 10 条推送上限。
- 文档：PRD v1.23、后端 TRD v1.28、前端 TRD v1.29，以及三份变更记录。两个仓库的六份文件逐字节一致。
- 日志里不出现消息正文和昵称。
- 所有给用户看的回复用简体中文。

## Review Focus

1. **追赶同步拉到回复**：前端用 `after=` 追赶时会收到回复。回复不能出现在通知列表、未读数和聊天列表预览里。→ Task 8 测 `watch(NoticeConversation)` 不含回复、`watchUnread` 不数回复、`watchLast` 不取回复。
2. **对已被审核撤回的通知回复或点表情**：应返回 `NOT_FOUND`，而不是写进去。→ Task 3 和 Task 4 各一个用例。
3. **屏蔽之后**：B 屏蔽 A 后，A 的表情不计入 B 看到的数字，A 的旧 inbox 条目对 B 不再返回。→ Task 4、Task 6 各一个用例。
4. **推送被限流或 Redis 挂了**：inbox 照样写入。→ Task 5 用一个永远失败的假 PushQueue 测。
5. **同一条通知反复点、取消表情**：inbox 只有一行，`actor_count` 等于当前不同的人数，并重新变成未读。取消表情不删除这一行。→ Task 5 用例。

---

### Task 1: 迁移 0012 + 消息带 `parent_id`

**Files:**
- Create: `db/migrations/0012_notice_replies_inbox.sql`
- Modify: `internal/model/message.go`, `internal/repository/message_repo.go`
- Test: `internal/repository/message_reply_repo_test.go`

**Interfaces:**
- Produces: `model.MessageView.ParentID *string \`json:"parent_id"\``; `model.NewMessage.ParentID *string`; `MessageStore.ParentOf(ctx, messageID, viewerID string) (model.ParentInfo, error)`，其中 `ParentInfo{RoomID, SenderID, Scope string; ParentID *string; ModStatus string}`，不存在或对 viewer 不可见（屏蔽）时返回 `model.ErrNotFound`；`MessageStore.CountReplies(ctx, senderID, roomID string, from time.Time) (int, error)`。

- [ ] **Step 1：写迁移**：
  - `messages.parent_id uuid null references messages(id) on delete cascade`
  - `check (parent_id is null or scope = 'room')`
  - 索引 `ix_messages_parent (parent_id, id) where parent_id is not null`
  - 建表 `notice_reactions`（按 spec 5.4，emoji check 用上面的 6 个短名）
  - 建表 `inbox_items`（按 spec 5.5，包括三个索引）
  - Down 按相反顺序删除。
- [ ] **Step 2：写失败的测试**：
  - `TestMessageRepo_ReplyNotCountedAsNotice`：插入 1 条通知和 2 条回复，`CountNotices` 应为 1。
  - `TestMessageRepo_ScopeRoomListExcludesReplies`：`ListForViewer(Scope: room)` 只返回通知；不带 scope 时返回 3 条，回复的 `ParentID` 非空。
  - `TestMessageRepo_LatestLetterSkipsReplies`：回复比通知新时，`LatestLetter` 的 `SentAt` 仍是通知的时间。
  - `TestMessageRepo_ParentOf`：屏蔽关系存在时返回 `ErrNotFound`；被审核撤回时返回 `ModStatus == "block"`。
  - `TestMessageRepo_CountReplies`：只数回复，不数通知。
- [ ] **Step 3**：运行 `go test -p 1 ./internal/repository -run 'Reply|ScopeRoom|LatestLetterSkips|ParentOf'`，预期 FAIL。
- [ ] **Step 4：实现**：
  - `messageCols` 加 `m.parent_id::text`，`scanMessage` 和 `ListForViewer` 的 Scan 同步改。
  - `InsertMessage` 写入 `parent_id`。
  - `CountNotices` 加 `and parent_id is null`。
  - `ListForViewer` 在 scope=room 时加 `and m.parent_id is null`。
  - `LatestLetter` 加 `and m.parent_id is null`。
  - 新增 `ParentOf`。
- [ ] **Step 5**：再跑 Step 3 的命令，预期 PASS；`go test -short ./...` 也要 PASS。

### Task 2: 撤回级联、回复分页、清理保护（repo）

**Files:**
- Modify: `internal/repository/message_repo.go`, `internal/service/ports.go`（`MessageStore`）
- Test: `internal/repository/message_reply_repo_test.go`

**Interfaces:**
- Produces:
  - `WithdrawReplies(ctx, parentID string, now time.Time) ([]model.Removed, error)`，其中 `Removed{MessageID, ReceiverID string}`：把父通知的全部回复及其 deliveries 标为 block，返回每个回复的每个接收者，**也包括回复的发送者**（发送者自己的副本也要移除）。
  - `ListReplies(ctx, roomID, parentID, viewerID string, q model.PageQuery) ([]model.MessageView, bool, error)`：可见性规则同 `ListForViewer`，按 id 升序。

- [ ] **Step 1：写失败的测试**：
  - `TestMessageRepo_WithdrawReplies`：2 条回复、3 个接收者，返回 6 个 (msg, receiver) 和 2 个 sender 项；之后 `ListForViewer` 对接收者不再返回这两条回复。
  - `TestMessageRepo_ListReplies`：分页 `limit=1` 时 `hasMore=true`；被屏蔽者的回复不返回。
  - `TestMessageRepo_PurgeKeepsThreadWithReportedReply`：父通知已到期，回复有一条 `open` 举报，`PurgeBefore` 不删除父通知；举报关闭后再跑会删除，回复被级联删除。
- [ ] **Step 2**：运行 `go test -p 1 ./internal/repository -run 'WithdrawReplies|ListReplies|PurgeKeepsThread'`，预期 FAIL。
- [ ] **Step 3：实现**：`PurgeBefore` 的 not exists 改为“自己或 `parent_id = m.id` 的任一回复有 open 举报”。
- [ ] **Step 4**：再跑 Step 2 的命令，预期 PASS。

### Task 3: 发送回复（service + handler）

**Files:**
- Modify: `internal/service/chat_service.go`, `internal/service/errors.go`, `internal/service/polish_service.go`（或者 `ChatService.Polish` 所在的文件）, `internal/service/translation_service.go`, `internal/service/events.go`, `internal/service/push_dispatcher.go`（只改 `Notifier` 接口和 `NopNotifier`）, `internal/handler/chat_handler.go`
- Test: `internal/service/chat_reply_test.go`, `internal/handler/chat_reply_handler_test.go`

**Interfaces:**
- Consumes：Task 1 的 `ParentOf`、Task 2 的 `WithdrawReplies` 和 `ListReplies`。
- Produces：
  - `SendInput.ParentID string`
  - `ReasonReplyDaily = "reply_daily"`
  - `Notifier.Reply(ctx, roomID, replyID, senderID, parentSenderID string)`
  - `ChatService.Replies(ctx, userID, roomID, parentID string, q model.PageQuery) (model.MessagePage, error)`
  - 路由 `GET /rooms/:id/messages/:mid/replies`
  - 发送请求体加可选字段 `parent_id`

- [ ] **Step 1：写失败的测试**（service，用现有 fake）：
  - `TestSend_ReplyValidation`：以下情况返回 `ValidationError{Fields:["parent_id"]}`：
    - parent 是私信
    - parent 本身是回复
    - parent 在别的房间
    - `kind=phrase`
    - `scope=dm` 且带了 parent
  - `TestSend_ReplyToWithdrawnIsNotFound`：parent 的 `ModStatus=block` 时返回 `ErrMessageNotFound`。如果现在没有这个错误就新增，handler 映射为 404 `NOT_FOUND`。
  - `TestSend_ReplyDailyLimit`：同一天第 31 条回复返回 `RateLimitedError{Reason: "reply_daily"}`；回复不影响通知的 10 条额度。
  - `TestSend_ReplyNeverPolished`：`Polish:true` 时写入的 `PolishRequested=false`，所有 delivery 的 `PolishStatus="none"`。
  - `TestSend_ReplyNotifiesOnlyParentSender`：fake Notifier 记录到一次 `Reply(..., parentSenderID)`，`Letter` 没有被调用；楼主自己回复时 `Reply` 也不调用。
  - `TestPolish_ReplyDeliveryRejected`：返回 `ValidationError`。
  - `TestTranslationWithdraw_CascadesReplies`：父通知被审核撤回后，会对每个 `Removed` 发出 `message.removed`。
- [ ] **Step 2**：运行 `go test -short ./internal/service -run 'Reply|CascadesReplies'`，预期 FAIL。
- [ ] **Step 3：实现**：
  - 回复额度用 Task 1 的 `CountReplies`。
  - `messageEvent` 的负载经 `MessageView` 自动带上 `parent_id`。
  - `TranslationService.withdraw` 在 `WithdrawMessage` 之后，如果被撤回的是顶层通知，就调用 `WithdrawReplies`，并对每一项 `publishRemoved`。
- [ ] **Step 4：写 handler 测试**：
  - `TestChatHandler_SendWithParentID` 透传 `parent_id`。
  - `TestChatHandler_Replies` 返回 200 和 `{items, has_more}`；非成员返回 404 `ROOM_NOT_FOUND`。
  - 然后实现。
- [ ] **Step 5**：`go test -short ./...` 预期 PASS。

### Task 4: 表情（repo + service + handler + WS 事件）

**Files:**
- Create: `internal/repository/reaction_repo.go`, `internal/service/reaction_service.go`, `internal/handler/reaction_handler.go`
- Modify: `internal/service/ports.go`, `internal/service/events.go`, `internal/model/message.go`, `cmd/api/main.go`
- Test: `internal/repository/reaction_repo_test.go`, `internal/service/reaction_service_test.go`, `internal/handler/reaction_handler_test.go`

**Interfaces:**
- Consumes：`ParentOf`，以及 `Notifier.Reacted`（在本任务里加到接口和 Nop 上，Task 5 再实现）。
- Produces：
  - `model.ReactionCount{Emoji string \`json:"emoji"\`; Count int \`json:"count"\`; Mine bool \`json:"mine"\`}`
  - `ReactionStore`：
    - `Add(ctx, messageID, userID, emoji string) (added bool, err error)`
    - `Remove(ctx, messageID, userID, emoji string) (removed bool, err error)`
    - `Counts(ctx, viewerID string, messageIDs []string) (map[string][]model.ReactionCount, error)`：屏蔽过滤，结果按 6 个表情的固定顺序排列
    - `DistinctReactors(ctx, messageID, ownerID string) (int, error)`：不含与 owner 有屏蔽关系的人，也不含 owner 自己
  - `ReactionService`：
    - `React(ctx, userID, roomID, messageID, emoji string, on bool) error`
    - `Counts(ctx, userID, roomID string, ids []string) (map[string][]model.ReactionCount, error)`
  - 事件 `EventNoticeReaction = "notice.reaction"`，`KindTransient`，负载为 `{room_id, message_id, emoji, user_id, op}`
  - `Notifier.Reacted(ctx, roomID, messageID, actorID, ownerID string)`
  - 路由：
    - `PUT/DELETE /rooms/:id/messages/:mid/reactions/:emoji`：204
    - `GET /rooms/:id/reactions?ids=`：200，返回 `{"<mid>": [...]}`

- [ ] **Step 1：写失败的测试**：
  - repo：`TestReactionRepo_AddRemoveIdempotent`、`TestReactionRepo_CountsHideBlocked`、`TestReactionRepo_DistinctReactors`。
  - service：
    - `TestReact_UnknownEmoji` 返回 `ValidationError{["emoji"]}`。
    - `TestReact_ReplyOrDMIsValidation`。
    - `TestReact_WithdrawnIsNotFound`。
    - `TestReact_NonMemberRoomNotFound`。
    - `TestReact_PublishesToSeatedUnblocked`：被屏蔽的成员收不到事件。
    - `TestReact_AddCallsReactedRemoveDoesNot`：`Add` 返回 `added=false`（重复点）时也不调用 `Reacted`。
    - `TestCounts_MoreThan100IDs` 返回 `ValidationError{["ids"]}`。
  - handler：`TestReactionHandler_Routes`。
- [ ] **Step 2**：分别跑 `go test -p 1 ./internal/repository -run Reaction` 和 `go test -short ./internal/service ./internal/handler -run React`，预期 FAIL。
- [ ] **Step 3：实现**，并在 `cmd/api/main.go` 里注册。
- [ ] **Step 4**：再跑 Step 2 的命令，预期 PASS。

### Task 5: 写入通知中心（`PushDispatcher` + inbox repo）+ `notice_reply` 推送

**Files:**
- Create: `internal/repository/inbox_repo.go`, `internal/model/inbox.go`
- Modify: `internal/service/push_dispatcher.go`, `internal/service/push_rules.go`, `internal/service/push_service.go`, `internal/service/ports.go`, `internal/service/events.go`, `cmd/api/main.go`
- Test: `internal/repository/inbox_repo_test.go`, `internal/service/push_dispatcher_test.go`, `internal/service/push_rules_test.go`, `internal/service/push_service_test.go`

**Interfaces:**
- Produces：
  - `model.NewInboxItem{UserID, Kind string; RoomID, ActorID, MessageID *string; At time.Time}`
  - `InboxStore`：
    - `Insert(ctx, items []model.NewInboxItem) ([]model.InboxItem, error)`：一条语句批量插入，`id` 用 uuidv7
    - `UpsertReaction(ctx, userID, roomID, messageID, actorID string, actorCount int, at time.Time) (model.InboxItem, error)`：按 `agg_key='reaction:'+messageID` 做 upsert，并把 `read_at` 置为 null
  - `PushDispatcher.WithInbox(s InboxStore, pub Publisher) *PushDispatcher`
  - `PushReply = "notice_reply"`，五种语言的文案：
    - zh-Hans：`{name} 回复了你的通知 💬`
    - zh-Hant：`{name} 回覆了你的通知 💬`
    - ja：`{name}さんがあなたのお知らせに返信したよ 💬`
    - ko：`{name}님이 내 공지에 답글을 남겼어요 💬`
    - en：`{name} replied to your notice 💬`
  - 事件 `EventInboxNew = "inbox.new"`，个人事件（投递规则同 `room.kicked`），负载为 `{item}`，结构同 Task 6 的列表项

- [ ] **Step 1：写失败的测试**：
  - `TestDispatcher_InboxWrittenWhenQueueFails`：`PushQueue` 永远返回错误，`Letter`（room）、`Joined`、`Kicked`、`Dissolved`、`CheckedIn`、`Leaving`、`Returned`、`Reply` 仍然各写入正确的 kind 和接收者。`Joined` 还要给持码人写 `code_void`。
  - `TestDispatcher_DMLetterNoInbox`。
  - `TestDispatcher_BlockLookupFailsNoInbox`。
  - `TestDispatcher_ReactedUpsertsOneRow`：调用 `Reacted` 两次，`UpsertReaction` 收到的 actorCount 等于 `DistinctReactors` 的值；`Reacted` 不推送。
  - `TestDispatcher_PublishesInboxNew`。
  - `TestPushText_NoticeReply`：覆盖五种语言。
  - `TestGates_NoticeReplyMergesAndCounts`。
  - repo 测试：`TestInboxRepo_UpsertReactionResetsRead`，先标已读，再 upsert 一次，`read_at` 应为 null，`actor_count` 应被更新。
- [ ] **Step 2**：分别跑 `go test -short ./internal/service -run 'Dispatcher|PushText|Gates'` 和 `go test -p 1 ./internal/repository -run Inbox`，预期 FAIL。
- [ ] **Step 3：实现**：
  - 每个 dispatcher 方法在 `reachable` 之后、`b.push` 之前调用 `d.inbox(ctx, items)`。inbox 写入用独立的 `context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)`，不受 `b.failed` 影响；失败只记 warn。
  - `Reply` 推送 `PushReply` 给楼主，不刷新 widget。
  - `gates` 的 `case` 加上 `PushReply`。
  - `Reacted` 用 `DistinctReactors` 算人数，这需要在 `WithInbox` 里额外注入 `ReactionStore`。
- [ ] **Step 4**：再跑 Step 2 的命令，预期 PASS。

### Task 6: 通知中心读取接口 + 30 天清理

**Files:**
- Create: `internal/service/inbox_service.go`, `internal/handler/inbox_handler.go`
- Modify: `internal/repository/inbox_repo.go`, `internal/service/retention_service.go`, `cmd/worker/main.go`, `cmd/api/main.go`
- Test: `internal/repository/inbox_repo_test.go`, `internal/service/inbox_service_test.go`, `internal/handler/inbox_handler_test.go`, `internal/service/retention_service_test.go`

**Interfaces:**
- Produces：
  - `model.InboxItem`，JSON 字段为：
    - `id`、`kind`、`room_id`、`room_owner_nickname`
    - `actor{user_id,nickname,pet_type}`、`actor_count`
    - `message_id`、`excerpt`
    - `created_at`、`updated_at`、`read`
  - `InboxStore` 再加：
    - `List(ctx, userID, before string, limit int) ([]model.InboxItem, bool, error)`
    - `HasUnread(ctx, userID string) (bool, error)`
    - `MarkRead(ctx, userID, id string, now time.Time) error`
    - `MarkAllRead(ctx, userID string, now time.Time) error`
    - `PurgeBefore(ctx, before time.Time, batch int) (int, error)`
  - 路由：
    - `GET /inbox`
    - `GET /inbox/unread` 返回 `{has_unread}`
    - `POST /inbox/:id/read` 返回 204
    - `POST /inbox/read-all` 返回 204

- [ ] **Step 1：写失败的测试**（repo）：
  - `TestInboxRepo_ListFiltersBlockedActor`。
  - `TestInboxRepo_ListDropsWithdrawnOrPurgedTarget`：`notice_new`、`notice_reply`、`notice_reaction` 指向的消息被撤回或删除后，这一条不返回。
  - `TestInboxRepo_ExcerptIsViewersTranslationTruncated60`：有译文时用译文，没有时用原文；61 个字符截断成 60 个。
  - `TestInboxRepo_OrderByUpdatedAt`：reaction 被 upsert 后排到最前。
  - `TestInboxRepo_MarkReadOnlyOwn`：别人的 id 无效果。
  - `TestInboxRepo_HasUnreadIgnoresFiltered`：被过滤掉的未读不算。
  - `TestInboxRepo_Purge30Days`。
- [ ] **Step 2：写 handler 测试**：
  - `TestInboxHandler_ListPaging`。
  - `TestInboxHandler_ReadAll`。
  - `TestInboxHandler_ReadBadID` 返回 204（幂等，不泄露存在性）。
- [ ] **Step 3**：运行测试，预期 FAIL；实现后再跑，预期 PASS。`RetentionService` 新增 `PurgeInbox`，在 `cmd/worker/main.go` 的定时任务表里加 `{Name: "purge_inbox", Run: retention.PurgeInbox}`。

### Task 7: OpenAPI + 后端全量验证

**Files:** `api/openapi.yaml`

- [ ] **Step 1**：补上以下内容：
  - `parent_id`，同时加到 MessageView 和发送请求体
  - replies 接口
  - reactions 的三个接口
  - inbox 的四个接口
  - `reply_daily` reason
  - 版本号改为 `0.11.0`
- [ ] **Step 2**：运行 `task lint`，然后 `go test -p 1 ./...`，预期全部 PASS。

### Task 8: 前端本地库与模型带上 `parent_id`

**Files（`../PetBridge_frontend`）：**
- Modify: `lib/features/chat/data/chat_database.dart`, `lib/features/chat/application/chat_message.dart`, `lib/features/chat/data/chat_repository.dart`, `lib/features/chat/data/chat_store.dart`, `lib/features/chat/application/unread.dart`
- Test: `test/features/chat/chat_database_test.dart`, `test/features/chat/chat_store_test.dart`, `test/features/chat/unread_test.dart`

**Interfaces:**
- Produces：
  - `ChatMessage.parentId String?`
  - `Messages.parentId` 列
  - `ChatStore.watchReplies(String roomId, String parentId) -> Stream<List<ChatMessage>>`（升序）
  - `ChatStore.watchReplySummary(String roomId) -> Stream<Map<String, ({int count, List<ChatMessage> latest2})>>`

- [ ] **Step 1：写失败的测试**：
  - `migrates v1 to v2 keeping rows`。
  - `notice watch excludes replies`。
  - `watchUnread does not count replies`。
  - `watchLast ignores replies`。
  - `reply summary counts and keeps latest two`。
  - `decode reads parent_id`。
- [ ] **Step 2**：运行 `flutter test test/features/chat`，预期 FAIL。
- [ ] **Step 3：实现**：
  - `schemaVersion` 改为 2，`onUpgrade` 里 `addColumn(messages, messages.parentId)`。
  - 运行 `dart run build_runner build --delete-conflicting-outputs`。
  - notice、unread、last 的查询都加上 `parentId.isNull()`。
- [ ] **Step 4**：再跑 `flutter test test/features/chat`，预期 PASS。

### Task 9: 前端回复（发送 + 通知卡片 + 回复页）

**Files:**
- Modify: `lib/features/chat/application/chat_sender.dart`（`OutboxItem.parentId`，会触及 Outbox 表，同属 schema v2）, `lib/features/chat/data/chat_repository.dart`（send 带 `parent_id`；新增 `replies(roomId, parentId, {after})`）, `lib/features/chat/presentation/widgets/notice_card.dart`, `lib/features/chat/presentation/notice_page.dart`, `lib/app/router/routes.dart`, `lib/app/router/app_router.dart`, `assets/l10n/*.arb`（改后跑 `flutter gen-l10n`）
- Create: `lib/features/chat/presentation/replies_page.dart`, `lib/features/chat/presentation/widgets/reply_section.dart`
- Test: `test/features/chat/reply_section_test.dart`, `test/features/chat/replies_page_test.dart`, `test/features/chat/chat_sender_test.dart`

**Interfaces:**
- Produces：
  - 路由 `Routes.noticeReplies = '/room/:roomId/notice/:messageId/replies'`
  - `ReplySection(roomId, notice)`

- [ ] **Step 1：写失败的测试**：
  - `shows two latest replies and "view all N" when N>2`。
  - `reply button expands input and sends with parentId`。
  - `reply input has no polish toggle; reply shows translation/original switch`。
  - `replies page loads older replies from server when local is short`。
  - `reply over daily limit shows reply_daily toast`。
- [ ] **Step 2**：运行测试，预期 FAIL；实现后再跑，预期 PASS。l10n 新增五种语言的文案：
  - 回复
  - 回复楼主…
  - 查看全部 {n} 条回复
  - 今天的回复次数用完了
  - 该通知已不存在

### Task 10: 前端表情

**Files:**
- Create: `lib/features/chat/application/reactions.dart`, `lib/features/chat/presentation/widgets/reaction_bar.dart`
- Modify: `lib/features/chat/data/chat_repository.dart`, `lib/features/room/application/realtime_coordinator.dart`（把 `notice.reaction` 帧转给 reactions）, `notice_card.dart`
- Test: `test/features/chat/reactions_test.dart`, `test/features/chat/reaction_bar_test.dart`

**Interfaces:**
- Produces：
  - `reactionsProvider(roomId)`：`Notifier<Map<String, List<ReactionCount>>>`，提供 `load(ids)`、`toggle(messageId, emoji)`（乐观更新，失败回滚）、`apply(event)`
  - 在 `room.snapshot` 或 `resync` 之后重新 `load` 当前已加载的通知 id

- [ ] **Step 1：写失败的测试**：
  - `toggle is optimistic and rolls back on error`。
  - `own echo event is not double counted`：事件的 user_id 是自己时，按 op 设置 mine，不重复加数。
  - `reload after resync replaces counts`。
  - `bar shows only nonzero emojis plus add button; picker has six fixed emojis`。
- [ ] **Step 2**：运行测试，预期 FAIL；实现后再跑，预期 PASS。

### Task 11: 前端通知中心

**Files:**
- Create: `lib/features/inbox/data/inbox_repository.dart`, `lib/features/inbox/application/inbox.dart`, `lib/features/inbox/presentation/inbox_page.dart`, `lib/features/inbox/presentation/inbox_bell.dart`
- Modify: `lib/features/chat/presentation/chat_tab.dart`（顶栏右侧放铃铛）, `realtime_coordinator.dart`（`inbox.new` 帧转给 inbox）, router, l10n
- Test: `test/features/inbox/inbox_test.dart`, `test/features/inbox/inbox_page_test.dart`, `test/features/chat/chat_tab_test.dart`

**Interfaces:**
- Produces：
  - `inboxUnreadProvider`：`bool`，在启动、回到前台、收到 `inbox.new` 时刷新
  - `inboxListProvider`：分页
  - `Routes.inbox = '/inbox'`

- [ ] **Step 1：写失败的测试**：
  - `bell shows dot only when has_unread`。
  - `unread row has tinted background and dot; read row plain`。
  - `tap marks read and navigates by kind`：notice 类跳到通知页并定位，reply 打开回复页，member、checkin 跳到小屋首页，kicked、dissolved、code_void 不跳转。
  - `read all clears dots`。
  - `missing target shows toast`。
  - `row shows room title via roomTitle(owner nickname)`。
  - `reaction row text uses actor_count ("mimi 等 3 人…")`。
  - 每种 kind 的五种语言文案都要渲染出来，不能是空串。
- [ ] **Step 2**：运行测试，预期 FAIL；实现后再跑，预期 PASS。

### Task 12: 前端全量验证

- [ ] 运行 `flutter analyze` 和 `flutter test`，预期全部 PASS。在模拟器上手动走一遍：
  1. A 发通知
  2. B 回复，并点 👍
  3. A 的铃铛出现红点，点进通知中心再跳到对应通知
  4. 点 “全部已读”

### Task 13: 文档同步

- [ ] 以下内容写进 PRD v1.23、后端 TRD v1.28（7.4、新表、新接口、第 9 章新帧、推送 kind）、前端 TRD v1.29（通知页、铃铛、通知中心、本地库 v2、事件处理）：
  - spec 第 5 节的全部决定
  - 标着【我的决定】的各项
- [ ] 变更说明写进三份变更记录。
- [ ] 把六份文件复制到 `../PetBridge_frontend`，用 `cmp` 确认逐字节一致。

### Task 14: 最终审阅

- [ ] 派一个审阅者（最强模型），对照 spec 和本计划审阅两个仓库的全部未提交改动；处理确认成立的问题后，交给用户审阅。
