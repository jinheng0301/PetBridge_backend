# B6c 稳定性与安全加固 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 流量突增、Redis 或数据库变慢、有人恶意刷接口时，后端拒绝多余请求、不整体卡死、留下能追查的记录。

**Architecture:** 在现有 Gin 中间件链前加“读完请求体 → 单 IP 上限 → 全局上限 → 时限”，Redis 用 go-redis Hook 加熔断，数据库用连接参数加超时，错误经一个出口变成 503。日志哈希放在 slog 的 `ReplaceAttr`，指标是一个独立包加独立端口。

**Tech Stack:** Go 1.26、Gin 1.10、pgx v5、go-redis v9.23、gobreaker v2（已有）、`prometheus/client_golang`（新）、`govulncheck`（仅 CI）

**Spec:** `docs/superpowers/specs/2026-11-25-b6c-hardening-design.md`

## Global Constraints

- **开工前提**：F3 后端部分（v1.16）已由用户审阅并提交到 main。在此之前不建 worktree、不写代码。
- 在单独的 git worktree 里做，基于那次提交之后的 main。不动主工作区，不停、不重启正在运行的 api / worker。
- **不提交**：每个任务最后只运行测试并列出改动文件；全部完成后用户审阅，得到指示才按任务拆成语义提交并推送 `jinheng` main。提交说明结尾为 `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`。
- 测试库 `petbridge_b6c_test`（`dbtest` 要求名字以 `_test` 结尾），Redis 用 1 号库：`TEST_DATABASE_URL=postgres://petbridge:petbridge@localhost:5432/petbridge_b6c_test?sslmode=disable`、`TEST_REDIS_URL=redis://localhost:6379/1`。下文“跑测试”都带这两个变量与 `-p 1`，一次一个进程。
- 不新增错误码，不加数据库迁移，前端不改代码。过载一律 503 `NOT_READY` + `Retry-After: 3`。
- `api/openapi.yaml` 只在 Task 8 改，且只改说明与 429 / 503 响应。
- 指标标签不放用户、IP、房间；日志不记正文、query、token。
- 代码注释与现有风格一致：英文，短，说明原因。

## Review Focus

1. 200 条慢速上传同时打开时，正常用户的请求仍应成功（Task 6 `TestLimit_SlowBodiesHoldNoSlot`）。
2. 处理函数 panic 或客户端中途断开后，并发名额要归还，否则几次之后永久 503（Task 6 `TestLimit_SlotReleasedOnPanicAndCancel`）。
3. 语句超时让 pgx 关掉连接后，连接池要能恢复，后续请求正常（Task 5 `TestPool_RecoversAfterTimeouts`）。
4. 普通请求设过写时限的 keep-alive 连接再升级为 WS，WS 不能在 15 秒后被切断（Task 6 `TestWS_SurvivesWriteDeadlineOfEarlierRequest`）。
5. 路径里带用户 id 的接口（`/blocks/{user_id}`、`/rooms/{id}/members/{user_id}`）不能让原始用户 id 进访问日志（Task 2 `TestAccessLog_HidesUserIDInPath`）。

---

## 文件结构

```
internal/handler/limit_ip.go            LimitIP
internal/handler/overload.go            FailInternal、FailBusy
internal/middleware/limit_middleware.go BufferBody、InFlight、InFlightIP、Deadline
internal/platform/logid/logid.go        用户 id → 哈希
internal/platform/redis/breaker.go      熔断 Hook
internal/platform/metrics/metrics.go    全部指标与 HTTP 服务
internal/platform/safego/safego.go      后台任务 recover
cmd/tools/modctl/whois.go               modctl whois
```

其余是对现有文件的修改，见各任务。

---

### Task 1: 配置、可信代理、IP 键、连接加密

**Files:**
- Create: `internal/handler/limit_ip.go`、`limit_ip_test.go`
- Modify: `internal/config/config.go`、`config_test.go`、`internal/server/router.go`、`internal/middleware/ratelimit_middleware.go`、`internal/handler/room_handler.go`、`cmd/api/main.go`、`.env.example`
- Test: `internal/server/router_test.go`（新）

**Interfaces:**
- Produces: `config.Config` 新字段 `TrustedProxies []string`、`RedisAllowPlaintext bool`、`APIMetricsAddr string`、`WorkerMetricsAddr string`；`handler.LimitIP(c *gin.Context) string`；`server.Options{TrustedProxies []string}`；`server.NewRouterWith(l *slog.Logger, o Options, h *handler.HealthHandler, mods ...Module) *gin.Engine`。`NewRouter(l, h, mods...)` 保留，等于零值 Options。

