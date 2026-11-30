# B7b 合规（账号删除、3 天反悔期、30 天清理）Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 用户能删除账号，3 天内登录可在挽留页撤销；满 3 天离开所有小屋、解散并关闭自己的小屋、抹掉个人资料；消息与已复核的审核记录满 30 天删除。

**Architecture:** `users.status` 新增 `pending_deletion` 与 `delete_after`（迁移 0009）。鉴权中间件分两种：`Auth` 拦下缓冲期账号（403 `ACCOUNT_PENDING_DELETION`），`AuthAllowPending` 只挂在 `GET /me`、`DELETE /me`、`POST /me/restore` 上。新的 `DeletionService` 负责申请、撤销、最终处理与自动打卡，最终处理复用 `ManageService.Leave / Dissolve`。worker 里加一个每 5 分钟一轮的清理循环（`task.RunCleanup`），依次跑自动打卡、到期处理、消息清理、审核记录清理。

**Tech Stack:** Go、Gin、pgx、goose、asynq。无新依赖。

**Spec:** `docs/superpowers/specs/2026-11-30-b7b-account-deletion-design.md`。状态第 4 节，接口第 5 节，缓冲期第 6 节，通知第 7 节，自动打卡第 8 节，最终处理第 9 节，扫描第 10 节，并发第 11 节，前端第 12 节，测试第 13 节，文档第 14 节。

## Global Constraints

- **不提交、不推送**：每个任务测试通过后停下，改动留在工作区。全部完成后交用户审阅，同意后再按任务分阶段提交（conventional commits，带 `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`），推送 `jinheng main`。
- **本会话直接实现，不派实现子代理**；最后可以派一个审阅者。
- **分层**：`handler → service → repository / platform`；service 不写 SQL；时间一律用注入的 `now()`。
- **测试**：数据库测试用 `dbtest.Reset(t)`（库 `petbridge_test`）；串行 `go test -p 1`，完整套件放后台。开跑前 `memurai-cli.exe ping`，没起就按 local-dev 记录手动启动。
- **数值**：缓冲期常量 `DeletionGrace = 72 * time.Hour`；扫描间隔 5 分钟；每轮最终处理最多 100 个账号；清理每批 1000 行、每轮每张表最多 20 批；保留期 `RetentionPeriod = 30 * 24 * time.Hour`。
- **状态**：`active / banned / pending_deletion / deleted`。`ACCOUNT_DISABLED` 只用于 `banned / deleted`；缓冲期内一律 `ACCOUNT_PENDING_DELETION`（403，`details.delete_after`）。
- **文案**：两种新推送照抄 spec 第 7 节的表；“已注销用户”五语种照抄 spec 第 12 节。
- **日志**：不记昵称、正文；用户 id 走现有哈希日志器。
- **推送失败不影响业务请求**（沿用 B7a）。

## Review Focus

1. **最终处理中途失败**（例如解散成功、抹资料前进程退出）：下一轮扫描重跑不报错、不重复发“离开”推送，最终状态正确。（Task 5 `TestFinalize_ResumesAfterPartialRun`）
2. **到期那一刻同时有人点撤销、扫描也在跑**：只有一个生效，账号要么恢复要么被抹，不会半恢复。（Task 5 `TestFinalize_RacesRestore`）
3. **扫描还没跑，满 3 天的人来登录**：拿到的是新账号的 token、`onboarded = false`，旧资料不可见。（Task 5 `TestLogin_ExpiredPendingStartsFresh`）
4. **缓冲期的人不在任何小屋 / 没 onboarding / 时区无效**：自动打卡跳过或按 UTC，不报错；最终处理只抹资料。（Task 4 `TestSystemCheckin_BadZoneIsUTC`、Task 5 `TestFinalize_NotOnboarded`）
5. **清理碰到大量过期消息**：每轮最多删 20 × 1000 行就停，下一轮继续；open 举报指向的消息不删。（Task 6 `TestPurgeMessages_BatchedAndKeepsOpenReports`）

