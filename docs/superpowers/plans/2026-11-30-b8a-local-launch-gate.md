# B8a 本机上线门槛 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 数据导出、网页删除入口（静态页 + 邮箱哈希 + `modctl`）、Sentry 接入、备份恢复脚本、压测工具 `loadgen`、本机故障演练与运维手册，并同步三份文档。

**Architecture:** 导出是一个新的只读 service（`ExportService`）+ repo，在 `repeatable read` 只读事务里先查小表、再按游标流式写消息；路由单独放宽时限。邮箱哈希挂在 `auth_identities` 上，登录时写入，`modctl` 用它查人，再走 `DeletionService.Request`（与 worker 一样经 Redis 频道发事件）。Sentry 是包在 slog handler 外面的一层，DSN 为空时不装。脚本类交付（备份、演练）用 PowerShell，压测工具用 Go。

**Tech Stack:** Go 1.26、gin、pgx v5、goose 迁移、go-redis、asynq、`github.com/getsentry/sentry-go`、PowerShell 5.1、PostgreSQL 16 `pg_dump` / `pg_restore`。

**Spec:** `docs/superpowers/specs/2026-11-30-b8a-local-launch-gate-design.md`

## Global Constraints

- **不提交**：所有改动留在工作区，用户审阅后再按语义拆成几个提交推到 `jinheng` 的 main（用户规矩）。下文没有 commit 步骤。
- 在 main 检出里直接做，不开 worktree；实现在本会话里完成，不派实现者子代理。
- 本机不新增必填 `.env` 键；新键（`SENTRY_DSN`、`SENTRY_ENVIRONMENT`、`SUPPORT_EMAIL`）都可为空。
- 集成测试用 `dbtest.Reset(t)`（`petbridge_test` 库），`go test -p 1 ./...` 串行跑；跑之前确认 Memurai 已启动（`task up`）。
- 演练、恢复、压测只用 `petbridge_drill` / `petbridge_restore` / `petbridge_load`，脚本拒绝以 `petbridge` 或 `petbridge_test` 为写入目标。
- 日志与 Sentry 里不出现消息正文、昵称、原始 user id、IP、token、邮箱（含哈希）。
- 导出限流：每用户每小时 3 次，`details.reason = "export_hourly"`；导出路由时限 60 秒（请求与写各 60 秒）。
- 邮箱规范化：`strings.ToLower(strings.TrimSpace(email))`；哈希 HMAC-SHA256，密钥 = `JWT_SIGNING_KEY`，消息前缀 `"email:"`，输出十六进制。
- OpenAPI 升到 `0.10.0`；迁移编号 `0010`。
- 文档：后端 TRD v1.20、前端 TRD v1.18、PRD v1.16，三份变更记录，六份文件与 `../PetBridge_frontend` 逐字节一致。
- 所有给用户看的回复用简体中文。

## Review Focus

1. **导出中途失败**：消息流写到一半数据库超时，用户不能拿到一个看起来完整的文件 → 连接被中止，响应没有收尾的 `}`。测试放 Task 3。
2. **缓冲期账号导出**：`pending_deletion` 的人能导出，`banned` 的人 403 → Task 3 两个用例。
3. **同一邮箱对应多个账号**（换过 Google 账号又用回同一邮箱、或 dev 与 google 同邮箱）：`find-email` 列出全部，`delete` 只接 user id，不按邮箱直接删 → Task 4 用例。
4. **屏蔽之后的导出**：B 屏蔽了 A 之后，A 发给 B 的信不出现在 B 的导出里，B 自己发的照样在 → Task 2 用例。
5. **Sentry 打开但不可达**：请求照常、关闭时最多等 2 秒 → Task 5 用例（假 transport 阻塞）。

---

### Task 1: 迁移 0010 与登录时写邮箱哈希

**Files:**
- Create: `db/migrations/0010_identity_email_hash.sql`
- Create: `internal/platform/emailhash/emailhash.go`, `internal/platform/emailhash/emailhash_test.go`
- Modify: `pkg/idtoken/google.go`（`Verify` 返回值）、`pkg/idtoken` 里的 `Verifier` 接口与 `NotConfiguredVerifier`、`pkg/idtoken/google_test.go`
- Modify: `internal/repository/auth_identity_repo.go`、`internal/service/ports.go`（`IdentityStore`）、`internal/service/auth_service.go`、`internal/handler/auth_handler.go`、`cmd/api/main.go`
- Test: `internal/service/auth_service_test.go`、`internal/repository/join_repos_test.go` 同目录新文件 `auth_identity_repo_test.go`

