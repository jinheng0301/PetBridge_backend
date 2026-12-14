# 后端技术设计文档（TRD）变更记录：PetBridge

> 本文收录《后端技术设计文档（TRD）：PetBridge》每个版本的变更说明，新版本写在最上面。正文只描述当前设计；正文中的“（v1.x 新增）”等标记指向这里对应版本的说明。

---

## V1.35 变更说明

小屋通知的两个边缘情况：删号后屏蔽失效、表情通知已离开的楼主。无迁移、无接口改动、无新错误码；PRD 与前端 TRD 不变（前端的屏蔽名单本来就把没有昵称的人显示为“已注销用户”）。

**起因**：2026-12-14 排查“成员退出、删号、被屏蔽后，他的通知与表情还在不在”。通知、回复、表情只有 30 天清理、审核撤回、本人取消表情三条路会消失，退出、删号、屏蔽、举报、封禁都不删；其中两处行为不对：

1. 最终删除（7.10 第 ③ 步）会删掉这个账号两个方向的 `blocks` 行。A 屏蔽过 B，B 删号满 3 天后，B 以前的通知与回复重新出现在 A 的列表里（显示“已注销用户”），B 的表情重新计入数量，A 通知中心里 B 留下的条目也重新出现。
2. 加表情时 `ReactionService.React` 直接通知楼主，不看楼主还在不在这间屋；楼主已退出或被移出时仍会写入他的通知中心，他点进去打不开。回复没有这个问题：只有楼主仍在接收人里才通知。

**用户的决定**：先修这两条；被全局封禁的人仍占着席位、仍收推送，离开的人的表情无法撤回，30 天清理按单条删除，这几条暂时放着。

**本文的改动**：版本格；7.10 最终处理第 ③ 步不再删除屏蔽，补一句保留的理由与对方名单里的显示；7.12 表情一段补“楼主已不在这间屋时也不算”。

**代码**：`AccountCleanupStore` 与 `AccountCleanupRepo` 去掉 `DeleteBlocks`，`DeletionService.Finalize` 不再调用；`ReactionService.React` 通知前用 `IsActiveMember` 检查楼主是否仍在席，查询失败只记日志、不通知；测试 `TestFinalize_ScrubsProfile` 改为断言两条屏蔽都保留，新增 `TestReact_PosterWhoLeftIsNotTold`。

---

## V1.34 变更说明

只对齐版本号：PRD v1.26 与前端 TRD v1.32 新增首页退出确认框（在四个 Tab 上按返回键先弹出带用户宠物的确认框），是纯前端改动。

**本文的改动**：版本格（对应 PRD v1.26、前端 TRD v1.32）。

**代码**：后端不改；接口、迁移、错误码都不变。

---

## V1.33 变更说明

表情计数只认本屋未撤回的顶层通知。无迁移、无新错误码，接口形状不变；PRD 与前端 TRD 不变（App 只会查当前小屋的通知）。

**起因**：2026-12-13 全面代码审查第 2 条（12-11 已记为延后小项）。`GET /rooms/{id}/reactions?ids=` 只检查调用者是否坐在 `{id}` 这间屋，`ReactionRepo.Counts` 却按 `message_id = any(ids)` 直接计数，不看消息属于哪间屋。被移出 A 屋的人只要还在任何一间屋，就能用以前见过的 A 屋消息 id 继续读那些通知的表情数与自己的 `mine`；已撤回（`mod_status='block'`）的通知同样能读。消息 id 是 UUIDv7，猜不出来，但这属于越权读。

**用户的决定**：修这一条；影响不大的（审查第 3–6、13 条）暂时放着。

**本文的改动**：版本格；7.12 表情一段补一句“只认本屋未撤回的顶层通知”。

**代码**：`ReactionStore.Counts` 增加 `roomID` 参数；`ReactionRepo.Counts` 连 `messages`，加上 `m.room_id = 本屋 and m.scope = 'room' and m.parent_id is null and m.mod_status <> 'block'`；`ReactionService.Counts` 传入小写后的房间 id；`api/openapi.yaml` 的说明补一句；测试 `TestReactionRepo_CountsOnlyThisRoomsNotices`（别屋通知、已撤回通知、回复都不返回，别屋通知在它自己的屋里照常返回）。

---

## V1.32 变更说明

`JWT_SIGNING_KEY` 在任何环境都必须不少于 32 位；`.env.example` 不再带示例密钥；Go 升到 1.26.12；修好 CI 的 gofmt 失败。无迁移、无接口改动、无新错误码；PRD 与前端 TRD 不变。

**起因**：2026-12-13 全面代码审查发现，本机 `.env` 的 `JWT_SIGNING_KEY` 与 `.env.example` 的示例值逐字相同（24 位）。仓库是公开的，后端又经 ngrok 对外，任何人都能用这个值签出 `sub` 为任意用户 id 的 access token，以该用户身份调用所有接口。同屋成员列表、举报、通知中心都会给出 user_id，所以冒充的前提不难满足。启动自检只在非 local 时查密钥长度，内测期间 `APP_ENV=local`，没有拦住。同一把密钥还派生邮箱哈希与日志里的用户 id 哈希。

同一次审查还发现：后端 CI 从 2026-12-11 起连续 4 次失败，原因是 `internal/service/push_dispatcher.go` 与 `push_inbox_test.go` 没有 gofmt 对齐；gofmt 是第一步，失败后 vet、测试与 govulncheck 都不执行，这几次推送等于没有自动验证（本机 Windows 的 CRLF 让 `gofmt -l` 列出几乎所有文件，掩盖了真正的两处）。补跑 govulncheck 又发现 Go 1.26.11 标准库有 5 个调用链可达的已知漏洞（GO-2026-7037 / 7039 / 7049 / 7051 / 7052，多为 CPU、内存消耗型），1.26.12 已修。

**用户的决定**：先修 JWT 密钥；随后决定 CI 格式与 Go 升级也一起修。

**本文的改动**：版本格；文档头“语言 / 运行时”改为不低于 1.26.12；15.4 `.env.example` 片段的 `JWT_SIGNING_KEY` 改为空值；15.4 启动自检把密钥长度从“非 local”挪到“任何环境”；15.5 内测第 2 步补一句密钥必须自己生成。

**代码**：`internal/config/config.go` 的密钥长度检查不再区分环境（`minJWTKeyLen = 32`）；`.env.example` 的 `JWT_SIGNING_KEY` 留空，说明放在上一行（godotenv 会把空值后面的行内注释读成值）；README“首次启动”加一条生成密钥的 PowerShell 命令（兼容 Windows PowerShell 5.1）；测试 `TestLoad_LocalRequiresStrongKey`（local 下 1 / 24 / 31 位拒绝、32 位放行），`TestEnvExampleLoads` 改为“示例只缺密钥，补上就能启动”。`go.mod` 升到 `go 1.26.12`，`golang.org/x/net` 0.62.0 → 0.64.0（随之 `golang.org/x/crypto` 0.58.0 → 0.60.0）；`push_dispatcher.go`、`push_inbox_test.go` 与 `config.go` 跑过 gofmt；README 的 Go 版本同步改为 1.26.12。

**运维**：本机 `.env` 已换成 64 位随机密钥。已签出的 access token 立即失效，但 refresh token 是随机串的哈希、与这把密钥无关，App 会自动刷新，测试者不用重新登录。已存的邮箱哈希对不上，要等本人再登录一次才更新，期间 `modctl find-email` 可能查不到（见 `docs/ops/runbook.md`）。api 与 worker 要重启才会用上新密钥。

**我替用户定的（可推翻）**：示例文件留空而不是放一个长占位值。长占位值能通过长度检查，复制即用的人又会对外暴露一把公开的密钥；留空则不填就启动不了。代价是首次启动多一步。

---

## V1.31 变更说明

AI 单次调用超时放宽，供应商失败按 HTTP 状态分类并把原始错误写进日志。无迁移、无接口改动、无新错误码；PRD 与前端 TRD 不变（失败时照旧显示原文与“暂无法翻译”，后台重试）。

**起因**：联调时翻译、润色时好时坏，worker 日志只有 `ai provider failed class=error`，看不出原因。直接对 `gemini-3.5-flash-lite`（免费层）按线上超时连调 40 次：13 次成功（0.5–1.3 秒）；7 次 504 `DEADLINE_EXCEEDED`，2.1–4.7 秒就返回；1 次 503 “high demand”；十几次之后其余全部 429。504 来自 genai SDK 把 context 截止时间以 `x-server-timeout` 头发给 Gemini，Gemini 判断来不及就自己回 504，所以 3 秒的翻译超时在 2 秒多就失败了；而 504、503 都落到了笼统的 `error` 类，日志也不带原始错误。

**用户的决定**：先修日志和超时；限流与过载要靠付费层或配上 Claude 备用，以后再定。

**本文的改动**：版本格；10.2 “超时”一行改为翻译 8 秒、润色 10 秒并说明 504 的来历；10.2 新增“失败分类”一行。

**代码**：`pkg/llm` 新增 `ErrOverloaded` 与 `HTTPError`（429 → `ErrRateLimited`，503 / 529 → `ErrOverloaded`，504 → `context.DeadlineExceeded`，都保留供应商原始错误）；`pkg/llm/gemini`、`pkg/llm/claude` 用它包装 API 错误（以前只认 429）；`internal/service/ai_gateway.go` 的 `errorClass` 新增 `overloaded`，`ai provider failed` 日志加 `op`、`err`；超时改为常量 `service.DefaultTranslateTimeout` / `DefaultPolishTimeout`，api 与 worker 共用（以前两处各写一遍）。测试：`TestHTTPError`；Gemini 503 / 504、Claude 529 用例；网关 `overloaded` 与 504 → `timeout` 用例。

**我替用户定的（可推翻）**：翻译 8 秒、润色 10 秒（实测成功的调用都在 1.3 秒内，失败的 504 最晚 4.7 秒，留出余量；翻译是异步的，接收方多看几秒“翻译中”）；新分类叫 `overloaded`，不与润色回退里的 `unavailable` 混用；熔断跳过仍记 debug（状态变化本来就记 warn），避免熔断期间每条请求刷一行日志。

---

## V1.30 变更说明

开发登录只回应本机直连，模拟器开发与经 ngrok 的内测真机可以同时进行。对齐 PRD v1.25 与前端 TRD v1.31。