---

## File Structure

| 文件 | 职责 |
| :-- | :-- |
| `db/migrations/0009_account_deletion.sql`（新） | 状态约束、`delete_after`、两个索引 |
| `internal/model/user.go`、`model/errcode.go`、`model/room.go`（改） | `AccountState`、`Profile` 两个新字段、新错误码、`MemberInfo.LeavingAt` |
| `internal/repository/user_repo.go`（改） | 账号状态读取、申请 / 撤销 / 抹资料、到期与缓冲期名单 |
| `internal/repository/account_cleanup_repo.go`（新） | 删除身份、全部 token、设备、屏蔽 |
| `internal/repository/room_member_repo.go`、`room_repo.go`（改） | 成员的 `leaving_at`、他在席的小屋、关闭小屋 |
| `internal/repository/message_repo.go`、`mod_flag_repo.go`（改） | 接收者含缓冲期、分批清理 |
| `internal/middleware/auth_middleware.go`（改） | `Auth` / `AuthAllowPending` |
| `internal/service/deletion_service.go`（新） | 申请、撤销、最终处理、到期批处理、自动打卡 |
| `internal/service/retention_service.go`（新） | 消息与审核记录清理 |
| `internal/service/auth_service.go`、`user_service.go`、`join_service.go`、`checkin_service.go`（改） | 登录与刷新的新状态、`Me`、入房拒绝、系统打卡 |
| `internal/service/push_rules.go`、`push_service.go`、`push_dispatcher.go`、`events.go`（改） | 两种新推送、`member.leaving` |
| `internal/task/cleanup_task.go`（新） | 每 5 分钟一轮的循环 |
| `internal/handler/user_handler.go`、`auth_handler.go`（改） | 新接口与响应字段 |
| `internal/platform/metrics/metrics.go`（改） | `petbridge_cleanup_total{step,result}` |
| `cmd/api/main.go`、`cmd/worker/main.go`（改） | 装配 |
| `api/openapi.yaml`、`internal/server/contract_test.go`（改） | 契约 |
| 两个仓库的六份文档（改） | Task 7 |

---

### Task 1: 账号状态、迁移与两种鉴权

**Files:**
- Create: `db/migrations/0009_account_deletion.sql`
- Modify: `internal/model/user.go`、`internal/model/errcode.go`、`internal/repository/user_repo.go`、`internal/middleware/auth_middleware.go`、`internal/service/user_service.go`、`internal/handler/response.go`（如需 `FailDetails` 已有则不改）、`internal/platform/db/migrate_test.go`（回滚循环多一步，注释改为 0009 最新）
- Test: `internal/middleware/auth_middleware_test.go`、`internal/repository/user_repo_test.go`（没有就新建）、`internal/platform/db/migrate_test.go`

**Interfaces:**
- Produces（`model`）：
  ```go
  type AccountState struct { Status string; DeleteAfter *time.Time }
  const CodeAccountPendingDeletion = "ACCOUNT_PENDING_DELETION"
  // Profile 新增：AccountState string `json:"account_state"`; DeleteAfter *time.Time `json:"delete_after"`
  ```
- Produces（`UserRepo`）：`Account(ctx, userID string) (model.AccountState, error)`（不存在返回 `model.ErrNotFound`）。`LoadProfile` 同时填 `Profile.AccountState`、`Profile.DeleteAfter`。
- Produces（`middleware`）：
  ```go
  type AccountChecker interface { Account(ctx context.Context, userID string) (model.AccountState, error) }
  func Auth(p TokenParser, a AccountChecker) gin.HandlerFunc            // pending → 403 ACCOUNT_PENDING_DELETION
  func AuthAllowPending(p TokenParser, a AccountChecker) gin.HandlerFunc // pending 放行
  ```
  `UserService.AccountStatus` 改名为 `UserService.Account`，返回 `model.AccountState`；`ws_handler` 的 ping 检查仍用 `State`，不改。

