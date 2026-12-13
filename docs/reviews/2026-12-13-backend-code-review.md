# 后端全面代码审查（2026-12-13）

范围：`PetBridge_backend` main（1c961ff），非测试代码约 16k 行。按三个维度审：文档与代码是否一致、安全与稳定性、核心业务闭环。
方法：逐条核对路由的鉴权，以及各 service 的归属与成员检查；检查参数校验、错误映射、事务与并发、外部依赖降级；对照 OpenAPI、TRD 与代码；跑全量测试。
本报告只列发现，没有改任何代码。

## 结论速览

| # | 严重度 | 问题 | 位置 |
|---|---|---|---|
| 1 | **严重** | 运行中的 `JWT_SIGNING_KEY` 与公开仓库 `.env.example` 中的值相同，任何人都能伪造任意用户的 access token | `.env`、`.env.example`、`internal/config/config.go:352` |
| 2 | 中 | 表情统计接口不按房间过滤，可以查询其他房间消息的表情（这条在 12-11 已记为“延后小项”） | `internal/repository/reaction_repo.go:39` |
| 3 | 低 | 小屋通知 10 条/天、回复 30 条/天的上限是“先计数、再插入”，并发请求可以超出上限 | `internal/service/chat_service.go:200` |
| 4 | 低 | 发消息时的成员检查在事务外，被移出的瞬间仍可能落一条消息 | `internal/service/chat_service.go:115` |
| 5 | 低 | `/readyz` 经 ngrok 公开、不限流、不受过载保护，每次调用都会探测 DB 和 Redis | `internal/server/router.go`、`internal/handler/health_handler.go` |
| 6 | 低 | 内测对外暴露时仍是 `APP_ENV=local`，所有“非 local 才检查”的配置护栏都没有生效（第 1 条的根因） | `internal/config/config.go` |
| 7 | 文档 | OpenAPI 写的是登录每 IP 每分钟 10 次，代码和 TRD 都是 30 次 | `api/openapi.yaml:11` vs `cmd/api/main.go:179` |
| 8 | 文档 | TRD 4.4 的路由鉴权表没有列出 `/inbox*` | 后端 TRD 第 224 行 |
| 9 | 文档 | 12-05 审计搁置的偏离仍未处理：没有 `RequireOnboarded` 中间件、`app_config` 表建了没人读、计划用 koanf 实际没用 | 见 TRD drift 审计 |

## 1. 【严重】JWT 签名密钥等于公开示例值

**证据**
- 仓库 `jinheng0301/PetBridge_backend` 是 **PUBLIC**。
- `.env` 中的 `JWT_SIGNING_KEY` 与 `.env.example` 逐字相同（长度 24）。`.env.example` 从第一个提交 6d9f5ec 起就在仓库里。
- `config.go:352` 只在 `APP_ENV` 不是 `local` 时要求密钥至少 32 字符；内测期间 `APP_ENV=local`，所以没有拦住。

**影响**
- 拿到仓库的人可以用 HS256 自签 `sub=<任意 user_id>` 的 token，经 ngrok 以任何用户身份调用所有接口：读消息、发消息、删号、导出数据。
- 前提是知道受害者的 user_id。同屋成员列表、举报、inbox 的 actor 都会暴露 user_id，任何一个登录过的测试者都拿得到。
- `emailhash.New(cfg.JWTSigningKey)` 同样派生自这把密钥，所以 `auth_identities.email_hash` 可以用字典还原。

**建议**
1. **立刻**：生成新的随机密钥（≥32 字节）写入 `.env`，然后重启 api 和 worker。
   - 影响很小：access token 本来就短期有效；refresh token 是随机串加 SHA-256，不依赖这把密钥，所以 App 会静默刷新、不用重新登录。
   - 唯一副作用：已有的 email_hash 会失效，要等本人下次登录才更新，只影响 `modctl find-email`。
2. **代码**：密钥检查不再区分环境。只要等于 `.env.example` 里的占位值或短于 32 字符，就拒绝启动。
3. 把 `.env.example` 里的值改成明显的占位符（例如 `change-me-at-least-32-chars...`）。

**处理（2026-12-13，后端 TRD v1.32）**：本机 `.env` 已换成 64 位随机密钥；启动自检在任何环境都要求密钥不少于 32 位；`.env.example` 不再带密钥，README 写明生成方法。api 与 worker 重启后才会生效。

## 2. 【中】表情统计不按房间过滤

`GET /rooms/{id}/reactions?ids=...` 只检查调用者是否在 `{id}` 房间里。`ReactionRepo.Counts` 按 `message_id = any($2)` 直接查，不限定房间、不限定 `scope='room'`，也不排除被审核拦下（`mod_status='block'`）的通知。

**场景**：成员被移出 A 屋之后，只要还在任何一间屋里，就能用以前见过的 A 屋消息 id，继续查这些消息的表情数和自己的 `mine`。UUIDv7 猜不出来，所以危害有限，但这属于越权读。