**Interfaces:**
- Produces:
  - `idtoken.Identity{Subject string; Email string; EmailVerified bool}`；`Verifier.Verify(ctx, idToken string) (idtoken.Identity, error)`
  - `emailhash.New(signingKey string) func(email string) string`（空邮箱返回 `""`）；`emailhash.Normalize(email string) string`
  - `IdentityStore.SetEmailHash(ctx, provider, subject, hash string) error`（hash 为 `""` 时写 NULL）
  - `IdentityStore.FindByEmailHash(ctx, hash string) ([]model.IdentityMatch, error)`；`model.IdentityMatch{UserID, Provider string}`
  - `AuthService.LoginWithIdentity(ctx, provider, subject, emailHash, deviceID string)`（新增 `emailHash` 参数，第 4 位）

- [ ] **Step 1: 写迁移**：`alter table auth_identities add column email_hash text;` 加 `create index idx_auth_identities_email_hash on auth_identities(email_hash) where email_hash is not null;`，Down 反向。
- [ ] **Step 2: 写失败测试** `TestEmailHash`：`New("k")("  A@B.com ") == New("k")("a@b.com")`；`New("k")("a@b.com") != New("k2")("a@b.com")`；`New("k")("") == ""`；结果长度 64；与 `logid.New("k")("a@b.com")` 不相等（用途前缀生效）。
- [ ] **Step 3: 实现 `emailhash`**，跑 `go test ./internal/platform/emailhash/` 通过。
- [ ] **Step 4: 改 `GoogleVerifier.Verify`**：从 claims 读 `email`（string）与 `email_verified`（Google 可能给 bool 或字符串 `"true"`，两种都认）。改 `google_test.go` 已有用例的返回值，新增 `TestGoogleVerify_Email`：带 `email_verified: true` / `"true"` / 缺省三种 token，断言 `EmailVerified` 分别为 true / true / false。
- [ ] **Step 5: 写失败测试** `TestAuthIdentity_EmailHash`（repo，集成）：`SetEmailHash` 后 `FindByEmailHash` 找到；再 `SetEmailHash(..., "")` 后找不到；两个身份同一哈希时返回两条。
- [ ] **Step 6: 实现 repo 两个方法**，`FindByEmailHash` 只返回 `users.status <> 'deleted'` 的。
- [ ] **Step 7: 写失败测试** `TestLoginWithIdentity_StoresEmailHash`（service，用现有假 store）：登录传 `"h1"` → 存进去；第二次登录传 `"h2"` → 更新为 `h2`；传 `""` → 不覆盖已有值（未验证邮箱的登录不抹掉旧哈希）。
- [ ] **Step 8: 实现**：`LoginWithIdentity` 在拿到最终 userID 之后、发 token 之前调 `SetEmailHash`（仅 `emailHash != ""`）；失败只 `slog.Warn`，不挡登录。`loginWith` 里 `EmailVerified` 为真才算哈希；`loginDev` 对 email 算哈希。`AuthHandler` 新增 `WithEmailHash(func(string) string)`，`cmd/api/main.go` 传 `emailhash.New(cfg.JWTSigningKey)`。
- [ ] **Step 9: 验证**：`go build ./... && go vet ./... && go test -p 1 ./pkg/idtoken/ ./internal/platform/emailhash/ ./internal/service/ ./internal/handler/ ./internal/repository/` 全部 PASS；`task migrate` 在开发库升到 10。

### Task 2: 导出的数据查询与组装（`ExportService`）

**Files:**
- Create: `internal/model/export.go`、`internal/repository/export_repo.go`、`internal/repository/export_repo_test.go`、`internal/service/export_service.go`、`internal/service/export_service_test.go`

