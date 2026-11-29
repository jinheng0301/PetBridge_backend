# B6c 设计：稳定性与安全加固

日期：2026-11-25
状态：用户已批准（2026-11-25）；批准后按对前端 F3 的核对改了三处，见 11.1（未提交）
上游：后端 TRD v1.16（12、13、14、15 章）、PRD R8 与防刷条款、B1–B6 现有代码

标注【我的决定】的地方用户没有逐条确认，审阅时请重点看。

## 1. 背景与目的

用户在 B7 前提出：面向真实用户的产品不只要“完成”，还要能应付突发状况（流量突增、验证码并发、大量用户涌入、消息并发）与攻击，并且出事能发现。

目的：流量突增、Redis 或数据库变慢、有人恶意刷接口时，后端**拒绝多余的请求、不整体卡死、留下能追查的记录**。

### 用户决定

- 先加固，再做 B7。
- 采用方案 A：应用内加固（见第 3 节）。方案说明里列出的数值随之采用，包括登录放宽到每 IP 每分钟 30 次、验证码每 IP 每小时 30 次只算输错。

### 不做

- 消息 30 天清理（并入 B7 账号删除）、压测、告警通知、备份恢复演练（B8，**公开上线的硬门槛**）。
- 设备指纹、异常邀请树检测、数据库账号拆分、CDN/WAF、Sentry。
- 多节点部署下的额外保证（见 5.4）。

### 反目标

- 不能让正常用户在平时感觉到限流。
- Redis 故障时消息收发仍要可用（TRD 12.2）。
- 过载保护本身不能变成新的攻击点（见 5.2）。

## 2. 现状（核查与实测）

| 问题 | 依据 |
| :-- | :-- |
| 可信代理写死为空；直接部署到 Caddy 后面，所有用户算成一个 IP，全站每分钟只能登录 10 次 | `server/router.go`、`cmd/api/main.go` |
| 没有全局并发上限；TRD 12.1“全局”一行未实现 | `server/router.go` |
| 连接池 20 条，没有语句超时和锁超时，普通请求没有总时限 | `platform/db/db.go` |
| 一个热门验证码会让很多请求排队等锁，占住连接池 | `join_service.go` |
| Redis 卡死：每次限流调用等 2.0 秒，300 并发最慢 4.1 秒；Redis 拒绝连接：约 0.5 秒（go-redis 默认拨号 5 次） | 本机实测 |
| `ratelimit.Memory` 不清理：20 万个过期计数一天后仍有 200001 个 | 本机实测 |
| 同一用户并发提交可绕过“输错 5 次”（冷却在事务前检查，失败在事务后记） | `join_service.go` |
| `/auth/refresh`、拉消息没有限流 | `cmd/api/main.go` |
| 访问日志没有 IP 和用户；5xx 也是 INFO；服务层有几处直接打印原始 `user_id`，与 TRD 14 的“哈希”不符 | `logger_middleware.go` 等 |
| 没有指标；CI 没有漏洞扫描 | `go.mod`、`ci.yml` |
| 非 local 只禁止 `sslmode=disable`，`prefer`、`require` 都不校验证书；允许明文 Redis | `config.go` |
| presence 清扫、worker 补偿扫描所在 goroutine 没有 panic 保护 | `cmd/api/main.go`、`cmd/worker/main.go` |

已有且保留：请求体 64KB 上限、读头 5 秒 / 读体 15 秒、AI 熔断与预算、消息与入房幂等、WS 单连接保护。

## 3. 方案

| | 做法 | 取舍 |
| :-- | :-- | :-- |
| **A 应用内加固（用户选定）** | 限流、超时、熔断、指标都在后端里 | 本机可测，能解决实测到的内部问题；挡不住 DDoS，上线仍要 CDN |
| B 外部设施 | 交给 Caddy、CDN、托管监控 | 目前没有云端，无法验证；解决不了 Redis 卡死、内存增长等内部问题 |

## 4. 可信代理与 IP

- 新配置 `TRUSTED_PROXIES`：逗号分隔的 IP 或 CIDR。local 默认空，即不信任任何代理。
- staging / production **必填**，直接对外时写 `none`。【我的决定】漏配会让全站共用一个 IP，宁可启动失败。
- 格式错误启动失败；不接受 `0.0.0.0/0` 与 `::/0`。
- IP 限流键统一由 `handler.LimitIP(c)` 生成：IPv4 用完整地址，IPv6 取 /64。【我的决定】一个家庭就有整段 /64，按单地址限流等于不限。日志仍记完整 IP。