**起因**：V1.29 为了内测把 `DEV_LOGIN_ENABLED` 关掉，模拟器的开发登录随之 404；两种场景要来回改 `.env` 并重启后端。

**用户的决定**：真机和模拟器都要能正常使用；开发登录只允许本机直连的请求。

**本文的改动**：版本格（对应 PRD v1.25、前端 TRD v1.31）；4.4 公开路由一行；15.5 “本地替代外部依赖”表的开发登录一行写明本机直连规则，内测第 2 步改为 `DEV_LOGIN_ENABLED=true`。

**代码**：`internal/handler/auth_handler.go` 新增 `directLocalOnly`（回环对端且无转发头，否则 404），放在登录限流之前；测试 `TestDevLogin_OnlyDirectLocal`（IPv4 / IPv6 回环放行；局域网、公网、`X-Forwarded-For`（含伪造成 `127.0.0.1`）、`X-Forwarded-Host`、`Forwarded`、`X-Real-IP` 均 404）；测试辅助函数的请求改为从 `127.0.0.1` 发出；`.env.example` 注释。

**我替用户定的（可推翻）**：被拒时返回 404 而不是 403，不暴露路由存在；局域网真机（`env/local.json`）也不能再用开发登录，改用 Google 登录或模拟器；不依赖 `TRUSTED_PROXIES`，只看对端地址和请求头是否存在。

---

## V1.29 变更说明

内测期间后端留在本机、经 ngrok 对外，配合前端 TRD v1.30 的内测 APK。不改代码、不改接口。对齐 PRD v1.24 与前端 TRD v1.30。

**用户的决定**：现在没有部署服务器，用 ngrok 让测试者的手机连到本机后端。

**本文的改动**：版本格（对应 PRD v1.24、前端 TRD v1.30）；15.5 新增“内测：经 ngrok 让外面的手机连到本机后端”；ngrok 命令写明 `127.0.0.1:8090`（联调时一个旧后端监听 `[::]`，ngrok 转发到 `localhost` 时被它接走，新配的 `GOOGLE_CLIENT_ID` 一直不生效）。

**我替用户定的（可推翻）**：`APP_ENV` 保持 `local`，只把 `DEV_LOGIN_ENABLED` 关掉；`APP_HOST` 不改；`TRUSTED_PROXIES` 设为本机地址；测试期间 `MIN_APP_VERSION` 保持 `0.0.0`。

---

## V1.28 变更说明

小屋通知的回复与表情、通知中心。设计见 `docs/superpowers/specs/2026-12-10-notice-replies-inbox-design.md`，计划见 `docs/superpowers/plans/2026-12-10-notice-replies-inbox.md`。迁移 0012；OpenAPI 0.11.0。对齐 PRD v1.23 与前端 TRD v1.29。

**用户的决定**：① 每条小屋通知下面可以回应楼主：点表情或打字回复。② 回复全屋公开，AI 只翻译、不润色。③ 固定 6 个表情（👍 ❤️ 😂 😮 😢 🙏）；有人回复时只推送给楼主。④ 加一个通知中心：聊天页右上角的铃铛，收集所有通知，**私信不进**；未读有底色和红点，已读后恢复普通样式；现有手机推送保留不变。⑤ 通知中心跨所有小屋、点一条就跳到对应地方并算已读、有“全部已读”、表情合并成一条、取消表情不删记录、保留 30 天、铃铛只显示红点、自己的动作不进自己的通知中心。⑥ 实现方式：回复复用消息管线（带 `parent_id`），通知中心在事件发生时写入记录（不在打开时临时拼）。

**本文的改动**：版本格；6.1 `messages` 补 `parent_id`，新表 `notice_reactions`、`inbox_items`；7.7 推送表新增 `notice_reply` 与五语种文案；新增 7.12；第 8 章新增回复、表情、通知中心接口与错误码 `MESSAGE_NOT_FOUND`，`RATE_LIMITED` 新 reason `reply_daily`；第 9 章新增 `notice.reaction`、`inbox.new`。

**代码**：迁移 `0012_notice_replies_inbox.sql`；`MessageRepo`（`parent_id`、`CountReplies`、`ParentOf`、`ListReplies`、`WithdrawReplies`，`CountNotices` / `ListForViewer(scope=room)` / `LatestLetter` 排除回复，`PurgeBefore` 保护有举报回复的整串，`PolishWork.IsReply`）；`ChatService`（`SendInput.ParentID`、`replyDailyLimit = 30`、`Replies`、回复拒绝润色）；`TranslationService` 撤回时级联回复；新 `ReactionRepo` / `ReactionService` / `ReactionHandler`；新 `InboxRepo` / `InboxService` / `InboxHandler`；`PushDispatcher.WithInbox`、`Reply`、`Reacted`，`PushReply`；`RetentionService.WithInbox` 与 worker 的 `purge_inbox`；`TestMigrate_0012NoticeRepliesInbox`，`migrate_test` 里“最新迁移”的回滚步数随之加一。

**我替用户定的（可推翻）**：错误码用 `MESSAGE_NOT_FOUND`（与 `DELIVERY_NOT_FOUND` 同一种写法，设计里写的是 `NOT_FOUND`）；表情与通知中心接口每用户每分钟 60 次；`inbox.new` 只带 `id` 与 `kind`，客户端自己刷新；`notice_reply` 条目的 `message_id` 是回复本身，另给 `notice_id` 指向顶层通知；worker 与 `modctl` 的 `PushDispatcher` 也写通知中心。

**联调修正（2026-12-11）**：真机联调时开发库没执行 0012，新代码的消息查询都带 `m.parent_id`，私聊、小屋通知、补消息、Widget 全部 500。根因是“先迁移、再启动”没有做；私聊的业务逻辑没有改动。补了两道防护：① api 与 worker 启动时 `db.CheckSchema`，数据库版本低于代码里最新的迁移就拒绝启动并提示 `task migrate`（15.6 首次启动步骤；测试 `TestCheckSchema_CurrentIsOK` / `TestCheckSchema_BehindIsRefused`）；② OpenAPI 里 `MessageView.parent_id` 移出 required（服务端照常总是返回），客户端缺这个字段时按顶层消息处理（7.12）。

---

## V1.27 变更说明

前端 F6（上线准备，设计见前端仓库 `docs/superpowers/specs/2026-12-08-f6-launch-readiness-design.md`）需要 REST 也能挡住旧版本，于是补上 v1.25 记下的缺口：REST 版本检查中间件。无迁移；新增错误码常量 `UPGRADE_REQUIRED`（第 8 章早已列出）。

**用户的决定**：强制更新同时看 WebSocket `hello.min_app_version` 与 REST 426。

**本文的改动**：版本格（对应 PRD v1.22、前端 TRD v1.27）；“版本检查”一条从“还没有做”改为实际做法；环境变量 `MIN_APP_VERSION` 的注释。

**代码**：`internal/middleware/app_version_middleware.go`（`ParseAppVersion`、`CompareAppVersions`、`MinAppVersion`）与测试；`server.Options.MinAppVersion`，`cmd/api` 传入 `cfg.MinAppVersion`；`api/openapi.yaml` 新增 `components.parameters.AppVersion` 与 `components.responses.UpgradeRequired`，并在说明里写明 426。

**我替用户定的（可推翻）**：没带或读不懂 `X-App-Version` 的请求放行；中间件放在限流之前；WS 路由不经过它。

---

## V1.26 变更说明

前端 F5b（Android 桌面 Widget，设计见前端仓库 `docs/superpowers/specs/2026-12-07-f5b-widget-design.md`）接上了 `GET /widget/snapshot`、`widget.refresh` 与 `widget_installed`。只改文档：无迁移、无接口改动、无新错误码。对齐 PRD v1.21 与前端 TRD v1.26。

**用户的决定**：关掉推送（或没给通知权限）的设备登记的是 `push_token: ""`，所以也收不到 `widget.refresh`；接受这一点，不为 Widget 单独加开关。

**本文的改动**：版本行；7.7“Widget 刷新推送”补一句上面的行为。

---

## V1.25 变更说明

后端计划（B1–B8a 与其后的加固、语言识别）全部完成后，按代码重新核对全文，把一直停在 B1 时期的“骨架”章节改成现状。只改文档：无迁移、无接口改动、无新错误码，前端不用改。对齐 PRD v1.20 与前端 TRD v1.25。

**用户的决定**：① 按核对清单改文档。② 下面“未记录的偏离”三项与 `app_config` 影响都不大，**暂时放着，正文照实写**，上线前（B8b）再定是否补代码。

**本文的改动**：

1. 版本格与表头（对应 PRD v1.20、前端 TRD v1.25）。
2. 第 3 章技术选型：数据访问改为 pgx 手写 SQL（没有 `sqlc`）；限流是固定窗口计数（不是令牌桶）；asynq 队列与权重；定时任务是 worker 进程内的两个循环（没有 asynq Scheduler）；配置用标准库读环境变量（没有 `koanf`）；指标只有 Prometheus（没有 OpenTelemetry）；对象存储暂不使用；接口契约手写、后端用契约测试代替 `oapi-codegen`；部署一行标为 B8b 计划。1.2 的“30 天脱敏”改为整行删除。
3. 4.1 架构图：去掉没接入的“内容审核 API”和 S3、去掉 v1.9 已删的 Stream，中间件与 Service 按实际列出，加上 Sentry 和 Redis 不可用时 api 直接调用模型的虚线。
4. 4.2 工具清单按实际改为 `migrate`、`seed`、`modctl`、`polisheval`、`loadgen`、`genhanzi`；原写的 `seedcodes`、`backfill` 没有做；注明线上生成零号种子码的工具还没有。
5. 4.3 分层：补 `internal/bootstrap`、`internal/server`；platform 与 pkg 清单按实际；中间件依赖 `AccountChecker`。
6. 4.4 整节改写：路由由各 handler 的 `Routes(v1)` 注册、限流挂在各自路由上；全站中间件与 `/api/v1` 过载保护的实际顺序；onboarding 与版本检查的现状（见下）；`GET /account/delete` 补进公开接口。4.5 入房时序图同步。
7. 第 5 章目录结构整段重写，按代码逐个文件列出。
8. 6.1 补漏写的列与约束：`users.onboarded_at` / `created_at`、`auth_identities.id`、`refresh_tokens.family_id` / `replaced_by`（迁移 0002，令牌轮换与重放检测靠它们）、`invite_codes.issued_at` 与三个索引、`messages (created_at)` 索引、各表的取值约束、故意不加外键的列（`ai_usage_daily.user_id`、`reports.room_id` / `message_id`）；`app_config` 标为“建了未启用”。“为什么不分区”一段写明清理按批删除（每批 1000 行、每轮每表最多 20 批）。
9. 7.2 奖励码数量改为读 `REWARD_CODE_COUNT`；10.3.4 注明代码里只有“轻”档，“标准”档提示词与开关都还没写。
10. 第 11 章：补通用限流键 `rl:{name}:u|ip:…` 及全部 name，`rl:polish:u` 单列；删去 `cfg:app`；asynq 队列权重。
11. 12.1 补数据导出、share-card、Widget 快照、网页删除入口几行，以及 WS 单进程 1 万条连接上限；12.2 降级开关改为环境变量（重启生效）。
12. 15.2 CI 目标流水线改为服务容器（不用 testcontainers）；15.4 去掉 koanf 与 `S3_*`，`APPLE_CLIENT_ID` 注明代码还不读，补 `TEST_DATABASE_URL` 说明；15.5 改为原生 PostgreSQL + Memurai、命令表换成 `Taskfile.yml` 的真实任务（原来的 Docker / `compose.dev.yml` / MinIO / air / `make load` 删去）；15.6 本地与线上两行同步。
13. 16 章契约测试一行按实际改写；19 章 F6 不再引用 `app_config`。
14. 18.1 新增第 18 条。

