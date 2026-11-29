# B7a 设计：触达（推送、Widget 快照、分享卡）

日期：2026-11-29
状态：草稿，待用户审阅
上游：后端 TRD v1.17（6.1、7.2、7.5、7.6、7.7、7.8、8、12.2、15.4、17 章）、前端 TRD v1.15（第 14、15 章，567、1035、1052 行）、PRD v1.13 F2.5 / F2.8 / F5.4 / F5.5 / F5.6

标注【我的决定】的地方用户没有明确说过，审阅时请重点看。

## 1. 背景与目的

TRD 17 章的 B7 是“推送、Widget 快照、分享卡片数据、账号删除”。本次拆成两段：**B7a 触达**（本文）和 **B7b 合规**（账号删除、消息 30 天脱敏、`mod_flags` 30 天清理、定时任务，另写设计）。

用户的目的（2026-11-29）：先做**熟人内测**。用户自己用安卓手机，和电脑连同一个 Wi-Fi。要让其他用户**不打开 App 也能收到通知**，所以要**真的接 Firebase**，不是只打日志。

用户决定：

1. 先做触达，再做合规。
2. 接真实的 FCM（HTTP v1）。没配凭据时只打日志（TRD 原有设计），配上就真发，后端不用再改。
3. 通知**只写事件，不带消息内容**，例如“Mika 给你寄来一封信 ✉️”。
4. 打卡提醒：**有人打卡后，提醒同屋今天还没打卡的人**，每人每间小屋每天最多一次；单人小屋不提醒。
5. Widget 快照的最新一封信**显示发信人昵称**（不带内容）。
6. 用户**在线（App 在前台）时也要提示，但不震动**；**不在线时推系统通知，要震动**。前台提示用 **App 内顶部横幅**，3 秒自动消失，不进通知栏。
7. 推送链路用**方案 1**：业务提交后入一个异步任务，worker 判断规则后调 FCM。
8. 用户确认了这几条复述：推送触发场景（收到信、有人进小屋、被移除、满员后码失效、打卡提醒）；在线不推 FCM；同屋 5 分钟只推第一条；夜间直接丢弃；每天 10 条后丢弃；多台设备都推；token 失效删登记；Widget 与分享卡的内容。

## 2. 现状（B6c 之后，main `4e7e36f`）

- 迁移到 `0007`。`devices` 表在 0001 就建了（`id, user_id, platform, push_token, locale, widget_installed, last_seen_at`），但没有任何代码读写它，也**没有能对应到客户端的设备标识列**。
- 登录时客户端可选地传 `device_id`（≤128 字符），只存在 `refresh_tokens.device_id`。access token 里没有设备信息。
- `POST /auth/logout` 只吊销 refresh token 族，不碰设备。
- presence：`PresenceService.Status(userID)` 读 Redis 里的连接计数（Redis 出错时读本机 Hub）。worker 没有 Hub，只能读 Redis。
- 前端：App 进入后台**立即**断开 WS（前端 TRD 567 行），所以“有 WS 连接”≈“App 在前台”。
- 前端未读已在本机计算（F3，`last_read_id`），服务端已读接口没有使用方。
- `InviteCodeRepo.VoidUnusedForRoom` 已返回被作废码的持有者，`joinEvents` 据此给持有者发 `code.invalidated`（KindPersonal）。
- 事务提交后的工作统一用 `context.WithoutCancel` + `afterCommitTimeout`（B6c）。
- 一个用户最多在 2 间小屋在席（自己的 + 1 间，`ROOM_LIMIT`）。
- worker 目前只跑 asynq（翻译、润色）和每 60 秒一次的补偿扫描。
- `.env.example` 已有 `FCM_CREDENTIALS_FILE=`；`APP_HOST` 真机联调时要改为 `0.0.0.0`。
- 前端没有装 `firebase_messaging` / `home_widget`，没有 Firebase 项目。

## 3. 目标、非目标、反目标

**目标**
1. `PUT /devices/current`：登记推送 token、手机语言、是否装了 Widget。登出时清掉这台设备的 token。
2. 推送：五种触发（收到信、有人进小屋、被移除、满员后码失效、打卡提醒），按第 6 节的规则过滤，经 FCM HTTP v1 发到用户每台设备。
3. Widget 静默刷新推送 `widget.refresh`。
4. `GET /widget/snapshot`（≤2KB，ETag / 304）。
5. `GET /codes/{code}/share-card`。
6. 通知文案五语种在本文定死。
7. 前端 TRD 写清 F5 要做的：通知渠道（震动）、token 上报、前台横幅、点击跳转。