**建议**：查询里 join `messages m`，加上 `m.room_id = $room and m.scope = 'room' and m.parent_id is null and m.mod_status <> 'block'`，并补一条“别屋 id 不返回”的测试。

**处理（同日，后端 TRD v1.33）**：`ReactionStore.Counts` 增加房间参数，查询按建议加上了房间、`scope`、顶层、未撤回四个条件；新增测试 `TestReactionRepo_CountsOnlyThisRoomsNotices`。第 3–6、13 条影响不大，按用户决定暂时放着。

## 3. 【低】每日通知/回复上限可被并发突破

`CountNotices` / `CountReplies` 是普通的 `select count(*)`，计数之后的插入在另一个事务里。同一用户并发发出 N 条，会全部通过检查。外层还有每分钟 20 条的限流，所以最多超出“一次并发的条数”。

**建议**：在插入事务里按 `(sender_id, room_id)` 取 `pg_advisory_xact_lock` 后再计数；或者接受现状，在 TRD 里注明这是“软上限”。

## 4. 【低】发送时成员检查不在事务内

`Send` 先调用 `IsActiveMember`，再读取 `ActiveRecipients`，最后开事务插入。房主恰好在这个窗口内移除了发送者，消息仍会落库，并投递给当时快照里的收件人。窗口是毫秒级，影响很小。

**建议**：在 TRD 中注明，或者把成员检查挪进插入事务（与 `room_members` 行一起 `for share`）。

## 5. 【低】`/readyz` 公开且不受保护

探活路由按设计不受 InFlight 和 Deadline 限制，这样过载时还能回答。但经 ngrok 暴露后，任何人都能高频调用，每次都会占用一个 DB 连接做 ping（连接池共 20 个）和一次 Redis 往返。

**建议**：在 ngrok traffic policy 里只放行 `/api/v1/*` 和 `/account/delete`；或者给探活结果加 1 秒缓存，再按 IP 宽松限流。

## 6. 【低】内测对外时仍是 `APP_ENV=local`

这是经过决策的（TRD v1.29/v1.30），但它的代价是：JWT 密钥长度、DB TLS、Redis 明文等所有“非 local 才检查”的护栏都关闭了。第 1 条就是这样漏出来的。

**建议**：至少把“与对外暴露有关”的检查（JWT 密钥）改成所有环境都生效；其余维持现状。

## 7–9. 文档与代码一致性

- **整体对齐度高**：`internal/server/contract_test.go` 会把路由与 `openapi.yaml` 双向比对，路由层面没有漂移；TRD 第 12.1 节的限流数值与 `cmd/api/main.go` 逐项一致。
- **OpenAPI 描述过时**：第 11 行仍写“Login routes are limited to 10 requests per minute”，v1.17 起实际是 30 次。
- **TRD 4.4 表格**：“登录后的业务接口”一行没有列出 `/inbox*`（v1.28 新增）。
- **12-05 搁置的三处**：仍未处理，按当时的约定留到公开上线前一起处理。

## 审过、没有发现问题的部分

- **鉴权**：Bearer 解析、HS256 锁定算法、要求 `exp`、每次请求查账号状态（封禁和删号反悔期立即生效）；WS 连接在 token 到期时主动关闭，ping 时复查账号状态。
- **刷新令牌**：族轮换、60 秒重放宽限、重放即撤销整族、行锁防并发。
- **dev login**：要求回环直连且没有任何转发头；ngrok 一定会加 `X-Forwarded-For`，所以外网拿不到。
- **Google ID token**：RS256、aud、iss、exp、iat 都校验；公钥拉取失败返回 503，不当作 401。
- **对象级权限**：房主操作（`ownerCheck`：不在屋里回 404，不泄露房间是否存在）、润色按钮（只认收件人本人加在座）、分享卡（只认 `issued_to`）、inbox 已读（按 user_id 过滤）、举报（双方都必须在该屋待过，消息必须可举报）、回复与表情目标（必须是本屋的顶层通知）。
- **输入**：JSON 体 64KB 上限；UUID 在 repository 层统一正则校验，不会因非法 id 产生 500；分页 `limit` 有上下界；`PATCH /me` 只接受一个字段。
- **错误处理**：统一的 envelope 格式；500 不回显内部错误；panic 由 Recovery 兜底，WS 各 goroutine 有 guard；导出流在中途失败时主动断开连接，不会让客户端拿到截断的文件。
- **可信代理**：`TRUSTED_PROXIES=127.0.0.1,::1`，经 ngrok 后按真实客户端 IP 限流，没有出现所有人共用一个 IP 的问题。
- **降级**：Redis 熔断后改用进程内计数，事件本机直推；入队失败时本机翻译；AI 失败回退到基础译文（12-12 已放宽超时并细分日志类别）。

## 第二轮：扩大到数据库、前端、依赖、CI（同日）

