# B7b 设计：合规（账号删除、3 天反悔期、30 天清理）

日期：2026-11-30
状态：草稿，待用户审阅
上游：后端 TRD v1.18（6.1、7.3、7.8、第 8 章、第 13 章“消息保留 / 账号删除”、17 章）、前端 TRD v1.16（设置、7 章规则、994 / 1107 行）、PRD v1.14（数据保留、个人信息保护）

标注【我的决定】的地方用户没有明确说过，审阅时请重点看。

## 1. 背景与目的

B7 拆成 B7a 触达（已完成）与 **B7b 合规**（本文）：账号删除（应用商店硬性要求）、消息 30 天清理、`mod_flags` 30 天清理，以及跑这些清理的定时任务。

用户的决定（2026-11-30）：

1. 删除账号后，这个人**离开所有小屋，自己的小屋解散**。
2. 但先有 **3 天缓冲期**，目的是**给本人反悔的机会**。缓冲期内本人和所在的小屋都留着，同屋的人收到通知说明情况，系统替他打卡。
3. 缓冲期内**系统记住他的资料**。他再登录时**不自动撤销**，而是进入一个挽留页（“是否回心转意啦？”），两个选择：
   - **回心转意**：撤销删除，一切恢复；
   - **真的要离开**：只是退出登录，倒计时照走。
4. 满 3 天立即抹掉个人资料（选项 A），不再等 30 天。他发过的信按普通消息 30 天清理，在那之前别人看到“已注销用户”。
5. 缓冲期账号的后端做法选**做法 1**：登录照常发 token，但账号进入“受限”状态，只能看自己的资料、撤销、刷新与登出。
6. 30 天清理时，还没处理完的举报所指的消息、还没复核的 `mod_flags` **留着，处理完再删**。
7. 用户同意了这些提议：删除时立即吊销 token、停推送；缓冲期内只替他打卡，不替他做别的；撤销时同屋收到“某某回来了”；满 3 天后不可撤销，同一个 Google 账号再登录就是全新的账号；小屋解散按房主解散的规则（成员移出、未用的码作废、能量与装扮保留）；到期处理用 worker 里的数据库扫描，不用 72 小时延时任务。

## 2. 现状（B7a 之后，main `b6cc91f`）

- 迁移到 `0008`。`users.status` 的取值是 `active / banned / deleted`，`users.deleted_at` 在 0001 就有，没有代码写过 `deleted`。
- 鉴权中间件每个请求查 `users.status`，非 `active` 返回 403 `ACCOUNT_DISABLED`；WS 每 25 秒的 ping 查状态，非 `active` 以 4403 断开；登录与刷新也拒绝非 `active`。
- `DELETE /me` 在 TRD 第 8 章列了，路由没写。
- 大量表用外键引用 `users.id`（`messages.sender_id / to_user_id`、`deliveries.receiver_id / polish_by`、`room_members`、`rooms.owner_id`、`invite_codes.issued_to / used_by`、`invite_edges`、`room_bans`、`reward_grants`、`checkins`、`blocks`、`reports`、`mod_flags.user_id`、`auth_identities`、`refresh_tokens`、`devices`）。用户行删不掉，只能留作墓碑。
- 消息的发信人昵称与 `pet_type` 是查询时从 `users` 联表读的（`message_repo.go`），抹掉昵称后历史消息自然显示为空昵称。
- `ManageService.Leave / Dissolve` 已有完整的离开与解散逻辑（事务、WS 事件、推送）。`CheckinService.Checkin` 用 `profileOf`，非 `active` 的人会被拒绝；全员奖励（`ClaimFullHouse`）只算 `active` 的在席成员。
- worker 只有 asynq 和每 60 秒一次的补偿扫描（`task.RunSweeper`），没有定时任务框架。
- `messages` 没有 `created_at` 索引；`mod_flags` 只有 `(status, created_at)`。

## 3. 目标、非目标、反目标

**目标**
1. `DELETE /me`：进入 3 天缓冲期。
2. 缓冲期内的受限账号：能登录、刷新、看 `GET /me`、`POST /me/restore` 撤销、登出，别的都不行。
3. 同屋的人在申请删除与撤销时都收到通知（推送 + WS）。
4. 缓冲期内系统每天替他在每间在席小屋打卡。
5. 满 3 天的最终处理：离开所有小屋、解散并关闭自己的小屋、抹掉个人资料、删除登录身份与设备。
6. 消息与 `mod_flags` 满 30 天删除。
7. 前端 TRD 写清删除入口、挽留页、“已注销用户”和离开标记。

