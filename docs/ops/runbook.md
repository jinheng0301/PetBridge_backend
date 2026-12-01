# PetBridge 运维手册（v1.20 新增，B8a）

本手册写给一个人运维的情形：出事时照着做，不用回头翻设计文档。依据是后端 TRD 第 12、13、14、15、16 章与 `docs/superpowers/specs/2026-11-30-b8a-local-launch-gate-design.md`。本机演练的实际结果见 `docs/ops/drills/`。

当前阶段只在本机运行（TRD 15.1）。标“B8b”的项目要等有服务器才能做，最后一节是清单。

---

## 1. 启动与停止（本机）

| 操作 | 命令 |
| :-- | :-- |
| 启动 Redis（Memurai，重启电脑后要手动启动）并检查 PostgreSQL | `task up` |
| 迁移开发库 | `task migrate` |
| 同时启动 api 与 worker | `task run` |
| 探活 | `task smoke`（`/healthz` 与 `/readyz`，以及 dev 登录主路径） |
| 停 Redis | `task down` |

`/readyz` 返回 `ok` 表示一切正常；`degraded` 表示 Redis 不可用、正在走兜底（见 3.1）。

## 2. 备份与恢复

| 操作 | 命令 | 说明 |
| :-- | :-- | :-- |
| 备份 | `task backup -- -Database petbridge -Keep 7` | `pg_dump -Fc` 写到 `backups/`（不进 git），保留最近 7 份 |
| 恢复演练 | `task restore-drill` | 把最新一份恢复到 `petbridge_restore`，比对迁移版本与每张表的行数，有差异退出码为 1 |

- 恢复脚本**拒绝**写入 `petbridge` 和 `petbridge_test`。真要把备份恢复回正式库时，先停 api 和 worker，再手动执行 `pg_restore --clean --no-owner -d <库> <文件>`，执行前务必再备份一次当前状态。
- **Redis 不备份**。里面只有限流计数、AI 缓存、presence、AI 成本计数和 asynq 队列。丢失后：限流计数从零开始（短时间偏宽）；翻译和润色由 worker 的补偿扫描补上；**队列中的推送会丢失**，与 Redis 故障时一样，可以接受；当天的 AI 成本计数会归零，预算保护在当天剩余时间偏宽（`ai_usage_daily` 表里有准确的用量可查）。
- 线上（B8b）：用托管数据库的自动快照和异地副本，并在那里重做一次恢复演练，记录 RTO 与 RPO。

## 3. 故障判断与处置

每项都给出“怎么发现、发生了什么、做什么”。本机演练脚本：`task drill-redis`、`task drill-kill`、`task drill-db`、`task drill-budget`。

**本机演练环境**（演练会停 Redis、改 Redis 里的计数，绝不能用日常开发共用的 6379）：

1. 另起一个 Memurai：`memurai.exe --port 6380 --bind 127.0.0.1 --save "" --appendonly no --dir <另一个数据目录>`。
2. 建库并迁移：`createdb -h localhost -U petbridge -O petbridge petbridge_drill`，再用 `DATABASE_URL` 指向它执行 `go run ./cmd/tools/migrate up`。
3. 编出二进制（`drill-kill` 要用来重启）：`go build -o tmp/api-b8a.exe ./cmd/api`，worker 同理。
4. 在同一个终端里设好环境变量后启动 api 与 worker，演练脚本也在这个终端里运行：`DATABASE_URL=...petbridge_drill...`、`REDIS_URL=redis://127.0.0.1:6380/0`、`AI_PROVIDER=fake`、`FAKE_AI_LATENCY=300ms`、`APP_PORT=8099`、`WORKER_METRICS_ADDR=127.0.0.1:9098`。
5. 演练脚本发现 `REDIS_URL` 是 6379 端口时会直接拒绝运行。
6. 结束后删掉 `petbridge_drill`，停掉 6380 的 Memurai。

**共用 Redis 的坑**：如果日常的 `task run` 也连着同一个 Redis，它的 worker 会抢走压测或演练产生的翻译任务（在开发库里找不到这些消息，就当作完成丢掉），结果看起来像是翻译全卡在 `pending`。所以演练和压测都要用独立的 Redis。

### 3.1 Redis 不可用