**核对中发现的问题**（按性质分两类，便于区分哪些是当时就决定的、哪些是事后补记的）：

- **当时有记录的决定，只是没写回本文**：不引入 `sqlc`（B2、B3 设计）；`app_config` 推迟（B3、B5 设计）；不用 Docker（B1 计划）；压测改用 `loadgen`（v1.20 已写）。
- **当时没有记录的偏离，这次补记**：
  - 配置：B1 计划写的是 `koanf`，第一次提交就直接用了 `os.Getenv` + `godotenv`。没有功能影响，启动自检照 15.4 实现。
  - REST 版本检查（426 `UPGRADE_REQUIRED`）：B4 设计写的是“中间件另做”，之后没做。现在靠 WS `hello` 的 `min_app_version` 强制更新（前端两种都已处理）；只发 REST 不连 WS 的旧版本拦不住，App 还没发布所以现在没影响。建议公开上线前补上。
  - onboarding：没有统一的 `RequireOnboarded()`；入房、屏蔽、举报和 WS 升级各自检查，其余接口靠“小屋在 onboarding 时才建、未 onboarding 的用户不在任何小屋里”兜住，没有越权，只是错误码不是 `ONBOARDING_REQUIRED`。
- **上线前要补的**：线上生成零号种子码的工具（原计划 `seedcodes`）还没有，`cmd/tools/seed` 只能在本地用，记入 B8b。

**我的决定（可推翻）**：`app_config` 表先留着不删（删要多写一个迁移，以后启用还得再建）；第 5 章不列测试文件；契约测试的范围照实写（只对路由与错误外壳，不逐字段比对响应）。

---

## V1.24 变更说明

消息语言识别与修改母语，设计见前端仓库 `docs/superpowers/specs/2026-12-03-message-language-detection-design.md`。对齐 PRD v1.19 与前端 TRD v1.24。

**用户的决定**：① 不管用户实际打什么语言都要认出来，翻译成接收方母语（不是界面语言）。② 识别方法用“按文字种类判断 + 翻译时模型兜底”（不接外部识别库，同语言聊天继续不花钱）。③ 新增修改母语接口，30 天一次。④ 润色强度不改。

**本文的改动**：版本格与表头；数据模型 `users` 加 `native_lang_changed_at`（迁移 0011）；7.4 源语言一段（`pkg/lang.Detect` 规则、翻译提示词、`PromptVersion t3`）；接口表 `PATCH /me`；错误码表 `NATIVE_LANG_COOLDOWN`；配置样例 `NATIVE_LANG_CHANGE_DAYS`；18.3 删去“修改母语”，原第 8 条改为第 7 条。

**我替用户定的（可推翻）**：简繁对照表用 Windows 自带的 `LCMapStringEx` 生成（不下载 OpenCC 字表；生成器只能在 Windows 上跑，生成结果提交进仓库），两边都通用、Windows 却会转换的常用字（台、准、只、面、著等）用生成器里的手工清单排除，否则台湾用户互发“台北”也会被当成简体、白花翻译费；不超过 2 个拉丁词按发送者母语；混打时“拉丁词数 × 2 > 中日韩字数”算英语；`PATCH /me` 这次只开放 `native_lang`；同一语言不算一次修改；`POST /me/restore` 返回的资料不计算 `native_lang_next_change_at`（下次 `GET /me` 才有）；改母语不发 WS 事件，同屋的人下次拉小屋时看到新国旗。

---

## V1.23 变更说明

配合前端 F4b（前端 TRD v1.21）与 PRD v1.18；无迁移、无接口改动、无新错误码。

**用户的决定**：① 修改母语等后端补接口，前端先只显示。② 举报继续用 `modctl` 处理；第二版以后要有网页运营后台。

**本文的改动**：版本格与表头；18.3 演进路线新增第 7 条（修改母语的接口）与第 8 条（网页运营后台的管理员接口与管理员登录）。

**前端 F4b 已接上的接口**：`GET/POST/DELETE /blocks`、`POST /reports`、`DELETE /me`、`POST /me/restore`、`GET /codes/{code}/share-card`、WS `member.leaving` 与成员的 `leaving_at`。前端的处理：只有重新登录才进挽留页；已登录的其他设备遇到 403 `ACCOUNT_PENDING_DELETION` 或 4403 时回登录页。

**我的决定**：后台需要独立的管理员身份（不复用 App 用户令牌）与操作审计，写进演进路线，具体设计到第二版再做。

---

## V1.22 变更说明

多人同时输入同一个验证码时，没抢到的人不再被记一次“输错”。对齐 PRD v1.17；无迁移、无新错误码；前端行为不变（仍是 `CODE_INVALID`），前端 TRD 不改。

**用户的决定**：抢码输了的人不计入“输错 5 次冷却”。

**背景**：入房事务先锁住验证码那一行，同一个码的请求排队处理，第一个人入房后码变成已用，其余人返回 `CODE_INVALID`（对外不区分原因，免得被用来试探哪些码是真的）。v1.21 之前这些人都会被记一次输错，计入用户冷却和 IP 每小时 30 次的输错上限；同一个码在群里被很多人同时输入时，同校或同运营商的真实用户可能因此被冷却。

**本文的改动**：版本格与表头；7.2 第 1 步两条箭头、“限流顺序与失败计数”一段；第 8 章错误码表 `CODE_INVALID` 一行；12.1 “验证码输入”一行；18 章新增第 17 条。

**实现**：新增 `service.ErrCodeTaken`（包住 `ErrCodeInvalid`，所以响应与原来一样是 `CODE_INVALID`）；码状态为 `used` 且使用人不是自己、或为 `void` 时返回它，`Join` 遇到它不调 `RecordFailure`；指标 `petbridge_join_total` 新增 `result="taken"`。

**我的决定**（审阅时请重点看）：范围只含“他人已用”和“已作废”两种状态，过期的码、自己已退出或被移除后再用原码，仍算输错；每用户每分钟 10 次与 IP 每小时总尝试 300 次照常计数，所以不会因此放松暴力猜码的防护：猜码命中一个已用的真码本来就很难，命中了也拿不到任何信息。

---

## V1.21 变更说明

B8a 之后的一轮加固：用户要求把 B6c 的稳定性与安全加固用到 B7a–B8a 新增的代码上，并跑竞态检测与全仓库审查。审查只逐个文件看了 B6c 之后改过的 136 个文件，B1–B6 在 B6c 时已整体审过。无迁移、无新错误码；PRD 不变（仍对齐 v1.16）；对齐前端 TRD v1.20；`openapi.yaml` 升到 0.10.1（只改说明与响应码）。

**用户的决定**：竞态检测在本机装 llvm-mingw 跑（不放进 CI）；审查找到的 5 条全部修。

**审查发现与修正**：
- ① `DELETE /me` 与 `POST /me/restore` 没有限流，而“申请注销 / 回心转意”推送按 v1.19 的设计不合并、不计入每天 10 条，反复“注销—撤销”可以无限打扰室友（WS 事件也一样）。改为两者合计每用户每小时 5 次，超出 429 `RATE_LIMITED`。
- ② `GET /me/export` 每个导出最长占一条数据库连接 60 秒，连接池只有 20 条，又没有单独的并发上限：约 20 个导出同时进行，全站请求就拿不到连接。改为全站同时最多 3 个，满了立即 503 `NOT_READY`；这道闸放在每小时限流之前，被拒的不占额度。
- ③ 每个账号的设备数没有上限：`install_id` 由客户端决定，每分钟可登记 10 台，worker 给一个用户推送时逐台发送，一个账号登记大量假设备就能拖慢推送队列。改为每个账号最多保留 10 台，登记时删掉最久没更新的，刚登记的一定留下。
- ④ worker 没有把配置好的日志器设为 `slog` 默认，经默认日志器打的日志（打卡服务的告警）不经过用户 id 哈希、也不送 Sentry。已补上，与 api 一致。
- ⑤ 8 个已提交的 Go 文件没有 gofmt，CI 也不检查。已格式化，CI 在 `go vet` 前加 gofmt 检查。

**竞态检测**：全量 `go test -race -p 1 ./...`（含数据库与 Redis 集成测试）没有数据竞争。唯一的失败是 `TestModeration_LogsCarryNoText` 的偶发误报：它断言日志里没有 "bad"，随机的房间 UUID 恰好是 `badfc489-…`；改为按整词匹配。

**本文的改动**：版本格与表头；6.1 `devices` 加数量上限；7.11 导出的限流行加并发上限；第 8 章设备登记加上限；12.1 新增“账号删除与撤销”“设备登记”两行，全局一行加导出；14 章日志一行补 worker；15.2 写明现有 CI 与本机竞态检测的方法；17 章 B8 一行补这轮加固；18 章新增第 16 条。

**实现者的决定**（【我的决定】，审阅时请重点看）：删除与撤销合计每小时 5 次、不带 `reason`（前端用通用的“稍后再试”）；导出并发 3、不排队；设备上限 10 台、按 `updated_at` 淘汰；新指标标签 `petbridge_rejected_total{reason="export"}`；竞态检测暂不进 CI（CI 的 Linux 机器跑 `-race` 不需要额外安装，以后想加只要一行）。