**Interfaces:**
- Consumes: `TxRunner`（现有），`model.ErrNotFound`。
- Produces:
  - `model.Export` 顶层结构，JSON 字段顺序：`schema_version`(=1)、`generated_at`、`notes`（map 语言→说明，五种语言）、`account`、`rooms`、`past_memberships`、`invite_codes`、`checkins`、`blocks`、`reports`、`devices`、`messages_sent`、`messages_received`。各子结构字段按 spec 5.1 表格，JSON 用 snake_case。
  - `repository.ExportRepo` 方法（全部接 `ctx` 与 `userID`，从 ctx 里的事务取连接，沿用 `conn(ctx, r.pool)`）：`Account`、`Rooms`、`PastMemberships`、`InviteCodes`、`Checkins`、`Blocks`、`Reports`、`Devices`，以及 `SentPage(ctx, userID, afterID string, limit int) ([]model.ExportSent, error)`、`ReceivedPage(ctx, userID, afterID string, limit int) ([]model.ExportReceived, error)`（按 `m.id` 升序游标）。
  - `service.ExportService.Write(ctx, userID string, w io.Writer) (started bool, err error)`：`started` 表示是否已经往 `w` 写过字节。
  - `service.NewExportService(tx ReadOnlyTxRunner, store ExportStore, now func() time.Time)`；`ReadOnlyTxRunner.WithReadOnlySnapshot(ctx, fn func(ctx) error) error`（在 `repository/tx.go` 加实现：`pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}`）。

可见性规则（写进 SQL，不在 Go 里过滤）：
- `SentPage`：`m.sender_id = $user`，不看 `mod_status`，带出 `removed = (m.mod_status = 'block')`；私聊对象昵称从 `users` 联表；不读 `deliveries`。
- `ReceivedPage`：`d.receiver_id = $user and d.mod_status <> 'block' and m.sender_id <> $user`，排除双向屏蔽（同 `ListForViewer` 的 `not exists` 子句），并且 `m.room_id` 在本人当前未离开的 `room_members` 里；发信人 `status = 'deleted'` 时昵称输出 `null`、`sender_deleted: true`（前端显示“已注销用户”）。
- `Rooms`：成员只出 `nickname`、`pet_type`、`role`、`joined_at`；`PastMemberships` 只出 `room_id`、`joined_at`、`left_at`、`left_reason`。
- `InviteCodes`：`issued_to = $user`；输出 `code`、`source`、`status`、`issued_at`、`expires_at`、`used`（bool），不出 `used_by`。
- `Reports`：`reporter_id = $user`；输出 `created_at`、`reason`、`note`、`status`，不出 `handled_note`、`target_id`。
- `Devices`：`platform`、`locale`、`widget_installed`、`last_seen_at`。
- `Account.login_providers`：`auth_identities.provider` 列表。

- [ ] **Step 1: 写失败测试** `TestExportRepo_Visibility`（集成）：A、B、C 同屋；A 发 2 条（其中 1 条 `mod_status='block'`）、B 发 1 条给全屋、C 发 1 条且 A 的 delivery `mod_status='block'`；A 屏蔽了 D（D 曾同屋、已离开）。断言：A 的 `SentPage` 2 条、`removed` 一真一假；`ReceivedPage` 只有 B 那条；`PastMemberships` 空、`Rooms` 成员不含 user id 字段；B 屏蔽 A 之后 B 的 `ReceivedPage` 没有 A 的信、`SentPage` 不变（Review Focus 4）。
- [ ] **Step 2: 写失败测试** `TestExportRepo_LeftRoomAndDeletedSender`：A 离开小屋 R 后，R 里 A 发的信仍在 `SentPage`，别人发的不在 `ReceivedPage`，R 出现在 `PastMemberships`；发信人被抹掉（`status='deleted'`、昵称 null）时 `sender_deleted` 为 true。
- [ ] **Step 3: 写失败测试** `TestExportRepo_Paging`：插 2500 条已收信件，`limit=1000` 翻三页共 2500 条、无重复、升序。
- [ ] **Step 4: 实现 `export_repo.go` 与 `WithReadOnlySnapshot`**，以上测试通过。
- [ ] **Step 5: 写失败测试**（service，用假 store）`TestExportService_WritesValidJSON`：输出能被 `json.Unmarshal` 成 `model.Export`，`schema_version==1`，两个消息数组按页拼接完整；`TestExportService_FailsMidStream`：`ReceivedPage` 第二页返回错误 → `started==true` 且 `err!=nil`；`TestExportService_FailsEarly`：`Account` 返回错误 → `started==false`。
- [ ] **Step 6: 实现 `ExportService.Write`**：事务里先查齐小表，用 `json.Encoder` 手写外层对象（逐字段写 key，再 `Encode` 值），两个消息数组按 1000 一页逐条编码；`started` 在第一次写 `w` 时置真。`notes` 五种语言文案写成常量（说明文件内容、30 天保留、时间为 UTC）。
- [ ] **Step 7: 验证**：`go test -p 1 ./internal/repository/ ./internal/service/ -run Export` PASS，`go vet ./...` 干净。