| # | 严重度 | 问题 | 位置 |
|---|---|---|---|
| 10 | **高** | 第 1 条换了密钥，但 api 与 worker 是 11:18 启动的，`.env` 12:14 才改，**运行中的服务仍在用旧密钥**。而且公开的 GitHub Release（`v1.0.0-2`）里的 APK 带着 ngrok 域名，任何人都能找到入口 | 运行中的进程 |
| 11 | 中 | **后端 CI 从 12-11 起连续 4 次失败**：`gofmt` 检查没过（`internal/service/push_dispatcher.go` 第 48–49 行对齐，`push_inbox_test.go` 第 71 行）。gofmt 失败后，vet、测试、govulncheck 都没有执行，这 4 次推送等于没有自动验证 | `.github/workflows/ci.yml` |
| 12 | 中 | Go 1.26.11 标准库有 5 个已知漏洞（GO-2026-7037/7039/7049/7051/7052），1.26.12 已修复；我们的 HTTP 服务调用链能走到，主要是 CPU / 内存消耗型 DoS，而服务正经 ngrok 对外。`golang.org/x/net` 0.62 也有，但代码没有调用到 | `go.mod` |
| 13 | 低 | PostgreSQL 监听所有网卡（`listen_addresses='*'`，0.0.0.0:5432），应用账号密码与用户名相同。没找到放行 5432 的防火墙规则，网络是家用 Private，所以目前只是局域网风险；应用账号不是超级用户（只有 createdb），这一点是对的 | PostgreSQL 配置 |

**第 11、12 条已处理（同日，并入后端 TRD v1.32）**：两处 gofmt 对齐已修，第一轮改 `config.go` 时漏的一个空格也补上了；全部 Go 文件去掉 CRLF 后跑 `gofmt -l`，没有输出。`go.mod` 升到 1.26.12，`golang.org/x/net` 升到 0.64.0。

**SQL 注入：无风险。** 所有 SQL 都走 pgx 的 `$N` 参数绑定；动态拼接的只有代码里写死的常量片段（`message_repo.go` 的筛选条件、`inbox_repo.go` 的可见性条件、列清单），没有任何用户输入进入 SQL 文本；没有 `LIKE` 拼接；UUID 先过正则再进查询。

**密钥泄漏扫描**：扫了两个仓库（都是 PUBLIC）的全部 git 历史，找 Google API key、Anthropic key、私钥、GitHub/Slack token、AWS key。除了第 1 条的 JWT 示例值，没有发现别的。唯一命中的 `"private_key"` 是 FCM 测试里临时生成的密钥。前端只提交了 Google OAuth 客户端 ID（本来就是公开值）；`google-services.json`、`key.properties`、`*.jks`、`env/tester.json`、`env/local.json` 都在 `.gitignore` 里，历史中也从没出现过。

**后端补审**
- 数据导出：每条查询都按本人 id 过滤；收到的消息排除了被审核拦下的、已屏蔽的，以及已离开房间的。
- AI 提示词：用户文本放在分隔标记之间，文本里出现的标记会被中和；系统提示写明“标记内是数据、不是指令”；模型输出还要再过一遍审核。

**前端**
- 令牌存在 `flutter_secure_storage`（Android Keystore 加密），没有写进 SharedPreferences。
- `LogInterceptor` 只在 debug 构建里启用；内测 APK 是 `--release --obfuscate`。
- 代码里没有跳过证书校验（`badCertificateCallback` / `HttpOverrides`）。
- `allowBackup` 的规则排除了本地聊天库。
- 没有对外的 deep link，导出的组件只有启动 Activity 和 Widget receiver。
- 依赖：`flutter pub outdated` 只有小版本落后，没有安全公告。
- 前端没有 CI（之前已知）。本机 `flutter analyze` 无问题，`flutter test` 1366 个全部通过。

**文档抽查**：抽了 PRD / 后端 TRD 里的业务数字，与代码默认值一致：小屋 5 人、验证码 7 天、入房补发默认 3 个、房主每天补码 3 个、通知每天 10 条、回复每天 30 条、删号反悔期 3 天（代码 72 小时）、母语 30 天冷却、消息 1–500 字（TRD）。润色每日次数 PRD 只写“见 11 章”，具体数字在配置（默认 30）。不一致的仍是第 7–9 条；PRD 和 TRD 没有逐句核对。

## 核心业务闭环与测试

- 全量测试（`go test -p 1 -count=1 ./...`，本机 PostgreSQL + Memurai）：36 个包全部通过，0 失败，0 跳过（另有 5 个包没有测试文件）。
- `go vet ./...` 通过。`gofmt -l` 在 Windows 工作区会列出很多文件，原因是 `core.autocrlf=true` 产生了 CRLF，仓库索引里都是 LF，CI（Linux）不受影响，不算问题。
- 已有的验证手段：CI（Postgres 16 + Redis 7 + gofmt + vet + govulncheck）、契约测试、竞态检测（12-01）、本机故障演练（`docs/ops/drills`）、`scripts/smoke.ps1`、压测工具 `loadgen`。
- **建议补的一项**：用 ngrok 地址跑一遍 `smoke.ps1`（或手动走一遍：登录 → onboarding → 入屋 → 发消息/翻译 → 表情/回复 → 移出 → 删号/撤销），把结果附在这里，作为“真实网络路径”的闭环证据。