**非目标**
- 数据导出（PRD 合规章节提到）：放到 B8 公开上线前。
- App 外的网页删除入口（Google Play 上架要求）：熟人内测还没上架，放到 B8【我的决定】。
- 被封禁账号自助删除：封禁账号调不了任何接口，需要时运营手动处理（以后可加 `modctl delete`）【我的决定】。
- 删除前的二次身份验证（重新登录 Google 再删）：客户端二次确认已够熟人内测【我的决定】。
- IP 日志 30 天保留：属于运维日志配置，不在代码里。
- `checkins`、`ai_usage_daily` 的清理：前者 TRD 定了不清理，后者没有外键、墓碑之后不再指向任何人。
- 前端实现（F5 / F4 做）。B7b 只交付后端、契约和文档。

**反目标（做成这样就算失败）**
- 满 3 天后还能用原账号登录回去，或者原来的昵称、MBTI 还能被别人看到。
- 缓冲期内的账号还能发信、入房、连 WS，或者还在收推送。
- 撤销后小屋、能量、装扮、席位有任何丢失。
- 清理任务一次删太多，长事务锁住消息表。
- 还没处理完的举报证据被清理掉。

## 4. 账号状态

迁移 0009：

```sql
alter table users drop constraint users_status_check;
alter table users add constraint users_status_check
    check (status in ('active','banned','pending_deletion','deleted'));
alter table users add column delete_after timestamptz;
create index idx_users_delete_after on users(delete_after) where delete_after is not null;
create index idx_messages_created on messages(created_at);
```

（约束名以实际库里的为准。）

| 状态 | 含义 | `delete_after` | `deleted_at` |
| --- | --- | --- | --- |
| `active` | 正常 | null | null |
| `pending_deletion` | 缓冲期内 | 申请时间 + 72 小时 | null |
| `deleted` | 已最终处理，墓碑 | 处理中保留原值，抹完后 null | 最终处理开始的时间 |
| `banned` | 封禁，不变 | — | — |

缓冲期长度写成代码常量 `DeletionGrace = 72 * time.Hour`，不进配置【我的决定】。

## 5. 接口

### 5.1 `DELETE /me`

- 登录即可（含未 onboarding）。`active` → `pending_deletion`，`delete_after = now + 72h`。
- 同一事务里：吊销这个用户全部 refresh token；删除他的全部 `devices` 行（推送立即停，撤销后客户端重新登记）。
- 已经是 `pending_deletion` 的重复调用：返回 200 和原来的 `delete_after`，不延长【我的决定】。
- 返回 200：`{"account_state": "pending_deletion", "delete_after": "<RFC3339>"}`。
- 事务提交后：给他所有在席小屋的其他成员发通知（第 7 节）；WS 现有连接在下一次 ping（≤25 秒）以 4403 断开（状态已非 `active`，现有逻辑）。
- 未 onboarding 的人没有小屋，照样走缓冲期，到期只抹资料。

### 5.2 受限账号能做什么

鉴权中间件读到 `pending_deletion`：

| 接口 | 行为 |
| --- | --- |
| `GET /me` | 照常返回资料，多两个字段 `account_state`、`delete_after` |
| `POST /me/restore` | 撤销（5.3） |
| `DELETE /me` | 幂等，见上 |
| `POST /auth/refresh`、`POST /auth/logout` | 照常 |
| 其他所有要登录的接口（含 `PUT /devices/current`） | 403 `ACCOUNT_PENDING_DELETION`，`details.delete_after` |
| WS 升级 | 403 `ACCOUNT_PENDING_DELETION` |

新错误码 `ACCOUNT_PENDING_DELETION`（403）。`ACCOUNT_DISABLED` 仍只用于 `banned` / `deleted`。

`active` 用户的 `GET /me` 也带 `account_state: "active"`、`delete_after: null`，前端只看一个字段。

### 5.3 `POST /me/restore`

- 只对 `pending_deletion` 且 `delete_after > now` 有效：改回 `active`，清 `delete_after`，返回 200 和完整资料。
- 已是 `active`：200，幂等。
- 已过期（`delete_after <= now`，扫描还没来得及处理）：先同步做最终处理（第 9 节），再返回 403 `ACCOUNT_DISABLED`。前端按“账号已停用”回到登录页，再登录就是新账号【我的决定】。
- 提交后通知同屋的人“某某回来了”（第 7 节）。不恢复设备，客户端登录后按 B7a 重新 `PUT /devices/current`。