### Task 3: `GET /me/export` 路由

**Files:**
- Modify: `internal/handler/user_handler.go`、`internal/server/router.go`、`cmd/api/main.go`、`api/openapi.yaml`、`internal/server/contract_test.go`（如需登记新路由）
- Test: `internal/handler/user_handler_test.go`、`internal/server/router_test.go`

**Interfaces:**
- Consumes: `service.ExportService.Write`（Task 2）、`middleware.RateLimitUser`、`middleware.AuthAllowPending`。
- Produces: `UserHandler.WithExport(svc *service.ExportService, limit gin.HandlerFunc) *UserHandler`；`server.ExportRoute = "/api/v1/me/export"`；`Options.LongTimeout time.Duration`（默认 60s）。

- [ ] **Step 1: 写失败测试**：`TestExport_ReturnsAttachment`（200、`Content-Type: application/json`、`Content-Disposition` 以 `attachment; filename="petbridge-export-` 开头、正文可解析）；`TestExport_PendingAllowed`（`pending_deletion` 账号 200）；`TestExport_BannedForbidden`（403 `ACCOUNT_DISABLED`）；`TestExport_RateLimited`（第 4 次 429，`details.reason == "export_hourly"`）；`TestExport_MidStreamFailureAborts`（Review Focus 1：假 service 写一半后返回错误 → 用 `httptest.NewServer` 真连接读，读到 `io.ErrUnexpectedEOF` 或正文不以 `}` 结尾）。
- [ ] **Step 2: 写失败测试** `TestRouter_ExportRouteGetsLongDeadline`：`ExportRoute` 上的 handler 看到的 `ctx.Deadline()` 距今 > 30s，普通路由 ≤ 8s。
- [ ] **Step 3: 实现**：路由 `g.GET("/export", h.authnPending, h.exportLimit, h.export)`；`RateLimitUser` 名称 `export`、3 次、1 小时，现有中间件的 429 没有 `details.reason`，给 `limitKey` 增加可选 reason（新增 `RateLimitUserReason(c, name, reason string, limit int, window time.Duration)`，旧函数行为不变）。handler 开头用 `http.NewResponseController(c.Writer).SetWriteDeadline(now+LongTimeout)`；`started==false && err!=nil` 走现有 `h.fail`；`started==true && err!=nil` 记 error 日志后 `panic(http.ErrAbortHandler)`（确认 `Recovery` 中间件对 `http.ErrAbortHandler` 重新 panic 而不是写 500，必要时在 `recovery_middleware.go` 加这一分支并测试）。router：`Deadline` 用 `Except(ExportRoute, …)` 跳过，另对 `ExportRoute` 挂 `Deadline(o.LongTimeout, …)`。
- [ ] **Step 4: OpenAPI**：加 `/me/export`（200 schema 引用新 `Export` 组件，403、429），`info.version: 0.10.0`。跑契约测试。
- [ ] **Step 5: 验证**：`go test -p 1 ./internal/handler/ ./internal/server/ ./internal/middleware/` PASS；本机 `task run` 后用 dev 登录 `Invoke-WebRequest .../me/export -OutFile` 能得到合法 JSON。

### Task 4: 网页删除入口（静态页 + `modctl find-email` / `delete`）

**Files:**
- Create: `internal/handler/static/account_delete.html`、`internal/handler/account_page_handler.go`、`internal/handler/account_page_handler_test.go`、`cmd/tools/modctl/delete.go`、`cmd/tools/modctl/delete_test.go`
- Modify: `internal/config/config.go`（`SupportEmail`）、`cmd/api/main.go`、`cmd/tools/modctl/main.go`、`cmd/tools/modctl/modctl.go`（usage 与分发）、`Taskfile.yml`（modctl 说明）

