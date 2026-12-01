# 本机演练记录 2026-11-30（B8a）

环境：Windows 11 开发机；PostgreSQL 16（原生服务）；**演练专用** Memurai 在 6380 端口（日常开发用的 6379 没有动）；api 与 worker 用 `go build` 编出的二进制，假 AI（`AI_PROVIDER=fake`，故障演练延迟 300ms，压测延迟 800ms）。演练库 `petbridge_drill`，压测库 `petbridge_load`，恢复库 `petbridge_restore`，三个都在演练结束后删除。代码为 main `598caf6` 加上 B8a 的未提交改动；数据库演练的重跑另含 `db.IsOverload` 的修正（第 4 节）。

处置步骤见 `docs/ops/runbook.md`；本文只记录做了什么、看到了什么。

## 结论一览

| 项目 | 结果 |
| :-- | :-- |
| 备份与恢复 | 通过 |
| 压测：1000 条 WS 保持 5 分钟 | 通过 |
| 压测：20 间满员小屋持续发信 | 通过 |
| 压测：入房 50 QPS | 通过 |
| 压测：润色打到限额 | 通过（见说明） |
| 故障：Redis 停掉 | 通过 |
| 故障：主 LLM 失败、主备都失败 | 通过 |
| 故障：杀 api | 通过 |
| 故障：杀 worker | 通过 |
| 故障：AI 日预算耗尽 | 通过 |
| 故障：数据库停掉 | 通过（第一次未通过：数据库断开时返回 500；修正后重跑通过，见第 4 节） |

只有数据库演练发现了一个代码问题（第 4 节），已经修正并重跑通过。另有两条是测试环境本身的坑，已经写进脚本和运维手册。

## 1. 备份与恢复

`task backup` 后 `task restore-drill`（开发库 `petbridge`，0.09 MB）：

- 备份 12.51 秒，恢复 6.60 秒；库这么小，时间几乎都花在 Windows 上启动 PostgreSQL 工具。
- 迁移版本一致（10），21 张表的行数全部一致，`RESTORE DRILL OK`。
- 自测：`-Target petbridge` 与 `-Target PetBridge_Test` 都被拒绝，开发库与测试库没有被写入。

## 2. 压测（`loadgen`）

api 设 `TRUSTED_PROXIES=127.0.0.1,::1`，每个虚拟用户带自己的 `X-Forwarded-For`。

| 场景 | 参数 | 结果 |
| :-- | :-- | :-- |
| ws | 1000 用户，保持 5 分钟 | 1000 条全部连上，5 分钟内掉线 0；建连 p50 22ms / p95 34ms / p99 50ms |
| room | 20 间满员小屋（100 人），每间每秒一封私信，5 分钟 | 6000 封全部 202；发送 p50 22ms / p95 32ms / p99 53ms；从发出到对方收到 `message.new` p50 15ms / p95 25ms / p99 49ms |
| join | 50 QPS，1 分钟，3000 个新用户各用一个码 | 3000 次全部 200；p50 12ms / p95 16ms / p99 23ms |
| ai | 20 人每人 35 封带润色的信（每 3.1 秒一封） | 700 封全部 202；润色请求被每分钟与每日限额拦下的部分自动降为不润色，发送本身不报错 |

内存（api）：开始时 heap 17 MB、RSS 45 MB；1000 条 WS 时 heap 57 MB、RSS 158 MB；之后的场景里回落到 heap 32–39 MB，连接关闭后 goroutine 回到 15 左右，没有看到持续上涨。

**隔离后补测翻译**：20 间小屋发 2 分钟（2400 封），结束后 20 秒内 2400 封全部翻译完成。

### 测试环境的两个坑（不是代码问题）

1. **`localhost` 走 IPv6**：第一轮 api 只信任 `127.0.0.1`，loadgen 连的 `localhost` 解析成了 `::1`，所有虚拟用户都被当成同一个 IP，WS 连到 60 条就被“每 IP 每分钟 60 次升级”挡住。改成同时信任 `::1`、loadgen 默认连 `127.0.0.1` 后正常。
2. **共用 Redis 时两个 worker 抢任务**：第一轮压测用的是日常的 6379 Memurai，而开发用的 `task run`（api 8090 + worker，连开发库）也在跑，它的 worker 抢走了大约六成翻译任务，在开发库里找不到这些消息就当作完成丢掉了，导致压测库里大量翻译停在 `pending`。所以从这一轮起，压测和演练一律用 6380 的独立 Memurai；演练脚本遇到 6379 会直接拒绝运行。（线上每个环境各有一个 Redis，不会出现这种情况。）

## 3. 故障演练（`petbridge_drill`，6380 Redis）