**非目标**
- 已读 `POST /deliveries/{id}/read`：没有使用方，继续往后放（用户同意了这个提议）。
- 通知带消息内容（以后可做成设置开关）。
- iOS / APNs（需要 Apple 开发者账号）。代码不区分平台，iOS 只是现在没有凭据，没有验证过。
- Widget 自己定时拉 `GET /widget/snapshot`（前端 TRD 列为 P1，要共享令牌）。
- 服务端的推送开关、免打扰时段设置：开关在客户端，关掉就上报空 token（见 5.2）【我的决定】。
- 夜间消息早上补发、5 分钟窗口结束后的汇总推送。
- 账号删除、30 天清理（B7b）。
- 前端实现（F5 做）。B7a 只交付后端、契约和文档。
- 部署、公网访问（B8）。

**反目标（做到了也算失败）**
- 通知或 Widget 快照里出现消息正文或译文。
- 推送失败或 Redis / FCM 故障让发信、入房、打卡、移除这些请求失败或变慢。
- 换了账号登录的手机还收到前一个账号的通知。
- 被屏蔽的人发的信触发了推送。
- 同一个人在同一间小屋同一天收到两次打卡提醒。
- 凭据文件内容、push token 出现在日志里。

## 4. 方案比较

用户选了 1。

| 方案 | 做法 | 取舍 |
| :-- | :-- | :-- |
| **1. 每个事件入异步任务（选定）** | 提交后 api 入 asynq 任务即返回；worker 判断规则，调 FCM | 与翻译任务同一套做法，api 不调外部服务，代码最少；Redis 故障期间推送丢失，可接受（通知是尽力送达，打开 App 能看到） |
| 2. 数据库待推送表 | 事务里写一行，worker 扫表 | 不丢，但多一张表、一个扫表循环和几秒延迟，对尽力送达的通知太重 |
| 3. worker 监听 WS 事件流 | 订阅现有事件推导推送 | 业务代码不改，但事件流发了不管、会漏；规则和 WS 事件格式绑死；打卡提醒需要的“谁没打”事件里没有 |

## 5. 设备登记

### 5.1 迁移 0008

```sql
alter table devices add column install_id text;          -- 客户端安装标识，与登录时的 device_id 相同
alter table devices add column updated_at timestamptz not null default now();
delete from devices;                                      -- 0001 起没有代码写过，表里不会有数据
alter table devices alter column install_id set not null;
create unique index uq_devices_user_install on devices(user_id, install_id);
create unique index uq_devices_push_token on devices(push_token) where push_token is not null;
```

down：删两个索引和两列。

### 5.2 `PUT /api/v1/devices/current`

请求体：

```json
{ "install_id": "…", "platform": "android", "push_token": "…" | null, "locale": "zh-Hans", "widget_installed": true }
```

- `install_id` 必填，1–128 字符，**必须与登录时传的 `device_id` 相同**（前端约定；服务端不校验两者一致）。
- `platform` 为 `ios` / `android`；`push_token` 可空（≤4096 字符），空表示这台设备不收推送（用户在设置里关了推送、或系统权限被拒）；`locale` 只接受五种 UI 语言 `ja` / `ko` / `zh-Hant` / `zh-Hans` / `en`，其他值存 null（文案回退见 7.1）。
- 一个事务内【我的决定，审阅后补】：
  1. `delete from devices where user_id <> $me and install_id = $install_id`：同一台手机上别的账号的登记整行删掉。这样即使前一个账号没登出（会话过期、登录时没传 `device_id`），或者新账号关了推送、上报的是空 token，前一个账号的通知也不会再到这台手机。
  2. token 非空时：`delete from devices where push_token = $token and not (user_id = $me and install_id = $install_id)`。token 只属于一行，同一用户换了 `install_id`（重装）也不会撞唯一索引。
  3. 按 `(user_id, install_id)` upsert，写 `last_seen_at = updated_at = now()`。