**Interfaces:**
- Consumes: `emailhash.New`、`IdentityStore.FindByEmailHash`（Task 1）、`service.DeletionService.Request`。
- Produces: `handler.NewAccountPageHandler(supportEmail string) *AccountPageHandler`，路由 `GET /account/delete`（挂在根上，不在 `/api/v1`，走 IP 限流 `RateLimitIP(counter, "page", 60, time.Minute)`）；modctl `Run` 签名不变，新增依赖通过 `Deps{Hash func(string) string; Deleter interface{ Request(ctx, userID string) (model.AccountState, error) }}` 传入（`Run(ctx, pool, args, out, now, hashID, deps)`）。

- [ ] **Step 1: 写页面**：一份 HTML，`<details>` 五段（ja / ko / zh-Hant / zh-Hans / en），内容按 spec 5.2 三点；邮箱处为占位 `{{SUPPORT_EMAIL}}`，内嵌一小段 JS 按 `navigator.language` 展开对应段。用 `embed` 嵌入。
- [ ] **Step 2: 写失败测试** `TestAccountPage`：200、`text/html; charset=utf-8`、含五种语言的标题、`SUPPORT_EMAIL` 为空时显示占位说明（不出现 `{{`）、有值时出现 `mailto:` 该地址；地址里的 `<` 被转义。
- [ ] **Step 3: 实现 handler 与配置**，`cmd/api/main.go` 挂到 engine 根（router 返回后 `r.GET`，或给 `server.NewRouterWith` 增加根模块参数，选改动小的）。
- [ ] **Step 4: 写失败测试**（modctl，集成）`TestFindEmail`：两个身份同一哈希 → 列出两行（user id、昵称、状态、注册时间、在席小屋数）；无匹配 → 打印 `no account`、返回 nil；`TestDelete`：用假 `Deleter`，`delete <uuid>` 调一次 Request 并打印 `delete_after`；非 UUID → usage 错误；`Request` 返回 `service.ErrAccountDisabled`（被封）→ 打印“被封禁账号不能删除”并返回错误；`find-email` 永远不调 Deleter（Review Focus 3）。
- [ ] **Step 5: 实现**：`find-email` 只读查询；`delete` 调 `deps.Deleter.Request`。`main.go` 照 `cmd/worker/main.go` 组装：Redis 客户端、`NewEventPublisher(realtime.NewBus(rdb,"ws:events",""), service.NewHub(rtCfg), …)`、`NewPushDispatcher(users, blocks, queue.New(rdb), pushstore.New(rdb,""), …)`、`NewDeletionService(...).WithNotify(rooms, pub, notifier)`。Redis ping 失败时仍组装并打印 `warning: redis unavailable, roommates will not be notified`。`delete` 结束前给发布器最多 2 秒发出事件（复用 `pub.Run` 的 ctx，命令结束 cancel）。
- [ ] **Step 6: 验证**：`go test -p 1 ./cmd/tools/modctl/ ./internal/handler/ ./internal/config/` PASS；本机：dev 登录 `x@local` → `task modctl -- find-email X@Local` 找到 → `task modctl -- delete <id>` → `GET /me` 显示 `pending_deletion`；同屋另一个 dev 账号的 WS 收到 `member.leaving`。

### Task 5: Sentry

**Files:**
- Create: `internal/platform/errreport/errreport.go`、`internal/platform/errreport/errreport_test.go`、`internal/platform/buildinfo/buildinfo.go`、`internal/platform/buildinfo/buildinfo_test.go`
- Modify: `internal/config/config.go`、`internal/platform/logger/logger.go`、`internal/middleware/recovery_middleware.go`、`internal/platform/safego/safego.go`、`cmd/api/main.go`、`cmd/worker/main.go`、`go.mod`

**Interfaces:**
- Produces:
  - `buildinfo.Revision() string`：`vcs.revision` 前 12 位，`vcs.modified=true` 时加 `-dirty`，没有则 `"unknown"`。
  - `errreport.Init(dsn, env, release string, transport sentry.Transport) (shutdown func(), err error)`：dsn 为空返回 no-op；`SendDefaultPII:false`；`BeforeSend` 清 `Request`、`User.IPAddress`、`ServerName`。
  - `errreport.Handler(next slog.Handler) slog.Handler`：`Enabled/WithAttrs/WithGroup` 委托；`Handle` 先交给 next，再在 level ≥ ERROR 且 Sentry 已初始化时发事件，事件 extra 只收 `request_id`、`route`、`user_id`（已哈希）、`where`、`error`，其余属性丢弃。
  - `errreport.Panic(v any, where string)`：带堆栈上报；`Recovery` 与 `safego.Do` 调它。
  - `logger.NewHashed` 增加可选包装：`logger.WithWrap(func(slog.Handler) slog.Handler)` 选项，或新函数 `NewHashedWrapped`（选改动小的），保证 `ReplaceAttr` 的哈希先于 Sentry 看到属性。