## 5. 过载保护

### 5.1 上限

| 对象 | 上限 | 超出 |
| :-- | :-- | :-- |
| 普通请求（`/api/v1`，WS 除外）同时处理数 | 200 | 立即 503 |
| 单个 IP（按 4 节的键）同时处理的普通请求 | 50【我的决定】 | 立即 503 |
| 入房同时处理数 | 8，最多等 2 秒【我的决定】 | 503 |
| WS 总连接 | 10000 | 升级返回 503 |

- 503 用现有错误码 `NOT_READY` 加 `Retry-After: 3`。前端已处理这个码，**不新增错误码**。单 IP 超限也用 503：F3 会把发消息的 429 显示成“发得太快了”，且不自动补发，而 `NOT_READY` 会按失败重试处理。
- `/healthz`、`/readyz`、指标不受限，过载时探活仍然有效。
- 数值是代码常量，B8 压测后再调。入房的 8 让热门验证码最多占 20 条数据库连接里的 8 条。
- WS 连接不占普通请求的名额。`WsHandler` 现有的 `active` 计数改为可读的数，达到上限就拒绝升级。

### 5.2 不能被拿来攻击

并发上限如果在读请求体之前就占名额，攻击者用 200 条慢速连接就能挤掉所有人。因此：

1. 中间件先读完请求体（超过 64KB 返回 400 `VALIDATION_FAILED`，与现状一致），再占名额；读体时限由 15 秒改为 10 秒。
2. 普通请求在处理前设写时限 15 秒，慢速读响应的连接不能一直占着名额。WS 升级时 `net/http` 会清掉时限，需有测试确认。
3. 单 IP 50 的上限。
4. `MaxHeaderBytes` 设为 32KB。

### 5.3 时限

- 普通请求的 context 总时限 **8 秒**，从占到全局名额开始算（含入房排队的 2 秒）。WS 不设。前端 `receiveTimeout` 是 10 秒，服务端要先超时，客户端才收得到 503。
- api 与 worker 的数据库连接：`statement_timeout` 5 秒、`lock_timeout` 3 秒、`idle_in_transaction_session_timeout` 15 秒。`seed`、`modctl`、`migrate` 和测试用的连接不设。
- 以下错误由统一的 `handler.FailInternal(c, err)` 变成 503 `NOT_READY` + `Retry-After: 3`：context 超时、PostgreSQL `57014`（语句超时）与 `55P03`（锁超时）。其他仍是 500 `INTERNAL`。现有各处 500 都改走这个函数。
- 客户端自己断开（context canceled）不算过载，也不记为错误。
- 超时后重试安全：发消息、入房、打卡幂等；refresh 有 60 秒宽限。房主补码不幂等，与今天网络超时的情形相同，受每日 3 次约束。

### 5.4 Redis 熔断（只用于 api）

- 以 go-redis Hook 实现，内部用已有的 `gobreaker`：连续 5 次失败打开；打开 2 秒后放 1 个请求试探，成功即恢复。打开期间立即返回错误，走现有兜底（本机限流、缓存直通、本机推送、本机翻译）。
- 算失败：连接、超时等网络错误。不算：`redis.Nil`、Redis 返回的错误应答、调用方自己取消、连接池等待超时（那是本机过载，不是 Redis 故障）。
- `DialerRetries` 改为 1。
- worker 不装熔断：它没有用户在等，且 asynq 用自己的连接。
- 状态变化记 WARN，并进指标。
- 多节点：兜底期间的事件只到本机，与现状（TRD 7.3）相同，窗口最多多 2 秒。单节点无损失。

### 5.5 本机限流计数

- `Memory` 每 30 秒最多清理一次过期项（随调用顺带做，不另起 goroutine）。
- 上限 10 万条。满了先清理（最多每 10 秒一次），仍满则**不跟踪新的计数键**（视为第 1 次，放行），已有的键照常限流，并记节流后的 WARN。冷却标记不受上限影响，只有登录用户才能产生。【我的决定】满的情形只在 Redis 故障同时遭到大量 IP 攻击时出现；拒绝新键会把所有正常用户关在门外。

## 6. 限流规则变化