- 返回 204。校验失败 400 `VALIDATION_FAILED`。限流：每用户每分钟 10 次【我的决定】（客户端只在启动、token 刷新、开关变化、Widget 增删时调用）。
- **登录即可，不要求完成 onboarding**，与 TRD 8 章的归类一致（`PUT /devices/current` 列在“登录即可（含未 onboarding）”）。
- 不带时区：安静时段用 `users.tz`。TRD 8 章“登记推送 token、语言、时区”改为“推送 token、语言、是否装了 Widget”。

### 5.3 登出

`AuthService.Logout` 吊销族之前先读出该 refresh token 的 `device_id`；吊销成功后，若 `device_id` 非空，`update devices set push_token = null where user_id = $u and install_id = $device_id`。清 token 失败只记日志，登出照样返回 204【我的决定】。客户端不用另调接口。

refresh token 族被检测到重放而整族吊销时不清设备（那是安全事件，不是用户登出）。

## 6. 推送

### 6.1 触发点与接收人

所有入队都在**事务提交之后**；入队失败只记日志和指标，不影响请求结果。现在只有 `chat_service.go` 用 `WithoutCancel + afterCommitTimeout`，`join_service.go`、`checkin_service.go`、`room_manage_service.go` 提交后只有 `WithoutCancel` 没有时限，推送入队要在这三处补上同样的时限（入队最多等 1 秒，与 TRD 已有的 asynq 入队等待一致）。

**屏蔽**【我的决定，审阅后补】：所有种类都过滤屏蔽关系。只要接收者和 `actor` 之间有任一方向的屏蔽，就不给这个接收者入队（推送和 `widget.refresh` 都不入）。信件本来就因为没有 delivery 而不会触发；`member_joined`、`checkin_nudge` 需要在算接收人时显式排除。理由：屏蔽是“双向不投递”，系统通知里出现被屏蔽者的名字等于投递。`kicked` / `dissolved` / `code_void` 的 actor 是房主，同样过滤（被移除者屏蔽了房主时，不推“你已离开该小屋”，打开 App 会看到）。

| 种类 `kind` | 触发 | 接收人 | 5 分钟合并 | 计入每日 10 条 | 夜间丢弃 |
| :-- | :-- | :-- | :-- | :-- | :-- |
| `message` | 消息落库（`message.new` 之后） | 这条消息的每个 delivery 的接收者（屏蔽已在建 delivery 时排除；小屋通知 = 其他在席成员） | 是，按 (接收者, 小屋) | 是 | 是 |
| `member_joined` | 入房成功 | 房内原有的其他在席成员 | 是，与 `message` 共用同一个键 | 是 | 是 |
| `kicked` | 房主移除成员 | 被移除者 | 否 | 是 | 是 |
| `dissolved` | 房主解散 | 解散前除房主外的在席成员【我的决定：TRD 只写了“被移除”，解散对成员是同一件事】 | 否 | 是 | 是 |
| `code_void` | 入房导致满员、码被作废（**只有这一种**；解散时的码作废不推 `code_void`，持有者若在席已收到 `dissolved`，房主是自己操作的）【我的决定】 | `VoidUnusedForRoom` 返回的持有者，去掉本次入房者 | 否 | 是 | 是 |
| `checkin_nudge` | 打卡成功（`already=false`） | 该小屋其他在席、`status=active`、按**各自时区**今天还没在这间打卡的成员；在席人数 < 2 时不发 | 否；改为每 (接收者, 小屋, 接收者当地日期) 一次 | 是 | 是 |

“接收人”在 api 侧算好（就在提交后的那段代码里，数据都在手边），**每个接收人一个任务**。

### 6.2 任务

- 类型 `push:send`，**新队列 `push`**，worker 权重 `translate 6、push 4、polish 3、default 1`【我的决定：推送很快，不该排在慢的 AI 任务后面，也不该只拿 default 的 1 份】。`MaxRetry(2)`，即最多 3 次尝试，与翻译对 TRD 12.2“重试 3 次”的读法一致。推送的重试间隔单独设为 10 秒、30 秒【我的决定：现有 `RetryDelay` 是给翻译的，太慢，晚几分钟的通知没有意义】。单个任务超时 10 秒。
- 载荷：`{kind, user_id, room_id, actor_id, actor_nickname, peer_id?, event_at}`。`peer_id` 只有私信有（= 发信人），用于点击跳转。昵称在入队时带上，worker 不再查。
- asynq `TaskID` 去重：`push:{kind}:{事件键}:{user_id}`。事件键：消息 id；入房、码作废、移除为 `{room_id}:{user_id}:{事件时刻毫秒}`（`AddMember` 不返回 `room_members.id`，写计划时调整）；解散为 `{room_id}:{事件时刻毫秒}`；打卡为打卡者的 `{room_id}:{actor_id}:{local_day}`（`checkins` 没有 id 列，主键就是这三项）。保证同一事件不会因为重复入队推两次。`Retention` 设 10 分钟。