- **信号**：`/readyz` 为 `degraded`；日志里有 `redis unavailable, ... use in-process ...`（每 30 秒最多一条）；指标 `petbridge_ratelimit_memory_keys` 上升。
- **发生了什么**：限流、润色配额、预算改用进程内计数（偏严）；WS 事件只由本机推送；新消息由 api 进程内翻译；推送任务入不了队，这段时间的推送会丢失。
- **处置**：恢复 Redis（本机：`task up`）。恢复后 api 向所有连接发 `resync`，worker 的补偿扫描会补上积压的翻译。不需要重启 api。

### 3.2 主 LLM 失败或变慢

- **信号**：指标里 AI 调用按 `provider` 分组，主供应商的错误率上升、备用供应商的调用增多；Sentry 里出现网关错误。
- **发生了什么**：自动切到备用供应商；两个都失败时显示原文、标记“暂无法翻译”，后台 24 小时内自动重试。
- **处置**：确认是不是供应商故障（看它的状态页）或 key 失效（日志里有 401 / 403）。key 失效就更换 `.env` 里的 key 并重启 api 与 worker。供应商长时间故障时，可以先把润色关掉（`AI_POLISH_ENABLED=false`，重启生效），减少调用。

### 3.3 api 进程崩溃

- **信号**：外部探活连续失败（B8b）；客户端大量重连。
- **发生了什么**：WS 连接全部断开，客户端自动重连并重新订阅、拿到快照；presence 由其他节点或下次上线修正；已经落库的消息不会丢。
- **处置**：重启 api。崩溃时的 panic 会进 Sentry（带堆栈）；先看堆栈再决定要不要回滚版本。
- **本机演练**：`task drill-kill -- -Process api-b8a -Exe tmp/api-b8a.exe`。2026-11-30 结果：宕机期间发信连接被拒，重启后之前已接受的信全部送达并翻译完成。

### 3.4 worker 进程崩溃

- **信号**：译文迟迟不到（消息一直是“翻译中”）；队列积压上升。
- **发生了什么**：翻译、润色、推送任务留在队列里；重启后继续处理；超时停住的翻译由补偿扫描捡起；删除与 30 天清理在下一轮（5 分钟内）照常进行。
- **处置**：重启 worker。
- **本机演练**：`task drill-kill -- -Process worker-b8a -Exe tmp/worker-b8a.exe`。2026-11-30 结果：宕机期间发信照常被接受，worker 重启后积压的翻译全部补上。

### 3.5 数据库慢或不可用

- **信号**：普通请求返回 503 `NOT_READY`（8 秒内）；日志里出现大量 `statement timeout` 或连接错误；`/healthz` 仍是 200。
- **发生了什么**：请求快速失败，不会把连接耗尽；数据库恢复后 api 与 worker 自动重连，不需要重启。
- **处置**：本机检查服务 `postgresql-x64-16`。线上先看托管数据库的监控（CPU、连接数、慢查询），必要时扩容或终止长事务。

### 3.6 AI 日预算耗尽

- **信号**：日志里有预算相关告警；润色请求返回降级；超过 2 倍预算后新消息只显示原文。
- **发生了什么**：超过预算先关润色，基础翻译照常；超过 2 倍预算连翻译也停止。UTC 零点自动恢复。
- **处置**：先查是不是被刷（`ai_usage_daily` 按用户排序，找出用量异常的账号，必要时用 `modctl ban`）。确认是正常增长时，再提高 `AI_DAILY_BUDGET_USD` 并重启。

## 4. 账号删除申请（网页入口）

网页 `GET /account/delete` 告诉用户两种方式：在 App 里删除，或用登录用的 Google 邮箱发邮件给运营邮箱（`SUPPORT_EMAIL`）。收到邮件后：

1. **只处理发件地址本身能对上账号的申请**：`task modctl -- find-email <发件地址>`。没有结果就回信说明“请用登录 PetBridge 的 Google 账号邮箱来信”。**不受理代他人申请**，也不接受“我的账号是某某昵称”这类说明。
2. **回信确认**：回复这封邮件，说明删除后会发生什么（3 天反悔期、离开所有小屋、资料抹除、信件 30 天删除），请对方回复“确认删除”。能收到这封回信，就说明对方确实掌握这个邮箱。
3. **收到确认后**执行 `task modctl -- delete <user_id>`（`user_id` 取自第 1 步）。效果与 App 内删除完全相同：进入 3 天反悔期、所有设备登出、同屋收到通知。命令会打印 `delete_after`。如果 Redis 不可用，删除照常生效，但同屋收不到通知，命令会打印警告。
4. 回信告知已受理和 `delete_after` 时间，并说明这段时间内重新登录可以撤销。
5. **时限**：收到确认后 7 天内处理（这是暂定时限，各地法规的要求待法务确认）。