**没有改、只记录的**：导出过程中客户端超过 15 秒不读数据时，数据库会因 `idle_in_transaction_session_timeout` 断开这条连接，导出中途失败；连接被切断，客户端按“传输中断”判定失败，不会拿到被截断却看似完整的文件，重试即可。

---

## V1.20 变更说明

B8a（本机能做完的上线门槛）落地，对齐 PRD v1.16 与前端 TRD v1.19；设计见 `docs/superpowers/specs/2026-11-30-b8a-local-launch-gate-design.md`，计划见 `docs/superpowers/plans/2026-11-30-b8a-local-launch-gate.md`。迁移 0010，新依赖 `github.com/getsentry/sentry-go`，`openapi.yaml` 升到 0.10.0，新配置 `SENTRY_DSN`、`SENTRY_ENVIRONMENT`、`SUPPORT_EMAIL`（都可为空），无新错误码。演练记录 `docs/ops/drills/2026-11-30-local-drill.md`，运维手册 `docs/ops/runbook.md`。

**用户的决定**：① 目前只在本机开发、没有服务器，B8 拆两段：**B8a 先做本机能做完的**，**B8b 等真要部署时再做**（真实规模压测与调参、告警与外部探活、Grafana、线上备份恢复、灰度）。② 数据导出用 **App 里一个按钮、`GET /me/export` 当场生成 JSON 下载**。③ 网页删除入口用**静态说明页 + 邮件申请**，由运营用 `modctl` 替他发起删除（用户让我按推荐做）。④ 导出里别人寄来的信**只给本人在 App 里看得到的那一版**（用户未反对）。

**本文的改动**：版本格与表头；4.4 路由分组的 `AuthAllowPending()` 加 `GET /me/export`；6.1 `auth_identities` 加 `email_hash`；7.10 反悔期放行列表加导出，“不做（放 B8）”注明已完成；新增 7.11 数据导出与网页删除入口；第 8 章加 `GET /me/export` 与 `GET /account/delete`，`ACCOUNT_PENDING_DELETION` 的放行列表加导出；12.1 并发常量改为 B8b 压测后再调；第 13 章区域与数据主体权利改为已做，日志脱敏补邮箱哈希；第 14 章 Sentry 改为已接入；15.3 补本机备份与恢复演练脚本；15.4 环境变量加三项；12.2 “数据库慢”一行改为“数据库慢或断开”，连不上数据库也返回 503；第 16 章压测改用 `loadgen`、故障演练写明本机六项与脚本；第 17 章 B8 拆 B8a / B8b；18.1 新增第 15 条。

**实现者的决定**（【我的决定】，审阅时请重点看）：
- 导出：反悔期内可导出，被封禁不可；不套 `data` 外壳，文件自带 `schema_version`、`generated_at` 与五种语言的说明；每人每小时 3 次（`details.reason = export_hourly`）；这条路由请求与写时限都是 60 秒；在一个只读 `repeatable read` 事务里读，小表先读齐，消息每页 1000 条流式写出；首字节前出错返回普通错误，之后出错断开连接（`Recovery` 对 `http.ErrAbortHandler` 改为重新抛出）。收到的信只含当前在席小屋；发出的信含已离开的小屋与被撤回的（标 `removed`）；离开过的小屋不列成员；不给码的使用者、举报处理备注与对象、推送 token、登录 subject 与邮箱哈希。
- 网页删除：页面挂在 api 根路径、按 IP 每分钟 60 次；邮箱哈希只在 `email_verified` 为真时写入（兼容布尔与字符串），每次登录更新，未验证的登录不覆盖，dev 登录也写；密钥由 `JWT_SIGNING_KEY` 派生，与日志哈希分开；`modctl find-email` 只读，`modctl delete` 只接 user id，经 Redis 频道 `ws:events` 发事件，Redis 不通时照删并警告；核实身份只认发件地址、回信确认、7 天内处理（待法务确认）。
- Sentry：包在 slog handler 外，只送白名单字段，`user_id` 用日志同一个哈希；panic 不另加上报点，沿用 `Recovery` 与 `safego` 已有的带堆栈的 ERROR 日志，转成 fatal 事件；release 取 git 提交号；关闭时最多等 2 秒。
- 压测：改用仓库里的 Go 工具 `cmd/tools/loadgen`，不装 k6；用户经服务层直接建在 `*_load` 库里，令牌用本机密钥签发；本机目标 1000 WS、20 间小屋、入房 50 QPS；结果只证明没有明显瓶颈，不据此改 B6c 常量。
- 数据库断开：`db.IsOverload` 原来只认超时，停数据库的演练里 `GET /me` 返回 500（B6c 起就是这样）；现在拨号被拒（`pgconn.ConnectError`）、连接已关闭（`pgconn.ErrConnClosed`）、pgx 包装的套接字错误（写失败、读到意外 EOF）、SQLSTATE 08 类、57P01 / 57P02 / 57P03、53300 都算“暂时不可用”，api 返回 503 `NOT_READY`，WS 回 `RATE_LIMITED`。只认 pgx 带 `SafeToRetry` 的包装，Redis、Gemini 等其他客户端的网络错误仍是 500；函数名不改。
- 演练：演练、恢复、压测各用专门的库；演练与压测用 6380 端口的独立 Redis，脚本拒绝 6379；Redis 不备份；用真实 Gemini 填错 key 的那一次没做（会向外发真实请求），放到 B8b 的预发环境。

**实现时定下的细节**：保留 `LoginWithIdentity` 作为 `LoginWithEmailHash` 的包装，现有调用不变；新增 `middleware.Only` 与 `RateLimitUserReason`；sentry-go v0.50 没有 `Event.Extra`，白名单字段放在 `Contexts["log"]`；`modctl` 新增 `RunWith(..., Deps)`，`Run` 不变。

**演练中发现的测试环境问题**（不是代码缺陷）：① Windows 上 `localhost` 可能解析为 `::1`，压测时 `TRUSTED_PROXIES` 要同时写 `127.0.0.1,::1`，否则所有虚拟用户被当作同一个 IP。② 压测或演练与日常 `task run` 共用一个 Redis 时，日常的 worker 会抢走翻译任务（在开发库里找不到消息就当作完成），看起来像翻译卡死；所以改用独立 Redis。

**停数据库的演练**（`drill-db.ps1`，用户在管理员 PowerShell 里执行）：第一次未通过（数据库停掉时返回 500，原因与修正见上）；修正后 2026-12-01 重跑通过，0.1 秒返回 503 `NOT_READY`，数据库恢复后 30 秒内请求成功，详见演练记录第 4 节。

---

## V1.19 变更说明

B7b（合规）落地，对齐 PRD v1.15 与前端 TRD v1.17；设计见 `docs/superpowers/specs/2026-11-30-b7b-account-deletion-design.md`，计划见 `docs/superpowers/plans/2026-11-30-b7b-account-deletion.md`。迁移 0009，新错误码 `ACCOUNT_PENDING_DELETION`，`openapi.yaml` 升到 0.9.0，无新依赖、无新配置。

**用户的决定**：① 删除后先有 **3 天反悔期**，目的是给本人反悔的机会；期内本人与所在的小屋都留着，同屋的人收到通知，系统替他打卡。② 满 3 天**离开所有小屋，自己的小屋解散**。③ 期内**系统记住他的资料**；再登录不自动撤销，而是进入挽留页（“是否回心转意啦？”）：“回心转意”撤销，“真的要放手离开了吗？”只**退出登录**、倒计时照走。④ 满 3 天**立即抹掉资料**（不再等 30 天）。⑤ 后端做法选“登录照常发 token，账号受限”。⑥ 30 天清理时，**没处理完的举报证据留着，处理完再删**。⑦ 用户同意了这些提议：删除时立即吊销 token、停推送；期内只替他打卡；撤销时同屋收到“回来了”；满 3 天后不可撤销，同一个登录账号再登录是新账号；解散按房主解散的规则；到期处理用数据库扫描。

**本文的改动**：4.4 路由分组加 `POST /me/restore` 与 `AuthAllowPending()`；第 5 章目录加 `deletion_service.go`、`retention_service.go`，`cleanup_task.go` 的说明改写；6.1 `users` 写明四种状态与 `delete_after`、墓碑行，`mod_flags` 只删已复核的；7.3 反悔期账号同样 4403、升级 403；7.7 加 `member_leaving`、`member_returned` 两种推送与五语种文案；新增 7.10 账号删除与数据保留（状态、四个时刻、谁触发最终处理、30 天清理、清理循环）；第 8 章 `DELETE /me` 改写、加 `POST /me/restore` 与 `ACCOUNT_PENDING_DELETION`；第 9 章加 `member.leaving`；第 13 章“消息保留”“账号删除”“数据主体权利”三行改写；17 章写 B7b 完成；18.1 加第 14 条。

**实现者的决定**（【我的决定】）：缓冲期写成代码常量 72 小时；重复申请不延长；名牌带 `leaving_at`（通知可能被夜间规则丢弃，标记保证看得到）；两种新推送不参与同屋合并、不计入每天 10 条、夜间照样丢弃；期内他小屋的码不能入房、撤销后恢复；期内照常给他投递信件；系统打卡不发打卡提醒；过期未处理时登录当场处理并按新用户登录，刷新与撤销返回 `ACCOUNT_DISABLED`；30 天清理改为整行删除；被封禁账号不能自助删除；删除前不重新验证身份；数据导出与 App 外的网页删除入口放 B8。

---

## V1.18 变更说明

B7a（触达）落地，对齐 PRD v1.14 与前端 TRD v1.16；设计见 `docs/superpowers/specs/2026-11-29-b7a-reach-design.md`，计划见 `docs/superpowers/plans/2026-11-29-b7a-reach.md`。迁移 0008，新错误码 `CODE_NOT_FOUND`，新依赖 `golang.org/x/oauth2`，`openapi.yaml` 升到 0.8.0。