### 6.3 worker 处理顺序

对一个任务，按顺序判断，任何一步不通过就**丢弃并以成功结束**（记一个按原因分类的计数指标）：

1. **账号**：`users.status = 'active'`，否则丢（`reason=inactive`）。
2. **在线**：presence 计数 > 0 则丢（`reason=online`）。前台的不震动提示由前端根据 WS 事件自己弹（见 9 节）。读 presence 出错时当作离线、继续推【我的决定：宁可多推一条】。
3. **夜间**：按 `users.tz`（缺失或无效按 UTC，与 `LocalDayBounds` 一致）当地时间在 `[23:00, 08:00)` 则丢（`reason=quiet`）。
4. **打卡提醒专用**：重新确认接收者今天（其当地日期）仍未在这间打卡、仍在席，否则丢（`reason=stale`）。
5. **合并**（`message` / `member_joined`）：`SET push:merge:{uid}:{room} 1 NX EX 300`，没设上就丢（`reason=merged`）。
6. **打卡提醒一天一次**：`SET push:nudge:{uid}:{room}:{local_day} 1 NX EX 93600`（26 小时），没设上就丢（`reason=nudged`）。
7. **每日上限**：`INCR push:daily:{uid}:{local_day}`，首次设 `EXPIRE 93600`；结果 > 10 就丢（`reason=daily_cap`）。
8. **查设备**：该用户 `push_token is not null` 的所有设备；没有就丢（`reason=no_device`）。
9. **发送**：每台设备发一条（7.2）。只要有一台成功，任务成功。

说明：
- 第 5–7 步的键在“发送失败”时**不回滚**【我的决定】：最多让下一条被合并掉，不会多推。
- 第 2 步在线被丢的 `checkin_nudge` 不占用第 6 步的“一天一次”，之后别人再打卡、自己已离线时还能收到一次。
- 第 5–7 步任何 Redis 错误：放行（不合并、不计数），继续发【我的决定】。Redis 真挂了的话 asynq 本身也停了，这种情况很少。

### 6.4 发送结果

| FCM 返回 | 处理 |
| :-- | :-- |
| 200 | 成功 |
| 404 `UNREGISTERED`，或 400 `INVALID_ARGUMENT` 且错误指向 token | 删除该设备的 `push_token`（置 null），这台算失败但不重试 |
| 429、500、503、网络错误、超时 | 这台算可重试失败；整个任务没有任何一台成功时返回错误，交给 asynq 重试。重试时第 5–7 步的键已设，所以重试要**跳过第 5–7 步**：载荷带 `attempt`，或用 asynq 的 `GetRetryCount(ctx) > 0` 判断【我的决定】 |
| 401 / 403 | 凭据问题：记 error 日志，不重试，不删 token |

## 7. 通知内容与 FCM

### 7.1 文案

语言选择：该设备 `locale` → 用户 `native_lang` → `en`。`{name}` 是 `actor_nickname`（没有时用该语言的“搭子”占位，见表末行）。