| 对象 | 现在 | 改为 |
| :-- | :-- | :-- |
| 登录 | 每 IP 每分钟 10 次 | **30 次** |
| `POST /auth/refresh` | 无 | 每 IP 每分钟 60 次 |
| `POST /auth/logout` | 无 | 与 refresh 共用【我的决定】 |
| `GET /rooms/{id}/messages` | 无 | 每用户每分钟 120 次 |
| 入房：每用户尝试 | 无 | 每分钟 10 次，超出 `RATE_LIMITED` |
| 入房：每 IP 输错 | 每小时 30 次（所有尝试都算） | 每小时 30 次，**只算 `CODE_INVALID`**；Redis 故障时 15 次 |
| 入房：每 IP 总尝试 | 同上 | 每小时 300 次；Redis 故障时 150 次 |

- 入房检查顺序：用户冷却 → IP 输错已满 → 用户每分钟 → IP 总尝试 → 事务。命中冷却仍不计任何次数。
- IP 输错满 30 次时设一个标记，时长是当前窗口的剩余时间；之后的请求先查标记。不需要给 `Counter` 加新方法。
- 每用户每分钟 10 次在事务前计数，所以并发提交最多放过 10 次，堵住绕过。
- 验证码每小时 30 次的规则写在 TRD 12.1，PRD R8 只有“5 次冷却 30 分钟”，不变。PRD 的防刷条款（同一设备 / IP / 账号限频）仍满足 IP 与账号两项。
- 限流器出错放行的原则不变。

## 7. 安全

### 7.1 日志

- 访问日志新增 `ip`、`user_id`（登录后才有）、`route`（路由模板）；`path` 保留，不记 query。
- 5xx 记 ERROR（过载的 503 记 WARN），其余 INFO。`/healthz` 与 `/readyz` 成功时记 DEBUG。
- 服务层的 panic 与 5xx 都从这一个日志出口以 ERROR 输出，B8 接 Sentry 时只需在 `logger.New` 处加一个 slog handler，现在不写空接口。
- `user_id` 由 `logger.New` 的 `ReplaceAttr` **统一**替换为哈希，现有直接打印的地方不用逐个改：`HMAC-SHA256(由 JWT_SIGNING_KEY 派生的键, id)` 取前 16 个十六进制字符。换签名密钥后哈希会变。【我的决定】不新增配置项。
- 只有哈希无法封号，所以加 `modctl whois <hash>`：遍历用户找出对应 id。
- IP 属于个人数据：部署时日志最长保留 30 天，写进 TRD 13。【我的决定】

### 7.2 连接

- 非 local：`DATABASE_URL` 必须 `sslmode=verify-full`（含 migrate 等工具用的 `LoadDB`）；`REDIS_URL` 必须是 `rediss://` 或 `unix://`。
- 例外：`REDIS_ALLOW_PLAINTEXT=true` 允许 `redis://`，用于只有内网明文的托管 Redis，或同机 Docker 网络。默认 false，启动时记 WARN。

### 7.3 CI

- 加 `govulncheck`，版本固定，发现**被调用到**的已知漏洞即失败。实现时若首次扫描就有结果，先列给用户再升级依赖。

## 8. 可观测

- 新依赖 `prometheus/client_golang`。
- 指标走单独端口：`API_METRICS_ADDR`、`WORKER_METRICS_ADDR`，空为关闭；`.env.example` 给 `127.0.0.1:9091` / `127.0.0.1:9092`。端口占用只记 ERROR，不影响主服务。
- 标签只用有限取值（路由模板、状态码、供应商名），不放用户、IP、房间。

| 指标 | 说明 |
| :-- | :-- |
| `petbridge_http_requests_total{method,route,status}`、`petbridge_http_request_duration_seconds{method,route}` | 流量、错误率、延迟；未匹配路由记 `unmatched` |
| `petbridge_http_in_flight`、`petbridge_rejected_total{reason}` | reason：`global`、`ip`、`join`、`ws`、`timeout` |
| `petbridge_ratelimited_total{name}` | 被限流次数，按规则名 |
| `petbridge_join_total{result}` | 成功、码无效、冷却、满员等 |
| `petbridge_ws_connections` | 当前连接数 |
| `petbridge_redis_breaker_open` | 0 / 1 |
| `petbridge_ratelimit_memory_keys` | 本机计数条数 |
| `petbridge_db_pool_*` | 使用中、空闲、等待次数、等待时间 |
| `petbridge_ai_calls_total{provider,op,result}`、`petbridge_ai_call_duration_seconds{provider,op}`、`petbridge_ai_cost_micros_today` | AI 成功率、延迟、成本 |
| `petbridge_queue_size{queue}` | worker 上报的队列积压 |
| `petbridge_panics_total{where}` | 被接住的 panic |