### 5.4 登录与刷新

- `POST /auth/*/login` 与 `POST /auth/refresh` 的响应加 `account_state` 与 `delete_after`。
- `pending_deletion` 且未过期：照常发 token。
- `pending_deletion` 且已过期：同步做最终处理，然后**按新用户继续登录**（登录身份已被删，`findOrCreateUser` 会建一个新用户），返回的是新账号的 token，`onboarded = false`【我的决定：用户不用等扫描】。刷新遇到这种情况返回 403 `ACCOUNT_DISABLED`。
- `deleted`：只会在最终处理与登录并发时短暂出现；登录身份已删，正常情况下查不到这个用户。

## 6. 缓冲期内的行为

- **在小屋里**：席位不动，成员列表里照常有他，宠物显示睡觉（他不在线）。快照与成员信息新增 `leaving_at`（可空，等于他的 `delete_after`），前端据此在名牌上标“即将离开”【我的决定：通知可能因夜间规则被丢，名牌上的标记保证同屋的人一定看得到】。
- **别人给他发信**：照常落库、投递（含翻译、润色、审核），他撤销后能看到；不推送（他没有设备）。现在 `MessageRepo.ActiveRecipients` 只收 `active` 的人，要改为 `active` 与 `pending_deletion` 都算接收者，私聊目标的校验同样放行 `pending_deletion`【我的决定：撤销后“一切恢复”应包括这三天收到的信】。
- **自动打卡**：第 8 节。
- **他的小屋被别人用码加入**：拒绝，返回现有的 422 `CODE_INVALID`（码不作废，撤销后照常能用）【我的决定：否则新人进来三天就被解散出去】。
- **他是别人小屋的成员，房主移除他 / 解散**：照常可以。
- **他的码**：`issued_to` 是他的码全都属于他自己的小屋（注册码、入房奖励码、补码都发在自己小屋，见 `reward.go`），所以缓冲期内按上一条被拒，最终处理时随解散作废（`VoidUnusedForRoom`）。他发出去的海报从申请删除起就不能用了，撤销后恢复。
- **屏蔽**：缓冲期内不动；他的屏蔽关系在最终处理时删除。

## 7. 通知

两种新推送，走 B7a 的 `PushDispatcher`（屏蔽过滤、在线不发 FCM、夜间丢弃）：

| kind | 触发 | 接收者 | 5 分钟同屋合并 | 每天 10 条 |
| --- | --- | --- | --- | --- |
| `member_leaving` | `DELETE /me` 成功 | 他所有在席小屋的其他在席成员 | 不参与 | 不计入 |
| `member_returned` | 撤销成功 | 同上 | 不参与 | 不计入 |

不参与合并与日上限【我的决定】：这两条很少发生，又是重要信息，不该被一封信挤掉。

文案（`{name}` 是他的昵称）：

| 语言 | `member_leaving` | `member_returned` |
| --- | --- | --- |
| zh-Hans | {name} 申请注销账号，3 天后将离开小屋 | {name} 回心转意，回到小屋啦 🏠 |
| zh-Hant | {name} 申請註銷帳號，3 天後將離開小屋 | {name} 回心轉意，回到小屋啦 🏠 |
| ja | {name}さんがアカウント削除を申請しました。3日後に小屋を離れます | {name}さんが考え直して、小屋に戻ってきたよ 🏠 |
| ko | {name}님이 계정 삭제를 신청했어요. 3일 후 오두막을 떠나요 | {name}님이 마음을 바꿔 오두막으로 돌아왔어요 🏠 |
| en | {name} asked to delete their account and will leave the cabin in 3 days | {name} changed their mind and is back in the cabin 🏠 |

ja / ko 文案与 B6b、B7a 一样待用户核对。

WS：新事件 `member.leaving{room_id, user_id, leaving_at}`（申请时 `leaving_at` 为时间，撤销时为 null），发给该房间其他在席成员，不带 seq，前端更新名牌标记；在线的人据此弹 App 内横幅（与 B7a 的在线规则一致）。