| kind | zh-Hans | zh-Hant | ja | ko | en |
| :-- | :-- | :-- | :-- | :-- | :-- |
| message | {name} 给你寄来一封信 ✉️ | {name} 寄給你一封信 ✉️ | {name}さんから手紙が届いたよ ✉️ | {name}님이 편지를 보냈어요 ✉️ | {name} sent you a letter ✉️ |
| member_joined | {name} 进了小屋 🏠 | {name} 進了小屋 🏠 | {name}さんが小屋に来たよ 🏠 | {name}님이 오두막에 들어왔어요 🏠 | {name} joined your cabin 🏠 |
| kicked / dissolved | 你已离开该小屋 | 你已離開該小屋 | 小屋から退出しました | 오두막에서 나왔어요 | You've left the cabin |
| code_void | 小屋已满，你的邀请码已失效 | 小屋已滿，你的邀請碼已失效 | 小屋が満員になり、招待コードは無効になりました | 오두막이 가득 차서 초대 코드가 만료됐어요 | The cabin is full, so your invite code no longer works |
| checkin_nudge | {name} 打卡了，一起来吧 ✨ | {name} 打卡了，一起來吧 ✨ | {name}さんがチェックインしたよ。一緒にしよう ✨ | {name}님이 출석했어요. 같이 해요 ✨ | {name} checked in. Come join them ✨ |
| （昵称缺失） | 搭子 | 搭子 | なかま | 친구 | A friend |

- 通知只有正文，标题统一为 `PetBridge`【我的决定】。
- ja / ko 文案需要母语者检查（与 B6b 相同的待办）。“小屋”沿用现有前端文案的叫法，实现时与前端 l10n 里现有的词对一遍，不一致以前端为准。
- 文案放在后端代码常量里（`internal/service/pushcopy.go`），改文案要发版。

### 7.2 FCM 消息

```json
{
  "message": {
    "token": "…",
    "notification": { "title": "PetBridge", "body": "…" },
    "data": { "type": "message", "room_id": "…", "peer_id": "…" },
    "android": {
      "priority": "HIGH",
      "notification": { "channel_id": "messages", "tag": "{room_id}" }
    }
  }
}
```

- `data.type` 即 `kind`；`peer_id` 只有私信有；`code_void` 带 `room_id`（被作废码的小屋）。
- `channel_id = "messages"`：前端创建的、**开震动**的高优先级通知渠道（9 节）。
- `tag = room_id`：同一间小屋的新通知在手机上替换旧的，通知栏不会堆一串【我的决定】。`code_void`、`kicked`、`dissolved` 不设 tag。
- 不设 `apns` 段（非目标）。

### 7.3 `pkg/fcm`

- `Sender` 接口：`Send(ctx, Message) (Outcome, error)`（token 在 `Message` 里），`Outcome` 区分成功 / token 失效 / 可重试 / 被拒（其他 400）/ 凭据错误。
- 实现一：HTTP v1，`POST {endpoint}/v1/projects/{project_id}/messages:send`。凭据用 `FCM_CREDENTIALS_FILE` 指向的服务账号 JSON，`project_id` 从文件里读；OAuth2 access token 用 `golang.org/x/oauth2/google`（新依赖，作用域 `https://www.googleapis.com/auth/firebase.messaging`）获取并缓存。单次 HTTP 超时 5 秒。
- 实现二：`LogSender`，`FCM_CREDENTIALS_FILE` 为空时使用，只打 info 日志（kind、user_id、设备数、文案语言，**不打 token**）。
- 新配置 `FCM_ENDPOINT`（默认 `https://fcm.googleapis.com`），只给测试指向假服务器用。
- production 下 `FCM_CREDENTIALS_FILE` 为空：照常启动但打一条 warn【我的决定：内测期间推送不是必需的】。文件存在但读不出或格式不对：拒绝启动。这一条**改了 TRD**：15.4 的配置表现在把 FCM 凭据列为 production 必填（缺了拒绝启动），要改成“可空，空则只打日志并告警”。
- 日志不记 token、不记凭据内容、不记文案中的昵称（只记 kind 和语言）。

## 8. Widget

### 8.1 `widget.refresh`

- 触发：`message`（每个接收者）、成员加入、退出、被移除、解散（房内其余在席成员，以及被移除 / 被解散的人）。
- 任务类型 `push:widget`，每个接收人一个，`TaskID` 同样按事件去重。
- 合并方式【我的决定，审阅后补】：Widget 显示的是**最新**一封信，所以不能像通知那样“只推第一条”，否则 5 分钟内的第二封信要等很久才显示。改为“首条立即、窗口内的后续合并成窗口结束时的一条”：
  - 事件到来时 `SET push:widget:{uid}:{room} 1 NX EX 300`。设上了 → 立即入队一个 `push:widget` 任务。
  - 没设上（窗口内已推过）→ 入队一个延迟任务，`ProcessAt` = 该键到期时刻（`PTTL` 算出），`TaskID = push:widget:trail:{uid}:{room}:{到期时刻的 unix 秒}`，所以一个窗口最多一条尾随任务，重复入队被 TaskID 挡掉。
  - 这一步在 api 入队时做（读写 Redis 键），Redis 出错时直接入队一个立即任务。
