# 设计：小屋通知的回复与表情 + 通知中心

日期：2026-12-10
状态：草稿，待用户审阅
上游：后端 TRD 7.4（消息）、第 9 章（WebSocket 帧）；B4 设计 5.2–5.4；B5 消息设计；B7a 设计 6.1（推送触发点）

标注【我的决定】的地方用户没有明确说过，审阅时请重点看。

## 1. 意图

小屋里有人发通知或提问（例：“tomorrow badminton ok guys?”）时，其他人现在只能再发一条新通知，看不出在回哪一条。用户要两件事：

1. **在每条小屋通知下面直接回应楼主**：点表情，或打字回复。全屋公开，像留言串。
2. **一个通知中心**：聊天页右上角的铃铛，收集所有通知事件，未读有底色和红点，已读后恢复普通样式。现有手机推送不变，通知中心是另外一份完整记录。

## 2. 目标 / 非目标 / 反目标

**目标**
- 回复挂在原通知下，全屋可见，按每个接收者的语言**只翻译、不润色**。
- 表情反应全屋可见，按表情计数，可点可取消。
- 通知中心记录除私信外的所有事件，**不受推送限流影响**（每天 10 条、23–8 点静音、在线不推，这些都只影响手机推送，不影响通知中心）。
- 逐条已读 + 全部已读；铃铛未读只显示红点。

**非目标**
- 回复的回复（只有一层）。
- 私信的回复 / 表情；私信进通知中心。
- 自定义表情、任意 emoji。
- 回复的润色。
- 改动现有推送的文案、触发、限流。

**反目标**（技术上能跑也算失败）
- 通知列表被回复刷屏：回复绝不能作为独立通知出现在通知列表里，也不能算“最新一封信”、不能占每天 10 条通知名额。
- 一条热门通知的表情刷满通知中心。
- 屏蔽关系被绕过：被我屏蔽（或屏蔽我）的人的回复、表情、通知中心条目我都不应看到。
- 推送被拦掉的事件在通知中心里也找不到。

## 3. 约束

- 消息管线（翻译、审核、撤回、举报、30 天清理）已经稳定，复用，不另起一套。
- 每人最多在 2 个小屋（B4 5.3），通知中心跨小屋。
- 推送接收人由 `PushDispatcher` 决定（`reachable` 过滤屏蔽）；限流在 worker 里（B7a 6.3）。
- 文档：PRD + 两份 TRD 同步，变更说明进变更记录文件，两个仓库六份文件一致（用户长期要求）。

## 4. 方案

**回复**：只有一种合理做法——回复是一条 `scope='room'`、带 `parent_id` 的消息，复用整条消息管线。另起回复表要把翻译、审核、撤回、清理重写一遍，不考虑。

**表情**：独立小表 `notice_reactions`。

**通知中心**（用户已选 A）：
- **A. 事件发生时写记录（采用）**：新表 `inbox_items`，在推送触发的同一处、限流之前给每个接收者写一行，带 `read_at`。完整、逐条已读、清理都简单。代价：多一张表，每个事件写“接收人数”行，小屋人少可忽略。
- B. 打开时从现有表拼：被移出 / 解散 / 邀请码失效没有历史记录，拼不出来；逐条已读做不到。否决。

## 5. 已定的设计

### 5.1 回复：数据

迁移 0012：
- `messages` 加 `parent_id uuid null references messages(id) on delete cascade`，加索引 `(parent_id, id)`。
- 约束：`parent_id` 非空时 `scope = 'room'`。
- 只能回复顶层通知：服务端校验父消息 `scope='room' and parent_id is null`，且与回复同一 `room_id`，否则 `VALIDATION_FAILED`。父消息已撤回 / 已清理 / 发信人对我屏蔽 → `NOT_FOUND`（不泄露存在性）。
- 回复写入时 `polish_requested=false`；所有 delivery 的 `polish_status='none'`；`ClaimPolish` 对 `parent_id` 非空的消息一律拒绝（【我的决定】返回 `VALIDATION_FAILED`）。
- 回复 kind 只允许 `text`（【我的决定】：快捷短语 Good morning 等是发通知用的，回复里不出现）。

### 5.2 回复：发送与限额