- [ ] **Step 1: 迁移**：spec 第 4 节的 SQL（部分索引用 `where delete_after is not null`，见 Task 5）；先查实际约束名（`\d users`），Down 还原成三值约束并删列与索引。在 `migrate_test.go` 加 `TestMigrate_0009StatusValues`：插 `pending_deletion` 成功、插 `bogus` 失败；回滚循环次数 +1。
- [ ] **Step 2: 写失败的测试** `auth_middleware_test.go`：
  - `TestAuth_PendingDeletionBlocked`：fake 返回 `{Status:"pending_deletion", DeleteAfter:&t}` → 403，`error.code == "ACCOUNT_PENDING_DELETION"`，`details.delete_after == t.Format(time.RFC3339)`。
  - `TestAuthAllowPending_PassesPending`：同一状态 → 200，`handler.UserID(c)` 有值。
  - `TestAuthAllowPending_StillRejectsBanned`：`banned` 和 `deleted` 都 → 403 `ACCOUNT_DISABLED`。
- [ ] **Step 3: 运行**：`go test -p 1 ./internal/middleware/ -run 'Auth'`，预期编译失败或 FAIL。
- [ ] **Step 4: 实现** `Account`、两个中间件（共用一个内部 `auth(p, a, allowPending bool)`）、`Profile` 的两个字段；`UserService.Account`；`profileOf` 不变（仍只放行 `active`）。
- [ ] **Step 5: 运行** `go test -p 1 ./internal/middleware/ ./internal/repository/ ./internal/platform/db/ ./internal/service/ ./internal/handler/`，预期 PASS（现有 `fakeAccounts` 之类的测试替身随接口一起改）。

---

### Task 2: `DELETE /me`、`POST /me/restore`、`GET /me`

**Files:**
- Create: `internal/service/deletion_service.go`、`internal/repository/account_cleanup_repo.go`
- Modify: `internal/repository/user_repo.go`、`internal/service/ports.go`、`internal/service/user_service.go`、`internal/handler/user_handler.go`、`cmd/api/main.go`
- Test: `internal/service/deletion_service_test.go`、`internal/handler/user_handler_test.go`

**Interfaces:**
- Consumes: Task 1 的 `AccountState`、`AuthAllowPending`。
- Produces（`UserRepo`，都要求在事务里调用、先锁行）：
  ```go
  LockAccount(ctx, userID string) (model.AccountState, error)          // select ... for update
  MarkPendingDeletion(ctx, userID string, deleteAfter time.Time) error
  ClearPendingDeletion(ctx, userID string) error                        // → active, delete_after null
  ```
- Produces（`AccountCleanupRepo`）：`RevokeAllTokens(ctx, userID string, now time.Time) error`、`DeleteDevices(ctx, userID string) error`；Task 5 再加 `DeleteIdentities`、`DeleteTokens`、`DeleteBlocks`。
- Produces（`service`）：
  ```go
  const DeletionGrace = 72 * time.Hour
  var ErrPendingDeletion = errors.New("account pending deletion")
  func NewDeletionService(tx TxRunner, users UserStore, cleanup AccountCleanupStore, now func() time.Time, log *slog.Logger) *DeletionService
  func (s *DeletionService) Request(ctx context.Context, userID string) (model.AccountState, error)
  func (s *DeletionService) Restore(ctx context.Context, userID string) (model.Profile, error)
  ```
  `UserService.Me` 改为 `active` 与 `pending_deletion` 都返回资料（其余 `ErrAccountDisabled`）。
- 路由：`GET /me`、`DELETE /me`、`POST /me/restore` 挂 `AuthAllowPending`；`POST /me/onboarding` 仍挂 `Auth`。`NewUserHandler(svc, del, authn, authnPending)`。