**用户的决定**：① B7 拆成 B7a 触达与 B7b 合规，**先做触达**，给熟人内测用（用户用安卓手机，和电脑连同一个 Wi-Fi）。② **接真实 FCM**，让其他用户不打开 App 也能收到通知；没配凭据时只打日志，配上就真发。③ 通知**只写事件，不带消息内容**。④ 打卡提醒：**有人打卡后提醒同屋今天还没打卡的人**，每人每间小屋每天最多一次，单人小屋不提醒。⑤ Widget 快照的最新一封信**显示发信人昵称**，不带内容。⑥ **在线时也要提示但不震动，不在线时推系统通知并震动**；前台提示用 **App 内顶部横幅**（3 秒消失、不进通知栏）。⑦ 推送链路用“每个事件入异步任务”的方案。⑧ 用户确认了这些复述：触发场景（收到信、有人进小屋、被移除、满员后码失效、打卡提醒）、在线不发 FCM、同屋 5 分钟只推第一条、夜间直接丢弃、每天 10 条后丢弃、多台设备都推、token 失效删登记；已读不做（用户同意了这个提议）。

**设计里的决定**（以下都是实现者的决定）：⑨ `PUT /devices/current` 不要求 onboarding（与第 8 章原归类一致）、不带时区（夜间判断用 `users.tz`）、每用户每分钟 10 次；一个事务内先删别的账号对同一安装的登记，再让 token 离开其他行，最后 upsert——同一台手机换账号时，即使前一个账号没登出或新账号关了推送，前一个账号的通知也不会到这台手机。⑩ 登出时清掉该 refresh token 对应设备的 token，失败只记日志；因重放整族吊销时不清。⑪ 推送开关只在客户端，关掉就上报空 token，服务端不存开关。⑫ 解散也推（`dissolved`，与被移除同一句）；解散时作废的码不推 `code_void`。⑬ **屏蔽对所有推送生效**（含进小屋、打卡、移除、码失效与 Widget 刷新）；查屏蔽出错时这次谁都不通知。⑭ 新队列 `push`，权重 translate 6、push 4、polish 3、default 1；推送单独的重试间隔 10 秒、30 秒。⑮ 合并、一天一次、每日计数的键在发送失败时不回滚；重试时跳过这三步；这三步 Redis 出错时放行；读 presence 出错当作离线；因在线被丢的打卡提醒不占“一天一次”。⑯ 通知标题统一 `PetBridge`；`tag = room_id`，同屋新通知替换旧的（移除、解散、码失效不设）。⑰ production 没配 FCM 凭据照常启动并告警（原写“缺则启动失败”）；凭据文件存在但读不出则拒绝启动。⑱ Widget 刷新“首条立即、窗口内后续合并成窗口结束时的一条”，保证 Widget 显示的是最新一封信。⑲ 分享卡：只有码的持有者能取，否则 404 `CODE_NOT_FOUND`；码失效仍返回 200 并带 `status`；Widget 快照与分享卡各每用户每分钟 30 次。⑳ 打卡提醒文案改为“{name} 打卡了，一起来吧 ✨”（原稿“就差你啦”在多人小屋会同时告诉好几个人“就差你了”）；ja / ko 文案待母语者检查。

**实现时定下的细节**：㉑ 入房、移除、离开的去重键用“小屋 + 用户 + 事件时刻毫秒”，解散用“小屋 + 时刻”（入房接口拿不到 `room_members.id`）。㉒ FCM 404 只有带 `UNREGISTERED` 才删 token（项目配置错时 FCM 也回 404，若照删会清空所有 token）；获取 OAuth 令牌有 5 秒超时、不随启动 context 取消，令牌服务器 4xx 视为凭据问题、其他失败可重试。㉓ 一个任务的所有设备都被 FCM 拒绝（非凭据、非可重试）时不重试。㉔ 每日计数的 INCR 与 EXPIRE NX 在一个 MULTI 里，计数键不会没有过期时间。㉕ `LatestLetter` 按消息时间排序（再按 id）。㉖ 被移除时，其余成员的 Widget 刷新按被移除者过滤屏蔽，房主自己的 Widget 也会刷新。㉗ 一次通知的全部入队共用 1 秒预算，第一次入队失败就放弃其余入队，Redis 故障时请求最多慢 1 秒。㉘ `.env.example` 里空值的说明放在单独的注释行（行尾注释会被当成值）。

**整体审阅后的修正**：㉙ Widget 快照的最新一封信也过滤屏蔽（原来屏蔽对方后，Widget 仍会显示对方的昵称）。㉚ 重试不再按“是第几次”跳过合并、一天一次与每日计数，改为任务通过这几步后写标记 `push:gated:{task_id}`，只有带标记的重试才跳过（原来数据库短暂出错时，同一天可能收到两次打卡提醒）。㉛ 登录时带了 `device_id` 的，删掉别的账号对这台设备的登记（原来新账号不上报设备时，旧账号的通知仍会到这台手机）。

**之后的补充**：㉜ 本地开发新增 `task run`，一条命令同时启动 api 与 worker（15.5，用户要求）。

---

## V1.17 变更说明

B6c（稳定性与安全加固）落地，对齐 PRD v1.13 与前端 TRD v1.15；设计见 `docs/superpowers/specs/2026-11-25-b6c-hardening-design.md`，计划见 `docs/superpowers/plans/2026-11-25-b6c-hardening.md`。无迁移、无新错误码、前端不改代码。**用户的决定**：① B7 之前先加固；② 采用应用内加固，登录放宽到每 IP 每分钟 30 次，验证码每 IP 每小时 30 次只算输错。

**本次的设计内容**（以下都是实现者的决定）：③ **可信代理**（15.4）：`TRUSTED_PROXIES`，非 local 必填。④ **过载保护**（12.1）：全局 200、单 IP 50、入房 8、WS 10000，超出 503；先读完请求体再占名额，写时限 15 秒。单 IP 超限用 503 而不是 429，因为前端把发消息的 429 显示为“发得太快了”。⑤ **时限**（12.2）：请求 8 秒、语句 5 秒、锁 3 秒，超时为 503。⑥ **Redis 熔断**（12.2）：只用于 api。⑦ **限流**（7.2、11、12.1）：每用户每分钟 10 次堵住并发绕过冷却；IPv6 按 /64；进程内计数有上限；刷新、登出、拉消息新增限流。⑧ **日志与指标**（13、14）：IP、哈希后的用户 id、`modctl whois`、单独的指标端口。⑨ **加密连接**（13、15.4）。⑩ **CI** 加 `govulncheck`。

**实现时定下的细节**：⑪ 写时限放在最外层、对所有路由生效：它会留在 keep-alive 连接上，只给部分路由设会让后来的请求写失败。⑫ WS 请求超时回 `RATE_LIMITED`：前端只在收到它时自动重订，其他错误码会让小屋一直没有快照。⑬ 熔断放行 go-redis 建连接时的内部命令，否则半开试探会被自己的握手拦住。⑭ 消息 30 天清理列入 B7；B8 写明是公开上线的硬门槛。⑮ 独立审查后补：消息落库后的推送与入队、事务提交都不再受请求时限影响（重试不会补发事件）；审核记录写入限 3 秒；Google 取密钥时等待者可按自己的时限放弃，失败后 5 秒内不重复下载；登录同时处理最多 40 个；单个 IP 连同上传中的请求最多 200 个；代理网段、数据库 DSN 与 Redis `skip_verify` 的检查收紧；`.env.example` 里空值后的注释会被当成值，改为单独成行。⑯ **Go 升到 1.26.11**（用户同意）：`govulncheck` 在 1.26.2 上发现 27 个会被调用到的标准库漏洞（含能让 HTTP 服务崩溃的），升级后为 0。

---

## V1.16 变更说明

为前端 F3 聊天补三项小改动，对齐 PRD v1.12 与前端 TRD v1.14；设计见 `docs/superpowers/specs/2026-11-25-f3-chat-design.md`，计划见 `docs/superpowers/plans/2026-11-25-f3-chat.md`（都在前端仓库）。**用户的决定**：① **私聊按成员分会话，全屋消息放小屋通知**：`scope=room` 的产品含义改为小屋通知（7.4、7.9 的“群聊”相应改称），真正的群聊列入第二版（18.3）。② **会话历史由消息接口按会话筛选**：不建 conversations 表，也不让客户端下载全部消息自己分组。

**本次的设计内容**（以下都是实现者的决定）：③ **按会话筛选**（7.4、第 8 章）：`GET /rooms/{id}/messages` 新增可选的 `scope=room` 与 `peer_id`，可与游标组合；两者同给或取值不合法返回 400 `VALIDATION_FAILED`；可见性规则不变，不加索引。④ **小屋通知上限**（7.4、第 8 章、12.1）：每人每间小屋每天 10 条【假设】，文本与短语都算，按发送者时区，从 `messages` 计数；检查放在查重放之后、前置审核之前；超出 429 `RATE_LIMITED`，`details.reason = "notice_daily"`，`Retry-After` 为到下一个零点的秒数；没有新错误码。⑤ **可空对象的契约写法**（第 8 章）：`MessageView.delivery` 仍在 `required` 里，写成 `oneOf: [{$ref: DeliveryView}, {enum: [null]}]`，生成的字段为 `@JsonKey(required: true) DeliveryView? delivery`（原计划的“移出 `required`”与升级 swagger_parser 都试过，没有用；swagger_parser 保持 2.2.0）；服务端输出不变。前端随包的 `assets/phrases/phrases.json` 是 `phrases.go`（version 2）的手工拷贝，要保持同步（7.9 短语一段）。⑥ 断线恢复（7.4）的“用本地最新消息 id 补齐”有漏洞，改为指向前端 TRD 第 7 章规则 11 的起点。⑦ 4.5 的链路②、第 13 章未成年人、第 16 章测试、第 17 章排期、18.1 假设同步更新；无迁移，`openapi.yaml` 版本 0.7.0。

---

## V1.15 变更说明

B6b（打卡与装扮）落地，对齐 PRD v1.11 与前端 TRD v1.13；设计见 `docs/superpowers/specs/2026-11-25-b6b-checkin-decor-design.md`，计划见 `docs/superpowers/plans/2026-11-25-b6b-checkin-decor.md`。**用户的决定**：① **打卡要有合作感**：同屋能看到今天谁打过卡，全员打卡有额外能量。② **全员奖励按 24 小时窗口**：每人按自己的日期打卡，不要求大家的“今天”是同一天。③ 用户确认的复述：打卡按小屋算；装扮自动摆在固定位置；单人小屋能打卡但没有全员奖励；退出、移除、解散都不清能量和装扮；打卡提醒推送留到 B7。