- 复用发消息接口，请求体加可选 `parent_id`。幂等（`client_msg_id`）、审核、翻译、`message.new` / `message.translated` 事件全部照旧；事件负载里多一个 `parent_id` 字段，前端据此挂到对应通知下。
- `CountNotices` 只数 `parent_id is null`：回复不占每天 10 条通知名额。
- 回复另有限额：每人每小屋每本地日 **30 条**（【我的决定】，常量 `replyDailyLimit`），超出返回现有的 `RateLimitedError`，新 Reason `ReasonReplyDaily`。
- 推送：回复只推给**楼主**（父消息发信人），新 kind `notice_reply`（文案见 5.6）。其他成员不推送。楼主自己回复不推送。
  - 推送规则【我的决定】：`notice_reply` 与 `message`、`member_joined` 一样走同房间合并窗口，并计入每天 10 条推送上限。这是新 kind 进入现有规则，不改现有规则（非目标仍成立）。反目标里的“不占 10 条”指的是**发通知名额**（`CountNotices`），不是推送上限。
  - 回复走 `PushDispatcher` 的新方法 `Reply`，不走 `Letter`：不给全屋推送，也不刷新 Widget（回复不算最新一封信）。

### 5.3 回复：读取与同步

**前端是本地库同步模型**（drift `chat_database.dart`；`ChatSync` 用 `GET /rooms/{id}/messages?after=<cursor>` 不带 scope 追赶）。所以【我的决定】回复**照常同步进本地库**：
- `MessageView` 增加 `parent_id`（顶层为 null）；`message.new` / `message.translated` / `message.removed` 负载同样带出。追赶接口不过滤回复，回复和通知一起按游标同步下来。
- 前端本地库 messages 表加 `parent_id` 列（drift schema 升版本）。通知页只查 `parent_id is null`；回复数、最近 2 条回复都在本地按 `parent_id` 算。
- 未读：`unread.dart` / `Conversations.lastReadId` 只数 `parent_id is null`，回复不算未读通知（回复的提醒交给通知中心）。
- 服务端 `ListForViewer` 在 `scope=room` 过滤时加 `and m.parent_id is null`（给显式按 scope 查的调用方用）；`LatestLetter` 排除回复。
- 新接口 `GET /api/v1/rooms/{rid}/messages/{mid}/replies?before=&after=&limit=`：分页返回某条通知的回复，升序。用于回复页补齐本地缺失的旧回复（例如加入小屋前的历史已在本地之外）。

**撤回**：现有代码没有用户撤回，只有审核撤回（`TranslationService.withdraw` → `WithdrawMessage`）。所以：
- 回复也会被审核撤回，走原路径，无改动。
- 父通知被审核撤回时，`WithdrawMessage` 级联标记其全部回复为 block，并对回复的各接收者也发 `message.removed`。【我的决定】：回复不能脱离原帖单独存在。
- 用户主动撤回不在本次范围。
- 回复可单独举报，走现有举报接口，无改动。

**30 天清理**：`PurgeBefore` 现在跳过有未处理举报的消息（B7b 10）。改为：父通知若**它自己或任一回复**有未处理举报，整串跳过；否则父通知删除时 `on delete cascade` 带走回复。回复自己到期也按原规则删（父未到期时）。

### 5.4 表情

迁移 0012：

```
notice_reactions(
  message_id uuid references messages(id) on delete cascade,
  user_id    uuid references users(id) on delete cascade,
  emoji      text check (emoji in ('👍','❤️','😂','😮','😢','🙏')),
  created_at timestamptz not null default now(),
  primary key (message_id, user_id, emoji)
)
```

- `PUT /api/v1/rooms/{rid}/messages/{mid}/reactions/{emoji}` 加，`DELETE` 同路径取消；都幂等。emoji 用 URL 编码；服务端另接受短名 `thumbs_up|heart|joy|wow|sad|pray`【我的决定：路径用短名更稳，存库存短名，前端映射显示】。
- 只能对顶层小屋通知加表情；自己的通知也可以点。非成员 → `ROOM_NOT_FOUND`。
- 读取：`GET /api/v1/rooms/{rid}/reactions?ids=<逗号分隔的通知 id，最多 100>` 返回 `{message_id: [{emoji, count, mine}]}`，只计与我无屏蔽关系的人。前端在打开通知页、收到 `room.snapshot`/`resync` 后，对当前可见的通知批量拉取，存在内存或本地表里。
- 实时：新瞬时事件 `notice.reaction`，`d = {room_id, message_id, emoji, user_id, op: add|remove}`，发给房间在席订阅者（按屏蔽过滤）。前端据此增减计数。瞬时事件不带 seq，断线期间丢的由上面的重新拉取补回。
- 表情不推送到手机。