- [ ] **Step 1: 写失败测试**

配置（`config_test.go`，表驱动）：

| APP_ENV | 输入 | 期望 |
| :-- | :-- | :-- |
| local | 无 `TRUSTED_PROXIES` | 通过，空 |
| production | 无 | 报 `TRUSTED_PROXIES is required unless APP_ENV=local (use "none" when directly exposed)` |
| production | `none` | 通过，空 |
| 任意 | `10.0.0.1, 172.16.0.0/12` | 两项 |
| 任意 | `0.0.0.0/0`、`::/0`、`abc`、`none,10.0.0.1` | 报 `TRUSTED_PROXIES must be a list of IPs or CIDRs, or none` |
| staging | `sslmode=require`、`prefer`、缺省 | 报 `DATABASE_URL must use sslmode=verify-full unless APP_ENV=local` |
| staging | `sslmode=verify-full` | 通过；`LoadDB` 同规则 |
| staging | `redis://` | 报 `REDIS_URL must use rediss:// or unix:// unless APP_ENV=local or REDIS_ALLOW_PLAINTEXT=true` |
| staging | `redis://` + `REDIS_ALLOW_PLAINTEXT=true`；`rediss://`；`unix://` | 通过 |

IP 键：`203.0.113.7` → 原样；`2001:db8:1:2:aaaa::1` 与 `2001:db8:1:2:bbbb::2` → 同为 `2001:db8:1:2::/64`；`::ffff:203.0.113.7` → `203.0.113.7`；不可解析 → 原字符串。

代理（`router_test.go`）：`TestRouter_TrustedProxy`——信任 `10.0.0.1`，远端 `10.0.0.1` + `X-Forwarded-For: 203.0.113.7` → ClientIP `203.0.113.7`；远端 `198.51.100.9` 带同样的头 → `198.51.100.9`；零值 Options 时头一律忽略。

- [ ] **Step 2: 跑测试，确认失败**：`go test -p 1 ./internal/config ./internal/handler -run 'Config|LimitIP' ./internal/server`
- [ ] **Step 3: 实现**。`RateLimitIP` 与入房取 IP 处改用 `LimitIP`。`main.go` 传 `cfg.TrustedProxies`；`RedisAllowPlaintext` 且非 local 时启动记 WARN。`.env.example` 加四项，local 默认留空，指标地址 `127.0.0.1:9091` / `127.0.0.1:9092`。现有配置测试里用到非 local 的 DSN 一并更新。
- [ ] **Step 4: 跑测试，确认通过**：`go test -p 1 ./internal/config ./internal/server ./internal/middleware ./internal/handler`
- [ ] **Step 5: 记录改动文件**。提交说明：`feat(config): trust proxies explicitly and require encrypted connections`

### Task 2: 访问日志、用户 id 哈希、modctl whois

**Files:**
- Create: `internal/platform/logid/logid.go`、`logid_test.go`、`cmd/tools/modctl/whois.go`
- Modify: `internal/platform/logger/logger.go`、`internal/middleware/logger_middleware.go`、`cmd/api/main.go`、`cmd/worker/main.go`、`cmd/tools/modctl/{main.go,modctl.go,modctl_test.go}`

**Interfaces:**
- Produces: `logid.New(signingKey string) func(userID string) string`（`HMAC-SHA256(HMAC-SHA256(signingKey, "petbridge-log-user-id"), id)` 前 16 个十六进制字符）；`logger.NewHashed(level string, w io.Writer, hash func(string) string) *slog.Logger`；`logger.New` 不变；`modctl.Run(ctx, pool, args, out, now, hashID func(string) string) error`。

- [ ] **Step 1: 写失败测试**
  - `logid`：同 key 同 id 稳定、16 位十六进制、换 key 变、换 id 变。
  - `TestNewHashed_ReplacesUserID`：`l.Warn("x","user_id",id)`、`l.With("user_id",id)` 与 `slog.Group` 内的输出都不含原 id。
  - `TestAccessLog_Fields`：登录请求含 `ip`、`route`、`user_id`；未登录没有 `user_id`；不含 query。
  - `TestAccessLog_HidesUserIDInPath`：`DELETE /api/v1/blocks/<uuid>` 的 `path` 为 `/api/v1/blocks/:user_id`；`DELETE /api/v1/rooms/<room>/members/<uuid>` 保留房间 id、替换用户 id。
  - `TestAccessLog_Levels`：500 → ERROR；503 → WARN；200、429、499 → INFO；`/healthz` 200 → DEBUG；`/readyz` 503 → WARN。
  - `modctl whois <hash>`：打印匹配的用户 id 与状态；无匹配返回错误 `no user matches`；参数不是 16 位十六进制返回用法错误。