**本次的设计内容**（用户把“怎么做”交给实现者，以下都是实现者的决定）：④ **实现方式**（7.5）：锁房间行、一个事务内累计（不选“只存流水现算”，因为改阈值会让已解锁的装扮消失；不选 Redis 计数，因为 Redis 可选、可能丢）。⑤ **数值**：打卡 +10，全员奖励固定 +20，与人数无关；12 件装扮，第一次打卡解锁第一件，集齐 2 人约 34 天、5 人约 20 天；写在代码常量，不放 `app_config`。⑥ **奖励用掉打卡**：只看 24 小时窗口的话一早一晚可以一天领两次，所以每次奖励用掉每人最早的一条（`bonus_at`）。⑦ **“全员”只算在席且 active 的成员**：被封账号席位不动（B6a），算进去奖励永远发不出来；长期不来的成员不豁免；只在打卡时判断。⑧ **数据**（6.1，迁移 0007）：`checkins`、`room_progress`、`room_decor`；去掉没有用处的 `level`；`checkins` 不清理。⑨ **接口**（第 8 章）：重复打卡幂等返回 200、`already: true`；打卡每用户每分钟 10 次；没有新错误码。⑩ **快照与事件**（第 9 章）：新字段只进快照，`GET /rooms/mine` 与 `member.joined` 不变（打完卡退出、当天又回来的人，别人在下次快照前看不到他的勾）；两个事件用 `KindTransient`、不带 seq，前端现有 reducer 遇到不认识的带 seq 事件不推进 `last_seq`，带 seq 会让它反复重新订阅。⑪ **解散**（7.8）：能量、装扮、打卡记录保留，是“与初始状态一致”的例外。

**实现时定下的细节**：⑫ **`LocalDayBounds` 修正**：有的时区春季夏令时会跳过零点（如 America/Havana），`time.Date` 可能落到前一天 23:00，那一整天会被算成前一天、打不了卡；改为取当天的第一个时刻。润色配额与补码的“当天”用同一个函数，一起修正。⑬ 打卡时刻在拿到房间锁之后取，同一间小屋的打卡时间单调。⑭ 装扮的 `unlocked_at` 一律返回 UTC。⑮ 第 5 章目录、12.1 限流、第 16 章测试、第 17 章排期、18.1 假设同步更新；`openapi.yaml` 版本 0.6.0。

---

## V1.14 变更说明

B6a（内容审核、举报与屏蔽）落地，对齐 PRD v1.10 与前端 TRD v1.12；设计见 `docs/superpowers/specs/2026-11-23-b6a-moderation-safety-design.md`，计划见 `docs/superpowers/plans/2026-11-23-b6a-moderation-safety.md`。**用户在设计阶段的决定**：① **先面向熟人内测**，不是应用商店送审，审核做到“挡住明显的坏内容、留下可查的记录”即可。② **B6 拆成两段**（第 17 章）：B6a 合规（审核、举报、屏蔽、昵称过滤），B6b 养成（打卡与装扮，另写设计）；未成年人规则已在 B3 / B5 完成。③ **审核选方案 A**：本地五语种词库 + 模型返回的 `risk`，不接外部审核 API（只靠模型保不住同步段 100ms；外部 API 熟人内测用不上，以后作为新的 `Moderator` 实现接入）。④ **屏蔽选方案 2**：双向不投递、双向不能私聊、对方无感知、不影响同屋；**译文高危按来源区分**：只有词库命中译文时只隐藏这一语言组（可能只是翻译用词碰巧命中），模型判 `risk = block` 时整条消息对所有接收者撤回（说明原文有问题）。

**本次的设计内容**：⑤ **词库与匹配**（7.9）：`pkg/wordfilter`，所有语种合成一个 Aho-Corasick 自动机（不看声明的语言，混用语言也能命中），词库 `go:embed` 随代码发版、不做热更新，繁简各一份；归一化为 NFKC + 小写、片假名转平假名、去零宽字符；英文词条整词匹配，其余子串匹配并忽略空白与分隔符。⑥ **各环节**（7.1、7.4、7.9）：发送前高危返回 422 `CONTENT_BLOCKED`（不入库、不扣配额，短语不审核，重放查找在审核之前）；疑似照常发、`messages.mod_status = review`；译文过词库并与 `risk` 取更严；润色高危回退 `fallback`、疑似照常存；onboarding 昵称在事务外检查，被拦返回 422 并带 `details.fields = ["nickname"]`。被隐藏的 delivery 拉取不返回、不推送，润色按钮在扣配额前返回 `DELIVERY_NOT_FOUND`；整条撤回时发送者照常看到消息，不暴露审核结论。翻译失败与同语言的接收者不做译后审核。⑦ **数据**（6.1，迁移 0006）：`deliveries.mod_status`、`messages.mod_status` 取值约束，新表 `mod_flags`（人工复核队列，只在内容没有别处可查时存正文，保留 30 天、随 B7 的消息清理一起做）、`blocks`、`reports`。⑧ **屏蔽与举报接口**（第 8 章、7.9）：`POST /blocks`、`DELETE /blocks/{user_id}`、`GET /blocks`，每人最多 500 人（409 `BLOCK_LIMIT`）；`POST /reports` 校验双方曾在该房间有席位、消息归属与可见性，同一目标同一消息已有 open 举报时返回原来那条，每人每个 UTC 日 20 次（429 `RATE_LIMITED`，`Retry-After` 到下一个 UTC 零点）。⑨ **WS**（第 9 章）：新事件 `message.removed{room_id, message_id}`，只发给仍在席、与发送者没有屏蔽关系的接收者；新关闭码 4403。⑩ **缓存**（10.2、第 11 章）：`tr:*`、`po:*` 的值改为 JSON `{"t", "r"}`，命中时 `risk` 不再一律为 none；旧的纯文本值当未命中，键前缀不变；`risk = block` 不写缓存。⑪ **运营 CLI `modctl`**（7.9）：查看审核记录与举报、处理举报、封禁 / 解封，这就是 MVP 的人工复核队列。⑫ 第 13 章内容安全、日志脱敏、输入校验三行，12.1 限流、第 16 章测试、18.1 假设、第 19 章对应关系同步更新；第 5 章目录按实际文件名更新（`block_*`、`report_*`、`mod_flag_repo`、`modctl`）；第 8 章顺带把误放进错误码表的“安全 / 设备 / Widget”三行挪回接口表。

**计划里自己拍板的决定**：⑬ `ModResult` 增加 `Model` 字段（模型自己的判断），整条撤回看它而不是 `Source`，“词库 block + 模型 review”只隐藏一组。⑭ 整条撤回时这条消息所有 delivery 的 `translation_status` 一律置 `done`、`base_text` 不动，补偿扫描自然不再捡起，不用改扫描的 SQL。⑮ 举报去重用部分唯一索引 `(reporter_id, target_id, coalesce(message_id, 全零 uuid)) where status = 'open'`，并发重复举报也只有一条。⑯ 昵称检查前先读一次是否已 onboarding：已完成的直接走原来的幂等路径，不检查新昵称。⑰ 新 WS 关闭码 4403：账号被封或删除，前端不重连、回到登录页。⑱ `WordlistModerator` 在 `cmd/api` 和 `cmd/worker` 启动时加载词库，加载失败拒绝启动。

**实现时定下的细节**：⑲ **英文多词短语整词匹配**：只由 ASCII 字母、数字和单个空格组成的词条（含多词短语）都走整词匹配，文本里的连续空白先合成一个空格，避免短语误伤只含其中一个词的正常句子；代价是短语中间夹标点（如 `add me, on line`）时不命中，可以接受。⑳ **润色入队移到一轮翻译的最后**（7.4 第 12 步）：原来每个语言组写完就入队，后面的语言组触发整条撤回时，前面已入队、已扣配额的润色还会跑；现在整轮结束再统一入队。㉑ **被封账号**（7.3、7.9）：接收者只取 `status = active` 的在席成员，被封者不再生成 delivery、不再花翻译费用；已建立的 WS 在 ping 循环（每 25 秒）里查账号状态，不是 active 就以 4403 关闭，最迟约 25 秒生效，不做跨进程通知；席位与自己的小屋不动。㉒ `/blocks` 与 `/reports` 不另设每分钟的限流，举报只有数据库里每日 20 次的上限，屏蔽只有 500 人的总上限。

---

## V1.13 变更说明

配合前端 F2（实时小屋、宠物绘制与房主管理）设计定稿，对齐 PRD v1.9 与前端 TRD v1.11。**后端接口、事件、错误码与数据模型都不变**，F2 只用 B4 已有的 WebSocket 协议与 B3 的房主管理接口。唯一改动是演进路线（18.3）新增一句：第二版加入宠物养成（吃 / 洗 / 睡累积 level，level 决定亲密度并解锁玩法），现在不预留字段，到第二版再单独设计。文首“对应 PRD”与“配套文档”的版本号同步更新。

---

## V1.12 变更说明