加上 Go 运行时与进程的默认指标。TRD 14 的告警阈值全部能由这些指标算出；告警通知本身在 B8。

### 后台任务

presence 清扫、事件订阅、worker 补偿扫描每轮都加 recover：记 ERROR、计数，继续下一轮。

## 9. 测试

- 单元：代理与 IP 键；并发上限（满、释放、panic 后释放、等待超时）；慢请求体不占名额；写时限对慢读生效、不影响 WS；时限与错误映射；熔断（打开、试探、恢复、哪些错误不算）；`Memory` 清理与上限；入房各项限流与顺序、并发 100 次错码最多放过 10 次；日志字段与哈希；配置校验；指标暴露与标签。
- 集成（`petbridge_b6c_test`）：语句超时与锁超时变成 503；超时后连接回到池中、后续请求正常；热门验证码并发入房时，`GET /me` 仍能及时返回。
- 卡死的 Redis（只接受连接不应答）：第一批之后，限流调用低于 10 毫秒；Redis 恢复后 3 秒内回到正常。
- 现有测试全部通过，尤其入房与打卡的并发测试。
- 一次只跑一个测试进程；本机构建加 `-p 1`。

## 10. 文档

后端 TRD v1.17（7.2、12.1、12.2、13、14、15.4、17）、前端 TRD（版本引用；登录与入房限流说明）、PRD（版本引用，规则未变），三份变更记录，两个仓库保持一致。`.env.example`、`README`、`openapi.yaml`（429 / 503）同步。排期表在 B6b 与 B7 之间加 **B6c**，并写明 B8 是公开上线的硬门槛。

## 11. 交付

- 无数据库迁移，无新错误码，前端不用改代码。
- 全部改动先给用户审阅，按小步语义提交，得到明确指示后才提交并推送 `jinheng` main。
- 分步：① 配置、代理、TLS 校验；② 日志与哈希、`modctl whois`；③ 限流内存与限流规则；④ Redis 熔断；⑤ 数据库超时与错误映射；⑥ 并发上限与读写时限；⑦ 指标与后台任务保护；⑧ CI 与文档。

### 11.1 与前端 F3 并行（2026-11-25 核对）

- **契约**：F3 的 `swagger_parser` 直接读后端工作区里的 `api/openapi.yaml`。因此本轮**最后才改** openapi，且只改说明文字和 429 / 503 响应，不动任何字段、参数、`info.version` 之外的内容；F3 Task 4 的生成结果提交之后再合入。
- **隔离**：F3 的双机验收会在后端主工作区 `task dev`。本轮在**单独的 git worktree** 里做，基于 F3 后端部分（v1.16）提交之后的 main，验收不会编译到写了一半的加固代码。
- **测试**：用单独的数据库 `petbridge_b6c_test` 和 Redis 1 号库，不与 F3 抢 `petbridge_test`。不重启、不停止正在运行的 api 与 worker。
- **合入**：全部完成、用户审阅后，选 F3 不在验收的时候合入 main。
- **本地开发不受影响**：`APP_ENV=local` 不要求 `TRUSTED_PROXIES`、证书校验和 Redis TLS；现有 `.env` 不用改。
- **限流**：F3 补消息每页 100 条，每分钟 120 次相当于 1.2 万条，正常用不到；碰到 429 时 F3 静默等下次再补，游标按页推进，不会重来。refresh 的 429 不在前端“结束会话”的判定里，不会把用户登出。
- 三份文档在 F3 的 v1.16 提交之后再同步，两个仓库一起改。

## 12. 完成的标准

1. 第 2 节每个问题都有修复和对应的测试，除第 1 节“不做”的部分。
2. 完整测试通过；`go vet` 干净；`govulncheck` 的结果已列给用户并处理。
3. 重跑第 2 节的两个实测并给出前后对比。
4. 文档六份一致。
5. 前端全部测试不改一行仍通过；用加固后的后端手动跑一遍 F3 已完成的流程。