满 3 天的离开与解散复用现有事件与推送：他离开别人的小屋发 `member.left`（`reason = "left"`），他的小屋解散时被移出的人收到现有的“你已离开该小屋”推送和 `room.kicked{reason: "dissolved"}`。

## 8. 自动打卡

- worker 扫描（第 10 节）每轮找出所有 `pending_deletion` 且未过期的用户，按他的时区算当天，对他每间在席小屋调用打卡。
- `CheckinService` 加一个系统入口（例如 `SystemCheckin`）：跳过 `active` 检查；**不发打卡提醒**（`nudge`）【我的决定：系统替人打卡不该去催别人】；其余（能量、全员奖励判定、装扮解锁、`checkin.updated` / `decor.unlocked` 事件）与手动打卡相同。
- 全员奖励只算 `active` 成员，他的自动打卡只给小屋 +10，不会凑成或挡住全员奖励（现有逻辑，不改）。
- 已打过（含他申请删除前当天自己打过）就跳过，`InsertCheckin` 本来幂等。

## 9. 最终处理

条件：`status = 'pending_deletion' and delete_after <= now`。由扫描触发，也由 5.3、5.4 里的过期情形同步触发，同一个函数。

步骤（每步可重入，中途失败下一轮扫描重来）。第 0 步先**封口**：锁用户行复核条件后立即改为 `status = 'deleted'`，`delete_after` 留着表示“还没抹完”，之后撤销一定失败，不会出现“撤销成功但已离开小屋”。`deleted` 且 `delete_after` 非空的账号也算到期（上次没做完）：

1. **离开别人的小屋**：对每间他以 `member` 身份在席的小屋，直接调用现有的 `ManageService.Leave`（状态检查只在中间件，服务层不查，可以原样用）：释放席位、`member.left`、`room.kicked`、推送规则同现在的主动退出。
2. **解散并关闭自己的小屋**：直接调用 `Dissolve`（未用的码作废、其他成员移出、被移出的人收到推送）。`Dissolve` 结束时会 `rooms.Reset` 成“房主一人、open”，所以要**新增**一步“关闭小屋”：房主席位离开（`left_reason = 'left'`），`rooms.status = 'closed'`，`member_count = 0`（`Leave` 对房主返回 `ErrOwnerCannotLeave`，不能复用）。能量与装扮留在库里（没人能再进，留着不影响）。
3. **抹掉资料并收尾**，一个事务，先锁用户行并复核条件：
   - `users`：`nickname, native_lang, mbti, pet_type, age_band, tz, region, mbti_changed_at, onboarded_at` 置 null；`delete_after = null`（`status` 与 `deleted_at` 已在封口时写好）。
   - 删除 `auth_identities`、`refresh_tokens`、`devices`、`blocks`（他是任一方）。
   - 不动：`messages` / `deliveries`（30 天清理）、`mod_flags`（30 天清理）、`reports`、`checkins`、`invite_codes`、`invite_edges`、`room_bans`、`reward_grants`、`ai_usage_daily`（都只剩一个不指向任何人的 uuid）。

`closed` 的小屋：`GET /rooms/mine` 等接口本来只看在席关系，没人在席就不会出现；入房对 `closed` 已返回 `CODE_INVALID`（实现者核对）。

他发过的信：昵称与 `pet_type` 为 null。前端对 null 昵称显示“已注销用户”（五语种，见第 12 节）。

## 10. 定时扫描

worker 里加一个与 `RunSweeper` 同样写法的循环，**每 5 分钟**一轮【我的决定】，依次：

1. 自动打卡（第 8 节）。
2. 最终处理到期账号（第 9 节），每轮最多 100 个。
3. 删除 `messages.created_at < now - 30 天`（`deliveries` 级联删除），每批 1000 条、每轮最多 20 批。**跳过还有 `open` 举报指向的消息**（`not exists (select 1 from reports r where r.message_id = m.id and r.status = 'open')`），举报处理完（`resolved` / `dismissed`）后的下一轮再删（用户的决定：没处理完的证据留着）。
4. 删除 `mod_flags.created_at < now - 30 天` 且 `status = 'reviewed'` 的行，同样分批；`open` 的留到复核完（用户的决定）。用现有的 `(status, created_at)` 索引，不必再加 `idx_mod_flags_created`。

每一步独立，出错只打日志并进下一步；每步记指标（处理数、失败数）。多个 worker 同时跑：最终处理靠锁用户行并复核条件，打卡本来幂等，批量删除用 `delete ... where id in (select id ... limit n for update skip locked)`，都不会重复做事。