B5b（润色与成本）实现时定下的细节，PRD 与前端 TRD 不变（客户端看到的字段、事件、错误码与 v1.9 一致）。计划见 `docs/superpowers/plans/2026-11-22-b5b-polish-cost.md`。① **重放在扣配额之前判定**（7.4 第 4 步）：B5a 的重放是在事务里插入冲突时才发现的，B5b 的发送方开关要在事务之前扣配额，弱网重试会被重复扣。现在先按 `(sender_id, client_msg_id)` 查一次，已有就直接返回原消息。同一 id 的两次请求**并发**到达时，两次都可能扣配额（最多多扣 1 次），不退还：这种情况很少见，而退还需要额外记账。② **接收方按钮先认领再扣配额**（7.4）：把 delivery 从 `none` 改为 `pending` 与扣配额放在同一个事务里，扣配额被拒就整体回滚。并发的另一次点击被行锁挡住，等前一次结束后再判断，所以连点、并发点击只扣 1 次；也不会出现另一次点击先拿到 `pending`、该行随后又退回 `none`，导致卡片一直显示“润色中”（客户端的状态只前进不后退）。已退出房间的接收者也返回 `DELIVERY_NOT_FOUND`。润色入队失败（Redis 不可用）时不在 api 进程内润色，留在 `pending`，按钮仍返回 202，由补偿扫描在 2 分钟后捡起。③ **极短文本的发送方开关**（7.4 第 4、5 步）：不扣配额，`polish_requested=true`；发送时已确定基础译文（同语言、只有符号）的那一行直接 `done`、润色文本等于基础译文，其余行由润色任务按基础译文再判一次。极短判断改为：有汉字、假名或韩文就按字数，否则按词数（10.3.1）。④ **缓存先于预算检查**（10.1）：翻译和润色都先查缓存，命中不花钱，超过预算也照样返回；未命中再查预算（翻译 2 倍、润色 1 倍）。B5a 时翻译是先查硬上限，这次一并改了。润色回了结果但没通过校验时，照样计入成本，不写缓存，也不换下一家供应商。⑤ **10.3.7 校验细则**：长度另设 4 个字符的下限（允许相差 max(30% × 字数, 4)），否则短句加一个语气词就回退；中日文数字只有紧跟单位字时才换算比较，单独一个“一”不算数字，“十分”（非常 / 足够）也不算，除非是“三点十分”“十分钟”这样的时间写法；@ 提及紧贴中日文时只取账号本身（拉丁字母）或名字的前两个字；MBTI 类型名只拦截基础译文里没有的。长度下限是否保留，等 `polisheval` 的真实评测结果出来再定。⑥ **`ai_usage_daily`**（10.2）：`day` 用 UTC 日期，与 `ai:cost` 一致；翻译记在发送者名下，润色记在 `polish_by` 名下，缓存命中不写；`user_id` 不加外键（统计表，账号删除时另行处理）。⑦ **配置**（15.4）：新增 `GEMINI_MODEL_POLISH`（配了 Gemini key 时必填）、`CLAUDE_MODEL_POLISH`（production 时必须在价目表里）、`AI_POLISH_ENABLED`；`AI_POLISH_DAILY_QUOTA` 限 0–10000；两个 `GEMINI_PRICE_*` 在任何环境都必须成对配置（原来只配一个时，非 production 下会被悄悄忽略）。⑧ **假供应商的润色结果**（15.5）改为“基础译文 ~”，原写法必然触发 MBTI 类型名校验。⑨ **评测工具**（10.3.9）：`cmd/tools/polisheval` 与评测集（五种语言各 41 句，9 类），`task polisheval` 运行，输出各语言的校验通过率与费用估算，导出 UTF-8 带 BOM 的打分表。达到 10.3.9 门槛仍是有真实用户之前的上线条件。⑩ worker 的 asynq 服务端改为用 go-redis 解析好的连接参数（与 api 一致），`GET /rooms/{id}/messages` 的 `limit=0` 改为 400（与 openapi 的 `minimum: 1` 一致）。

---

## V1.11 变更说明

B5a 实现后的全分支总审阅发现的问题，PRD 与前端 TRD 不变。① **付费 Gemini 计入成本**（10.2、15.4）：Gemini 的模型名来自配置，代码内置价目表里没有它的价格，付费 Gemini 的调用一直记为 0 元，每日预算与 2 倍翻译硬上限都看不到这部分花费。新增 `GEMINI_PRICE_IN_USD_PER_M`、`GEMINI_PRICE_OUT_USD_PER_M`（每百万 token 的美元价格）；`APP_ENV=production` 时，链上每家付费供应商都必须查得到价格（付费 Gemini 配齐这两个变量，Claude 的 `CLAUDE_MODEL_TRANSLATE` 必须在内置价目表里），否则拒绝启动；非 production 查不到价格仍记 0 并打一次警告。② **Redis 卡住时发消息不再等几秒**（7.4、第 11 章）：asynq 原先自己建一个 Redis 客户端（5 秒连接超时、会重试），入队也没有超时，Redis 无响应时发消息要等 5～20 秒才改走进程内翻译。现在 api 的 asynq 客户端共用应用已有的 Redis 连接（2 秒超时、不重试），入队最多等 1 秒，超时即走进程内翻译。③ `AI_DAILY_BUDGET_USD` 与两个 `FAKE_AI_*_FAIL_RATE` 拒绝 `NaN` 与无穷大（15.4）。

---

## V1.10 变更说明

配合前端 F1（前端 TRD v1.10），PRD 不变。PRD F2.9 要求背包显示房主今日剩余补码次数，但补码接口只在用完时返回 `CODE_ISSUE_LIMIT`（`daily_limit`），客户端拿不到这个数字。现在 `GET /rooms/mine` 中自己的小屋增加 `regen_remaining_today`，取值为 `OWNER_REGEN_DAILY_LIMIT` 减去房主时区今天已补码的次数（不小于 0），与补码校验第 4 步共用计数；他人小屋为 `null`，`room.snapshot` 不带这个字段（7.8、第 8 章、第 9 章）。它只反映每日次数，其他拒绝原因仍以补码接口为准。

---

## V1.9 变更说明

B5（消息收发与 AI 网关）设计定稿，对齐 PRD v1.8 与前端 TRD v1.9，详细设计见 `docs/superpowers/specs/2026-11-21-b5-messaging-ai-gateway-design.md`。① **落库即推原文卡片**（4.5②、7.4、第 9 章）：原写法是翻译完成才发 `message.new`，AI 一慢接收者就什么都看不到，与 12.2“先发原文卡片”和前端的“翻译中”骨架屏矛盾。现在消息落库后立即给每个接收者和发送者本人发 `message.new`，翻译结束发新事件 `message.translated`，润色结束发 `message.polished`。三者共用 `MessageView` 结构、都不带 seq、只投给订阅了该房间的连接，客户端按消息 id 插入或更新，delivery 状态只前进不后退。② **断线后从数据库补消息**（7.3、7.4、第 11 章）：`GET /rooms/{id}/messages` 支持 `before` / `after` 双向游标，重新订阅后用 `after` 补齐；删除 B4 留待评估的 Redis Stream `room:{rid}:events`。③ **供应商定为 Gemini 主力 + Claude 备用**（第 3 章、10.1、10.2、15.4）：都用官方 Go SDK，主备顺序由 `AI_PRIMARY` 决定，模型名都在环境变量里；Claude 默认用 `claude-haiku-5-5`。Gemini 免费层的数据会被 Google 用于改进产品，只能用于开发，production 下 `GEMINI_FREE_TIER` 必须为 false。**不接机器翻译兜底**，删除 `pkg/mt` 与 `MT_FALLBACK_API_KEY`、`LLM_PRIMARY_*`、`LLM_SECONDARY_*`。④ **翻译失败自动重试**（7.4、12.2）：都失败时 `translation_status = failed`，卡片显示原文 + “暂无法翻译”，不提供手动重试；asynq 重试 3 次后，由 worker 的补偿扫描每 10 分钟再试，24 小时后放弃。补偿扫描同时捡起停住的 `pending` 翻译与润色。⑤ **Redis 不可用时消息照常翻译**（4.1、7.4、12.2）：无法入队时 api 在本进程内有上限地翻译，结果经 B4 的本机兜底推送。⑥ **预算与配额**（10.2、第 11 章）：翻译与润色的估算成本都累加进 `ai:cost:{yyyymmdd}`；超过日预算关闭润色，超过 2 倍连翻译也停止；发送方润色开关每条消息扣 1 次，失败不退；润色总开关先用 `AI_POLISH_ENABLED`（B5 不建 `app_config`）。⑦ **接口与错误码**（第 8 章）：新增 `DELIVERY_NOT_FOUND`（404）、`POLISH_NOT_READY`（409）、`QUOTA_EXCEEDED` 的 `details.reason`、`CONTENT_BLOCKED` 定为 422；短语接口版本相同返回 304；已读接口移到 B7。⑧ **表结构**（6.1）：`deliveries` 增加 `translation_status`、`translate_attempts`、`polish_by`、`created_at`、`updated_at`，`messages` 增加 `phrase_id`、`polish_requested`；迁移 0004（B5a）、0005（B5b，`ai_usage_daily`）。⑨ 源语言取发送者母语，不做语言识别；纯 emoji 或标点的文本不翻译（7.4）。⑩ 第 17 章 B5 拆为 B5a（消息与翻译）、B5b（润色与成本）；15.5 本地运行加 `task worker`、冒烟步骤更新；16、18 章补充测试、假设与风险。

---

## V1.8 变更说明

前后端代码审查发现的问题，对齐前端 TRD v1.8，PRD 不变。① **refresh token 重试宽限**（7.1、第 13 章）：轮换后的旧 refresh token 在 **60 秒内**再次出现、且所在 token 族里仍有可用 token 时，视为客户端没收到或没存下上一次轮换的响应（超时、存储写一半时 App 被杀），返回一对新 token，并吊销该族其余所有可用 token，保证同一族始终只有一个可用 token；超过 60 秒、或该族已登出/已被判定盗用，仍按重放处理（吊销整族，`REFRESH_REUSED`）。并发用同一个旧 token 刷新时按行锁排队，每个请求都成功，最后一个留下。② **Google 公钥拉取失败返回 503 `NOT_READY`**（7.1、第 8 章）：此前 JWKS 下载失败和签名错误一样回 401，客户端会当成“登录被拒”；现在区分开，前端提示“服务暂时不可用，请稍后重试”。③ **`ROOM_CAPACITY` 生效**（7.1、15.4）：此前该变量只写在配置里，代码从未读取，房间容量始终是建表默认值 5。现在 onboarding 新建小屋时使用它，取值 2–5（`room_members.seat_no` 只有 1–5 号座位），超出范围启动即报错；只影响之后新建的小屋。分配座位时按房间自己的容量取座位号，不再写死 5。④ **注册邀请码的过期时间截到微秒**（7.1）：与奖励码、补码一致，首次 onboarding 的响应与之后幂等重放返回的 `expires_at` 完全相同。⑤ **进程崩溃后补发离线**（7.3、第 11 章）：v1.4 的已知局限是节点被强杀时不广播 `offline`。现在每个节点每 35 秒（presence TTL 的一半）扫描一次 `presence:u:*`，清掉已过期的连接；谁清掉了某用户最后一条连接，谁就向他的室友广播 `offline`（一次清理只有一个节点能删到，所以只广播一次）。为此 `presence:u:{uid}` 键本身的 TTL 改为 140 秒（成员仍是 70 秒），查询在线状态时不再顺手清理过期成员。Redis 不可用时不扫描。

---

## V1.7 变更说明