- [ ] **Step 1: 写失败的测试** `deletion_service_test.go`（真库，注入时钟 `t0`）：
  - `TestRequest_EntersGrace`：返回 `{pending_deletion, t0+72h}`；该用户的 refresh token 全部 `revoked_at` 非空；`devices` 行数 0。
  - `TestRequest_RepeatKeepsDeadline`：`t0` 申请，`t0+1h` 再申请，`delete_after` 仍是 `t0+72h`。
  - `TestRestore_BackToActive`：申请后撤销 → `Profile.AccountState == "active"`，`DeleteAfter == nil`；席位不变（`ListForMember` 前后相同）。
  - `TestRestore_ActiveIsNoop`：没申请过直接撤销 → 200、状态不变。
  - `TestRequest_BannedRejected`：`banned` → `ErrAccountDisabled`。
- [ ] **Step 2: 写失败的测试** `user_handler_test.go`：
  - `TestDeleteMe_Returns200`：响应 `data.account_state == "pending_deletion"`，`data.delete_after` 是 RFC3339。
  - `TestMe_PendingShowsState`：缓冲期 `GET /me` 200，带两个字段；`active` 时 `account_state == "active"`、`delete_after == null`。
  - `TestOnboarding_PendingBlocked`：缓冲期 `POST /me/onboarding` → 403 `ACCOUNT_PENDING_DELETION`。
- [ ] **Step 3: 运行**，预期 FAIL。
- [ ] **Step 4: 实现**：`Request` 一个事务里 `LockAccount` → 按状态分支 → `MarkPendingDeletion`、`RevokeAllTokens`、`DeleteDevices`。`Restore` 遇到已过期的情形本任务先返回 `ErrAccountDisabled`，Task 5 改为先做最终处理。
- [ ] **Step 5: 运行** `go test -p 1 ./internal/service/ ./internal/handler/ -run 'Request|Restore|DeleteMe|Me_|Onboarding'`，预期 PASS。

---

### Task 3: 两种通知、`member.leaving` 与名牌标记

**Files:**
- Modify: `internal/model/room.go`、`internal/repository/room_member_repo.go`、`internal/repository/room_repo.go`、`internal/service/push_rules.go`、`internal/service/push_service.go`、`internal/service/push_dispatcher.go`、`internal/service/events.go`、`internal/service/deletion_service.go`、所有实现 `Notifier` 的测试替身
- Test: `internal/service/push_rules_test.go`、`push_service_test.go`、`push_dispatcher_test.go`、`deletion_service_test.go`、`internal/repository/join_repos_test.go`

**Interfaces:**
- Produces（`model.MemberInfo`）：`LeavingAt *time.Time \`json:"leaving_at"\``，`ListMembers` 与 `ListForMember` 用 `case when u.status='pending_deletion' then u.delete_after end` 填。
- Produces（`service`）：
  ```go
  const PushMemberLeaving = "member_leaving"; const PushMemberReturned = "member_returned"
  const EventMemberLeaving = "member.leaving" // KindTransient，不带 seq；Data: room_id, user_id, leaving_at (RFC3339 或 nil)
  // Notifier 新增：
  Leaving(ctx context.Context, roomID, actorID string, others []string, at time.Time)
  Returned(ctx context.Context, roomID, actorID string, others []string, at time.Time)
  ```
- `DeletionService` 新增依赖：`WithNotify(rooms RoomLister, pub Publisher, n Notifier)`，其中 `RoomLister` 是 `ListForMember(ctx, userID) ([]model.RoomDetail, error)`。

- [ ] **Step 1: 写失败的测试**：
  - `push_rules_test.go` `TestPushText_LeavingReturned`：五语种逐条等于 spec 第 7 节的表（`{name}` 替换成 `Mika`）。
  - `push_service_test.go` `TestPushSend_LeavingSkipsMergeAndCap`：先让同屋合并窗口打开、每日计数到 10，再发 `member_leaving` → 照常送达；夜间仍丢弃（`reason = quiet`）。
  - `push_dispatcher_test.go` `TestDispatcher_LeavingSkipsBlocked`：`others` 里有屏蔽过他的人 → 只给其余人入队。
  - `deletion_service_test.go` `TestRequest_NotifiesRoommates`：他在自己小屋和别人小屋各有一名同屋 → 两间房各一次 `Leaving`，`others` 不含他；两条 `member.leaving` 事件，`leaving_at` 等于 `delete_after`。`TestRestore_NotifiesReturned` 同理，`leaving_at` 为 nil。
  - `join_repos_test.go` `TestListMembers_LeavingAt`：缓冲期成员的 `LeavingAt` 等于 `delete_after`，其他人为 nil。