TRD 原写的是“30 天后脱敏为元数据”。这里改为**整行删除**【我的决定】：元数据没有使用方，留着只占空间；举报和审核记录本来就不存外键。`modctl` 查看举报时，消息查不到要能正常显示（实现者核对）。

## 11. 并发与边界

- 申请删除与入房 / 打卡 / 发信并发：申请删除在一个事务里锁用户行改状态；其他请求在中间件已放行的，按各自事务完成，不回滚。下一个请求起就被拦。
- 撤销与最终处理并发：两边都先锁用户行并复核 `delete_after`，只有一个会成功。
- 最终处理与他人入房并发：入房先锁用户再锁房间（现有顺序）；第 9 节第 2 步走 `Dissolve` 的锁顺序，不新开顺序。
- 他在缓冲期内被 `modctl ban`：`ban` 只接受 `active`，会报错；运营需要时先等他到期【我的决定】。

## 12. 前端（写进前端 TRD，F4 / F5 实现）

- **删除入口**：设置 → 删除账号 → 二次确认，说明“3 天内重新登录可以撤销，3 天后资料会被抹掉、不可恢复”。确认后调 `DELETE /me`，清空本地全部数据（走登出钩子），回到登录页。
- **挽留页**：登录或启动时 `account_state = pending_deletion` 就进入，显示剩余时间。文案（zh-Hans 为准，其余语种 F 阶段定）：标题“是否回心转意啦？”，按钮“回心转意”→ `POST /me/restore`，成功后按正常登录继续（含 `PUT /devices/current`）；按钮“真的要放手离开了吗？”→ 二次确认后 `POST /auth/logout`，回登录页。
- 其他接口收到 403 `ACCOUNT_PENDING_DELETION`：跳到挽留页。
- **名牌**：成员 `leaving_at` 非空时标“即将离开”；收到 `member.leaving` 更新标记，在线时弹 App 内横幅。
- **已注销用户**：消息发信人昵称为 null 时显示“已注销用户 / 已註銷用戶 / 退会したユーザー / 탈퇴한 사용자 / Deleted user”。
- 新推送 kind `member_leaving`、`member_returned`：点击打开对应小屋。

## 13. 测试

集成测试用 `petbridge_test`，注入时钟：

- 删除 → 受限：允许的接口通、其余 403 `ACCOUNT_PENDING_DELETION`、WS 升级 403、token 已吊销、设备已删。
- 重复删除不延长；撤销恢复席位与资料；过期后撤销 / 登录 / 刷新的三种行为。
- 通知：同屋收到两种推送与 WS 事件；屏蔽过的人收不到。
- 自动打卡：跨时区当天只打一次、不发提醒、不计入全员奖励。
- 最终处理：离开别人的小屋、解散自己的小屋（成员收到推送、码作废、小屋 closed）、资料与身份被抹、同一身份再登录得到新用户；中途失败重跑不出错。
- 别人用他小屋的码入房被拒，撤销后能用。
- 30 天清理：边界、分批、deliveries 级联、mod_flags；open 举报指向的消息与 open 的 mod_flags 不删，处理完后下一轮删。
- 并发：撤销与最终处理同时跑只有一个生效。

## 14. 文档

后端 TRD v1.19：6.1（users 状态与 `delete_after`、新索引）、7.3（WS 升级与 4403）、7.6 / 7.7（两种新推送与文案）、7.8（缓冲期与最终处理对小屋的影响）、第 8 章（`DELETE /me`、`POST /me/restore`、`GET /me` 新字段、新错误码）、第 9 章（`member.leaving`、快照 `leaving_at`）、第 13 章“消息保留 / 账号删除”按本文改写、17 章（B7b 完成）、18 章假设。前端 TRD v1.17：设置、挽留页、名牌、已注销用户、错误码与推送 kind。PRD v1.15：账号删除与 3 天反悔期、数据保留改为整行删除。三份变更记录。两个仓库六份文件逐字节一致。`openapi.yaml` 加两个接口、新字段与错误码。

## 15. 留给实现者

- 内部入口（跳过 `active` 检查的离开、解散、打卡）的具体拆法，只要复用现有事务与事件逻辑。
- 指标名、日志字段。
- 扫描各步的批量大小可以按测试调整。
- 迁移里约束的实际名字。