- [ ] **Step 2: 跑测试，确认失败**
- [ ] **Step 3: 实现**。main 与 worker 用 `NewHashed(cfg.LogLevel, os.Stdout, logid.New(cfg.JWTSigningKey))`；modctl 传同一函数。whois 按 id 顺序每批 1000 行扫描 `users`。
- [ ] **Step 4: 跑测试，确认通过**：`go test -p 1 ./internal/platform/... ./internal/middleware ./cmd/...`
- [ ] **Step 5: 记录改动文件**。`feat(log): add client ip and hashed user ids, log server errors as errors`

### Task 3: 限流内存与限流规则

**Files:**
- Modify: `internal/platform/ratelimit/{memory.go,ratelimit.go}` 及测试、`internal/service/{ports.go,join_service.go}`、`internal/handler/{auth_handler.go,chat_handler.go}`、`cmd/api/main.go`、`internal/handler/helpers_test.go`

**Interfaces:**
- Produces: `(*JoinGuard).Allow(ctx, userID, ip string) (ok bool, retryAfter time.Duration)`；`(*JoinGuard).RecordFailure(ctx, userID, ip string)`；`service.JoinGuard` 接口同步；`(*Memory).Len() int`；`(*Memory).WithCap(n int, onFull func()) *Memory`（默认 100000）；`(*AuthHandler).WithRefreshLimit(mw gin.HandlerFunc)`；`(*ChatHandler).WithListLimit(mw gin.HandlerFunc)`。

- [ ] **Step 1: 写失败测试**
  - `TestMemory_SweepsExpired`：20 万键过期后再调用一次，`Len()` ≤ 1；两次清理间隔不足 30 秒不重复扫。
  - `TestMemory_CapKeepsExistingLimits`：cap=3 且满：新键 `Count == 1` 且 `Len()` 仍为 3、`onFull` 被调用；已有键继续累加；`SetFlag` 仍生效；窗口过期且距上次清理 ≥ 10 秒后新键重新被跟踪。
  - `TestJoinGuard_UserMinute`：同一用户第 11 次被拒，`retry` 在 (0, 1m]；换用户不受影响。
  - `TestJoinGuard_IPCountsOnlyFailures`：同 IP 不同用户 100 次 `Allow` 无失败 → 都放行；30 次 `RecordFailure` 后下一次 `Allow` 被拒，`retry` ≤ 1 小时；窗口过后恢复。替换 `TestJoinGuard_IPLimit30`。
  - `TestJoinGuard_IPAttempts300`：第 301 次被拒。
  - `TestFallback_DegradedUsesTighterIPLimit` 改为：失败 15 次后被拒；另一 IP 总尝试第 151 次被拒。
  - `TestJoinGuard_CooldownSpendsNothing`（service 层）：冷却中的请求不增加任何计数。
  - `TestJoin_ParallelWrongCodes`（service 层，计数存根）：同一用户并发 100 次错码，进入事务的不超过 10 次。
  - handler：refresh 与 logout 共用第 61 次得 429 + `Retry-After`；拉消息第 121 次得 429；发消息不受其影响。
- [ ] **Step 2: 跑测试，确认失败**
- [ ] **Step 3: 实现**。常量：`userJoinLimit=10/分`、`ipFailLimit=30`、`ipFailLimitDegraded=15`、`ipAttemptLimit=300`、`ipAttemptLimitDegraded=150`，窗口 1 小时。键：`rl:join:um:{uid}`、`rl:join:ip:{ip}`（总尝试）、`rl:join:ipf:{ip}`（输错）、`cd:join:ip:{ip}`（标记，TTL 为 `Hit.Resets`）。`main.go`：登录改 30、`RateLimitIP(counter,"refresh",60,time.Minute)`、`RateLimitUser(counter,"msglist",120,time.Minute)`。
- [ ] **Step 4: 跑测试，确认通过**：`go test -p 1 ./internal/platform/ratelimit ./internal/service -run 'Join|Concurrent' && go test -p 1 ./internal/handler`
- [ ] **Step 5: 记录改动文件**。`feat(ratelimit): bound the in-process counters and limit refresh, listing and join attempts`

