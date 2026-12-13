# PetBridge Backend

跨国 MBTI 情感 AI 电子宠物的后端服务（Go 模块化单体）。设计见仓库根目录的 PRD 与后端 TRD。

## 本地依赖

- Go（以 `go.mod` 为准）
- PostgreSQL 16（库 `petbridge`、`petbridge_test`，用户/密码 `petbridge`）
- Redis 兼容服务（本机为 Memurai，手动启动）
- [go-task](https://taskfile.dev)：`go install github.com/go-task/task/v3/cmd/task@latest`

## 首次启动

```powershell
copy .env.example .env    # 本地配置；.env 不进仓库。端口默认 8090，可改 APP_PORT
# 生成 JWT 密钥（必填，所有环境 >=32 位；示例文件里没有值，不填不能启动），把输出填进 .env 的 JWT_SIGNING_KEY=
$b = New-Object byte[] 48; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); [Convert]::ToBase64String($b)
task up                   # 启动 Redis，并检查 PostgreSQL 服务
task migrate              # 建表
task dev                  # 启动 API
task smoke                # 另开终端：检查 /healthz 与 /readyz
```

Redis 不是系统服务，**重启电脑后需要重新执行 `task up`**。

## 常用命令

| 命令 | 作用 |
| :-- | :-- |
| `task run` | 同时启动 api 和 worker，日志带 `[api]` / `[worker]` 前缀，Ctrl+C 一起停止（先 `task up`） |
| `task test` | 单元测试（不需要外部服务） |
| `task test-int` | 全部测试（需要 PostgreSQL 与 Redis） |
| `task lint` | `go vet` |
| `task down` | 停掉 Redis |
| `task modctl -- whois <哈希>` | 由日志里的 `user_id` 哈希反查用户 |
| `task modctl -- find-email <邮箱>` / `delete <user_id>` | 处理网页删除申请：按登录邮箱找账号、替他发起删除（流程见 `docs/ops/runbook.md` 第 4 节） |
| `task backup` / `task restore-drill` | 备份开发库到 `backups/`；把最新备份恢复到 `petbridge_restore` 并逐表核对 |
| `task drill-redis` / `drill-db` / `drill-budget` | 本机故障演练（api 要用 `petbridge_drill` 库与假 AI，见运维手册第 3 节） |
| `task loadgen -- ws …` | 压测工具，只写名字以 `_load` 结尾的库（见运维手册第 7 节） |

出事时先看 `docs/ops/runbook.md`（运维手册），演练记录在 `docs/ops/drills/`。

## 推送与真机联调（B7a）

- 推送由 worker 发出：另开终端运行 `task worker`。没配 `FCM_CREDENTIALS_FILE` 时只打日志（`push not sent: fcm not configured`）。
- 要在手机上看到真通知（安卓）：
  1. 在 Firebase 控制台新建项目，添加 Android 应用（包名与 Flutter 工程一致），把 `google-services.json` 交给前端。
  2. 项目设置 → 服务账号 → 生成新的私钥，把 JSON 文件放在**仓库外**。
  3. `.env` 里填 `FCM_CREDENTIALS_FILE=<该文件的完整路径>`，重启 worker。
- 手机与电脑连同一个 Wi-Fi：`.env` 设 `APP_HOST=0.0.0.0`，Windows 防火墙放行 8090，前端 base URL 用电脑的局域网 IP。
- iPhone 还需要 Apple 开发者账号的 APNs 密钥，目前不处理。

## 部署必填（非 local）

- `TRUSTED_PROXIES`：反向代理的 IP 或 CIDR，直接对外写 `none`。漏填拒绝启动。
- `DATABASE_URL` 用 `postgres://…?sslmode=verify-full`；`REDIS_URL` 用 `rediss://`，只有内网明文时才设 `REDIS_ALLOW_PLAINTEXT=true`。
- `API_METRICS_ADDR`、`WORKER_METRICS_ADDR`：Prometheus 指标端口，**不要对公网开放**，空为关闭。
- `SENTRY_DSN`：错误上报，空为关闭；`SENTRY_ENVIRONMENT` 默认取 `APP_ENV`。`SUPPORT_EMAIL`：网页删除入口 `/account/delete` 上显示的运营邮箱。
- CI 用 `govulncheck` 扫描已知漏洞，扫出即失败。Go 不低于 1.26.12（`go.mod`），本机较旧的 Go 会自动下载该版本。

## 探活

- `GET /healthz`：进程存活。
- `GET /readyz`：PostgreSQL 不可用返回 503；仅 Redis 不可用返回 200 且 `status` 为 `degraded`。