- [ ] **Step 1: 写失败测试** `TestRevision`（构建信息不可得时 `"unknown"`，用可注入的 `read func() (*debug.BuildInfo, bool)`）。
- [ ] **Step 2: 写失败测试**（假 transport 记录事件）：`TestHandler_ErrorSent`（ERROR 一条 → 1 个事件，extra 里的 `user_id` 等于哈希值、不含原始 id）；`TestHandler_InfoWarnNotSent`；`TestHandler_DropsUnknownAttrs`（`ip`、`nickname`、`body` 属性不出现在事件里）；`TestInit_EmptyDSNNoop`；`TestShutdown_BoundedWhenUnreachable`（transport 的 `Flush` 阻塞 → `shutdown()` 在 2.5 秒内返回，Review Focus 5）；`TestPanic_HasStacktrace`。
- [ ] **Step 3: 实现**，`go get github.com/getsentry/sentry-go@latest`，测试通过。注意：`user_id` 的哈希在 `ReplaceAttr` 里发生，而 `ReplaceAttr` 只作用于 JSON 输出；包装层要自己对 `user_id` 调同一个 hash 函数（把 hash 传进 `Handler`），测试 `TestHandler_ErrorSent` 覆盖这一点。
- [ ] **Step 4: 接线**：配置 `SENTRY_DSN`、`SENTRY_ENVIRONMENT`（空则取 `APP_ENV`）；api 与 worker 启动时 `Init`，`defer shutdown()`；启动日志加 `release`。
- [ ] **Step 5: 验证**：`go test -p 1 ./internal/platform/... ./internal/middleware/ ./internal/config/` PASS；`govulncheck ./...` 无新增问题；不设 DSN 启动 api，行为与之前一致。

### Task 6: 备份与恢复演练脚本

**Files:**
- Create: `scripts/backup.ps1`、`scripts/restore-drill.ps1`、`scripts/lib/pg.ps1`（共用：找 `pg_dump.exe`、解析 `DATABASE_URL`、拒绝受保护库）
- Modify: `Taskfile.yml`（`backup`、`restore-drill`）、`.gitignore`（`backups/`）

**Interfaces:**
- Produces: `task backup -- -Database petbridge -Keep 7` → `backups/<db>-<yyyyMMddTHHmmssZ>.dump`；`task restore-drill -- -Dump <path>`（缺省取最新）→ 恢复到 `petbridge_restore`，打印 `VERSION ok|mismatch`、每表 `table src dst ok|DIFF`、`backup_seconds`、`restore_seconds`、`size_mb`，有差异时退出码 1。

- [ ] **Step 1: 写 `lib/pg.ps1`**：`Get-PgBin`（`C:\Program Files\PostgreSQL\16\bin`，找不到则报错退出）、`Assert-WritableTarget($db)`（`petbridge`、`petbridge_test` 直接 `throw`）。密码通过 `PGPASSWORD` 环境变量传，不放命令行。
- [ ] **Step 2: 写 `backup.ps1`**：`pg_dump -Fc`，计时，删除超过 `-Keep` 份的旧文件（只删匹配 `<db>-*.dump` 的）。
- [ ] **Step 3: 写 `restore-drill.ps1`**：`dropdb --if-exists` + `createdb petbridge_restore -O petbridge`，`pg_restore --no-owner -d`，比较 `goose_db_version` 最大版本与源库，逐表 `count(*)`（表名从 `pg_tables where schemaname='public'` 取）。
- [ ] **Step 4: 自测受保护库**：`task restore-drill -- -Target petbridge` 必须报错且不改动开发库（脚本参数 `-Target` 只为这条自测存在，默认 `petbridge_restore`）。
- [ ] **Step 5: 跑一遍真演练**：先 `task backup`，再 `task restore-drill`，全部 `ok`；记下三个数字，留给 Task 8 写进演练记录。

### Task 7: 压测工具 `loadgen`