### Task 4: Redis 熔断

**Files:**
- Create: `internal/platform/redis/breaker.go`、`breaker_test.go`
- Modify: `internal/platform/redis/redis.go`（`DialerRetries = 1`）、`cmd/api/main.go`

**Interfaces:**
- Produces: `redis.WithBreaker(c *goredis.Client, onChange func(open bool))`；`redis.ErrBreakerOpen`。

- [ ] **Step 1: 写失败测试**（用只接受连接不应答的 TCP 监听器，读时限在测试里缩短）
  - `TestBreaker_OpensAfterFiveFailures`：第 6 次调用 < 10ms，返回 `ErrBreakerOpen`，`onChange(true)` 一次。
  - `TestBreaker_HungRedisStaysFast`：打开后 300 并发 `ratelimit.Fallback.Incr` 全部 < 10ms（试探的那一个除外）。
  - `TestBreaker_RecoversWithinThreeSeconds`：换成真实 Redis 应答后 3 秒内恢复，`onChange(false)`。
  - `TestBreaker_ProbesOne`：半开时 50 并发只有 1 个真正发出。
  - `TestBreaker_IgnoredErrors`：各 10 次 `redis.Nil`、`WRONGTYPE` 应答、调用方取消、`ErrPoolTimeout` 都不打开。
  - `TestBreaker_PipelinesCount`：`TxPipelined` 失败同样计数。
  - `TestWS_RedisDownStillDelivers`（现有）在装了熔断的客户端上也通过。
- [ ] **Step 2: 跑测试，确认失败**
- [ ] **Step 3: 实现**。gobreaker：`MaxRequests=1`、`Timeout=2s`、`Interval=0`、`ConsecutiveFailures >= 5`；实现 `ProcessHook` 与 `ProcessPipelineHook`，`DialHook` 直通。“算失败”= 非 nil、非 `redis.Error`、非 `redis.Nil`、非 `ErrPoolTimeout`、且调用方 ctx 未结束。只在 `cmd/api` 调用，`onChange` 记 WARN。
- [ ] **Step 4: 跑测试，确认通过**：`go test -p 1 ./internal/platform/... && go test -p 1 ./internal/handler -run 'Redis|WS'`
- [ ] **Step 5: 重跑 spec 第 2 节的 Redis 实测**，记录前后对比。`feat(redis): stop waiting on a Redis that keeps failing`

### Task 5: 数据库超时与错误映射

**Files:**
- Create: `internal/handler/overload.go`、`overload_test.go`
- Modify: `internal/platform/db/db.go` 及测试、`internal/handler/{auth,room,user,ws}_handler.go`、其他 handler 中的 500、`internal/middleware/auth_middleware.go`、`cmd/api/main.go`、`cmd/worker/main.go`

**Interfaces:**
- Produces: `db.OpenService(ctx, url string) (*pgxpool.Pool, error)`；`db.IsOverload(err error) bool`；`handler.FailInternal(c *gin.Context, err error)`；`handler.FailBusy(c *gin.Context)`（503 `NOT_READY`、`Retry-After: 3`、文案 `server busy`）。

- [ ] **Step 1: 写失败测试**
  - `TestOpenService_Timeouts`：`show statement_timeout` = `5s`、`lock_timeout` = `3s`、`idle_in_transaction_session_timeout` = `15s`；`db.Open` 仍为 0。
  - `TestIsOverload`：`57014`、`55P03`、`context.DeadlineExceeded`（含包裹）为真；`context.Canceled`、`23505`、普通错误为假。
  - `TestFailInternal`：过载 → 503 + 头；普通 → 500 `INTERNAL`；请求 ctx 已 canceled → 499、无响应体、`c.Errors` 为空。
  - `TestPool_RecoversAfterTimeouts`：20 条连接全部 `pg_sleep` 到超时后，`GET /me` 返回 200。
  - `TestLockTimeout_Is503`：另一事务锁住房间行，退出小屋在约 3 秒后得 503，不是 500。