- 处理：账号 active → 在线则丢（App 在前台会自己写共享存储）→ 发给该用户 `widget_installed = true` 且有 token 的设备。**不看夜间、不计每日上限**（TRD 7.7）。客户端收到后拉快照，拉到的就是那时最新的状态。
- FCM 消息只有 `data: {"type":"widget.refresh"}`，`android.priority = "NORMAL"`，没有 `notification` 段。
- 结果处理同 6.4。

### 8.2 `GET /api/v1/widget/snapshot`

```json
{
  "data": {
    "generated_at": "2026-11-29T10:00:00Z",
    "me": { "pet_type": "…" },
    "rooms": [
      {
        "room_id": "…",
        "is_own": true,
        "members": [ { "user_id": "…", "nickname": "Mika", "pet_type": "…", "presence": "online" } ],
        "latest_letter": { "from_nickname": "Mika", "scope": "dm", "sent_at": "…" } | null
      }
    ]
  }
}
```

- `rooms`：调用者所有在席小屋（最多 2 间），自己的小屋排第一。只有自己一人的小屋 `members` 为空数组，前端据此显示“打瞌睡 / 等待搭子”。
- `members` 不含调用者自己；被封禁的成员照常列出（与快照一致）。
- `latest_letter`：这间小屋里**发给调用者**、对调用者可见（`deliveries.mod_status <> 'block'`、消息未整条撤回）的最新一条，**不含正文和译文**；自己发的不算。没有则 null。
- `presence` 用 `PresenceService.Status`。
- 响应 `ETag` = 响应体（去掉 `generated_at`）的 SHA-256 前 16 字节的十六进制，弱 ETag；`If-None-Match` 相同返回 304。
- 大小：2 间 × 5 人，昵称最长 20 字，实测应在 2KB 内；测试里构造最大情况断言 ≤ 2048 字节。
- 限流：每用户每分钟 30 次【我的决定】。

## 9. 前端要做的（写进前端 TRD，F5 实现）

1. **通知渠道**：启动时创建 `messages` 渠道（高重要性、开震动、有声音，遵守系统静音与勿扰）。
2. **token 上报**：拿到推送权限后取 FCM token，调 `PUT /devices/current`；token 刷新、语言切换、推送开关变化、Widget 增删时再调。设置里关掉推送 → 上报 `push_token: null`。`install_id` 用登录时的 `device_id`（没有就生成一个持久化，并在下次登录时传）。
3. **前台横幅**（用户决定 A）：App 在前台、收到 `message.new`（别人发的）、`member.joined`、`checkin.updated`（别人打卡、自己今天没打）时，若当前不在该会话 / 该小屋页，从顶部滑出 App 内横幅，3 秒消失，**不震动**，不进通知栏，点击跳转。打卡横幅每间小屋每天最多一次，与后端规则一致。取代前端 TRD 1052 行“前台只更新状态”的写法。
4. **前台收到 FCM**：`onMessage` 收到的通知不再展示（理论上后端不会在在线时发；时序竞争下收到了也忽略）。
5. **点击通知跳转**：`message` 有 `peer_id` → 私聊页，否则 → 小屋通知页；`member_joined` / `checkin_nudge` → 小屋页；`kicked` / `dissolved` / `code_void` → 首页。
6. **`widget.refresh`**：后台收到后调 `GET /widget/snapshot`（带 `If-None-Match`），写共享存储并刷新 Widget。
7. **权限时机**：沿用前端 TRD 832 行（首次加入小屋或首次分享验证码之后）。

## 10. 分享卡 `GET /api/v1/codes/{code}/share-card`

```json
{ "data": { "code": "ABCD2345", "expires_at": "…", "pet_type": "…", "member_count": 2, "capacity": 5, "member_pets": ["…", "…"] } }
```