**Files:**
- Create: `cmd/tools/loadgen/main.go`、`cmd/tools/loadgen/client.go`（dev 登录、onboarding、入房、WS 拨号）、`cmd/tools/loadgen/stats.go`（延迟直方与分位数）、`cmd/tools/loadgen/stats_test.go`、`cmd/tools/loadgen/scenarios.go`
- Modify: `Taskfile.yml`（`loadgen`）

**Interfaces:**
- Produces: `loadgen ws -users N -hold 2m`、`loadgen room -rooms M -rate 1/s -dur 2m`、`loadgen join -qps Q -dur 1m`、`loadgen ai -users N`；公共参数 `-base http://localhost:8090 -prefix lg`（dev 登录邮箱为 `<prefix>-<i>@load.local`）、`-metrics http://localhost:9090/metrics`（结束时抓一次快照写到输出）。输出：每个场景一段 `ok/err 计数（按状态码与错误码）`、`p50/p95/p99`、开始与结束时 api 的 `go_memstats_heap_inuse_bytes`。
- `stats.Recorder`：`Add(d time.Duration)`、`Quantile(q float64) time.Duration`、并发安全。

- [ ] **Step 1: 写失败测试** `TestRecorder_Quantiles`：1..100ms 各一个 → p50≈50ms、p99≈99ms（容差 1ms）；并发 100 协程各 Add 1000 次后 `Count()==100000`。
- [ ] **Step 2: 实现 `stats.go`**，通过。
- [ ] **Step 3: 实现 client 与四个场景**：`room` 场景里每条信的 `client_msg_id` 带发送时间，接收方从 `message.new` 计算延迟；`join` 场景先由 `-rooms` 个房主生成码池（用现有补码接口与种子），预期的 409 / 429 单独计、不算错误；`ai` 场景对同一批消息连点润色直到看到配额 429。启动时检查 `/readyz`，非 `ok` 就退出。
- [ ] **Step 4: 本机运行前准备**：建 `petbridge_load` 库并迁移；用 `DATABASE_URL` 指向它、`AI_PROVIDER=fake`、`FAKE_AI_LATENCY=800ms`、`DEV_LOGIN_ENABLED=true` 启动 api 与 worker（写进运维手册的“压测”一节，不改 `.env`）。
- [ ] **Step 5: 跑本机目标**：`ws -users 1000 -hold 5m`、`room -rooms 20 -rate 1/s -dur 5m`、`join -qps 50 -dur 1m`、`ai -users 20`；结果（含错误分布与内存首尾值）留给 Task 8。若出现非预期 5xx、内存持续上涨或单个 SQL > 500ms（看 api 日志），按 systematic-debugging 处理后再跑，修复单独列给用户审阅。

### Task 8: 故障演练与运维手册

**Files:**
- Create: `scripts/drill-redis.ps1`、`scripts/drill-db.ps1`、`scripts/drill-budget.ps1`、`docs/ops/runbook.md`、`docs/ops/drills/2026-12-01-local-drill.md`（日期以实际演练日为准）

**Interfaces:**
- Consumes: `task backup` / `task restore-drill`（Task 6）、`loadgen`（Task 7）、`/readyz`、指标端口、`ai:cost:<day>` Redis 键与 `ai_usage_daily` 表。