- [ ] **Step 2: 跑测试，确认失败**
- [ ] **Step 3: 实现**。`OpenService` 用 `ConnConfig.RuntimeParams`；两个 main 改用它，工具不变。所有 `_ = c.Error(err); Fail(c, 500, …)` 改为 `FailInternal(c, err)`，`rg 'StatusInternalServerError' internal` 只剩 `overload.go` 与 recovery。WS 的 `errCode` 遇过载返回 `NOT_READY`。
- [ ] **Step 4: 跑测试，确认通过**：`go test -p 1 ./internal/platform/db ./internal/handler ./internal/middleware`，再后台跑 `./internal/service` 全部（并发测试不能变慢或失败）
- [ ] **Step 5: 记录改动文件**。`feat(db): time out slow statements and lock waits and answer 503`

### Task 6: 并发上限、请求体、读写时限

**Files:**
- Create: `internal/middleware/limit_middleware.go`、`limit_middleware_test.go`
- Modify: `internal/server/{router.go,server.go}` 及测试、`internal/handler/{room_handler.go,ws_handler.go}`、`cmd/api/main.go`

**Interfaces:**
- Consumes: `handler.LimitIP`、`handler.FailBusy`、`handler.MaxBodyBytes`
- Produces: `middleware.BufferBody() gin.HandlerFunc`；`middleware.InFlightIP(max int, onReject func()) gin.HandlerFunc`；`middleware.InFlight(max int, wait time.Duration, onReject func()) gin.HandlerFunc`；`middleware.Deadline(request, write time.Duration) gin.HandlerFunc`；`(*RoomHandler).WithJoinLimit(mw)`；`(*WsHandler).WithMaxConns(n int)`、`(*WsHandler).Conns() int`；`server.Options` 加 `MaxInFlight`（0 → 200）、`MaxInFlightIP`（0 → 50）、`RequestTimeout`（0 → 8s）、`OnReject func(reason string)`。

- [ ] **Step 1: 写失败测试**
  - `TestLimit_GlobalRejectsAtOnce`：上限 2，第 3 个请求 < 50ms 得 503 `NOT_READY` + `Retry-After: 3`；放行后恢复。
  - `TestLimit_PerIP`：同 IP 第 3 个（上限 2）503，另一 IP 正常；空闲后内部 map 无残留。
  - `TestLimit_SlowBodiesHoldNoSlot`：上限 2，10 条只发一半请求体的连接挂着，正常请求 200。
  - `TestLimit_SlotReleasedOnPanicAndCancel`：上限 1，先 panic、再客户端断开，随后请求 200。
  - `TestBufferBody`：64KB 内 handler 读到原文；超过 → 400 `VALIDATION_FAILED`；无体的 GET 不受影响。
  - `TestDeadline_HandlerSeesTimeout`：时限 50ms，handler 的 ctx 到点 `DeadlineExceeded`，响应 503。
  - `TestLimit_ExemptRoutes`：名额用尽时 `/healthz`、`/readyz` 仍 200，`/api/v1/ws` 仍能升级。
  - `TestWS_SurvivesWriteDeadlineOfEarlierRequest`：同一连接先 GET 再升级，写时限设 200ms，1 秒后仍能收发。
  - `TestWS_MaxConns`：上限 1，第 2 条升级得 503；第 1 条断开后可连。
  - `TestJoinLimit_HotCodeLeavesPoolFree`（集成）：锁住一间小屋的验证码行，100 人同时提交该码，其间 `GET /me` 全部 200 且 < 1 秒；解锁后恰好一人成功，其余为 404 / 409 / 503。
- [ ] **Step 2: 跑测试，确认失败**
- [ ] **Step 3: 实现**。`/api/v1` 组内顺序：`BufferBody → InFlightIP → InFlight(global, 0) → Deadline`，`FullPath()=="/api/v1/ws"` 跳过。入房：`authn → InFlight(8, 2s) → handler`。名额用 `defer` 归还；写时限用 `http.NewResponseController(c.Writer).SetWriteDeadline`（15 秒）。`server.go`：`ReadTimeout` 10 秒、`MaxHeaderBytes` 32KB。main 里 WS `WithMaxConns(10000)`。
- [ ] **Step 4: 跑测试，确认通过**：`go test -p 1 ./internal/middleware ./internal/server ./internal/handler`
- [ ] **Step 5: 记录改动文件**。`feat(server): shed load instead of stalling`

### Task 7: 指标与后台任务保护