- 只有码的持有者（`issued_to = 调用者`）能取；其他情况（码不存在、不是自己的）一律 404 `CODE_NOT_FOUND`，不泄露码是否存在。
- 码不是 `unused` 或已过期：仍返回 200，加 `"status": "used" | "expired" | "void"`，前端显示“这张码已失效”而不是海报【我的决定】。正常时 `status = "unused"`。
- `pet_type` 是调用者自己的宠物；`member_pets` 是这间小屋在席成员的宠物（不含昵称、不含 id），供海报画“小屋里已经有谁”。
- 不返回任何昵称、用户 id、地区、MBTI 以外的个人信息（PRD R9）。
- 限流：`/codes` 现在没有限流可沿用，单独加每用户每分钟 30 次【我的决定】。

## 11. 配置与运行

- 新增：`FCM_ENDPOINT`（可选）。已有：`FCM_CREDENTIALS_FILE`。
- 常量（代码里，改要发版）：每日上限 10、合并窗口 5 分钟、夜间 23:00–08:00、FCM 单次超时 5 秒、任务最多 3 次尝试（`MaxRetry(2)`）、重试间隔 10 秒 / 30 秒。
- 本机联调：`APP_HOST=0.0.0.0`，手机与电脑同一 Wi-Fi，前端 base URL 指向电脑局域网 IP；Windows 防火墙要放行 8090（写进 TRD 15.5）。
- Firebase 准备步骤（用户自己做，写进 README / TRD 15.5）：建 Firebase 项目 → 添加安卓应用（包名与 Flutter 工程一致）→ 下载 `google-services.json` 给前端 → 项目设置 → 服务账号 → 生成私钥 JSON，放在仓库外，路径填 `FCM_CREDENTIALS_FILE`。
- worker 新增注册 `push:send`、`push:widget` 两个处理器；api 进程只入队。

## 12. 测试

- `pkg/fcm`：用 `httptest` 假 FCM 服务器验证请求体、Authorization 头、各状态码到 `Result` 的映射、超时；OAuth 部分用假 token source。
- push 规则（service，真 Redis DB 1）：在线丢、夜间边界（22:59 / 23:00 / 07:59 / 08:00、无效时区）、5 分钟合并（同屋第二条丢、另一间小屋不受影响、`kicked` 不合并）、每日第 11 条丢、打卡提醒一天一次、在线丢的提醒不占名额、`stale`、重试跳过 5–7 步、token 失效置 null、多设备一台成功即成功。用记录型假 Sender。
- 触发点（集成）：发私信、小屋通知、入房（含满员作废码）、移除、解散（不产生 `code_void`）、打卡各自入队的任务种类和接收人正确；任一方向屏蔽的接收者在每种 kind 下都不产生任务；入队失败请求仍成功。
- Widget 尾随：窗口内第二、三个事件只产生一个延迟任务，执行时间在窗口结束。
- 设备：upsert、同 token 换账号、同 install_id 换账号（新账号上报空 token 时旧行也被删）、同用户换 install_id 带同一 token 不报错、登出清 token、校验、未 onboarding 也能调用。
- Widget 快照：结构、不含正文、自己发的不算、block 的不算、304、最大情况 ≤ 2048 字节。
- 分享卡：持有者 200、他人 404、失效状态。
- 手工冒烟：配上真凭据，安卓手机（前端 F5 之前可用 Firebase 控制台拿到的测试 token，直接调一次 worker 发送）收到震动通知。

## 13. 文档

后端 TRD v1.18：6.1（devices 新列）、7.6、7.7 按本文重写、7.8（移除与解散的推送）、8 章（新接口；`PUT /devices/current` 的说明去掉“时区”；已读注明继续延后）、12.2（推送故障）、15.4（配置；FCM 凭据在 production 改为可空）、15.5（真机联调与 Firebase 准备）、17 章（B7 拆 B7a / B7b）、18 章假设。前端 TRD v1.16：第 15 章按第 9 节重写、14 章 Widget 数据来源、1052 行改写、排期。PRD v1.14：F5.6 写清在线 / 离线两种提示与打卡提醒规则，F5.4 写明 Widget 显示昵称不显示内容。三份变更记录。两个仓库六份文件逐字节一致。`openapi.yaml` 加三个接口。

## 14. 留给实现者

- 任务载荷字段名、Go 包内的文件划分、指标名。
- 各触发点里“接收人”查询放在哪个 repo 方法。
- `ETag` 的具体计算细节（只要相同内容得到相同值）。