同一个邮箱查到多个账号时，逐个和用户确认要删哪个。被封禁的账号不能自助删除，`delete` 会拒绝；这种情况按封禁处理流程走。

**邮箱哈希**：登录时只保存“经 Google 验证的邮箱”的哈希，密钥由 `JWT_SIGNING_KEY` 派生。**更换 `JWT_SIGNING_KEY` 后，已存的哈希全部对不上**，要等用户再登录一次才会更新。这期间收到的申请可能查不到账号，只能请用户先登录一次，或者在 App 内删除。

## 5. 数据导出

用户在 App 里点“导出我的数据”，调用 `GET /me/export`，每人每小时 3 次。如果用户来信说导出失败：先请他稍后重试（失败多半是超时，文件不会给出半份）。仍然失败时，在 Sentry 里搜 `export failed after the response started`。

## 6. 错误上报与指标

- **Sentry**：设置 `SENTRY_DSN` 后启用，`SENTRY_ENVIRONMENT` 默认取 `APP_ENV`，release 是 git 提交号（工作区有改动时带 `-dirty`），启动日志会打印 `release` 与 `error_reports`。只上报 ERROR 和 panic，并且只带 `request_id`、路由、哈希后的 `user_id`、错误和堆栈；**不带** IP、昵称、正文、邮箱。用户 id 的哈希可以用 `task modctl -- whois <哈希>` 反查。
- **指标**：`API_METRICS_ADDR` / `WORKER_METRICS_ADDR`（Prometheus 格式，不对公网）。常用的有：`petbridge_ws_connections`、`petbridge_ratelimit_memory_keys`、请求按路由和状态码分组、AI 调用按供应商分组、`go_memstats_heap_inuse_bytes`。

## 7. 压测（本机）

1. 建库：`createdb -h localhost -U petbridge -O petbridge petbridge_load`，然后用 `DATABASE_URL` 指向它执行 `go run ./cmd/tools/migrate up`。
2. 用以下环境变量启动 api 与 worker（不要改 `.env`）：`DATABASE_URL=...petbridge_load...`、`REDIS_URL=redis://127.0.0.1:6380/0`（独立 Redis，见第 3 节）、`AI_PROVIDER=fake`、`FAKE_AI_LATENCY=800ms`、`TRUSTED_PROXIES=127.0.0.1,::1`（loadgen 给每个虚拟用户一个 `X-Forwarded-For`，否则单 IP 的限流会先触发；`localhost` 在 Windows 上可能走 IPv6 的 `::1`，两个都要信任，`-base` 也写 `127.0.0.1`）、`API_METRICS_ADDR=127.0.0.1:9099`。
3. 用同样的 `DATABASE_URL` 运行：`task loadgen -- ws -base http://127.0.0.1:8099 -metrics http://127.0.0.1:9099/metrics -users 1000 -hold 5m`。另外三个场景分别是 `room -rooms 20 -rate 1s -dur 5m`、`join -qps 50 -dur 1m`、`ai -users 20`。
4. 跑完删库：`dropdb -h localhost -U petbridge petbridge_load`。

loadgen 只肯往名字以 `_load` 结尾的库里写数据。

## 8. B8b 待办（有服务器后、公开上线前）

- 真实规模压测（5 万 WS、验证码 500 QPS），用于确定单节点上限，并据此调整 B6c 的并发常量。
- 外部探活（`/healthz`、`/readyz`）：连续 3 次失败通知手机。
- 告警：5xx > 1% 持续 5 分钟；队列积压 > 1000；AI 成功率 < 90%；Sentry 出现新错误类型即时通知。
- Grafana 看板一页：流量、AI 成本、裂变漏斗。
- 托管数据库的自动备份与异地副本，并在线上做一次恢复演练，记录 RTO 与 RPO。
- 灰度发布流程（先放一小部分用户、观察指标、再放量）。
- Sentry 账号与 DSN；运营邮箱 `SUPPORT_EMAIL`；隐私政策写明邮箱哈希、IP 日志 30 天和数据导出。
- 法务确认：删除与导出的处理时限和格式是否满足 APPI、PIPA、台湾个资法的要求。