- [ ] **Step 2: 运行**，预期 FAIL。
- [ ] **Step 3: 实现**：文案进 `pushCopy`；`gates` 开头对两种新 kind 直接返回 `""`；FCM `tag` 用 `room_id`；dispatcher 两个方法仿照 `Kicked`（`reachable` 过滤后每人 `b.push`，事件 key `roomID:actorID:at.UnixMilli()`）；`Request` / `Restore` 在提交后，对每间在席小屋发事件并调 `Leaving` / `Returned`（`context.WithoutCancel`）。
- [ ] **Step 4: 运行** `go test -p 1 ./internal/service/ ./internal/repository/`，预期 PASS。

---

### Task 4: 缓冲期内的行为（收信、入房、系统打卡）

**Files:**
- Modify: `internal/repository/message_repo.go`、`internal/service/join_service.go`、`internal/service/checkin_service.go`
- Test: `internal/service/chat_service_test.go`、`join_service_test.go`、`checkin_service_test.go`

**Interfaces:**
- `MessageRepo.ActiveRecipients` 的条件改为 `u.status in ('active','pending_deletion')`（名字不改）。
- `JoinService.checkEligible`：目标小屋房主 `users.State` 为 `pending_deletion` → `ErrCodeInvalid`。
- Produces：`func (s *CheckinService) SystemCheckin(ctx context.Context, userID, roomID string) (model.CheckinResult, error)`：跳过 `active` 检查（用 `LoadProfile` 只要求 `pending_deletion` 或 `active`），不调 `nudge`；其余与 `Checkin` 共用一个内部函数 `checkin(ctx, userID, roomID string, system bool)`。

- [ ] **Step 1: 写失败的测试**：
  - `TestSend_PendingReceiverGetsDelivery`：同屋发小屋通知 → 缓冲期成员有 delivery 行，`target_lang` 是他的母语。
  - `TestSend_DMToPendingAllowed`：私聊缓冲期成员成功（不再 422）。
  - `TestJoin_PendingOwnerRoomRejected`：用缓冲期房主小屋的码入房 → `ErrCodeInvalid`，码仍是 `unused`；房主撤销后同一个码能用。
  - `TestSystemCheckin_NoNudgeNoBonus`：两人小屋，另一人已打卡 → 系统替缓冲期成员打卡，`EnergyGained == 10`、`BonusGained == 0`；notifier 的 `CheckedIn` 没被调用；同一天再调 `Already == true`。
  - `TestSystemCheckin_BadZoneIsUTC`：`tz` 为乱写的值 → 按 UTC 日期落 `local_day`，不报错。
- [ ] **Step 2: 运行**，预期 FAIL。
- [ ] **Step 3: 实现**上面三处。
- [ ] **Step 4: 运行** `go test -p 1 ./internal/service/ ./internal/repository/`，预期 PASS。

---

### Task 5: 最终处理，以及登录 / 刷新 / 撤销遇到过期

**Files:**
- Modify: `internal/repository/user_repo.go`、`internal/repository/account_cleanup_repo.go`、`internal/repository/room_member_repo.go`、`internal/repository/room_repo.go`、`internal/service/deletion_service.go`、`internal/service/auth_service.go`、`internal/handler/auth_handler.go`、`internal/model/auth.go`
- Test: `internal/service/deletion_finalize_test.go`（新）、`auth_service_test.go`、`internal/handler/auth_handler_test.go`