- [ ] **Step 1: 建 `petbridge_drill`**（迁移 + `task seed` 指向它），api 与 worker 用它启动。
- [ ] **Step 2: `drill-redis.ps1`**：记 `/readyz` → 停 Memurai → 断言 `/readyz` 为 degraded、dev 账号发信 200、对方 `GET` 拉到译文（fake 供应商）→ 启动 Memurai → 30 秒内 `/readyz` 回到 ok。每步打印 `PASS/FAIL`。
- [ ] **Step 3: LLM 失败**（手动 + 记录）：`FAKE_AI_FAIL_RATE=1` 重启 → 译文来自 `fake-secondary`（看指标 `provider` 标签）；再加 `FAKE_AI_SECONDARY_FAIL_RATE=1` → 消息状态 `failed`、恢复后补偿扫描补上；填错 Gemini key 用真实配置各发一条，确认走同一降级。
- [ ] **Step 4: 杀进程**（手动 + 记录）：`ws` 场景挂 50 条连接时 `Stop-Process -Force` api → 重启后 loadgen 重连数、期间发出的消息无丢失（按 `client_msg_id` 对账）；同样杀 worker，确认积压的翻译与推送在重启后处理。
- [ ] **Step 5: `drill-db.ps1`**：`Stop-Service postgresql-x64-16`（需要管理员权限：脚本检测到没有权限就提示用户在管理员 PowerShell 里运行这一条，不自己提权）→ 普通请求 503 `NOT_READY` 且 10 秒内返回、`/healthz` 仍 200 → `Start-Service` → 30 秒内恢复。
- [ ] **Step 6: `drill-budget.ps1`**：把 `ai:cost:<UTC 日期>` 写成 `AI_DAILY_BUDGET_MICROS + 1` → 润色返回降级、翻译照常；写成 `2×预算 + 1` → 新消息不翻译（原文）；删除该键 → 恢复。脚本结束时总是删键。
- [ ] **Step 7: 写演练记录**：六项故障 + 备份恢复（Task 6 数字）+ 本机压测（Task 7 数字），每项“怎么造、预期、实际、结论”；与预期不符的项单独列出，不在本任务里顺手改代码（先给用户看）。
- [ ] **Step 8: 写 `docs/ops/runbook.md`**：启动 / 停止；备份与恢复；六项故障的判断信号（哪个指标、哪条日志）与处置；删除申请处理流程（spec 5.2 的核实步骤、`find-email` → 回信确认 → `delete`、7 天时限）；密钥轮换对邮箱哈希的影响；Sentry 与指标在哪看；Redis 不备份的理由；B8b 待办清单。
- [ ] **Step 9: 清理**：删除 `petbridge_drill`、`petbridge_load`、`petbridge_restore`（脚本或 `dropdb`），确认开发库 `petbridge` 行数与演练前一致。

### Task 9: 文档同步

**Files:**
- Modify: 仓库根六份文档（PRD、前端 TRD、后端 TRD 及三份变更记录），然后复制到 `../PetBridge_frontend`；`README.md`（新 task 命令、`SENTRY_*`、`SUPPORT_EMAIL`）

- [ ] **Step 1: 后端 TRD v1.20**：版本格新增一行（放最上）；第 8 章加 `GET /me/export`、`GET /account/delete`；数据模型加 `auth_identities.email_hash` 与迁移 0010；13 章“区域与数据主体权利”改为已做（导出、网页删除入口），日志脱敏补“邮箱只存哈希，用途仅限删除申请”；14 章 Sentry 改为已接入（DSN 空为关闭）；16 章压测改为 `loadgen`、写明本机演练与 B8b 的分工；17 章 B8 拆 B8a / B8b；18.1 新增第 15 条假设（spec 的【我的决定】摘要）。
- [ ] **Step 2: 前端 TRD v1.18**：设置页“导出我的数据”（下载后交给系统分享 / 保存；下载不完整时提示重试）、挽留页也提供导出、网页删除入口网址写进设置与隐私政策说明、429 `export_hourly` 的提示文案。
- [ ] **Step 3: PRD v1.16**：1.1 版本记录加一行；个人信息保护一行改为导出与网页删除已做；F1.8 补网页删除入口；新增 F1.9 数据导出（P0）。
- [ ] **Step 4: 三份变更记录**各在顶部加 `## V1.x 变更说明`（①②③ 格式，与既有条目一致）。正文新增内容标注 `（v1.20 新增）` 等版本号，不写日期。
- [ ] **Step 5: 同步与核对**：复制六份到 `../PetBridge_frontend`，`md5sum` 两边逐一相等。
- [ ] **Step 6: 全量验证**：`task up` 后 `go build ./... && go vet ./... && go test -p 1 ./...` 全部 PASS；`task smoke` 通过。

### Task 10: 最终审阅

- [ ] **Step 1**：派一个新的审阅者子代理（最强模型）审阅整份工作区 diff 对照 spec 与本计划，重点看 Review Focus 五项与反目标。
- [ ] **Step 2**：按 receiving-code-review 处理意见，重要问题修复并重跑 Task 9 Step 6。
- [ ] **Step 3**：把改动、演练结论与待用户处理事项（运营邮箱、法务确认、Sentry 账号、隐私政策）交给用户审阅；提交方案按语义拆分（迁移与登录哈希 / 导出 / 删除入口与 modctl / Sentry / 脚本与 loadgen / 运维文档与演练记录 / 三份文档），等用户说提交再提交。