| 演练 | 怎么造故障 | 看到了什么 |
| :-- | :-- | :-- |
| Redis 停掉（`drill-redis.ps1`） | 结束 6380 上的 Memurai | `/readyz` 变为 `degraded`；发信 202（0.04 秒）；api 在进程内翻译完成；重启 Memurai 后 30 秒内 `/readyz` 回到 `ok`，之后的信又经队列翻译。api 日志：熔断打开、限流与成本计数改用进程内计数、推送入队失败（预期中，这段时间的推送会丢失），然后熔断关闭 |
| 主 LLM 失败 | worker 以 `FAKE_AI_FAIL_RATE=1` 重启 | 翻译成功；指标 `fake-primary` 出错 1 次、`fake-secondary` 成功 1 次 |
| 主备都失败 | 再加 `FAKE_AI_SECONDARY_FAIL_RATE=1` | 发信 202，投递为 `failed`、显示原文；日志 `ai provider failed` ×2、`translation failed` ×1；之后由补偿扫描每 10 分钟重试一次，24 小时内都会重试 |
| 杀 api（`drill-kill.ps1`） | 发 3 封后强制结束 api | 宕机期间发信连接被拒（客户端会重试）；重启后 api 很快就绪；宕机前后共 5 封已接受的信全部送达并完成翻译 |
| 杀 worker（`drill-kill.ps1`） | 发 3 封后强制结束 worker | 宕机期间发信照常 202（入队成功）；worker 重启后 6 封全部翻译完成 |
| AI 日预算耗尽（`drill-budget.ps1`） | 把 `ai:cost:<UTC 日期>` 写到预算 + 1，再写到 2 倍预算 + 1 | 超 1 倍：翻译照常、润色变为 `none`；超 2 倍：信照常送达、翻译为 `failed`；删掉计数后翻译恢复 |

**没做的部分**：用真实 Gemini 配置填错 key 的那一次没有做。那样会向 Google 发出真实请求，而失败处理走的是和假供应商同一条网关路径（以上两项已覆盖）。上线前在 B8b 的预发环境补做。

## 4. 数据库停掉（用户在管理员 PowerShell 里执行）

### 第一次（2026-12-01 凌晨）：未通过

`drill-db.ps1` 停掉 Windows 服务 `postgresql-x64-16`（日常开发用的数据库会一起停）：

| 检查 | 结果 |
| :-- | :-- |
| 停之前 API 就绪 | PASS |
| 请求快速失败并返回 503 `NOT_READY` | **FAIL**：`GET /me` 在 0.0 秒内返回 **500 `INTERNAL`** |
| `/healthz` 仍然响应 | PASS |
| 服务恢复后 30 秒内请求成功 | PASS（连接池自动重连，不用重启 api） |

**原因**：api 日志里这次 500 的错误是 `write failed: ... wsasend: An existing connection was forcibly closed by the remote host`，即连接池里的旧连接被数据库断开。`db.IsOverload`（`internal/platform/db/db.go:37`）只把超时（请求截止、语句超时 57014、锁等待超时 55P03）认作“暂时不可用”，连接断开、连接被拒、PostgreSQL 正在关闭（57P01、57P03 等）都不算，于是 `FailInternal` 返回 500。这是 B6c 就有的行为，不是 B8a 引入的。

**影响**：数据库故障或重启期间，客户端看到的是“出错了”，而不是“服务暂时不可用，请稍后重试”；Sentry 会把每个请求都记成错误。数据本身不受影响，恢复也正常。

**状态**：已修正，见下面的重跑。

### 修正

`db.IsOverload` 改为把数据库连不上也算作“暂时不可用”：拨号被拒（`pgconn.ConnectError`）、连接已关闭（`pgconn.ErrConnClosed`）、pgx 包装的套接字错误（写失败、读到意外 EOF）、SQLSTATE 08 类、57P01 / 57P02 / 57P03、53300（连接数已满）。只认 pgx 自己的包装（带 `SafeToRetry`），Redis、HTTP 等其他客户端的网络错误仍返回 500。先写了失败的测试再改：`TestIsOverload` 的错误表、`TestIsOverload_RefusedDial`（连没有程序监听的端口）、`TestIsOverload_TerminatedConnection`（用 `pg_terminate_backend` 断开连接池里的一条连接，本机复现了第一次的 `wsasend ... forcibly closed`）。全量测试通过。后端 TRD 12.2 与 v1.20 变更记录同步更新。

### 重跑（2026-12-01 14:28）：通过

重新编译 api 与 worker（含修正），重新启动 6380 的 Memurai，同样的命令重跑：

| 检查 | 结果 |
| :-- | :-- |
| 停之前 API 就绪 | PASS |
| 请求快速失败并返回 503 `NOT_READY` | PASS：0.1 秒返回 503 |
| `/healthz` 仍然响应 | PASS |
| 服务恢复后 30 秒内请求成功 | PASS |

脚本输出 `DRILL OK`。api 日志里这次 503 的原因是拨号被拒（`dial tcp [::1]:5432: connectex: No connection could be made ...`），即停库时连接池里没有可用的旧连接，新建连接被拒；第一次遇到的“旧连接被断开”这条路径没有在重跑中出现，由上面的 `TestIsOverload_TerminatedConnection` 覆盖。恢复后开发用的 api（8090）与演练 api（8099）的 `/readyz` 都是 200，不用重启。