### 5.5 通知中心：数据

迁移 0012：

```
inbox_items(
  id          uuid primary key,          -- uuidv7，按时间排序
  user_id     uuid not null references users(id) on delete cascade,
  room_id     uuid null,                 -- 解散后房间可能不存在，不加外键
  kind        text not null,
  actor_id    uuid null,
  message_id  uuid null,                 -- 回复/表情/新通知指向的顶层通知
  agg_key     text null,                 -- 表情合并用
  actor_count int not null default 1,    -- 表情合并后的人数
  created_at  timestamptz not null,
  updated_at  timestamptz not null,
  read_at     timestamptz null
)
index (user_id, updated_at desc)
unique (user_id, agg_key) where agg_key is not null
partial index (user_id) where read_at is null
```

**kind 与接收人**（接收人 = 与推送完全相同的一组人，经 `reachable` 屏蔽过滤，但**在限流之前**写入）：

| kind | 何时 | 谁收到 |
| :-- | :-- | :-- |
| `notice_new` | 有人发小屋通知 | 小屋其他成员 |
| `notice_reply` | 有人回复通知 | 楼主 |
| `notice_reaction` | 有人对通知点表情 | 楼主（合并，见下） |
| `member_joined` | 有人进小屋 | 其他成员 |
| `kicked` / `dissolved` | 被移出 / 小屋解散 | 当事人 |
| `code_void` | 邀请码因满员失效 | 持码人 |
| `checkin_nudge` | 有人打卡 | 与推送相同（尚未打卡的成员） |
| `member_leaving` / `member_returned` | 申请注销 / 撤回注销 | 其他成员 |

私信（`PushMessage` 且 `dm=true`）不写。自己的动作不写给自己（`reachable` 已排除 actor）。

**表情合并**：`agg_key = 'reaction:' || message_id`。同一通知的表情 upsert 成一行：`actor_id` 更新为最新点的人，`actor_count` 为当前点过表情的不同人数（不含屏蔽），`updated_at = now()`，`read_at = null`（重新变未读）。取消表情不改这一行（用户已定）。

**写入位置**：在 `PushDispatcher` 的各方法里、`b.push` 旁边写 inbox，使用同一个 `reachable` 屏蔽过滤结果。`notice_new` 在 `Letter`（`dm=false`）里写；`notice_reply` 在新方法 `Reply` 里写；`notice_reaction` 由表情服务调新方法 `Reacted` 写（只写 inbox，不推送）。
- inbox 写入**先于**推送入队，并且不受 `b.failed` 影响：Redis 入队失败不能连带丢掉 inbox 行。
- 屏蔽查询失败时（`reachable` 返回 ok=false）推送和 inbox 一起不写，记 warn（与现在推送同等级；屏蔽关系读不出时宁可不发，也不能发给被屏蔽的人）。
- inbox 写失败只记 warn，不影响主流程。

**实时**：写入后给接收者发个人事件 `inbox.new`，`d = {item}`（同列表项结构），投给该用户所有连接，不管订阅（同 `room.kicked` 的投递规则）。

**清理**：`RetentionService` 增加一步，删除 `updated_at < now() - 30 天` 的行。

### 5.6 通知中心：接口与文案