**Interfaces:**
- Produces（repository）：
  ```go
  UserRepo.SealDeletion(ctx, userID string, at time.Time) error // status=deleted，deleted_at=at，delete_after 不动
  UserRepo.Scrub(ctx, userID string) error                 // spec 9 第 3 步的字段置 null，delete_after=null
  UserRepo.DueDeletions(ctx context.Context, now time.Time, limit int) ([]string, error)
  AccountCleanupRepo.DeleteIdentities / DeleteTokens / DeleteBlocks(ctx, userID string) error
  RoomRepo.Close(ctx, roomID string) error                 // status=closed, member_count=0
  ```
  他在席的小屋用现有 `RoomRepo.ListForMember`（`IsOwner` 区分）。
- Produces（`DeletionService`）：
  ```go
  WithRooms(m RoomLeaver) // RoomLeaver: Leave(ctx, userID, roomID string) error; Dissolve(ctx, ownerID, roomID string) (model.RoomSummary, error) —— 即 *ManageService
  func (s *DeletionService) Finalize(ctx context.Context, userID string) (bool, error) // 条件不满足返回 false, nil
  func (s *DeletionService) FinalizeDue(ctx context.Context, limit int) (int, error)
  ```
- Produces（`model.LoginResult`）：新增 `AccountState string`、`DeleteAfter *time.Time`；登录 / 刷新响应 `user` 对象加 `account_state`、`delete_after`。
- `AuthService.WithDeletion(f interface{ Finalize(ctx context.Context, userID string) (bool, error) })`。

- [ ] **Step 1: 写失败的测试** `deletion_finalize_test.go`（注入时钟，先 `Request`，再把时钟拨到 `t0+72h`）：
  - `TestFinalize_LeavesAndCloses`：他是 A 小屋成员、B 小屋房主（B 里还有一人 C、一张未用的码）→ A 里席位 `left_reason='left'`；B 里 C 被移出（`dissolved`）、码 `void`、房主席位离开、`rooms.status='closed'`、`member_count=0`；C 收到一次 `Dissolved` 通知。
  - `TestFinalize_ScrubsProfile`：`users` 里 spec 9 第 3 步列的字段全为 null，`status='deleted'`；`auth_identities`、`refresh_tokens`、`devices`、`blocks`（两个方向）里没有他；`messages` 里他发的信还在，`ListMembers` / 拉消息时 `nickname == nil`。
  - `TestFinalize_NotYetDue`：`t0+71h` → 返回 `false`，什么都没变。
  - `TestFinalize_NotOnboarded`：没 onboarding 的人 → 只抹资料，不报错。
  - `TestFinalize_ResumesAfterPartialRun`：先手动调一次 `Dissolve` 模拟做到一半，再 `Finalize` → 成功，C 没有收到第二次通知。
  - `TestFinalize_RacesRestore`：20 轮，每轮新账号；`Restore` 用时钟 `t0+72h-1ms`、`Finalize` 用时钟 `t0+72h`（两个服务实例）并发跑 → 每轮结束时账号要么 `active` 且席位完整，要么 `deleted` 且不在任何小屋；不会出现 `active` 却已离开小屋。
- [ ] **Step 2: 写失败的测试** `auth_service_test.go`：
  - `TestLogin_PendingGetsTokens`：缓冲期登录 → 有 token，`AccountState == "pending_deletion"`。
  - `TestLogin_ExpiredPendingStartsFresh`：过期未处理 → 返回的 `UserID` 不同于旧 id，`Onboarded == false`；旧账号 `deleted`。
  - `TestRefresh_ExpiredPendingDisabled`：→ `ErrAccountDisabled`。
  - `TestRestore_ExpiredFinalizes`（`deletion_finalize_test.go`）：→ `ErrAccountDisabled`，账号 `deleted`。