对齐 PRD v1.7 与前端 TRD v1.7，补上 AI 信使中最核心、此前只有原则没有规则的部分：MBTI 语气重构。① **新增 10.3 MBTI 语气重构逻辑**：MBTI 四个维度各对应一个语气旋钮（E/I 表达能量、S/N 具体度、T/F 情感温度、J/P 结构感），16 型是四个旋钮的组合，提示词由 8 个维度片段拼成，不为每一型单独写规则；写明能改与不能改的范围、两档润色强度、五种目标语言的礼貌规则（优先于旋钮）、示例、程序校验、提示词结构、评测门槛。② **润色只按接收方 MBTI 调整**【假设】：PRD v1.6 8.1 写的“发送方 MBTI + 关系语境”MVP 不使用，与 10.2 原有的“润色缓存只按接收者 MBTI 分 16 档”一致，PRD 8.1 同步修改。③ **MVP 只开放“轻”档**【假设】，“标准”档由 `app_config` 开关控制、默认关闭；润色缓存键加入档位（10.2）。④ **程序校验不通过即回退基础译文**（10.3.7）：数字、时间、链接等不一致、长度超限或新增 emoji 时丢弃润色结果，`deliveries.polish_status = fallback`，`message.polished` 带 `polish_status`，前端显示“未润色”（第 9 章、7.4）。⑤ 极短文本不调用模型（10.3.1）。⑥ 18.1、18.2 补充对应假设与风险。

---

## V1.6 变更说明

前端 F0 在模拟器上端到端联调时发现的问题，对齐前端 TRD v1.6，PRD 不变，接口行为不变。① **契约修正**（第 8 章）：`api/openapi.yaml` 是 OAS 3.0.3，`nullable: true` 的枚举字段必须把 `null` 写进 `enum` 列表；原先 Profile 的 `native_lang`、`age_band` 没写，未 onboarding 用户的 `GET /me` 返回 `null` 时，按契约生成的前端模型解析失败。现两个字段的枚举值都加上 `null`。② **本机集成测试串行运行**（15.5）：各包的集成测试共用同一个本机测试库，并行跑会互相清数据，`make test-int` 须用 `go test -p 1 ./...`（`Taskfile.yml` 的 `test-int` 已如此）。

---

## V1.5 变更说明

B4 实现后做了安全审查与代码审查，WebSocket 加固如下，对齐前端 TRD v1.5，PRD 不变。① **连接不再比 token 活得久**（7.3、第 9 章）：v1.4 只在升级时校验 token，被盗的 access token 连上后，即使用户登出也能一直收房间消息；现在服务端在该 access token 到期（默认 15 分钟）时以关闭码 **4401** 断开，客户端刷新 token 后立即重连。登出、封号对 WS 的影响因此与 REST 一样，最迟在 access token 到期时生效。② **限流**（7.3、12.1）：升级请求按 IP 每分钟 60 次、按用户每分钟 20 次，超出返回 HTTP 429 `RATE_LIMITED`；每条连接每 10 秒最多 10 次 `room.sub`，超出回 `error{RATE_LIMITED}`；`room_id` 不是 UUID 的直接回 `ROOM_NOT_FOUND`，不查库。③ **其余加固**（7.3）：服务重启开始后新的升级请求返回 HTTP 503 `NOT_READY`；`hello` 保证是第一帧；订阅等待快照期间暂存的事件超过 64 条即以 1008 断开；每个客户端请求背后的数据库与 Redis 操作 5 秒超时；连接的读写心跳协程与 Redis 订阅回调都有 panic 保护，不会拖垮整个进程。

---

## V1.4 变更说明

对齐 PRD v1.6 与前端 TRD v1.4，配合 B4（WebSocket Hub、presence、事件分发）设计定稿，详见 `docs/superpowers/specs/2026-11-17-b4-realtime-design.md`。① **断线恢复改为“每次订阅都下发快照”**（4.5③、7.3）：`room.sub` 一律返回从数据库生成的完整 `room.snapshot`，早于快照 seq 的事件客户端本来就会丢弃，补发没有收益，所以 B4 不写 Redis Stream `room:{rid}:events`，`last_seq` 字段保留但暂不使用，B5 有了 `message.new` 再评估是否需要重放；`resync` 改为“客户端重新发 `room.sub`”，`GET /rooms/{id}` MVP 不实现（第 8 章）。② **第 9 章协议重写**：WS 路径与其他接口一样在 `/api/v1` 下（`GET /api/v1/ws`）；新增 `room.unsub` 与 `error` 帧；只有发给全房在席成员的状态事件（`member.joined`、`member.left`）带 seq，个人事件与瞬时事件不带；`pet.tap` / `pet.action` 负载定稿，动作差异由前端宠物动画内部实现；`member.joined` 带新成员的 presence；`room.kicked` 新增 `reason=left`，`code.invalidated` 的 reason 补上 `dissolved`。③ **presence 只有 online / offline**（7.3、第 11 章）：离线时前端把宠物画成睡觉；`presence:u:{uid}` 改为 ZSET（成员为连接 id、分数为过期时间），最后一条连接关闭才判定离线，每次上下线都实时广播。④ **Redis 故障时本机兜底**（7.3、12.2）：写 Redis 失败的事件由本进程 Hub 直接推送（不带 seq），presence 退化为进程内计数；Redis 订阅重连后向本机所有连接发 `resync`。⑤ **补齐 B3 两处事件**（7.8）：解散时给房主发每个被移出成员的 `member.left{dissolved}`；主动退出时给退出者本人发 `room.kicked{left}`，让其其他设备同步离开。⑥ 新增环境变量 `MIN_APP_VERSION`（15.4），只用于 `hello`；WS 协议参数（心跳 25 秒、presence 70 秒、每用户 3 条连接等）为代码常量。⑦ 优雅重启改为发 `server.restart` 后立即断开（7.3）。

---

## V1.3 变更说明

对齐 PRD v1.5 与前端 TRD v1.3，配合前端 F0（登录与 onboarding）设计定稿，无接口变更。① **Google 登录接入真实校验**（7.1、第 5 章 `pkg/idtoken`）：`pkg/idtoken` 新增 Google 验证器——从 Google 的 JWKS（`https://www.googleapis.com/oauth2/v3/certs`，按 `Cache-Control` 缓存）取公钥，用 `golang-jwt` 校验 RS256 签名、`iss`（`accounts.google.com` 或 `https://accounts.google.com`）、`aud == GOOGLE_CLIENT_ID`、`exp`，返回 `sub`；`GOOGLE_CLIENT_ID` 为空时仍返回 501 `PROVIDER_NOT_CONFIGURED`。`GOOGLE_CLIENT_ID` 明确为 Google Cloud 中 **Web 应用类型** OAuth 客户端的 ID（前端 `google_sign_in` 的 `serverClientId` 用同一个值，Android 端另建 Android 客户端，不需要传给后端）。② **Apple 登录延后**：没有 Mac 与 Apple 开发者账号，Apple 继续使用占位验证器，上架 iOS 前补齐。③ 本地端口统一为 **8090**（与 `.env.example` 一致，15.4、15.5）。④ 4.4 公开路由组补上 `POST /auth/login/dev`（仅 local）。⑤ Go 版本按 `go.mod` 改为 1.26。⑥ 15.5 本地命令以 go-task（`task …`）为准，`make` 写法仅作对照；worker 尚未实现。

---

## （2026-11-14 结构调整，无接口变更）

第 4 章“总体架构”扩写为 4.1～4.6：新增 mermaid 架构总图、分层与依赖方向、路由分组与鉴权、三条关键链路时序图、子系统解耦说明；第 5 章“项目目录结构”改为 `handler / service / repository / model / middleware / task / platform / pkg` 的经典分层（api 与 worker 共用 service、repository、model，仅入口层不同）。原按业务域分包（`internal/auth`、`internal/invite` 等）的结构作废；已实现代码需按新结构迁移。

---

## V1.2 变更说明

对齐 PRD v1.4，并修正 V1.1 的几处设计缺陷。① **新增房主管理**（新增 7.8 节）：房主可移除成员、解散小屋、自助补码，房主不可退出自己的小屋；对应新增 `room_bans` 表、`room_members.left_reason`、`invite_codes.source=owner_regen`，第 8 章新增 3 个接口与 `ROOM_LIMIT`/`NOT_ROOM_OWNER`/`OWNER_CANNOT_LEAVE`/`CODE_ISSUE_LIMIT` 四个错误码，第 9 章新增 `room.kicked` 事件、`member.left` 增加 `reason` 字段。② **入房事务（7.2）补全**：V1.1 只写了规则、没落实到事务步骤——新增用户行锁（否则同一用户并发用两个码入房会突破"最多 2 间房"）、禁用自己的码、`room_bans` 黑名单校验、未成年人双向隔离（成年人也不能进含未成年成员的房间）；并定下全局统一加锁顺序 `users → invite_codes → rooms → room_members`，防止入房与解散并发时死锁。③ 奖励码数量改为 `min(配置值, 自己小屋空位数 − 现有未用有效码数)`，终身上限 20 的口径改为除种子码外所有来源累计，新增环境变量 `OWNER_REGEN_DAILY_LIMIT`。④ **`messages` MVP 不分区**：PostgreSQL 分区表的主键和唯一索引必须包含分区键 `created_at`，V1.1 的"按月分区"会让 `(sender_id, client_msg_id)` 无法全局唯一、重发幂等失效；单库 200 QPS 写入不分区足够，靠 30 天清理任务控制体积，第 1.2、3、6.1、18.3 节同步。⑤ 新增 Widget 刷新用的 data-only 推送 `widget.refresh`，`devices` 表新增 `widget_installed`（7.7）：V1.1 前端依赖静默推送刷新 Widget，后端却未定义。⑥ **纯本地运行说明**（15.1、15.5）：当前没有云端预算，仅本地开发与测试；补充依赖服务的两种运行方式（Docker Desktop / 原生安装）及 Windows 下用 go-task 替代 make。第 16 章测试与第 17 章排期同步。5.x 的整体架构、第 10 章 AI 网关、第 11~12 章 Redis 与稳定性设计不变。**（2026-11-14 补充，无接口变更）** 7.1 新增“账号状态与前后顺序”表：登录只建空 `users` 行，小屋与 signup 码只在 onboarding 事务里创建；并约定未完成 onboarding 的用户入房返回 `ONBOARDING_REQUIRED`（B3 实现，尚未列入第 8 章错误码清单）。

---

## V1.1 变更说明

暂不首发中国大陆；补充强制更新接口（`UPGRADE_REQUIRED`（HTTP 426）、WebSocket `hello.min_app_version`）。