- `GET /api/v1/inbox?before=&limit=`：按 `updated_at desc, id desc` 分页。每项：`id, kind, room_id, room_owner_nickname(可空), actor{user_id,nickname,pet_type}, actor_count, message_id, excerpt(可空), created_at, updated_at, read`。
  - 小屋没有名字字段，App 现在显示为“{房主昵称}'s room”。所以条目带 `room_owner_nickname`，前端用现有同一句文案拼出小屋名【我的决定】。解散的小屋只是重置、不删除，`room_id` 一直有效，可以照查房主。
  - `excerpt`：对 `notice_new` / `notice_reply` 给出该消息对我的译文（无译文时原文），截断 60 字【我的决定】。
  - 读取时再过滤：当前有屏蔽关系的 actor 的条目不返回；指向的消息已被审核撤回（`mod_status='block'`）或已清理的 `notice_new` / `notice_reply` 条目不返回【我的决定】，避免泄露被拦文字，也避免点进去是空的。`notice_reaction` 指向的通知不存在时同样不返回。
  - 文案由**前端**按 kind 本地化渲染（例：“laofan 回复了你的通知”“mimi 等 3 人对你的通知点了表情”），后端只给结构化数据【我的决定：五种语言的文案在前端 l10n 维护，避免后端再多一套文案】。
- `GET /api/v1/inbox/unread`：`{has_unread: bool}`，App 启动与回到前台时调用。
- `POST /api/v1/inbox/{id}/read`：单条已读，幂等。
- `POST /api/v1/inbox/read-all`：全部已读。
- 推送文案新增 `notice_reply` 一种（五种语言），例：zh-Hans “{name} 回复了你的通知 💬”。

### 5.7 前端

**通知页**（`notice_page.dart`）每条通知下方：
```
│ 👍 3   😂 1   [+😀]               │  我点过的表情高亮；点一下加/取消
│ ─────────────────────────────── │
│ 🐶 laofan  明天几点？             │  最近 2 条回复（只显示译文，可切原文）
│ 🐱 mimi    我可以！               │
│ 查看全部 5 条回复                  │  >2 条时出现，进入回复页
│ [ 回复楼主…              ] [发送]  │
```
- `[+😀]` 弹出 6 个固定表情。
- 回复输入框：点“回复”后才展开（【我的决定】：每条都常驻输入框太占地方），默认收起成一个“回复”文字按钮。
- 回复页：顶部是原通知，下面全部回复，底部输入框。
- 回复的翻译 / 原文切换复用现有组件，不显示润色按钮。

**铃铛**：聊天页顶栏右侧，有未读时右上角红点。

**通知中心页**：列表，未读行有底色 + 右侧红点，已读行普通样式；右上角“全部已读”；点一行 → 标记已读 + 跳转：
- `notice_new` / `notice_reply` / `notice_reaction` → 通知页并滚动定位到该通知（回复则打开回复页）
- `member_joined` / `checkin_nudge` / `member_leaving` / `member_returned` → 该小屋首页
- `kicked` / `dissolved` / `code_void` → 不跳转，只标记已读
- 目标通知已不存在（撤回 / 清理）→ toast “该通知已不存在”

每行显示小屋名（跨小屋，“{房主昵称}'s room”，同现有文案）。

**本地库**：drift messages 表加 `parent_id`；通知页、未读、聊天列表预览都只看 `parent_id is null`。

## 6. 文档同步

PRD（新功能条目）、后端 TRD（7.4 消息字段、新表、新接口、第 9 章新帧、推送 kind）、前端 TRD（通知页、铃铛、通知中心、事件处理）；变更说明写进变更记录文件；两个仓库共六份保持一致。

## 7. 测试

- repo：回复不进 `scope=room` 列表 / 不进 LatestLetter / 不计入 CountNotices；追赶接口带出 `parent_id`；审核级联撤回；清理时有举报的回复保住整串；表情幂等、计数与屏蔽过滤；inbox 合并 upsert、已读、读取过滤（屏蔽 / 撤回）、30 天清理。
- service：回复限额 30；回复不能润色；不能回复回复 / 私信；inbox 在推送被限流、Redis 入队失败时仍写入；私信不写 inbox；屏蔽过滤；`notice_reply` 的推送合并与计数。
- handler：新接口的参数校验与错误码。
- 前端：通知页回复 / 表情交互、铃铛红点、通知中心已读样式与跳转。

## 8. 留给实现者

- 迁移的具体 SQL 与索引名、uuidv7 生成沿用现有工具。
- 表情计数在前端存内存还是本地表。
- `notice.reaction` 是否需要节流合并（预期量很小，先不做）。
- 前端状态管理与现有 `conversation.dart` 的整合方式。