**Files:**
- Create: `internal/platform/metrics/metrics.go`、`metrics_test.go`、`internal/middleware/metrics_middleware.go`、`internal/platform/safego/safego.go`、`safego_test.go`
- Modify: `go.mod`、`internal/server/router.go`、`internal/middleware/{ratelimit,recovery}_middleware.go`、`internal/handler/{room_handler.go,ws_handler.go}`、`internal/service/{ai_gateway.go,event_publisher.go,presence_service.go,translation_service.go}`、`internal/task/sweep_task.go`、两个 main

**Interfaces:**
- Produces: 包级指标（名称与标签逐字照 spec 第 8 节）；`metrics.Serve(ctx, addr string, l *slog.Logger)`（addr 空则直接返回）；`metrics.RegisterPool(*pgxpool.Pool)`、`metrics.RegisterQueue(size func() (map[string]int, error))`、`metrics.RegisterGauge(name string, f func() float64)`；`safego.Do(l *slog.Logger, where string, f func())`（recover、记 ERROR 与栈、计数）；`service.GatewayConfig.OnCall func(provider, op, result string, d time.Duration)`。service 不直接依赖 Prometheus。

- [ ] **Step 1: 写失败测试**
  - `TestMetrics_AllNamesExposed`：抓一次 `/metrics`，spec 第 8 节每个名字都在。
  - `TestHTTPMetrics_RouteTemplate`：1000 个不同房间 id 只产生 1 个 `route`；404 记 `unmatched`。
  - `TestMetrics_NoSensitiveLabels`：遍历所有标签名，不含 `user`、`ip`、`room`。
  - `TestServe_AddrInUseOnlyLogs`：端口被占只有 ERROR 日志，函数返回，不退出进程。
  - `TestSafego_RecoversAndCounts`；`TestRunSweeper_PanicDoesNotStopLoop`；presence 清扫同理。
  - `TestGateway_OnCall`：成功、超时、限流、熔断打开、缓存命中各报一次正确的 result（缓存命中为 `cached`）。
- [ ] **Step 2: 跑测试，确认失败**
- [ ] **Step 3: 实现**。`go get github.com/prometheus/client_golang@latest` 后 `go mod tidy`，`go.mod` 锁定所得版本。入房结果在 `joinRoom` 按错误归类：`ok/invalid/cooldown/limited/full/already/age/room_limit/banned_or_other/error`。指标服务器只监听 `API_METRICS_ADDR` / `WORKER_METRICS_ADDR`，不挂在主路由上。队列大小由 worker 用 `asynq.Inspector` 读。
- [ ] **Step 4: 跑测试，确认通过**；`go build -p 1 ./...`
- [ ] **Step 5: 记录改动文件**。`feat(metrics): expose metrics on a private port and guard background loops`

### Task 8: CI、契约说明、文档、终验

**Files:**
- Modify: `.github/workflows/ci.yml`、`api/openapi.yaml`、`README.md`、后端 TRD、前端 TRD、PRD 与三份变更记录（两个仓库）

- [ ] **Step 1: CI 加 `govulncheck`**。版本取 `go list -m golang.org/x/vuln@latest` 的结果并写死。先在本机跑一次，**有结果先列给用户，再决定升级哪些依赖**。
- [ ] **Step 2: 改 openapi**：登录、refresh、logout、拉消息、入房的 429 说明；`/api/v1` 各接口的 503 `NOT_READY`；入房说明里“30 attempts per hour”改为新规则。不动字段、参数与 `info.version`。在前端仓库的临时副本里跑 `gen_api.ps1`，确认 `lib/gen` 的差异只有注释。
- [ ] **Step 3: 文档**，按 spec 第 10 节，后端 TRD v1.17，六份在两个仓库逐字节一致（`git hash-object` 比对）。12.1 的限流表按 spec 第 6 节与 5.1 更新；13 章加“日志 IP 最长保留 30 天”；17 章加 B6c，写明 B8 是公开上线的硬门槛；消息 30 天清理写进 B7。
- [ ] **Step 4: 终验**：`go vet ./...`；后台跑 `go test -p 1 ./...` 全部通过；前端 `flutter test` 不改一行通过；重跑 spec 第 2 节两个实测；用 worktree 的 api（端口 8190、库 `petbridge_b6c_test` 之外另建的 `petbridge_b6c`）手动走：登录 → 入房 → 发消息 → 停 Redis 再发 → 恢复。
- [ ] **Step 5: 交用户审阅**：改动清单、测试输出、前后对比、拟定的提交拆分。**不提交、不推送、不合入，等指示。**