- [ ] **Step 3: 运行**，预期 FAIL。
- [ ] **Step 4: 实现** `Finalize`，分三段：
  1. **封口**（短事务）：`LockAccount`；若 `pending_deletion` 且 `delete_after <= now` → 改为 `status='deleted'`、`deleted_at=now`，**`delete_after` 保留**（表示“还没抹完”）；若已是 `deleted` 且 `delete_after` 非空 → 上次没做完，继续；其余返回 `false`。封口之后 `Restore`（只认 `pending_deletion`）一定失败，所以不会出现“撤销成功但已离开小屋”，与各进程时钟差多少无关。
  2. **离开**：对别人的小屋逐个 `Leave`、自己的小屋 `Dissolve`（对“已不在席 / 已解散”本来就是成功，可重入）。
  3. **抹资料**（一个事务）：房主席位 `members.Leave(own, uid, "left")`、`RoomRepo.Close`、删身份 / token / 设备 / 屏蔽、`Scrub`（置 `delete_after = null`）。关闭与抹资料同一事务，重跑时自己的小屋已不在 `ListForMember` 里，不会再被 `Dissolve`（其末尾的 `Reset` 会把小屋改回 open）。

  `UserRepo.DueDeletions` 的条件：`(status='pending_deletion' and delete_after <= now) or (status='deleted' and delete_after is not null)`；迁移里的部分索引相应改为 `where delete_after is not null`。`LoginWithIdentity`：`State` 读到过期的 `pending_deletion`，或 `deleted` 且身份还在（上次没做完）→ `Finalize` → 重新 `findOrCreateUser`。
- [ ] **Step 5: 运行** `go test -p 1 ./internal/service/ ./internal/handler/ ./internal/repository/`，预期 PASS。

---

### Task 6: worker 清理循环与 30 天清理

**Files:**
- Create: `internal/service/retention_service.go`、`internal/task/cleanup_task.go`
- Modify: `internal/repository/message_repo.go`、`internal/repository/mod_flag_repo.go`、`internal/repository/user_repo.go`、`internal/service/deletion_service.go`、`internal/platform/metrics/metrics.go`、`cmd/worker/main.go`
- Test: `internal/repository/retention_repo_test.go`（新）、`internal/service/deletion_service_test.go`、`internal/task/task_test.go`

**Interfaces:**
- Produces（repository）：
  ```go
  MessageRepo.PurgeBefore(ctx context.Context, before time.Time, batch int) (int, error)
  // delete from messages where id in (select id from messages m where created_at < $1
  //   and not exists (select 1 from reports r where r.message_id = m.id and r.status = 'open')
  //   order by created_at limit $2 for update skip locked)
  ModFlagRepo.PurgeReviewedBefore(ctx context.Context, before time.Time, batch int) (int, error) // status='reviewed'
  UserRepo.InGrace(ctx context.Context, now time.Time) ([]string, error) // pending_deletion 且 delete_after > now
  ```
- Produces（service）：
  ```go
  const RetentionPeriod = 30 * 24 * time.Hour
  func NewRetentionService(msgs MessagePurger, flags ModFlagPurger, now func() time.Time) *RetentionService
  func (s *RetentionService) PurgeMessages(ctx context.Context) (int, error)  // 最多 20 批 × 1000，一批不满即停
  func (s *RetentionService) PurgeModFlags(ctx context.Context) (int, error)
  func (s *DeletionService) WithCheckin(c interface{ SystemCheckin(ctx context.Context, userID, roomID string) (model.CheckinResult, error) })
  func (s *DeletionService) AutoCheckins(ctx context.Context) (int, error)    // InGrace × ListForMember
  ```
- Produces（task）：
  ```go
  type CleanupStep struct { Name string; Run func(ctx context.Context) (int, error) }
  func RunCleanup(ctx context.Context, every time.Duration, steps []CleanupStep, log *slog.Logger)
  ```
  步骤顺序：`auto_checkin`、`finalize`（`FinalizeDue(ctx, 100)`）、`purge_messages`、`purge_mod_flags`。每步独立 `safego.Do`，记 `metrics.Cleanup.WithLabelValues(step, "ok"|"error")`，处理数 > 0 打一条 Info。
- 指标：`Cleanup = counter("petbridge_cleanup_total", "Cleanup steps by outcome.", "step", "result")`。

- [ ] **Step 1: 写失败的测试**：
  - `TestPurgeMessages_BatchedAndKeepsOpenReports`：插 2500 条 31 天前的消息（其中 1 条有 `open` 举报、1 条有 `resolved` 举报）和 5 条 29 天前的 → `PurgeBefore(batch=1000)` 第一次删 1000；`RetentionService.PurgeMessages` 跑完后只剩 open 举报那条与 29 天的 5 条；对应 deliveries 级联消失。
  - `TestPurgeModFlags_KeepsOpen`：31 天前 `open` 与 `reviewed` 各一条 → 只删 `reviewed`。
  - `TestAutoCheckins_AllSeatedRooms`：缓冲期成员在两间小屋 → 两间各一条今天的打卡；再跑一次总数不变；已过期的人不打。
  - `TestRunCleanup_StepErrorDoesNotStopOthers`（`task_test.go`）：第一步返回错误、第二步计数 → 第二步仍被调用。
- [ ] **Step 2: 运行**，预期 FAIL。
- [ ] **Step 3: 实现**，并在 `cmd/worker/main.go` 装配：worker 里建 `PushDispatcher`（`users, blocks, q, pushstore`）、`ManageService`（与 api 相同的参数，`WithNotifier`）、`CheckinService`（`WithNotifier`）、`DeletionService`、`RetentionService`；`go task.RunCleanup(cleanupCtx, 5*time.Minute, steps, log)`，退出时与 sweeper 一样等它结束。
- [ ] **Step 4: 运行** `go test -p 1 ./internal/... ./cmd/...`（后台），预期 PASS；`go vet ./...` 干净。手动：`task run` 起 api + worker，用 dev 登录一个账号 `DELETE /me`，再登录看到 `pending_deletion`，`POST /me/restore` 后 `GET /me` 为 `active`。

---

### Task 7: 契约与文档

**Files:**
- Modify: `api/openapi.yaml`（版本 0.9.0）、`internal/server/contract_test.go`、`README.md`（如有接口清单）
- Modify（两个仓库，六份文件逐字节一致）：后端 TRD、前端 TRD、PRD 与三份变更记录

- [ ] **Step 1: openapi**：`DELETE /me`、`POST /me/restore`；`Profile` 加 `account_state`（enum `active`、`pending_deletion`）与 `delete_after`（nullable date-time）；登录 / 刷新响应 `user` 加同两项；`MemberInfo.leaving_at`；错误码 `ACCOUNT_PENDING_DELETION`。`contract_test.go` 覆盖两个新路由。运行 `go test -p 1 ./internal/server/`，预期 PASS。
- [ ] **Step 2: 后端 TRD v1.19**：按 spec 第 14 节逐项改；第 13 章“消息保留”改为“30 天整行删除，open 举报指向的消息与未复核的审核记录留到处理完”，“账号删除”改为 3 天反悔期 + 到期立即抹资料；第 5 章目录加 `deletion_service.go`、`retention_service.go`、`cleanup_task.go`；17 章写“v1.19：B7b 完成”；非目标里写数据导出与网页删除入口放 B8。表头版本列表最上面加一行，配套文档引用改为前端 v1.17、PRD v1.15。
- [ ] **Step 3: 前端 TRD v1.17**：spec 第 12 节全部内容（删除入口、挽留页与文案、`ACCOUNT_PENDING_DELETION` 处理、名牌标记、“已注销用户”五语种、两种新推送 kind 的点击跳转）。
- [ ] **Step 4: PRD v1.15**：账号删除写清 3 天反悔期、挽留页、同屋通知、到期离开与解散；数据保留改为 30 天删除、未处理的举报证据保留到处理完。
- [ ] **Step 5: 三份变更记录**：用户的决定逐条（spec 第 1 节），【我的决定】单列。复制到 `../PetBridge_frontend`，用 `cmp` 确认六份文件两边一致。
- [ ] **Step 6: 全量验证**：`go build ./...`、`go vet ./...`、`go test -p 1 ./...`（后台）全部通过；停下，交用户审阅。
