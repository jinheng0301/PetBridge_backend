# 后端技术设计文档（TRD）：PetBridge

| 项目 | 内容 |
| :-- | :-- |
| 版本 | v1.35（草案，待自评审）<br>• v1.35 较 v1.34：账号最终删除时不再删除屏蔽关系，两个方向都保留（原来会删掉，被屏蔽的人删号后，他的通知、回复、表情和通知中心条目会重新出现在屏蔽者那里）（7.10）；表情只在楼主仍坐在这间屋时才写入楼主的通知中心（原来已退出的楼主也会收到，点进去却打不开）（7.12）；无迁移、无接口改动、无新错误码，PRD 与前端 TRD 不变。<br>• v1.34 较 v1.33：只更新对应文档版本（PRD v1.26、前端 TRD v1.32：首页退出确认框，纯前端）；后端代码、接口、迁移都不变。<br>• v1.33 较 v1.32：表情计数 `GET /rooms/{id}/reactions` 只返回本屋未撤回的顶层通知，别屋消息、回复、已撤回通知的 id 一律不返回（原来只查调用者在不在这间屋，被移出别屋的成员还能凭旧消息 id 读那间屋的表情数）（7.12）；无迁移、无新错误码，接口形状不变，PRD 与前端 TRD 不变。<br>• v1.32 较 v1.31：`JWT_SIGNING_KEY` 在任何环境都必须不少于 32 位，否则拒绝启动（原来只查非 local）；`.env.example` 不再带示例密钥（原示例值公开在仓库里，又被当成本机实际密钥经 ngrok 对外，任何人都能伪造 access token），README 写明生成方法；本机密钥已轮换（15.4、15.5）；Go 升到 1.26.12、`golang.org/x/net` 升到 0.64.0，修复 5 个标准库已知漏洞；修好两处 gofmt 对齐（CI 从 12-11 起因此失败，后面的测试与漏洞扫描都没执行）；无迁移、无接口改动、无新错误码，PRD 与前端 TRD 不变。<br>• v1.31 较 v1.30：AI 单次调用超时放宽为基础翻译 8 秒、润色 10 秒（原 3 秒、6 秒；Gemini 免费层常要 2–5 秒，SDK 把截止时间以 `x-server-timeout` 头带给 Gemini，来不及就回 504，好好的调用被判失败）；供应商失败按 HTTP 状态分类：429 `rate_limited`、503 / 529 `overloaded`（新）、504 `timeout`，`ai provider failed` 日志带 `op` 和供应商原始错误（10.2）；无迁移、无接口改动、无新错误码，PRD 与前端 TRD 不变。<br>• v1.30 较 v1.29：开发登录只回应本机直连：`POST /auth/login/dev` 前加 `directLocalOnly`，TCP 对端必须是回环地址（`127.0.0.1` / `::1`）且请求不带 `X-Forwarded-For`、`X-Forwarded-Host`、`X-Forwarded-Proto`、`Forwarded`、`X-Real-IP`，否则 404（与路由未注册相同）；内测期间 `DEV_LOGIN_ENABLED` 改回 true，模拟器与经 ngrok 的真机可同时使用（15.5）；无迁移、无接口改动、无新错误码；对齐 PRD v1.25 与前端 TRD v1.31。<br>• v1.29 较 v1.28：内测期间后端留在本机、经 ngrok 对外（15.5）：`APP_ENV` 仍为 `local`、`DEV_LOGIN_ENABLED=false`、`APP_HOST` 保持 `127.0.0.1`、`TRUSTED_PROXIES=127.0.0.1,::1`；测试期间不调高 `MIN_APP_VERSION`；不改代码、不改接口；对齐 PRD v1.24 与前端 TRD v1.30。<br>• v1.28 较 v1.27：小屋通知的回复与表情、通知中心（7.12）：回复是带 `parent_id` 的小屋消息，只翻译不润色，每人每间小屋每天 30 条（`reply_daily`），只推送楼主（新推送 kind `notice_reply`）；固定 6 个表情（`notice_reactions`）；通知中心 `inbox_items` 在推送限流之前写入、逐条已读、30 天清理；迁移 0012；新接口 `GET /rooms/{id}/messages/{mid}/replies`、表情三个、`/inbox` 四个；新 WS 事件 `notice.reaction`、`inbox.new`；新错误码 404 `MESSAGE_NOT_FOUND`；OpenAPI 0.11.0；`MessageView.parent_id` 在契约里是可选字段；api 与 worker 启动时检查迁移版本，数据库落后就拒绝启动；对齐 PRD v1.23 与前端 TRD v1.29。<br>• v1.27 较 v1.26：REST 版本检查中间件落地：`/api/v1` 的 REST 请求带 `X-App-Version`，低于 `MIN_APP_VERSION` 返回 HTTP 426 `UPGRADE_REQUIRED`；没带或读不懂的放行，WS 仍由 hello 判断（前端 F6）。<br>• v1.26 较 v1.25：前端 F5b 接上 Android 桌面 Widget（快照、`widget.refresh`、`widget_installed`）；7.7 补一句：关掉推送的设备登记 `push_token: ""`，因此也收不到 `widget.refresh`（用户认可，不改代码）；无迁移、无接口改动、无新错误码；对齐 PRD v1.21 与前端 TRD v1.26。<br>• v1.25 较 v1.24：后端计划全部完成后，按代码重新核对全文的“骨架”章节并改写：第 3 章技术选型（没有引入 `sqlc`、`koanf`、`oapi-codegen`、asynq Scheduler、对象存储）、4.1 架构图、4.2 工具清单、4.3 分层、4.4 路由与中间件链（onboarding 由 service 检查，426 版本检查还没做）、第 5 章目录结构整段重写、6.1 补漏写的列与索引（`refresh_tokens` 令牌族等）、`app_config` 标为“建了未启用”、第 11 章 Redis 键、12.1 补几行限流、12.2 降级开关改为环境变量、15.4–15.6 配置与本地环境（不用 Docker / MinIO，命令改为 `Taskfile.yml`）、16 章契约测试；新增 18.1 第 18 条；无迁移、无接口改动、无新错误码；对齐 PRD v1.20 与前端 TRD v1.25。<br>• v1.24 较 v1.23：消息语言识别（新包 `pkg/lang`，按文字种类判断 `src_lang`，翻译提示词把源语言当提示、`PromptVersion` 升为 `t3`）；新增 `PATCH /me` 修改母语（`NATIVE_LANG_CHANGE_DAYS` 默认 30 天，新错误码 409 `NATIVE_LANG_COOLDOWN`，`Profile` 新增 `native_lang_next_change_at`，迁移 0011）；18.3 删去“修改母语”；对齐 PRD v1.19 与前端 TRD v1.24。<br>• v1.23 较 v1.22：前端 F4b 接上举报屏蔽、删号与撤销、share-card；18.3 演进路线新增两条：修改母语的接口、网页运营后台需要的管理员接口与管理员登录；无迁移、无接口改动；对齐 PRD v1.18 与前端 TRD v1.21。<br>• v1.22 较 v1.21：验证码是真的、只是被别人先用掉或已作废（满员、解散），返回的仍是 `CODE_INVALID`，但不再计入输错冷却与 IP 输错上限（抢输了不是猜错）；指标 `petbridge_join_total` 新增 `result="taken"`；对齐 PRD v1.17；无迁移、无新错误码，前端不用改。<br>• v1.21 较 v1.20：B8a 之后补一轮加固，把 B6c 的规则用到 B7a–B8a 的新接口：`DELETE /me` 与 `POST /me/restore` 每用户每小时合计 5 次；全站同时最多 3 个数据导出，满了立即 503；每个账号最多保留 10 台设备；worker 的日志同样哈希用户 id、送 Sentry；CI 加 gofmt 检查；本机竞态检测全量通过；无迁移、无新错误码；PRD 不变（仍对齐 v1.16）。<br>• v1.20 较 v1.19：B8 拆为 B8a（本机能做完的上线门槛，已完成）与 B8b（有服务器后、公开上线前）；B8a 落地：数据导出 `GET /me/export`（当场生成 JSON 文件、反悔期内也可用、每人每小时 3 次）、网页删除入口 `GET /account/delete` 与运营命令 `modctl find-email` / `modctl delete`（迁移 0010：`auth_identities.email_hash` 存经验证邮箱的哈希）、Sentry 接入（没配 DSN 不工作，只送白名单字段）、备份与恢复演练脚本、压测工具 `loadgen`（取代 k6）、本机故障演练与运维手册 `docs/ops/runbook.md`；对齐 PRD v1.16。<br>• v1.19 较 v1.18：B7b 合规落地：`DELETE /me` 进入 3 天反悔期（迁移 0009：`users.status` 新增 `pending_deletion`、新列 `delete_after`），期内只能看资料、撤销（`POST /me/restore`）、刷新与登出，其余返回 403 `ACCOUNT_PENDING_DELETION`；同屋收到“申请注销 / 回心转意”推送与 WS `member.leaving`，成员信息带 `leaving_at`；系统每天替期内账号打卡；满 3 天离开所有小屋、解散并关闭自己的小屋、抹掉资料与登录身份；消息与已复核的审核记录满 30 天整行删除，未处理举报指向的消息与未复核记录留到处理完；worker 每 5 分钟一轮清理；对齐 PRD v1.15。<br>• v1.18 较 v1.17：B7a 触达落地：设备登记 `PUT /devices/current`（迁移 0008，登出清这台设备的 token）、FCM HTTP v1 真推送（没配凭据只打日志）、推送规则（在线不推、同屋 5 分钟合并、夜间丢弃、每天 10 条、屏蔽过滤、打卡提醒）、Widget 静默刷新与 `GET /widget/snapshot`、`GET /codes/{code}/share-card`、新错误码 `CODE_NOT_FOUND`；B7 拆为 B7a / B7b，已读继续延后；对齐 PRD v1.14。<br>• v1.17 较 v1.16：B6c 稳定性与安全加固落地：可信代理、全局与单 IP 并发上限、请求与数据库时限、Redis 熔断、限流计数有上限、登录与入房限流规则调整、日志带 IP 与哈希后的用户 id、指标端口、连接强制校验证书；B8 列为公开上线的硬门槛；无迁移、无新错误码；对齐 PRD v1.13。<br>• v1.16 较 v1.15：为前端 F3 聊天补三项小改动：拉消息可按 `scope=room` 或 `peer_id` 筛选，小屋通知（`scope=room`）每人每间小屋每天 10 条（429 `RATE_LIMITED`，`details.reason = "notice_daily"`），`MessageView.delivery` 的可空对象契约写法；`scope=room` 的产品含义改为小屋通知，真正的群聊列入第二版；对齐 PRD v1.12。<br>• v1.15 较 v1.14：B6b 打卡与装扮落地：按小屋打卡、全员奖励（24 小时窗口、用掉打卡记录）、12 件装扮按能量解锁，迁移 0007，快照新增能量 / 装扮 / 打卡状态，新 WS 事件 `checkin.updated` 与 `decor.unlocked`（不带 seq），`LocalDayBounds` 修正没有零点的日期。<br>• v1.14 较 v1.13：B6a 内容审核、举报与屏蔽落地：本地五语种词库 + 模型 `risk` 两层审核（发送前拦截 422 `CONTENT_BLOCKED`，译文高危只隐藏该语言组或整条撤回，润色高危回退基础译文），审核记录表 `mod_flags` 与运营 CLI `modctl`，屏蔽（双向不投递、对方无感知）与举报接口，新 WS 事件 `message.removed` 与关闭码 4403，翻译 / 润色缓存改存 JSON 并带上 `risk`，B6 拆为 B6a / B6b。<br>• v1.13 较 v1.12：对齐 PRD v1.9 与前端 TRD v1.11：演进路线（18.3）补一句第二版宠物养成，接口与数据模型不变。<br>• v1.12 较 v1.11：B5b 润色与成本落地：重放在扣配额前判定，接收方按钮先认领再扣配额，网关缓存先于预算检查，润色校验的长度下限与数字规范化细则，`ai_usage_daily` 按用户记账，新增评测工具 `polisheval`。<br>• v1.11 较 v1.10：B5a 总审阅后修正：付费 Gemini 按配置的价格计入成本，production 缺价格拒绝启动；asynq 共用应用的 Redis 客户端，入队最多等 1 秒。<br>• v1.10 较 v1.9：配合前端 F1，`GET /rooms/mine` 的自己小屋增加 `regen_remaining_today`（今日剩余补码次数）。<br>• v1.9 较 v1.8：B5 消息与 AI 网关设计定稿：落库即推原文卡片、译文与润色另发事件，断线后从数据库补消息，Gemini 主力 + Claude 备用，不接机翻，翻译失败自动重试，每日预算与翻译硬上限，B5 拆为 B5a / B5b。<br>• v1.8 较 v1.7：refresh token 轮换加 60 秒重试宽限，Google 公钥拉取失败返回 503，`ROOM_CAPACITY` 生效，presence 补发进程崩溃后的离线。<br>• v1.7 较 v1.6：新增 10.3 MBTI 语气重构逻辑，润色只按接收方 MBTI 调整，失败回退基础译文。<br>• v1.6 较 v1.5：F0 联调后修正契约中可空枚举的写法，补充本机集成测试须串行运行。<br>• v1.5 较 v1.4：B4 安全审查后加固 WebSocket：连接在 access token 到期时关闭（4401），连接与订阅限流。<br>• v1.4 较 v1.3：B4 WebSocket 协议定稿，断线恢复改为每次订阅下发快照，presence 只有在线 / 离线，Redis 故障时本机兜底推送。<br>• v1.3 较 v1.2：对齐 PRD v1.5 与前端 TRD v1.3，Google 登录接入真实校验，Apple 登录延后，本地端口统一为 8090。<br>• v1.2 较 v1.1：对齐 PRD v1.4，新增房主管理，修正消息表分区方案，补充本地运行说明。 |
| 对应 PRD | 《跨国 MBTI 情感 AI 电子宠物 PRD v1.26》 |
| 配套文档 | 《前端 TRD（Flutter）v1.32》：WebSocket 协议、API 调用方式以本文第 8、9 章为准 |
| 语言 / 运行时 | Go 1.26（以 `go.mod` 为准；v1.32 起不低于 1.26.12，修复 1.26.11 标准库的 5 个已知漏洞；v1.17 曾升到 1.26.11） |
| 开发模式 | **单人全栈开发**，所有选型以“一个人能长期维护”为第一约束 |
| 目标区域 | 日本东京区域起步（覆盖 JP / KR / TW 延迟；中国大陆暂不首发） |

> **变更记录**：每个版本的变更说明见同目录《后端技术设计文档（TRD）变更记录》，新版本在最上面。
>
> 标记【假设】的是 PRD 没写清、由本文做出的设计决定，汇总在第 18 章。

---

## 1. 设计前提与原则

### 1.1 五条原则

1. **模块化单体，不做微服务。** 一个人维护多服务意味着多套部署、多套日志、多套联调。只在“扩容特征完全不同”的地方拆进程：API/WebSocket 一个进程，AI 与定时任务（worker）另一个进程，二者同一代码库、同一镜像、不同启动参数。
2. **正确性靠数据库事务，不靠分布式技巧。** 验证码占位、房间满员这类强一致逻辑，用 PostgreSQL 行锁和条件更新解决，不引入分布式锁。
3. **托管优先。** 数据库、Redis、对象存储、推送、TLS 证书能托管就托管，把时间花在业务上。
4. **先单节点，但接口预留。** WebSocket 事件分发抽象成“发布/订阅”接口，MVP 用 Redis Pub/Sub，将来加节点不改业务代码。
5. **AI 一律可降级。** 任何一次模型调用失败，用户都必须仍然收到消息（至少是原文，v1.9 起不接机翻）。

### 1.2 对“大厂高并发方案”的取舍

| 手段 | 本项目做法 | 原因 |
| :-- | :-- | :-- |
| 微服务拆分 | 不做，模块化单体 + 独立 worker | 单人维护成本过高 |
| K8s + 自动扩缩容 | MVP 不上，用 Docker Compose；灰度后再评估托管容器服务 | 3–5 万在线一台 4C8G 可承载，K8s 的运维成本不划算 |
| 分库分表 | 不做；消息表 MVP 也**不分区**，靠 30 天清理任务（整行删除，v1.19）控制体积 | 峰值写入约 200 QPS，单库远未到瓶颈；且分区表要求唯一键包含分区键，会破坏消息幂等约束 |
| 限流 / 熔断 / 降级 | **第一天就做** | 真正会出事的是 LLM 调用与验证码刷量，见第 12 章 |
| 读写分离、多级缓存 | 灰度后按监控数据再决定 | 没有数据就不优化 |

---

## 2. 容量与性能目标

以下为估算【假设】，上线前用灰度数据校准。

| 指标 | 估算 / 目标 |
| :-- | :-- |
| DAU | 5–10 万 |
| 同时在线 | 约 3–5 万（每人 1 条 WebSocket） |
| 日消息量 | 约 200 万（人均 20 条） |
| 消息写入峰值 | 约 200 QPS（峰值系数 8） |
| AI 调用峰值 | 约 55 QPS（按 30% 消息需要调用模型，其余走短语模板与缓存） |
| 验证码校验峰值 | ≥ 500 QPS（社交平台集中传播时） |
| 接口延迟 | 普通 REST P95 ≤ 200ms |
| 消息送达（不含润色） | P95 ≤ 1.5s |
| 小屋状态同步 | P95 ≤ 300ms（PRD 指标） |
| 润色 | P95 ≤ 5s，超 8s 自动降级 |
| 可用性 | 月可用性 ≥ 99.9% 为目标，单节点阶段按 99.5% 预期并接受 |

---

## 3. 技术选型

| 层 | 选型 | 理由 / 备注 |
| :-- | :-- | :-- |
| 语言 | Go 1.26（以 `go.mod` 为准） | 协程适合长连接与并发 IO |
| Web 框架 | Gin | 生态成熟，资料多，单人上手快 |
| WebSocket | `coder/websocket` | 维护活跃，API 简洁，原生支持 context |
| 数据库 | **PostgreSQL 16** | JSONB、行级锁、`FOR UPDATE SKIP LOCKED` 一套搞定 |
| 数据访问 | `pgx`，SQL 手写在 repository 里 | v1.25：原计划的 `sqlc` 没有引入（B2、B3 设计时决定：查询量不大，手写更直接），以后查询多到难管理再评估 |
| 迁移 | `goose` | 纯 SQL 迁移，简单可靠；迁移文件用 `go:embed` 打进二进制（`db/migrations/embed.go`），由 `cmd/tools/migrate` 执行 |
| 缓存 / 限流 / 在线状态 | Redis 7（`go-redis`） | 缓存、固定窗口计数限流、presence、Pub/Sub（v1.25：原写“令牌桶”，实际一直是固定窗口计数） |
| 异步任务 | `asynq`（基于 Redis） | 重试、延迟、优先级队列，省去自己搭 Kafka；队列 `translate` / `push` / `polish` / `default`，权重 6 / 4 / 3 / 1 |
| 定时任务 | worker 进程内的两个循环（v1.25：没有用 asynq 的 Scheduler） | 补偿扫描每 60 秒（`task.RunSweeper`）；清理每 5 分钟（`task.RunCleanup`：自动打卡、到期删号、消息清理、审核记录清理）。只跑一个 worker 时足够；加第二个 worker 前要先确认两个 worker 同时跑这些循环不会出问题 |
| 熔断 | `sony/gobreaker` | 给每个 AI 供应商单独一个熔断器 |
| LLM 供应商（v1.9） | 主：Google Gemini（`google.golang.org/genai`）；备用：Anthropic Claude（`github.com/anthropics/anthropic-sdk-go/v2`） | 都用官方 Go SDK；开发期 Gemini 用免费层，有真实用户前须换付费层或让 Claude 当主力（见 10.2）；MVP 不接机器翻译兜底 |
| 鉴权 | `golang-jwt/jwt/v5` + Apple / Google ID Token 校验 | 见第 13 章 |
| 推送 | FCM HTTP v1（iOS 通过 FCM 转 APNs） | 一个入口覆盖双端；中国大陆厂商推送通道暂不做 |
| 配置 | 环境变量，`os.Getenv` 读取；local 时用 `godotenv` 读 `.env`（不覆盖已有变量） | 12-factor，密钥不进仓库。v1.25：原计划的 `koanf` 没有用，B1 实现时直接用标准库（变量都是扁平字符串，不需要多来源合并），当时没有记录，这次补记；启动自检照 15.4 实现 |
| 日志 | 标准库 `log/slog`（JSON） | 零依赖，够用 |
| 指标 / 追踪 | Prometheus metrics（`prometheus/client_golang`） | 先指标；OpenTelemetry 追踪没有接，等多节点后再说 |
| 错误上报 | Sentry（`sentry-go`） | 免费额度足够 MVP；没配 DSN 不工作 |
| 对象存储 | 暂不使用（v1.25） | 分享海报由客户端渲染，宠物与装扮由客户端代码绘制；原写的 S3 + CDN 到真正需要时再接 |
| 接口契约 | OpenAPI 3（`api/openapi.yaml`），手写维护 | **前后端都是你一个人写**，契约是对接的唯一依据。v1.25：后端没有用 `oapi-codegen` 生成桩代码，改为契约测试（`internal/server/contract_test.go`，用 `kin-openapi` 加载契约：契约本身合法、真实路由与契约里的接口一一对应、每个接口都声明了错误外壳；响应字段不逐一比对，靠各 handler 的测试）；前端用 `swagger_parser` 生成客户端（前端 TRD v1.3） |
| 部署 | Docker + Docker Compose + Caddy（自动 HTTPS，原生支持 WebSocket） | 计划，B8b 才做；现在只在本机运行，见第 15 章 |

**刻意不选**：Kafka（量级不需要，asynq 足够）、gRPC（对外是移动端，REST + WS 更省事）、Elasticsearch（没有搜索需求）、自建 K8s。

---

## 4. 总体架构

### 4.1 系统总览

```mermaid
flowchart TB
    subgraph Clients["客户端"]
        AppRest["Flutter App\nREST / HTTPS"]
        AppWs["Flutter App\nWebSocket / WSS"]
    end

    Caddy["Caddy\nTLS 终止 · 反向代理 · WS Upgrade 透传"]

    subgraph ApiProc["api 进程（cmd/api）"]
        direction TB
        MW["Middleware 层\n请求ID · 访问日志 · 指标 · Recovery · 写时限\n并发上限 · 请求时限 · 鉴权 · 限流"]
        Handler["Handler 层\nREST 接口 + ws_handler（HTTP→WS 升级）\n+ /account/delete 静态页"]
        Service["Service 层\nauth · user · join · room · manage · code · chat · translation\ncheckin · block · report · moderation · deletion · export\ndevice · widget · push_dispatcher · hub · presence · realtime"]
        Repo["Repository 层\n（pgx 手写 SQL，唯一访问 PostgreSQL 的地方）"]
        Hub["WS Hub（hub_service）\n本机连接池 · 订阅 ws:events 后只推本机连接"]
    end

    subgraph WorkerProc["worker 进程（cmd/worker）"]
        direction TB
        Tasks["Task 层\nasynq 消费者：translate · polish · push\n进程内循环：补偿扫描（60 秒）· 清理（5 分钟）"]
        WService["Service 层（与 api 同一份代码）\nai_gateway · translation · polish · push_service\nmoderation · deletion · retention"]
        WRepo["Repository 层"]
    end

    subgraph Storage["存储"]
        PG[("PostgreSQL 16\n业务数据 · messages · 行锁事务")]
        Redis[("Redis 7\n缓存 · 限流 · presence\nPub/Sub · asynq 队列")]
    end

    subgraph External["外部依赖"]
        LLM["LLM 供应商\nGemini（主）/ Claude（备用）"]
        FCM["FCM（iOS 经 APNs）"]
        IDP["Google ID Token 校验\n（Apple 延后）"]
        Sentry["Sentry\n（配了 DSN 才上报）"]
    end

    AppRest --> Caddy
    AppWs --> Caddy
    Caddy --> MW
    MW --> Handler
    Handler --> Service
    Service --> Repo
    Repo --> PG
    Service -->|"限流/缓存/presence"| Redis
    Service -->|"enqueue 翻译/推送任务"| Redis
    Service -->|"Publish 事件 → ws:events"| Redis
    Redis -->|"Subscribe ws:events"| Hub
    Hub -->|"推送给本机连接"| AppWs
    Handler --> Hub
    Service -->|"登录校验"| IDP

    Redis -->|"dequeue"| Tasks
    Tasks --> WService
    WService --> WRepo --> PG
    WService -->|"缓存/配额/熔断状态"| Redis
    WService -->|"message.translated 等事件 publish"| Redis
    WService --> LLM
    WService --> FCM
    Service -.->|"Redis 不可用时本进程内翻译（v1.9）"| LLM
    ApiProc -.->|"ERROR 日志 · panic"| Sentry
    WorkerProc -.->|"ERROR 日志 · panic"| Sentry
```

v1.25：图里去掉了没有接入的“内容审核 API”和“S3 兼容存储”，Redis 里去掉了 v1.9 已删的 Stream；中间件换成实际的链（见 4.4），Service 列表按现有文件补齐。

**读图要点：**

- **api 与 worker 是同一代码库、同一镜像、不同启动参数**（`cmd/api` / `cmd/worker`），Service、Repository、Model 三层完全共用，只有入口层不同：api 的入口是 Handler，worker 的入口是 Task。
- **api 进程正常情况下不调用 AI / 推送供应商**：发消息的同步段只做校验、审核、幂等落库、推送原文卡片，然后把 `translate:{message_id}` 入队即返回，慢操作与外部调用都在 worker（对应原则 5「AI 一律可降级」）。唯一例外（v1.9）：Redis 不可用、无法入队时，api 在本进程内有上限地直接翻译（见 7.4）。
- **事件走 Redis，不走进程内通信**：业务代码只调 `Publisher.Publish(event)`，事件写入 Redis 频道 `ws:events`，每个 api 节点订阅后只推给本机连接。worker 发布的 `message.translated`、`message.polished` 同样走这条路，所以 api 与 worker 之间没有任何直连。
- **强一致逻辑只靠 PostgreSQL 事务**：验证码入房、房间满员等在 Repository 层的事务里用行锁解决，不引入分布式锁（原则 2）。

### 4.2 进程职责

| 进程 | 入口 | 职责 | 扩容方式 |
| :-- | :-- | :-- | :-- |
| api | `cmd/api` | REST、WebSocket 长连接、事件分发、同步校验与落库 | 加节点；因事件走 Redis Pub/Sub，节点之间无状态依赖 |
| worker | `cmd/worker` | AI 翻译/润色、推送、补偿扫描（每 60 秒）、清理循环（每 5 分钟：删除反悔期内自动打卡、到期删号、消息与审核记录 30 天清理） | 调大 asynq 并发数或加节点，与 api 独立伸缩（加节点前见第 3 章“定时任务”一行） |
| tools | `cmd/tools/*` | 手动运行的命令行工具，不参与线上常规请求（v1.25 按实际补齐）：`migrate`（`up` / `down` / `status`）、`seed`（本地测试数据，只能 `APP_ENV=local`）、`modctl`（运营：审核记录、举报、封禁与解封、`whois`、`find-email`、`delete`）、`polisheval`（润色评测）、`loadgen`（压测）、`genhanzi`（生成 `pkg/lang` 的简繁字表，只能在 Windows 上跑）。原写的 `seedcodes`、`backfill` 没有做；**线上生成零号种子码的工具还没有**，`seed` 只能在本地用，上线前要补（B8b） | 不扩容，手动运行 |

### 4.3 分层架构与依赖方向

```mermaid
flowchart LR
    Entry["入口层\ncmd/api · cmd/worker\n（装配用 internal/bootstrap、internal/server）"]
    MW["middleware\n鉴权 · 限流 · 并发与时限"]
    H["handler\nREST / WS 接入"]
    T["task\nasynq 任务入口 · 后台循环"]
    S["service\n业务逻辑"]
    R["repository\n数据访问"]
    P["platform\ndb · redis · queue · ratelimit · realtime\naistore · pushstore · metrics · errreport 等"]
    M["model\n实体 · DTO · 事件帧 · 错误码"]
    PK["pkg\nllm · fcm · idtoken · wordfilter · lang"]

    Entry --> MW --> H --> S
    Entry --> T --> S
    S --> R --> P
    S --> PK
    MW -.->|"仅依赖 TokenParser 接口"| S
    H -.-> M
    S -.-> M
    R -.-> M
```

| 层 | 目录 | 职责 | 不允许做的事 |
| :-- | :-- | :-- | :-- |
| 入口 | `cmd/*` | 读配置、装配依赖、启动 HTTP 服务 / asynq 消费者 / 后台循环；`internal/bootstrap` 放 api 与 worker 共用的装配（AI 供应商链、价格），`internal/server` 放路由与 HTTP 服务 | 不含业务逻辑 |
| middleware | `internal/middleware` | 请求ID、访问日志、指标、Recovery、写时限、全局与单 IP 并发上限、请求时限、JWT 鉴权（`Auth` / `AuthAllowPending`）、按 IP / 用户限流 | 不直接查库（鉴权通过 `AccountChecker` 接口） |
| handler | `internal/handler` | 参数绑定与校验、调用 service、组装 `{data}` / `{error}` 响应、WS 升级、`/account/delete` 静态页；每个 handler 用 `Routes(v1)` 注册自己的路由，并用 `With…Limit` 挂自己的限流 | 不含业务规则，不直接访问 Repository |
| task | `internal/task` | asynq 任务处理函数（translate、polish、push）与两个后台循环（补偿扫描、清理）；与 handler 同级，都只是 Service 的调用方 | 不含业务规则 |
| service | `internal/service` | 核心业务逻辑：验证码入房、消息发送、AI 网关、打卡、举报屏蔽、事件发布；事务边界在这里划定 | 不写 SQL，不依赖 Gin |
| repository | `internal/repository` | **唯一**访问 PostgreSQL 的地方，对上暴露 interface，便于单测 mock；跨表事务通过 `TxManager` 传入 | 不含业务规则 |
| model | `internal/model` | 数据库实体、接口 DTO、WS 事件帧、业务错误码；不依赖任何其他层 | 不含逻辑 |
| platform | `internal/platform` | 数据库连接池与迁移、Redis 客户端与熔断、asynq 队列、限流计数（Redis + 进程内兜底）、事件总线与 presence 存储、AI 缓存与成本计数、推送状态、指标、Sentry、日志等基础设施（清单见第 5 章）；时间统一由构造函数传入 `time.Now`，没有单独的 clock 包 | 不含业务概念 |
| pkg | `pkg/*` | 与业务无关、可复用的外部能力封装（LLM 供应商、FCM、Apple/Google ID Token 校验、敏感词自动机、按文字种类识别语言） | 不依赖 `internal/*` |

**依赖规则（单向）：** `handler / task → service → repository → platform`；`model` 被所有层引用但自身不引用任何层；`middleware` 只依赖自己声明的小接口（如 `TokenParser`，由 `service.Issuer` 满足；`AccountChecker`，由 `user_service` 满足），写错误响应时复用 `handler` 的 `Fail`；`handler` 不反向依赖 `middleware`，请求ID、用户ID 通过 `model` 里的上下文键常量在两者之间传递；`service` 之间通过接口通信，禁止循环依赖，例如 `chat_service` 只依赖 `Translator`、`Publisher` 接口，不依赖具体的 `ai_gateway`。

### 4.4 路由分组与鉴权

所有路由由 `internal/server/router.go` 装配：每个 handler 实现 `Routes(v1)`，在 `/api/v1` 下注册自己的路由，鉴权与限流由 handler 自己挂在路由上（v1.25：原写的“按分组统一挂中间件链”没有这样实现）。

**全站中间件（`router.go`，所有请求）**：`JoinForwardedFor` → `RequestID` → `AccessLog` → `Metrics` → `Recovery` → `WriteDeadline`（15 秒）。

**`/api/v1` 下的过载保护（WS 除外）**：`InFlightIP`（单 IP 连同上传中的请求 200）→ `BufferBody`（先读完请求体）→ `InFlightIP`（单 IP 50）→ `InFlight`（全局 200）→ `Deadline`（8 秒；`GET /me/export` 为 60 秒）。数值见 12.1。

| 类别 | 接口 | 路由上挂的中间件 |
| :-- | :-- | :-- |
| 公开 | `POST /auth/login/apple`、`/auth/login/google`、`POST /auth/refresh`、`POST /auth/login/dev`（仅 `APP_ENV=local` 且 `DEV_LOGIN_ENABLED=true`，并且只回应本机直连、不经代理的请求，v1.30）；探活 `/healthz`、`/readyz`（不在 `/api/v1` 下，也不受过载保护）；网页删除入口 `GET /account/delete`（不在 `/api/v1` 下） | 登录：按 IP 限流 + 登录并发上限；刷新与登出：按 IP 限流；删除入口页：按 IP 限流 |
| 登录即可（含未 onboarding） | `POST /auth/logout`、`GET /me`、`PATCH /me`、`POST /me/onboarding`、`PUT /devices/current`、`DELETE /me`、`POST /me/restore`、`GET /me/export` | `Auth()`；`GET /me`、`DELETE /me`、`POST /me/restore`、`GET /me/export` 用 `AuthAllowPending()`，放行删除反悔期内的账号（v1.19，见 7.10；导出 v1.20，见 7.11）；删除与撤销、导出、设备登记各有按用户限流 |
| 登录后的业务接口 | `/codes*`、`/rooms*`、`/deliveries*`、`/config/phrases`、`/reports`、`/blocks*`、`/widget/snapshot`、`GET /ws` | `Auth()` + 各自的按用户限流（12.1） |
| 房主专属 | `DELETE /rooms/{id}/members/{uid}`、`POST /rooms/{id}/dissolve`、`POST /rooms/{id}/codes` | 同上；房主身份由 `room_manage_service` 在事务内校验，失败返回 `NOT_ROOM_OWNER` |

- **onboarding 校验（v1.25 按实际改写）**：没有统一的 `RequireOnboarded()` 中间件。`POST /rooms/join`、`/blocks*`、`POST /reports` 在 service 里检查、WS 升级在 `ws_handler` 里检查，未 onboarding 返回 403 `ONBOARDING_REQUIRED`。其余业务接口不单独检查：自己的小屋在 onboarding 事务里才建（`user_service`），未 onboarding 的用户不在任何小屋里，按“不是成员”处理或拿到空结果，不会越权。这一点当时没有写进设计，v1.25 补记；是否补一个统一中间件，放到上线前（B8b）再定。
- **版本检查（v1.27 落地）**：`internal/middleware/app_version_middleware.go` 的 `MinAppVersion` 挂在 `/api/v1` 中间件链的**第一个**（在 in-flight 限流与 `BufferBody` 之前，旧版本不占名额、不查 token），排除 WS 路由（WS 由 `hello.min_app_version` 判断）。读请求头 `X-App-Version`：按 `x.y.z` 逐段比较数字，`+build` / `-pre` 后缀忽略、缺的段当 0（与前端 `compareAppVersions` 一致）；低于 `MIN_APP_VERSION` 返回 HTTP 426 `UPGRADE_REQUIRED`；**没带或读不懂的请求放行**（curl、运营工具、旧测试不受影响）。`MIN_APP_VERSION` 默认 `0.0.0`，任何版本都放行。登录接口同样会被挡。
- `Auth()` 校验 access token，并通过 `AccountChecker` 查一次 `users.status`，把 `user_id` 写入请求上下文；被封或已删返回 403 `ACCOUNT_DISABLED`，反悔期内（非 `AuthAllowPending` 路由）返回 403 `ACCOUNT_PENDING_DELETION`。
- **WebSocket** 沿用 7.3：升级请求用 `Authorization` 头携带 access token，经按 IP 限流、`Auth()`、按用户限流与连接总数上限后，由 `ws_handler` 升级并注册进 Hub；WS 不受上面的过载保护与请求时限。

### 4.5 三条关键链路（跨层调用示意）

**① 验证码入房（强一致，全程在 api 进程、单个数据库事务内，详见 7.2）**

```mermaid
sequenceDiagram
    participant C as Flutter App
    participant MW as middleware
    participant H as room_handler
    participant S as join_service
    participant R as repository（TxManager）
    participant PG as PostgreSQL
    participant Pub as Publisher（Redis）

    C->>MW: POST /rooms/join {code}
    MW->>MW: 过载保护 → Auth → 入房并发上限（8）
    MW->>H: 通过
    H->>S: Join(userID, code)
    S->>S: 未 onboarding → ONBOARDING_REQUIRED；输错冷却与 IP 计数（JoinGuard，防刷码）
    S->>R: WithTx(fn) 开启事务
    R->>PG: 按固定顺序加锁 users → invite_codes → rooms → room_members
    S->>S: 校验：码有效、非自己的码、未被 ban、房间未满、≤2 间房、年龄规则
    S->>R: 占码 · 写 room_members · member_count+1 · 发放奖励码（幂等）
    R->>PG: COMMIT
    S->>Pub: Publish member.joined（房间内成员）/ code.invalidated（房满时）
    S-->>H: 房间详情
    H-->>C: 200 {data}
```

**② 发送消息与 AI 信使（同步段在 api，异步段在 worker，详见 7.4）**

```mermaid
sequenceDiagram
    participant C as Flutter App
    participant H as chat_handler
    participant S as chat_service
    participant R as repository
    participant Q as asynq（Redis）
    participant T as task（worker）
    participant AI as ai_gateway（AI 网关）
    participant Pub as Publisher
    participant Hub as hub_service（各 api 节点）

    C->>H: POST /rooms/{id}/messages
    H->>S: Send(...)
    S->>S: 校验 · 限流 · 小屋通知上限（v1.16）· 前置审核 · 润色配额（发送方开关）
    S->>R: 一个事务：幂等写 messages + 每个接收者一行 deliveries
    Note over S,R: 同语言、短语、纯 emoji 直接 done；其余 pending
    S->>Pub: Publish message.new（原文卡片，各自视角）
    Pub->>Hub: Redis ws:events
    Hub-->>C: WS message.new（接收者看到“翻译中”）
    opt 有 pending
        S->>Q: enqueue translate:{message_id}（失败则本进程内翻译，v1.9）
    end
    S-->>H: 202 + MessageView
    H-->>C: 响应

    Q->>T: dequeue
    T->>AI: 按目标语言分组翻译（缓存 → 并发上限 → 熔断 → Gemini → Claude）
    AI-->>T: 译文（都失败则 failed，卡片显示原文，之后自动重试）
    T->>R: 写 deliveries · 后置审核
    T->>Pub: Publish message.translated（每个接收者一条）
    Pub->>Hub: Redis ws:events
    Hub-->>C: WS message.translated（含各自译文）
    Note over T,Q: 接收者不在线 → 入队 push 任务 → FCM（B7）
```

**③ WebSocket 连接与断线重放（详见 7.3）**

```mermaid
sequenceDiagram
    participant C as Flutter App
    participant WH as ws_handler
    participant Hub as hub_service
    participant Pres as presence_service
    participant Redis as Redis（seq / Pub/Sub / presence）
    participant PG as PostgreSQL

    C->>WH: GET /api/v1/ws（Authorization 头）
    WH->>Hub: 注册连接（单用户 ≤3 条，超出踢掉最旧的）
    Hub->>Pres: 该用户在线连接数 0→1 时广播 presence.update（online）
    Hub-->>C: hello（服务器时间 · 心跳间隔 · proto · min_app_version）
    C->>Hub: room.sub {room_id, last_seq}
    Hub->>Hub: 先登记订阅，之后到达的该房间事件暂存
    Hub->>Redis: 读 room:{rid}:seq 得到 S
    Hub->>PG: 读房间与成员（同时校验在席）
    Hub-->>C: room.snapshot{seq:S, 成员 + presence}，再发暂存事件
    loop 每 25 秒
        Hub->>C: WS ping，成功则刷新 presence:u:{id}（70s）
    end
    Redis-->>Hub: ws:events 订阅，只分发给本机上订阅了该房间的目标用户连接
    Note over Hub,Redis: 写 Redis 失败 → 本机直接推送（不带 seq）；订阅重连 → 向本机连接发 resync
```

### 4.6 子系统解耦说明

- **AI 网关与业务解耦**：`chat_service` 只依赖 `Translator` / `Polisher` 两个接口，不知道背后是哪家模型、是否命中缓存、是否已降级；换供应商、调提示词版本只改 `ai_gateway` 与 `pkg/llm`，不触及聊天流程（详见第 10 章）。
- **实时分发与业务解耦**：业务代码只调用 `Publisher.Publish(event)`，不感知当前有几个 api 节点、目标用户连在哪台——这是“单节点起步、加节点零改动”的关键（原则 4）。
- **审核与业务解耦**：本地词库（Aho-Corasick，`pkg/wordfilter`）与外部审核 API 都封装在 `moderation_service` 的 `Moderator` 接口后面，`chat_service` 只拿到“通过 / 拒绝 / 标记待审”三种结果。v1.14：MVP 的实现是 `WordlistModerator`（本地词库 + 模型 `risk`，见 7.9）；外部审核 API 以后作为新的 `Moderator` 实现接入，调用方不用改。
- **推送策略与 FCM 解耦**：推送时机、合并与免打扰规则在 `push_service`（v1.18：入队在 api 的 `push_dispatcher`，Redis 键在 `internal/platform/pushstore`），FCM 调用细节在 `pkg/fcm`。

---

## 5. 项目目录结构

采用经典分层：`handler`（接入）→ `service`（业务）→ `repository`（数据）→ `model`（实体），外加 `middleware`、`task`、`platform`、`pkg`。api 与 worker 共用同一套 service / repository / model。

v1.25：本章按代码重写。原写的 `seedcodes`、`backfill`、`invite_handler`、`app_config_service` / `app_config_repo`、`delivery_repo`、`sqlcgen/`、`version_middleware`、`onboarding_middleware`、`task/scheduler.go`、`platform/storage`、`platform/clock`、`db/queries/`、`deploy/`、`test/` 都不存在（原因见第 3 章与 4.4）；测试文件（`*_test.go`）与源文件放在同一目录，下表不列。

```
petbridge/
├── .github/workflows/ci.yml           # CI：gofmt → go vet → 测试（PostgreSQL 16 / Redis 7 服务容器）→ govulncheck
├── Taskfile.yml                       # go-task 任务（Windows 上代替 make），见 15.5
├── .env.example                       # 本地配置样例（不含真实密钥）
├── cmd/
│   ├── api/
│   │   ├── main.go                    # 入口：装配依赖、各 handler 的限流，启动 HTTP + WS 服务
│   │   └── fallback_log.go            # Redis 不可用时“已改用本机兜底”的限频日志
│   ├── worker/
│   │   ├── main.go                    # 入口：asynq 消费者（translate / polish / push）+ 补偿扫描与清理两个循环
│   │   └── fallback_log.go
│   └── tools/
│       ├── migrate/                   # 迁移：up / down / status
│       ├── seed/                      # 本地测试数据（只能 APP_ENV=local，见 15.5）
│       ├── modctl/                    # 运营 CLI：flags、reports、ban / unban、whois、find-email、delete（v1.14、v1.20）
│       ├── polisheval/                # 润色评测（v1.12），testdata/ 放评测集
│       ├── loadgen/                   # 压测：ws / room / join / ai（v1.20）
│       └── genhanzi/                  # 生成 pkg/lang/hanzi_tables.go，只能在 Windows 上跑（v1.24）
├── api/
│   └── openapi.yaml                   # 接口契约（前后端共用），手写维护，契约测试见 internal/server
├── db/
│   └── migrations/                    # goose SQL（0001–0011）+ embed.go（打进二进制）
├── internal/
│   ├── bootstrap/
│   │   └── ai.go                      # api 与 worker 共用：按配置组装 AI 供应商链、价格、是否计成本
│   ├── config/
│   │   └── config.go                  # 读环境变量（local 时先读 .env），启动自检（15.4）
│   ├── server/
│   │   ├── router.go                  # 全站中间件、/api/v1 过载保护、挂各 handler 的路由（4.4）
│   │   └── server.go                  # HTTP 服务：超时、优雅停机（先给 WS 发 server.restart）
│   ├── handler/                       # HTTP / WS 接入层（Gin）
│   │   ├── response.go                # 统一 {data} / {error} 响应
│   │   ├── overload.go                # 503 NOT_READY：过载、数据库超时或断开
│   │   ├── limit_ip.go                # 按 IP 计数用的地址（IPv6 取 /64）
│   │   ├── health_handler.go          # /healthz、/readyz
│   │   ├── auth_handler.go            # 登录（Google；Apple 延后）、dev 登录、刷新、登出
│   │   ├── user_handler.go            # /me（含 PATCH 改母语）、onboarding、删号与撤销、数据导出
│   │   ├── device_handler.go          # PUT /devices/current
│   │   ├── code_handler.go            # GET /codes、share-card
│   │   ├── room_handler.go            # 入房、我的小屋
│   │   ├── room_manage_handler.go     # 移除成员、解散、补码、退出
│   │   ├── chat_handler.go            # 发送 / 拉取消息、接收方润色
│   │   ├── checkin_handler.go         # 打卡、装扮
│   │   ├── config_handler.go          # /config/phrases
│   │   ├── block_handler.go           # /blocks
│   │   ├── report_handler.go          # /reports
│   │   ├── widget_handler.go          # /widget/snapshot
│   │   ├── account_page_handler.go    # GET /account/delete（网页删除入口，v1.20）
│   │   ├── static/account_delete.html # 上面那一页（go:embed）
│   │   └── ws_handler.go              # HTTP → WebSocket 升级、读写循环、关闭码、停机
│   ├── middleware/
│   │   ├── request_id_middleware.go
│   │   ├── logger_middleware.go       # AccessLog：slog JSON，IP 与哈希后的用户 id
│   │   ├── metrics_middleware.go      # 按路由模板与状态码计数、计时
│   │   ├── recovery_middleware.go
│   │   ├── limit_middleware.go        # 并发上限（全局 / 单 IP）、先读完请求体、请求时限、写时限、X-Forwarded-For 合并
│   │   ├── auth_middleware.go         # Auth()、AuthAllowPending()
│   │   └── ratelimit_middleware.go    # 按 IP / 用户的固定窗口限流
│   ├── service/                       # 业务逻辑层（不写 SQL，不依赖 Gin）
│   │   ├── ports.go                   # service 依赖的 repository 接口（TxRunner、UserStore 等）
│   │   ├── realtime_ports.go          # 实时相关接口：Conn、Bus、PresenceStore 等
│   │   ├── errors.go                  # 业务哨兵错误与带详情的错误类型
│   │   ├── retry_tx.go                # 遇到序列化 / 死锁类错误最多重试一次的事务
│   │   ├── local_day.go               # 按用户时区算“当天”的起止（处理没有零点的日期）
│   │   ├── auth_service.go            # ID Token 登录、刷新令牌轮换与重放检测、登出
│   │   ├── token_service.go           # JWT Issuer、刷新令牌生成与哈希
│   │   ├── user_service.go            # 资料、onboarding 事务（同时建自己的小屋与注册验证码）、账号状态
│   │   ├── native_lang.go             # 修改母语与冷却（v1.24）
│   │   ├── pet.go                     # MBTI → 宠物映射
│   │   ├── invite_service.go          # 验证码生成与格式
│   │   ├── reward.go                  # 入房奖励码数量
│   │   ├── join_service.go            # 验证码入房事务（7.2）
│   │   ├── room_service.go            # 我的小屋查询
│   │   ├── room_manage_service.go     # 房主管理：移除、解散、补码；成员退出（7.8）
│   │   ├── code_service.go            # 我的验证码、share-card
│   │   ├── chat_service.go            # 消息同步段：校验、审核、幂等落库、推原文卡片、入队；拉取；润色入口
│   │   ├── translation_service.go     # 翻译任务、本进程内翻译池（Redis 不可用时）、补偿扫描
│   │   ├── polish_service.go          # 润色任务与 10.3 程序校验
│   │   ├── ai_gateway.go              # AI 网关：缓存 → 并发上限 → 预算 → 熔断 → 供应商链
│   │   ├── quota_service.go           # 润色配额与每日预算
│   │   ├── phrases.go                 # 短语模板表（代码常量，带版本号）
│   │   ├── moderation_service.go      # Moderator 接口与 WordlistModerator（本地词库 + 模型 risk）
│   │   ├── modwords/                  # 五语种种子词库（go:embed）
│   │   ├── block_service.go           # 屏蔽
│   │   ├── report_service.go          # 举报
│   │   ├── checkin_service.go         # 打卡事务、全员奖励、装扮列表
│   │   ├── decor.go                   # 装扮目录与阈值（代码常量）
│   │   ├── device_service.go          # 设备登记
│   │   ├── widget_service.go          # Widget 快照
│   │   ├── push_dispatcher.go         # api 与 worker 共用：算接收人、过滤屏蔽、入队推送
│   │   ├── push_rules.go              # 夜间判断、语言选择、五语种文案
│   │   ├── push_service.go            # worker：在线、合并、每日上限判断后经 FCM 发送
│   │   ├── deletion_service.go        # 账号删除：申请、撤销、反悔期内自动打卡、到期最终处理
│   │   ├── retention_service.go       # 消息与审核记录 30 天清理
│   │   ├── export_service.go          # 数据导出（一个只读快照事务）
│   │   ├── events.go                  # 事件类型、编号与路由方式
│   │   ├── event_publisher.go         # Publisher：房间 seq、写 ws:events、Redis 故障时本机兜底
│   │   ├── hub_service.go             # WS Hub：本机连接池、订阅 ws:events、分发
│   │   ├── presence_service.go        # presence 刷新与上下线广播
│   │   └── realtime_service.go        # WS 的房间请求：订阅快照、pet.tap
│   ├── repository/                    # 数据访问层（pgx 手写 SQL），唯一访问 PostgreSQL 的地方
│   │   ├── tx.go                      # TxManager：WithTx、只读快照事务、可重试错误判断；全局加锁顺序
│   │   ├── user_repo.go
│   │   ├── auth_identity_repo.go      # 含 email_hash
│   │   ├── refresh_token_repo.go      # 含令牌族
│   │   ├── device_repo.go
│   │   ├── room_repo.go
│   │   ├── room_member_repo.go
│   │   ├── ban_repo.go                # room_bans
│   │   ├── invite_code_repo.go
│   │   ├── reward_repo.go             # reward_grants、invite_edges
│   │   ├── message_repo.go            # messages 与 deliveries
│   │   ├── checkin_repo.go            # checkins、room_progress、room_decor
│   │   ├── block_repo.go
│   │   ├── report_repo.go
│   │   ├── mod_flag_repo.go
│   │   ├── ai_usage_repo.go
│   │   ├── account_cleanup_repo.go    # 删号：吊销令牌、删设备、抹资料与登录身份
│   │   └── export_repo.go             # 数据导出要读的全部内容
│   ├── model/                         # 实体、DTO、事件帧、错误码（不依赖其他层）
│   │   ├── user.go
│   │   ├── auth.go
│   │   ├── room.go                    # 小屋、成员、验证码
│   │   ├── message.go
│   │   ├── checkin.go
│   │   ├── moderation.go
│   │   ├── push.go                    # 推送任务负载
│   │   ├── export.go                  # 导出文件结构
│   │   ├── event.go                   # WS 帧、事件负载、关闭码（第 9 章）
│   │   └── errcode.go                 # 业务错误码（第 8 章）、上下文键常量、ErrNotFound 等
│   ├── task/                          # worker 入口层
│   │   ├── translate_task.go          # translate
│   │   ├── polish_task.go             # polish
│   │   ├── push_task.go               # push:send、push:widget
│   │   ├── sweep_task.go              # RunSweeper：每 60 秒重新入队停住的翻译 / 润色
│   │   └── cleanup_task.go            # RunCleanup：每 5 分钟依次跑自动打卡、到期删号、消息清理、审核记录清理
│   └── platform/                      # 基础设施，不含业务概念
│       ├── db/                        # pgx 连接池（语句、锁、空闲事务超时）、迁移执行；dbtest/ 是测试用的库
│       ├── redis/                     # 客户端与熔断
│       ├── queue/                     # asynq 入队、队列名、重试间隔、队列积压
│       ├── ratelimit/                 # 计数器（Redis、进程内、二者兜底）、入房与润色的限流规则
│       ├── realtime/                  # 房间 seq 与 ws:events（bus）、presence 存储
│       ├── aistore/                   # 翻译 / 润色缓存、AI 成本计数
│       ├── pushstore/                 # 推送合并、每日计数、Widget 刷新窗口等键
│       ├── metrics/                   # Prometheus 指标与指标端口
│       ├── errreport/                 # Sentry（白名单字段）
│       ├── logger/                    # slog JSON 日志构造
│       ├── logid/                     # 日志里的用户 id 哈希
│       ├── emailhash/                 # 登录邮箱哈希（v1.20）
│       ├── buildinfo/                 # 当前构建的 git 提交号（Sentry release）
│       └── safego/                    # 后台 goroutine 的 panic 兜底与计数
├── pkg/                               # 与业务无关、可复用，不依赖 internal/*
│   ├── llm/                           # 接口、提示词、润色校验、价目表；gemini/、claude/、fake/ 三个实现
│   ├── fcm/                           # FCM HTTP v1；没配凭据时用只打日志的实现
│   ├── idtoken/                       # ID Token 校验（Google 用 JWKS 真实校验，Apple 暂未配置）
│   ├── wordfilter/                    # Aho-Corasick 敏感词自动机与归一化
│   └── lang/                          # 按文字种类识别语言、简繁字表（v1.24）
├── scripts/                           # 本地 PowerShell 脚本：起 Redis、查 PostgreSQL、备份与恢复演练、故障演练、冒烟；lib/ 是共用函数
└── docs/
    ├── ops/                           # 运维手册 runbook.md、本机演练记录 drills/
    └── superpowers/                   # 各阶段的设计（specs/）与实现计划（plans/）
```

各层职责与允许/禁止事项见 4.3 的表格；这里再补充几条目录层面的约定：

- **handler 只做接入**：参数绑定与校验、调用 service、组装响应，不含业务规则。
- **service 划定事务边界**：需要多表原子性的操作（入房、onboarding、房主解散、删号）由 service 通过 `TxRunner`（`repository.TxManager` 实现，必要时包一层 `RetryTx`）开启事务，Repository 方法从 context 取事务句柄；全局加锁顺序 `users → invite_codes → rooms → room_members`（见 7.2）统一在 `tx.go` 的约定与注释里维护。
- **repository 由接口隔离**：接口声明在 `service/ports.go`（service 需要什么就声明什么），repository 只提供实现；单元测试用假实现，集成测试用真实 PostgreSQL。
- **model 零依赖**：只放结构体与常量，任何层都可引用。
- **task 与 handler 同级**：二者都只是 service 的调用方；worker 进程不加载 Gin 与 handler。
- **pkg 不依赖 internal**：保证外部供应商封装可单独测试、可复用。
- **依赖方向**：`handler / task → service → repository → platform`，`model` 被各层共用；各 service 之间只通过接口通信，避免循环依赖。

---

## 6. 数据库设计（PostgreSQL）

### 6.1 表一览

| 表 | 关键字段 | 说明 |
| :-- | :-- | :-- |
| users | id(uuid), nickname, native\_lang, mbti, pet\_type, age\_band, tz, region, mbti\_changed\_at, onboarded\_at, status(active/banned/pending\_deletion/deleted), deleted\_at, delete\_after, native\_lang\_changed\_at, created\_at | 登录时只建空行，onboarding 时填资料并写 `onboarded_at`（为空即“待 onboarding”，v1.25 补记）；`native_lang`、`age_band`、`mbti` 有取值约束；pet\_type 由 mbti 映射后落库，保证宠物形象长期稳定；v1.19（迁移 0009）：`pending_deletion` 是删除反悔期，`delete_after` 是到期时间，最终处理开始时状态改为 `deleted`、`delete_after` 留到抹完资料才清空；删号后这一行留作墓碑（很多表的外键指向它），资料字段全部置空；部分索引 `(delete_after) where delete_after is not null`；v1.24（迁移 0011）：`native_lang_changed_at` 是上次修改母语的时间，为空表示从没改过（注册时选的不算） |
| auth\_identities | id(bigserial), provider(apple/google/dev), subject, user\_id, email\_hash, created\_at | 唯一键 (provider, subject)，索引 (user\_id)，一个用户可绑多种登录方式；`email_hash`（v1.20，迁移 0010）是经提供方验证的登录邮箱的 HMAC-SHA256（密钥由 `JWT_SIGNING_KEY` 派生），只用于运营按邮箱找到删除申请人，不存邮箱本身，见 7.11 |
| refresh\_tokens | id, user\_id, token\_hash, device\_id, family\_id, replaced\_by, expires\_at, revoked\_at, created\_at | 只存哈希（`token_hash` 唯一）；`family_id` 是同一次登录轮换出来的令牌族、`replaced_by` 指向轮换后的新令牌，用于重放检测与 60 秒重试宽限（迁移 0002，v1.8；v1.25 补记）；索引 (user\_id)、(family\_id) |
| devices | id, user\_id, install\_id, platform, push\_token, locale, widget\_installed, last\_seen\_at, updated\_at | 推送与 Widget 使用（v1.18，迁移 0008）：`install_id` 是客户端安装标识，等于登录时的 `device_id`；唯一键 (user\_id, install\_id)；`push_token` 非空时全表唯一；`locale` 只存五种 UI 语言之一，否则为 null；`widget_installed` 由 `PUT /devices/current` 上报，决定是否发送 `widget.refresh`；FCM 报 token 失效时置 null；v1.21：每个账号最多保留 10 台（`repository.MaxDevicesPerUser`），登记第 11 台时删掉最久没更新的，刚登记的这台一定留下：`install_id` 由客户端决定，worker 给一个用户推送时逐台发送，列表不能无限长 |
| rooms | id, owner\_id, capacity(默认5), member\_count, status(open/full/closed), created\_at | 每个用户 onboarding 时自动拥有一间“自己的小屋”，`owner_id` 唯一 |
| room\_members | id(bigserial), room\_id, user\_id, seat\_no(1–5), role(owner/member), joined\_at, left\_at, left\_reason(left/kicked/dissolved) | 在席唯一约束见 6.2；`left_at` 与 `left_reason` 同时为空或同时有值；索引 (user\_id) |
| room\_bans | room\_id, user\_id, banned\_by, created\_at | 被房主移除者的黑名单，主键 (room\_id, user\_id)；入房时命中则按 CODE\_INVALID 处理 |
| invite\_codes | code, room\_id, issued\_to, source, status, used\_by, used\_at, expires\_at, issued\_at, reward\_for（B3 迁移 0003：奖励码由哪个码触发，可空） | source：zero / signup / join\_reward / owner\_regen；status：unused / used / expired / void；`code` 有格式约束（8 位，字符集见下）；索引 (room\_id, status)、(issued\_to)、(reward\_for) |
| reward\_grants | user\_id, room\_id, granted\_count, created\_at | 唯一键 (user\_id, room\_id)，保证奖励幂等 |
| invite\_edges | inviter\_id, invitee\_id, code, created\_at | 裂变关系树，运营分析与风控用 |
| messages | id(uuidv7，服务端生成), room\_id, sender\_id, scope(room/dm), to\_user\_id, kind(text/phrase；sticker 延后), phrase\_id, src\_lang, body, client\_msg\_id, polish\_requested, mod\_status(ok/review/block), created\_at | **MVP 不分区**（见下方说明）；主键 id，唯一键 (sender\_id, client\_msg\_id) 保证重发幂等；索引 (room\_id, id) 支撑游标分页，(created\_at) 供 30 天清理（迁移 0009）；`scope = dm` 时 `to_user_id` 必填，`room` 时必须为空；B5a 迁移 0004（v1.9）。`mod_status`（v1.14，迁移 0006 加取值约束）：`review` 为发送前疑似；`block` 只由整条撤回写入（7.9），发送前被拦的消息不入库。`parent_id`（v1.28，迁移 0012）：回复所在的顶层小屋通知，顶层消息为空；`check (parent_id is null or scope = 'room')`，随父消息级联删除，部分索引 (parent\_id, id)，见 7.12 |
| deliveries | id, message\_id, receiver\_id, target\_lang, base\_text, translation\_status(pending/done/failed), translate\_attempts, polished\_text, polish\_status(none/pending/done/fallback), polish\_by, mod\_status(ok/review/block), read\_at, created\_at, updated\_at | 每个接收者一行（发送者没有），存各自语言的结果；随消息级联删除；唯一键 (message\_id, receiver\_id)；索引 (receiver\_id, message\_id)；补偿扫描用部分索引 (updated\_at) where 翻译 pending / failed 或润色 pending；B5a 迁移 0004（v1.9）。`mod_status`（v1.14，迁移 0006，默认 `ok`）是**这份译文**的审核结论，`block` 的行对接收者隐藏（7.9） |
| checkins | room\_id, user\_id, local\_day, energy, bonus\_at, created\_at | 打卡（v1.15，迁移 0007）；主键 (room\_id, user\_id, local\_day)，按用户时区算“当天”；`bonus_at` 是被全员奖励用掉的时间，null 为还没用；索引 (room\_id, created\_at)；不定期清理 |
| room\_progress | room\_id, energy\_total, updated\_at | 小屋能量，只增不减；没有行等于 0（v1.15，迁移 0007；原写的 `level` 没有用处，去掉） |
| room\_decor | room\_id, item\_id, unlocked\_at | 已解锁装扮（v1.15，迁移 0007）；主键 (room\_id, item\_id)；目录变化不影响已解锁的 |
| mod\_flags | id, created\_at, stage(outgoing/translation/polish/nickname), verdict(review/block), source(wordlist/model/both), terms(text[]), user\_id, room\_id, message\_id, delivery\_id, target\_lang, text, status(open/reviewed) | 审核记录，即 MVP 的人工复核队列（v1.14，迁移 0006）；`user_id` 是内容作者，只有它有外键（消息清理后记录仍在）；`terms` 最多 10 个；`text` 只在内容没有别处可查时才存（被拒的发送原文、润色结果、昵称），其余到 messages / deliveries 里查；索引 (status, created\_at)；保留 30 天，随消息清理任务一起做；v1.19：只删已复核（`reviewed`）的，`open` 的留到复核完 |
| blocks | blocker\_id, blocked\_id, created\_at | 屏蔽（v1.14，迁移 0006）；主键 (blocker\_id, blocked\_id)，索引 (blocked\_id)，`check (blocker_id <> blocked_id)`；每人最多 500 行 |
| reports | id, reporter\_id, target\_id, room\_id, message\_id, reason(harassment/spam/sexual/self\_harm/minor\_safety/other), note, status(open/resolved/dismissed), created\_at, handled\_at, handled\_note | 举报（v1.14，迁移 0006），应用商店 UGC 合规必备；只有 `reporter_id`、`target_id` 有外键（`room_id`、`message_id` 没有，消息清理后举报仍在）；索引 (status, created\_at)、(reporter\_id, created\_at)；部分唯一索引 (reporter\_id, target\_id, coalesce(message\_id, 全零 uuid)) where status='open'，并发重复举报也只留一条 |
| notice\_reactions | message\_id, user\_id, emoji(thumbs\_up/heart/joy/wow/sad/pray), created\_at | 小屋通知的表情（v1.28，迁移 0012）；主键 (message\_id, user\_id, emoji)，随消息、用户级联删除，见 7.12 |
| inbox\_items | id(uuidv7), user\_id, room\_id, kind, actor\_id, message\_id, agg\_key, actor\_count, created\_at, updated\_at, read\_at | 通知中心（v1.28，迁移 0012）：每个接收者一行，`read_at` 为空即未读；`agg_key = 'reaction:'+message_id` 把同一条通知的表情合并成一行（部分唯一索引 (user\_id, agg\_key)）；`room_id`、`actor_id`、`message_id` 不加外键；索引 (user\_id, updated\_at desc, id desc)、未读部分索引 (user\_id)、(updated\_at) 供 30 天清理，见 7.12 |
| ai\_usage\_daily | day, user\_id, kind(translate/polish), calls, tokens\_in, tokens\_out, cost\_micro | 成本看板；主键 (day, user\_id, kind)；`day` 是 UTC 日期；`user_id` 故意不加外键（统计表，不能挡住删号）；配额本身在 Redis（第 11 章）；B5b 迁移 0005（v1.9） |
| app\_config | key, value(jsonb), updated\_at | **建了但没有启用**（v1.25 补记）：迁移 0001 建表，至今没有代码读写它。B3、B5 设计时决定业务数值与 AI 开关先放环境变量（改后重启生效），等出现必须不发版热切换的需求再接（届时加读取逻辑与进程内缓存）。表先留着，不删 |

> **为什么 messages 不分区**：PostgreSQL 分区表上的主键和唯一索引必须包含分区键（`created_at`），这样 `(sender_id, client_msg_id)` 就无法全局唯一，重发幂等会失效。MVP 单库约 200 QPS 写入、每日 200 万行，30 天保留期内约 6000 万行，配合 `(room_id, id)` 索引完全够用。过期数据由 worker 的清理循环整行删除（v1.19；每批 1000 行、每轮每张表最多 20 批，避免长事务）。若日后确需分区，再用单独的 `msg_idempotency` 表承担幂等。

### 6.2 验证码与房间核心约束

```sql
-- 同一用户在同一房间只能有一条在席记录
CREATE UNIQUE INDEX uq_member_active ON room_members(room_id, user_id) WHERE left_at IS NULL;
-- 座位号在房间内唯一（仅在席）
CREATE UNIQUE INDEX uq_seat_active ON room_members(room_id, seat_no) WHERE left_at IS NULL;
-- 房间人数不得超过容量
ALTER TABLE rooms ADD CONSTRAINT ck_member_cap CHECK (member_count <= capacity);
-- 验证码唯一
ALTER TABLE invite_codes ADD CONSTRAINT pk_code PRIMARY KEY (code);
-- 黑名单：同一房间对同一用户只记一次
ALTER TABLE room_bans ADD CONSTRAINT pk_room_ban PRIMARY KEY (room_id, user_id);
```

**验证码格式**：8 位，字符集 32 个（去掉易混淆的 0/O/1/I），约 1.1 万亿种组合；用 `crypto/rand` 生成，撞库时依赖主键冲突重试，展示为 `XXXX-XXXX`，输入时不区分大小写、自动去连字符。

---

## 7. 核心流程设计

### 7.1 注册与 onboarding

1. 客户端用 Apple / Google 登录，把 ID Token 交给 `POST /auth/login/apple|google`，后端校验后创建或找到用户，返回 access + refresh token。
   - **Google 校验**（v1.3）：`pkg/idtoken` 的 Google 验证器从 `https://www.googleapis.com/oauth2/v3/certs` 取 JWKS（按响应的 `Cache-Control` 缓存，遇到未知 `kid` 时刷新一次），用 `golang-jwt` 校验 RS256 签名、`iss ∈ {accounts.google.com, https://accounts.google.com}`、`aud == GOOGLE_CLIENT_ID`（Web 应用类型 OAuth 客户端 ID）、`exp`，以 `sub` 作为 `auth_identities` 的主体。`GOOGLE_CLIENT_ID` 为空时不启用，返回 501 `PROVIDER_NOT_CONFIGURED`。拉取 JWKS 失败（Google 侧故障、网络不通）返回 503 `NOT_READY`，不当作 token 无效（v1.8）。单测用本地生成的 RSA 密钥与假 JWKS 服务器，不依赖外网。
   - **Apple 校验**：延后（没有 Mac 与 Apple 开发者账号），继续使用占位验证器；上架 iOS 前补齐。
   - **refresh 轮换与重试宽限**（v1.8）：`POST /auth/refresh` 每次都把旧 token 作废、发一对新的（同一 token 族）。作废的旧 token 再次出现时：若距它被轮换不超过 60 秒，且该族仍有可用 token，视为客户端重试（上一次的响应没收到或没存下），吊销该族其余可用 token 后发一对新的；否则视为盗用，吊销整族并返回 `REFRESH_REUSED`。登出会吊销整族，所以登出后旧 token 不会落入宽限。
2. 新用户调用 `POST /me/onboarding`（母语、MBTI、昵称、年龄区间、时区）。**一个事务内**完成：写 users → 按映射表写 pet\_type → 创建 rooms（owner=自己，member\_count=1，capacity=`ROOM_CAPACITY`（v1.8））→ 写 room\_members（seat 1）→ 生成 1 个 signup 验证码绑定该房间。
   - **昵称过滤**（v1.14，B6a）：字段校验通过后、**进入事务之前**，先读一次是否已 onboarding；已完成的走第 4 条的幂等路径，不检查新昵称。未完成的用 `CheckOutgoing`（与发消息同一套词库，见 7.9）检查昵称：高危返回 422 `CONTENT_BLOCKED`，`details: {"fields": ["nickname"]}`；疑似照常放行。两种情况都写一条 `mod_flags`（stage `nickname`，存昵称）。检查放在事务外，否则 422 会把 `mod_flags` 的写入一起回滚。以后实现 `PATCH /me` 改昵称时必须走同一个检查。
3. 极简测试在**客户端本地**计分，只把结果 MBTI 传给后端，后端不存题库。
4. 接口幂等：已完成 onboarding 的用户再次调用，直接返回现有结果。

**账号状态与前后顺序**（对应 PRD 5.1：先有账号，再用验证码）：

| 阶段 | 数据状态 | 能做什么 |
| :-- | :-- | :-- |
| 已登录、未 onboarding | `users` 行已存在但资料列为空，`onboarded_at` 为空；**没有 rooms、room\_members、邀请码** | 只能调用 `GET /me`、`POST /me/onboarding`；不能入房、不能输入验证码 |
| 已 onboarding（单人模式） | 资料、`pet_type` 已写入；自己的小屋只有自己一人，并有 1 个 signup 码 | 可输入他人验证码入房，也可分享自己的码 |

登录接口只负责创建或找到 `users` 行与 `auth_identities`，不创建小屋；小屋只在 onboarding 事务里创建，所以“登录先建 users 行”与“onboarding 写 users”不矛盾：前者建空行，后者填资料。客户端据此判断是否需要 onboarding（`GET /me` 的 `onboarded` 字段）。验证码入房（7.2）要求调用者已完成 onboarding，否则返回 `ONBOARDING_REQUIRED`。

### 7.2 验证码入房（最关键的一段）

`POST /rooms/join`，请求体 `{ code }`，请求头必带 `Idempotency-Key`。服务端一个数据库事务内按固定顺序执行：

```
0. 前置：限流检查（Redis，见第 12 章）
0a. SELECT 1 FROM users WHERE id=$me FOR NO KEY UPDATE
      （不能用 FOR UPDATE：第 5 步写 invite_edges.inviter_id 时外键检查要给对方用户行加 KEY SHARE 锁，
        A 进 B 的房、B 进 A 的房并发时会互相等待而死锁；FOR NO KEY UPDATE 与自身仍互斥）
      （串行化同一用户的并发入房，否则两个并发请求会同时通过“最多 2 间房”的检查）
1. 先查出码所属房间（不加锁），锁住该房间全部 status=unused 的码（ORDER BY code FOR UPDATE），
      再 SELECT * FROM invite_codes WHERE code=$1 FOR UPDATE。
      （先锁整组 unused 码：房间被填满时赢家要作废该房间所有 unused 码，其中包含另一位入房者已锁住的码，
        若各自只锁自己的码，会在“抢最后一席”时死锁。按 code 排序是为了让所有事务顺序一致）
      → 不存在/已过期/已作废：回滚，返回 CODE_INVALID（对外不区分原因）；v1.22：已作废的码不计输错（是满员或解散时作废的，不是猜错）
      → 已用且 used_by=自己，且自己此刻仍是该码所属房间的在席成员：视为重放（客户端数秒内的超时重试），
        返回当前房间、座位与首次的奖励码；不重复入房、不重复发奖励、不计失败，也不清零失败计数
        （否则已入房的用户可靠重放旧码无限重置计数，绕过冷却）；已过期的已用码重放同样是 CODE_INVALID
      → 已用且不满足上一条（他人用过，或自己已退出/被移除）：CODE_INVALID；v1.22：他人用过的不计输错（多人同时输入同一个码，只有第一个拿到行锁的人成功，其余是抢输了），自己已退出 / 被移除的照常计入
1a. 按 id 升序一次锁定两间房：码所属房间、用户自己的小屋（SELECT ... WHERE id IN (...) ORDER BY id FOR UPDATE）。
      奖励码要写进自己的小屋，所以一次入房涉及两间房；统一升序加锁才不会在“A 进 B 的房、B 进 A 的房”并发时互相等待
1b. 业务校验（已持有房间锁，读到的成员稳定）。多条同时成立时按下列顺序，第一条命中即返回：
      · 房间 status=closed → CODE_INVALID（防御性，当前不会产生）
      · 码所属房间的房主就是自己（用自己的码）→ CODE_INVALID
      · 命中 room_bans（曾被房主移除）→ CODE_INVALID（对外不暴露“被移除”的事实）
      · 已是该房间在席成员 → ALREADY_MEMBER（不消耗码、不发奖励）
      · 用户当前在席房间数 ≥ 2 → ROOM_LIMIT
      · 未成年人双向隔离：用户与房间现有全部成员的“是否成年”必须一致，否则 AGE_RESTRICTED
        （房主永远在席，其年龄段即决定整间房的类别）
2. UPDATE rooms SET member_count = member_count + 1
      WHERE id=$room AND status='open' AND member_count < capacity RETURNING member_count
      → 0 行：返回 ROOM_FULL（不计入失败冷却）
3. 取最小空位号，INSERT room_members（“已在房”已在 1b 判断，唯一索引仅作兜底）
4. UPDATE invite_codes SET status='used', used_by, used_at
5. INSERT invite_edges（zero 码没有持有人，邀请人记为该房房主）；INSERT reward_grants ON CONFLICT DO NOTHING（即使本次奖励数量为 0 也写入，granted_count=0，
      否则用户可退出再加入同一房间，在腾出空位后刷奖励）
      → 本次真正插入才生成奖励码（invite_codes.reward_for 记录触发它的码，供重放回读），绑定到**用户自己的小屋**；数量 = min(`REWARD_CODE_COUNT`（默认 3）, 自己小屋空位数 − 现有未用有效码数)，下限 0，并受终身上限 20 约束（口径：除种子码外所有来源累计，见 PRD R6）
6. 若 member_count = capacity：rooms.status='full'；
      UPDATE invite_codes SET status='void' WHERE room_id=$room AND status='unused'
7. COMMIT；提交后发布事件 member.joined、code.invalidated（对被作废码的持有者）
```

**为什么不需要分布式锁**：竞争只发生在同一个房间的 5 个席位上，`UPDATE ... WHERE member_count < capacity` 是数据库级原子条件更新，多人同时抢最后一个席位时只有一个能得到 `RETURNING` 行。热点房间的锁竞争范围天然被 5 人上限限制住了。

**统一加锁顺序（防死锁）**：凡是同时涉及多张表的事务（入房、踢人、解散、补码、退出），一律按 `users → invite_codes → rooms → room_members` 的顺序加锁，不得反向；打卡接在后面 `→ checkins → room_progress → room_decor`，不锁 `users`（v1.15，见 7.5）。入房事务是“码 → 房间”，所以解散房间时也必须先作废码、再改房间，且“先作废码”要按与入房相同的顺序锁定：先把该房间全部 unused 码按 code 排序 `FOR UPDATE`，再锁房间，不得直接 `UPDATE invite_codes ... WHERE room_id=...`（按扫描顺序加锁会与入房成环）。同一事务需要锁多间房时（入房：目标房 + 自己的小屋），按房间 id 升序一次锁定。

**限流顺序与失败计数**（v1.17 改）：事务前依次为 ①用户冷却检查（命中即 CODE_COOLDOWN，不计任何次数）→ ②IP 输错已满的标记 → ③用户每分钟 10 次（并发提交错码也越不过冷却检查）→ ④IP 每小时总尝试 300 次，②③④ 超限都是 RATE_LIMITED → ⑤onboarding 检查 → 事务。入房同时处理最多 8 个，其余最多等 2 秒，再返回 503 `NOT_READY`：热门验证码的请求都在排队等同一行锁，不能占满连接池。只有 CODE_INVALID（含格式错误的码）计入 10 分钟 5 次的失败；ROOM_FULL、ALREADY_MEMBER、ROOM_LIMIT、AGE_RESTRICTED 不计入，也不消耗码。每次 CODE_INVALID 也计入该 IP 每小时 30 次的输错数。Redis 不可用时改用进程内计数，IP 上限收紧为每小时输错 15 次、总尝试 150 次。 v1.22：只有“猜错”才计输错，即码不存在、格式不对、已过期、自己的码、被移除过、小屋已关闭；他人已用、已作废的码（抢输了）与 `ROOM_FULL` 一样不计。

**测试要求**：集成测试里 100 个协程同时抢同一房间最后一个席位，断言恰好 1 人成功、member\_count 不超限、奖励只发 1 次；同一用户并发用两个不同的码加入两间不同的房间，断言最多只成功到“自己的 + 1 间”。

### 7.3 实时连接与房间事件

- 客户端连接 `GET /api/v1/ws`（升级请求用 `Authorization` 头携带 access token，避免 token 进 URL 日志）。升级前走与 REST 相同的鉴权，未完成 onboarding 返回 403 `ONBOARDING_REQUIRED`。连接在升级所用 access token 到期时以关闭码 4401 断开，客户端刷新 token 后立即重连；登出因此最迟在 access token 到期时对 WS 生效，与 REST 一致（v1.5，取代 v1.4 的“连接建立后过期不断开”）。封号与删号更快：每 25 秒一次的 ping 顺带查一次 `users.status`，不是 `active` 就以关闭码 **4403** 断开（v1.19：删除反悔期内的账号也一样；它的升级请求返回 403 `ACCOUNT_PENDING_DELETION`），最迟约 25 秒生效，不需要跨进程通知（v1.14，见 7.9）。升级请求按 IP 每分钟 60 次、按用户每分钟 20 次限流，超出返回 429 `RATE_LIMITED`；服务重启开始后新的升级请求返回 503 `NOT_READY`（v1.5）。
- 连接建立后服务端下发 `hello`（含服务器时间、心跳间隔、`proto`、`min_app_version`），客户端对每个要看的房间发送 `room.sub`。
- **每次订阅都下发快照（v1.4）**：服务端先登记订阅（此后该房间的事件暂存），再读 `room:{rid}:seq` 得到 S，再从 PostgreSQL 读房间与成员、从 presence 读在线状态，发 `room.snapshot{seq:S}`，最后按序发暂存的事件。快照是唯一可信的状态，客户端用它整体替换房间状态，并把 `last_seq` **设为** S（不取较大值）。非在席成员订阅返回 `error{ROOM_NOT_FOUND}`；每条连接最多订阅 2 个房间。
- **事件分发**：业务代码调用 `Publisher.Publish(event)`。发给全房在席成员的状态事件（`member.joined`、`member.left`）先 `INCR room:{rid}:seq` 取得 seq；事件写入 Redis 频道 `ws:events`；每个 api 节点订阅该频道，只推给本机上订阅了该房间的目标用户连接。个人事件（`room.kicked`、`code.invalidated`）推给目标用户的所有连接，不需要订阅；服务端收到 `room.kicked` 时同时取消该用户对该房间的订阅。单节点阶段这层看似多余，但它让“加第二台 api”变成零改动。
- **Redis 故障时本机兜底（v1.4）**：`INCR` 或 `PUBLISH` 任一步失败，事件由本进程的 Hub 直接推送，不带 seq，客户端收到即应用（成员事件按 `user_id` 幂等）。单节点阶段实时功能不中断；多节点时兜底只覆盖本机，其他节点的客户端在下次订阅时由快照修正。Redis 订阅断开后重连成功，向本机所有连接发一次 `resync`，客户端重新订阅拿新快照（Redis 重启后 seq 会从头开始，也由此恢复）。
- **断线重放**：v1.4 起不做。早于快照 seq 的事件客户端会丢弃，补发没有收益；`room.sub` 的 `last_seq` 保留但暂不使用。v1.9：消息也不做 Redis Stream 重放，重新订阅后客户端用 `GET /rooms/{id}/messages?after=` 从数据库补齐（见 7.4）。
- **Presence（v1.4）**：只有 `online` / `offline` 两种，前端把离线成员画成宠物在睡觉。`presence:u:{uid}` 为 ZSET（成员是连接 id，分数是过期时间），服务端每 25 秒对每条连接发 WS ping，成功即刷新（过期时间 = 现在 + 70 秒），10 秒无回应则关闭连接。用户在线连接数 0→1 时广播 `online`，降到 0 时广播 `offline`，发给他所有在席房间的其他成员，状态持续实时更新：离线的人回到 App，同屋在线的人立刻看到他的宠物醒来。新成员入房时，`member.joined` 里带上他当前的 presence。Redis 不可用时退化为进程内连接计数。进程被强杀时，它持有的连接不会走正常的关闭流程：其他节点每 35 秒扫描一次 `presence:u:*`，清掉过期成员，清掉某用户最后一条连接的那个节点负责广播 `offline`（v1.8，取代 v1.4 的“已知局限：不广播 offline”）。键本身保留 140 秒（成员的两倍），保证扫描时还看得到过期成员；查询在线状态只计数、不清理，清理只由连接关闭和扫描来做。Redis 不可用时不扫描。
- **连接保护**：单用户最多 3 条并发连接，超出时关闭最旧的一条（关闭码 4001）；读帧上限 4KB；每连接每秒最多 10 个客户端帧；每条连接一个容量 64 的发送队列，队列满或写超时 5 秒即断开（慢客户端）；`pet.tap` 每连接每秒最多 2 次，超出静默丢弃；`room.sub` 每连接每 10 秒最多 10 次，超出回 `error{RATE_LIMITED}`，`room_id` 不是 UUID 的直接回 `ROOM_NOT_FOUND`；订阅等待快照期间暂存的事件超过 64 条即以 1008 断开；每个客户端请求背后的数据库与 Redis 操作 5 秒超时（v1.5），`room.sub` 因此失败时回 `error{RATE_LIMITED}`，客户端会自动重订（v1.17）；单进程最多 10000 条连接，超出时升级返回 503（v1.17）。
- **优雅重启**：收到 SIGTERM 先向所有连接下发 `server.restart` 帧，随即以 1001 断开全部连接，再关闭 HTTP 服务；客户端随机等待 1–10 秒后重连（v1.4：不再等待 30 秒）。

### 7.4 消息发送与 AI 信使

v1.9 按 B5 设计（`docs/superpowers/specs/2026-11-21-b5-messaging-ai-gateway-design.md`）重写。B5 分两段交付：**B5a** 消息与翻译，**B5b** 润色与成本（第 17 章）。v1.14 按 B6a 设计（`docs/superpowers/specs/2026-11-23-b6a-moderation-safety-design.md`）接入审核与屏蔽，下面只写它们在流程里的位置，规则见 7.9。

`POST /rooms/{id}/messages`，体：`client_msg_id`（客户端生成，1–64 个字母、数字、`-`、`_`）、`kind`（`text` / `phrase`）、`text`（文本消息）或 `phrase_id`（短语消息）、`scope`（`room` 小屋通知 / `dm` 私聊，默认 `room`；v1.16 起 `room` 在产品上就是小屋通知，发给全屋，真正的群聊列入第二版）、`to_user_id`（私聊必填）、`polish`（布尔，默认 false，只对文本有效）。幂等以请求体里的 `client_msg_id` 为准，`Idempotency-Key` 头服务端不读。

```
同步段（api，目标 < 100ms）
  1. 校验：调用者在席（否则 ROOM_NOT_FOUND）；文本去首尾空白后 1–500 字；phrase_id 存在；
     私聊对象是同房间其他在席成员，且双方都是成年人（否则 AGE_RESTRICTED）；
     接收者只取账号 status=active 的在席成员，被封的人不再生成 delivery，也不花翻译费用（v1.14）；
     去掉与发送者有屏蔽关系的接收者（v1.14）：小屋通知里他们没有 delivery、也收不到 message.new；
     私聊对象有屏蔽关系时照常返回 202、消息入库，但不生成 delivery，发送方看不出区别
  2. 限流：每用户每分钟 20 条、每日 1000 条（RATE_LIMITED）；限流在审核之前，被拦的消息也计数
  3. 先按 (sender_id, client_msg_id) 查重放：已存在直接返回原消息，不扣配额、不再审核（v1.12）
     小屋通知上限（v1.16）：不是重放且 scope=room 时，该用户当天在这间小屋的小屋通知已有 10 条
       → 429 RATE_LIMITED（details.reason = notice_daily），不入库、不审核、不扣配额，规则见下
  4. 前置审核（v1.14）：短语不审核（模板是我们自己写的）；文本过本地词库（7.9）：
       高危 → 422 CONTENT_BLOCKED（不带 details），消息不入库、不扣配额，写 mod_flags（stage outgoing，存原文）；
              同一 client_msg_id 重发会再次被拦（重放查不到）
       疑似 → messages.mod_status = review，照常发送，入库后写 mod_flags
     polish=true 且是文本时扣发送者 1 次润色配额（不论几个接收者）；配额不足不拒绝消息，只是 polish_requested=false；
     极短文本（10.3.1）不扣配额，polish_requested=true（v1.12）
  5. 一个事务：以 (sender_id, client_msg_id) 幂等写 messages；为每个接收者写一行 deliveries
       同语言、短语（按接收者语言取模板）、去掉空白标点 emoji 后为空的文本 → base_text 直接确定，done
       其余 → pending；polish_requested 时 polish_status = pending、polish_by = 发送者；
       基础译文发送时已确定且是极短文本的那一行直接 polish done、polished_text = 基础译文（v1.12）
  6. 提交后：给每个接收者和发送者本人各发一条 message.new（各自视角；发送者的 delivery 为空）
     有 pending 就入队 translate:{message_id}（TaskID 去重）；入队最多等 1 秒（v1.11），失败或超时 → 本进程内翻译（协程池 4 个）
     翻译已 done、润色 pending 的行入队 polish:{delivery_id}；入队失败不在本进程润色，交给补偿扫描（v1.12）
  7. 返回 202 + 发送者视角的 MessageView；同一 client_msg_id 重放直接返回原消息，不扣配额、不发事件

异步段（worker）
  8. 读 pending 的 deliveries，按 target_lang 分组（同语言只翻译一次，PRD F4.5）
  9. 对每个语言：AI 网关（第 10 章）→ 基础翻译；成功写 base_text、done，都失败写 failed
 10. 后置审核（v1.14，7.9）：译文过词库，并与模型返回的 risk 取更严的一个；翻译失败的不审核
       疑似 → 照常 done，该组 deliveries.mod_status = review，各写一条 mod_flags
       只有词库判高危 → 只隐藏这一语言组：done、base_text 照存、mod_status = block，
              等待中的润色置 fallback，发 message.removed 代替 message.translated
       模型判 risk = block → 整条消息对所有接收者撤回，本次剩下的语言组不再调用模型
 11. 每个 delivery 写完就发 message.translated（只发给仍在席、且与发送者没有屏蔽关系的接收者，v1.14）
 12. polish_status = pending 且翻译 done → 入队 polish:{delivery_id}（B5b，规则见 10.3）；
     v1.14：整轮跑完再统一入队，后面的语言组触发整条撤回时，不会留下已经入队的润色
 13. 接收者不在线 → 入队推送（B7）
```

**接收者先看到原文卡片**（v1.9）：消息落库后立即推 `message.new`，卡片显示原文，译文一栏为“翻译中”；译文好了再推 `message.translated`。AI 变慢或队列积压时，接收者也不会“收不到消息”。

**翻译失败与重试**（v1.9）：整条供应商链都失败时记为 `failed`，卡片显示原文 + “暂无法翻译”，**不提供手动重试**。asynq 重试 3 次（间隔 15 秒、60 秒）；之后由补偿扫描继续：worker 每 60 秒扫一次，重新入队 ① 停在 `pending` 超过 2 分钟的翻译，② 消息发出不到 24 小时、距上次尝试已过 10 分钟的 `failed` 翻译（供应商故障期间熔断器是打开的，这些重试不会真的调用供应商），③ 翻译已 `done`、停在 `pending` 超过 2 分钟的润色。超过 24 小时仍失败的翻译不再重试，挂在上面的润色记为 `fallback`。

**小屋通知上限**（v1.16）【假设】：`scope=room` 的消息，每人每间小屋每天 **10 条**，文本与短语都算，写成代码常量；私聊不受限。“天”按发送者时区（`LocalDayBounds`，与润色配额一致），条数从 `messages` 表计，被前置审核拦下的没有入库，不计。检查放在查重放之后、前置审核之前，所以重放不受限，超限的消息不送审、不扣配额。超出返回 429 `RATE_LIMITED`，`Retry-After` 为距发送者下一个零点的秒数，`error.details.reason = "notice_daily"`；第 2 步的每分钟 / 每日限流不带 `reason`，前端靠这个区分文案。并发首发最多多放过一两条，可接受。

**源语言**（v1.24，取代 v1.9 的“取发送者母语”）：文本消息发送时由 `pkg/lang.Detect(正文, 发送者母语)` 按文字种类判断，结果存进 `messages.src_lang`；短语消息仍取发送者母语。规则：数完韩文、假名、汉字的字数和拉丁字母的词数后，韩文占中日韩字符一半以上 → `ko`；有假名 → `ja`；拉丁词数 × 2 大于中日韩字数 → `en`（只有拉丁字母且不超过 2 个词时按发送者母语）；有汉字 → 发送者母语是 `ja` 就算 `ja`，否则按简繁对照表（`cmd/tools/genhanzi` 用 Windows `LCMapStringEx` 生成的 `pkg/lang/hanzi_tables.go`）比较只在简体 / 只在繁体出现的字数，多的一方胜，一样多按发送者的中文母语，不是中文就当 `zh-Hans`；什么都没有（纯 emoji、数字）→ 发送者母语。接收者母语等于 `src_lang` 就不翻译。翻译提示词把源语言写成“大概是 X（按文字判断，可能不准）”，让模型按实际语言翻成目标语言、已经是目标语言就原样返回；`PromptVersion` 升为 `t3`，旧缓存自然失效（PRD 8.1 v1.19）。

**拉取** `GET /rooms/{id}/messages?before=|after=&limit=&scope=|peer_id=`（v1.9；`scope` / `peer_id` 为 v1.16 新增）：`limit` 默认 30、最大 100；不给游标取最新的，`before` 取紧挨着它之前的，`after` 取紧挨着它之后的，二者不能同时给。返回 `{ items, has_more }`，`items` 一律按 id 从旧到新。只返回调用者自己发的或有自己 delivery 的（私聊只有双方可见）；调用者必须当前在席。接收者在发送那一刻确定：之后入房的人看不到之前的消息。v1.14：调用者自己那份 delivery 被审核隐藏（`mod_status = block`）的消息不返回；发送者与调用者有屏蔽关系的消息也不返回（自己发的照常返回），解除屏蔽后重新出现（7.9）。**断线恢复**：重新 `room.sub` 后，客户端用 `after=` 补齐（不带筛选；起点怎么取见前端 TRD 第 7 章规则 11，`after` 只要求是 UUID，不要求真有这条消息，v1.16），不做 Redis Stream 重放。

**按会话筛选**（v1.16）：两个可选参数，与 `before` / `after` / `limit` 可组合。`scope=room` 只返回小屋通知；`peer_id=<uuid>` 只返回调用者与该用户之间的私聊（双向），对方已离席也照常返回历史，查不到就是空列表；两者都不给与原来相同（混合）。两者同时给、`scope` 不是 `room`、`peer_id` 不是 UUID 或等于自己：400 `VALIDATION_FAILED`，`fields` 列出对应参数；空值视为没给。上面的可见性规则（delivery、屏蔽、审核隐藏、在席）全部不变，筛选只是再收窄。不加索引：现有的 `(room_id, id)` 对一间小屋 30 天的量够用。

**`MessageView`**（REST 响应与三种消息事件共用）：`id`、`room_id`、`sender{user_id, nickname, pet_type}`、`scope`、`to_user_id`、`kind`、`phrase_id`、`src_lang`、`text`（原文）、`client_msg_id`（只在发送者自己的视图里有）、`polish_requested`、`created_at`、`delivery`（发送者视角为 null，键始终输出，契约写法见第 8 章，v1.16；接收者为自己那一行：`id`、`target_lang`、`base_text`、`translation_status`、`polished_text`、`polish_status`）。

**润色的两个入口**【假设】（B5b）：
- **发送方开关**：`polish=true`，扣发送者 1 次（第 4 步），每个接收者的翻译完成后各自润色；翻译最终放弃时润色记为 `fallback`，配额不退。同一 `client_msg_id` 并发首发时两次请求都可能扣配额（最多多扣 1 次），不退还（v1.12）。
- **接收方按钮**：`POST /deliveries/{id}/polish`，只有该接收者、且仍在席时能调用（否则 `DELIVERY_NOT_FOUND`）；把该行从 `none` 认领为 `pending` 与扣配额放在同一个事务里，扣配额被拒就整体回滚（该行仍是 `none`）；并发的另一次点击被这一行的锁挡住，等前一次结束后再判断，所以连点、并发点击只扣 1 次，也不会有人先拿到 `pending`、该行随后又退回 `none`；入队失败仍返回 202，由补偿扫描在 2 分钟后捡起（v1.12）；扣接收者 1 次，返回 202 与当前视图，结果以 `message.polished` 通知。这份 delivery 被审核隐藏（`mod_status = block`）或与发送者有屏蔽关系时，在认领之前就返回 `DELIVERY_NOT_FOUND`，不扣配额（v1.14）；已经 `pending` / `done` / `fallback` 时直接返回、不再扣；翻译未完成或是短语消息返回 `POLISH_NOT_READY`；配额、每分钟上限、全局预算或开关不允许时返回 `QUOTA_EXCEEDED`（`details.reason`：`daily_quota` / `minute_limit` / `global_budget` / `disabled`）。
- 两个入口共用缓存与配额；极短文本（10.3.1）不调用模型、不扣配额。

**卡片切换“润色译文 / 基础译文 / 原文”完全在客户端完成**：`MessageView` 里同时有原文、基础译文与润色译文。

**短语** `GET /config/phrases?v=`（v1.9）：短语表是代码常量，带版本号；先定 8 个（`good_morning`、`good_night`、`thank_you`、`sorry`、`ok`、`see_you`、`congrats`、`take_care`），每个有五种语言文字。`v` 等于当前版本返回 304，否则返回 `{ version, phrases: [{ id, texts }] }`。发短语只传 `phrase_id`，不调用 AI，也不能润色。前端随包带一份 `assets/phrases/phrases.json`，是 `phrases.go` 的手工拷贝（现为 version 2）；改短语或版本号时两边必须同步（v1.16）。

### 7.5 打卡与装扮

v1.15 按 B6b 设计（`docs/superpowers/specs/2026-11-25-b6b-checkin-decor-design.md`）重写，数值是代码常量（`internal/service/decor.go`），改动要发版。

**规则**
- 打卡按小屋算，在席成员每间每天一次（打卡者自己时区的日期，唯一键保证），每次 +10 能量；一个人的小屋也能打。
- **全员奖励** +20：每次成功打卡后判断，在席且 `users.status = 'active'` 的成员（至少 2 人）每人都有一条最近 24 小时内、还没用掉的本小屋打卡时发放，并把每人最早的那条标 `bonus_at`（用掉）。所以奖励次数不会超过任何一个人的打卡次数。只在打卡时判断，有人退出、被移除或被封之后不会当场补发；长期不来的成员不豁免，房主可以移除。
- **打卡状态** `checkin_expires_at`：今天打过是当地的下一个零点，没打是 null；客户端比较时间即可，过零点不推事件。它看“当地今天”，全员奖励看“24 小时内没用掉的”，两者偶尔不一致，界面不解释规则。
- **装扮**（12 件，阈值为累计能量）：`wall_clock` 10、`picture_frame` 40、`floor_lamp` 80、`string_lights` 140、`potted_tree` 220、`wall_map` 320、`woven_basket` 440、`bookshelf` 580、`mailbox` 740、`yarn_ball` 920、`record_player` 1120、`wind_chime` 1340。每次打卡后，阈值已达到且还没记录的都写入 `room_decor`；调高阈值不会收回。名称与画法在前端，后端只认 `item_id`。
- 能量、装扮、打卡记录不因退出、移除、解散而变化；屏蔽不影响打卡与状态显示。

**事务** `POST /rooms/{id}/checkin`

```
1. 锁房间行；房间不存在或调用者不在席 → ROOM_NOT_FOUND
2. 按调用者时区算 local_day 与当地下一个零点（时刻在拿到锁之后取）
3. INSERT checkins ON CONFLICT DO NOTHING；0 行 = 今天打过：返回 already=true 与当前进度，不发事件
4. 判断全员奖励（一条 SQL），满足则标记 bonus_at
5. room_progress 加 10 或 30；写入新达标的 room_decor
6. COMMIT 后向全部在席成员（含自己）发 checkin.updated，每件新装扮发一条 decor.unlocked
```

锁房间行让同一间小屋的打卡排队，也与入房、退出、移除、解散互斥，“最后两个人同时打卡”一定恰好发一次奖励。重复打卡幂等返回 200，超时重试与连点不用特殊处理。

`GET /rooms/{id}/decor` 返回能量、下一个阈值和完整目录（未解锁的 `unlocked_at` 为 null）。打卡提醒推送留到 B7。

### 7.6 桌面 Widget 数据

v1.18 按 B7a 设计（`docs/superpowers/specs/2026-11-29-b7a-reach-design.md` 第 8 节）落地。

`GET /widget/snapshot`（每用户每分钟 30 次）：`{generated_at, me: {pet_type}, rooms: [...]}`。`rooms` 是调用者所有在席小屋（最多 2 间），自己的小屋排第一，每间带 `room_id`、`is_own`、`members`（**不含调用者自己**，只有自己时为空数组，前端据此显示“打瞌睡 / 等待搭子”；每人 `user_id`、`nickname`、`pet_type`、`presence`）和 `latest_letter`（这间小屋里发给调用者、对其可见的最新一封信的 `from_nickname`、`scope`、`sent_at`，**不含正文和译文**，自己发的不算，与发信人有任一方向屏蔽的不算（与拉消息一致），没有为 null）。最大情况（2 间 × 5 人、昵称 20 字）响应体在 2KB 内。

`ETag` 是去掉 `generated_at` 后内容的 SHA-256 前 16 字节（弱 ETag），`If-None-Match` 相同返回 304。Widget 由系统调度刷新，**不依赖 WebSocket**；Widget 显示发信人昵称，不显示内容（用户决定）。

### 7.7 推送策略

v1.18 按 B7a 设计（同上，第 6、7 节）重写。

**链路**：业务事务提交后，api 里的 `PushDispatcher` 算好接收人、过滤屏蔽、带上 actor 昵称，每个接收人入一个 asynq 任务（`push:send` / `push:widget`，队列 `push`，worker 权重 `translate 6、push 4、polish 3、default 1`，最多 3 次尝试，重试间隔 10 秒、30 秒，任务超时 10 秒）。一次通知的全部入队共用 1 秒预算，第一次入队失败就放弃这次的其余入队；入队失败不影响业务请求。worker 的 `PushService` 判断规则后经 `pkg/fcm` 发出。Redis 故障期间推送会丢（通知是尽力送达，打开 App 能看到）。

**触发与接收人**

| kind | 触发 | 接收人 | 同屋 5 分钟合并 |
| :-- | :-- | :-- | :-- |
| `message` | 消息落库 | 每个 delivery 的接收者（私信 = 对方，小屋通知 = 其他在席成员） | 是 |
| `member_joined` | 入房成功 | 原有其他在席成员 | 是，与 `message` 共用 |
| `kicked` | 房主移除成员 | 被移除者 | 否 |
| `dissolved` | 房主解散 | 除房主外的在席成员 | 否 |
| `code_void` | 入房导致满员、码被作废（解散时作废不推） | 被作废码的持有者，去掉本次入房者 | 否 |
| `checkin_nudge` | 打卡成功（非重复）且在席 ≥ 2 人 | 其他在席、按**各自时区**今天还没在这间打卡的成员 | 否；每 (接收者, 小屋, 接收者当地日期) 最多一次 |
| `member_leaving`（v1.19） | `DELETE /me` 成功（重复调用不再发） | 他每间在席小屋的其他在席成员 | 否；**不计入每天 10 条**，夜间照样丢弃 |
| `member_returned`（v1.19） | `POST /me/restore` 撤销成功 | 同上 | 否；同上 |
| `notice_reply`（v1.28） | 有人回复小屋通知（楼主自己回复不发） | 楼主 | 是，与 `message` 共用；计入每天 10 条 |

**屏蔽**：任何 kind，接收者与 actor（发信人、入房者、房主、打卡者）之间任一方向有屏蔽，就不给这个接收者入任何任务；查屏蔽出错时这次谁都不通知。

**worker 判断顺序**（任何一步不通过就丢弃并以成功结束，按原因计入 `petbridge_push_total{kind,result}`）：① 账号 `active`；② 有 WebSocket 连接（presence）就不推，读 presence 出错当作离线；③ 接收者时区（缺失或无效按 UTC）`[23:00, 08:00)` **直接丢弃，不补发**；④ 打卡提醒再确认接收者仍在席、今天仍没打卡；⑤ 合并 `push:merge:{uid}:{room}`（SET NX EX 300）；⑥ 打卡提醒一天一次 `push:nudge:{uid}:{room}:{day}`；⑦ 每日上限 `push:daily:{uid}:{day}` 超过 10 丢弃；⑧ 该用户有 token 的设备，没有就丢；⑨ 每台设备各发一条。⑤–⑦ 的 Redis 出错时放行；发送失败不回滚这些键。一个任务通过 ⑤–⑦ 后写 `push:gated:{task_id}`（10 分钟），它的重试看到这个标记才跳过 ⑤–⑦；在 ⑤–⑦ 之前就失败的任务（如数据库短暂出错），重试时照常经过 ⑤–⑦，所以不会因此多发打卡提醒或绕过合并与每日上限。打卡提醒因在线被丢时不占“一天一次”。

**发送结果**：任一台成功即成功；FCM 404 `UNREGISTERED` 或 400 指向 token 的 `INVALID_ARGUMENT` → 该设备 `push_token` 置 null；其他 4xx 记 warn 不重试；401/403 凭据被拒 → 不重试、不删 token；429/5xx/网络错误/超时 → 交给 asynq 重试。

**通知内容**：只写事件，**不带消息正文或译文**（用户决定）。标题统一 `PetBridge`；正文按该设备 `locale` → 用户 `native_lang` → `en` 选语言，文案在 `internal/service/push_rules.go`：

| kind | zh-Hans | zh-Hant | ja | ko | en |
| :-- | :-- | :-- | :-- | :-- | :-- |
| message | {name} 给你寄来一封信 ✉️ | {name} 寄給你一封信 ✉️ | {name}さんから手紙が届いたよ ✉️ | {name}님이 편지를 보냈어요 ✉️ | {name} sent you a letter ✉️ |
| member_joined | {name} 进了小屋 🏠 | {name} 進了小屋 🏠 | {name}さんが小屋に来たよ 🏠 | {name}님이 오두막에 들어왔어요 🏠 | {name} joined your cabin 🏠 |
| kicked / dissolved | 你已离开该小屋 | 你已離開該小屋 | 小屋から退出しました | 오두막에서 나왔어요 | You've left the cabin |
| code_void | 小屋已满，你的邀请码已失效 | 小屋已滿，你的邀請碼已失效 | 小屋が満員になり、招待コードは無効になりました | 오두막이 가득 차서 초대 코드가 만료됐어요 | The cabin is full, so your invite code no longer works |
| checkin_nudge | {name} 打卡了，一起来吧 ✨ | {name} 打卡了，一起來吧 ✨ | {name}さんがチェックインしたよ。一緒にしよう ✨ | {name}님이 출석했어요. 같이 해요 ✨ | {name} checked in. Come join them ✨ |
| member_leaving | {name} 申请注销账号，3 天后将离开小屋 | {name} 申請註銷帳號，3 天後將離開小屋 | {name}さんがアカウント削除を申請しました。3日後に小屋を離れます | {name}님이 계정 삭제를 신청했어요. 3일 후 오두막을 떠나요 | {name} asked to delete their account and will leave the cabin in 3 days |
| member_returned | {name} 回心转意，回到小屋啦 🏠 | {name} 回心轉意，回到小屋啦 🏠 | {name}さんが考え直して、小屋に戻ってきたよ 🏠 | {name}님이 마음을 바꿔 오두막으로 돌아왔어요 🏠 | {name} changed their mind and is back in the cabin 🏠 |
| notice_reply（v1.28） | {name} 回复了你的通知 💬 | {name} 回覆了你的通知 💬 | {name}さんがあなたのお知らせに返信したよ 💬 | {name}님이 내 공지에 답글을 남겼어요 💬 | {name} replied to your notice 💬 |
| （昵称缺失时的 {name}） | 搭子 | 搭子 | なかま | 친구 | A friend |

ja / ko 文案待母语者检查。FCM 消息：`android.priority = HIGH`，`android.notification.channel_id = "messages"`（前端创建的开震动渠道），`tag = room_id`（同屋新通知替换旧的；`kicked`、`dissolved`、`code_void` 不设），`data = {type, room_id, peer_id?}`（`peer_id` 只有私信有，用于点击跳转），不设 `apns` 段。

**前台提示**（用户决定）：App 在前台时后端不发 FCM（第 ② 步），由前端根据 WebSocket 事件弹不震动的 App 内横幅，见前端 TRD 第 15 章。

**Widget 刷新推送**：新信、有人加入 / 离开 / 被移除 / 被解散时，给相关成员中装了 Widget 的设备发 data-only `{type: "widget.refresh"}`（`android.priority = NORMAL`）。合并方式是“首条立即，窗口内后续合并成窗口结束时的一条”：api 入队时 `SET push:widget:{uid}:{room} NX EX 300`，设上了立即入队；没设上就按该键剩余时间入一个延迟任务，`TaskID = push:widget:trail:{uid}:{room}:{到期 unix 秒}`，一个窗口最多一条尾随任务。worker 只看账号与在线，**不看夜间、不计每日上限**。它与通知一样只发给有 `push_token` 的设备：前端在推送开关关闭或没有通知权限时登记 `push_token: ""`，这样的设备收不到 `widget.refresh`，Widget 只在打开 App 时更新（v1.26，用户认可）。iOS 对静默推送有系统节流，**不保证送达**，前端文案不得承诺实时。

**日志**：不记 push token、凭据内容、昵称与文案，只记 kind、结果与设备 id。

### 7.8 房主管理（踢人、解散、自助补码、退出）

对应 PRD R10、R11。以下操作都只有**房主**能对**自己的小屋**执行，服务端校验 `rooms.owner_id = 当前用户`，否则返回 `NOT_ROOM_OWNER`。所有操作各自一个事务，遵守 7.2 的统一加锁顺序。

**移除成员** `DELETE /rooms/{id}/members/{user_id}`

```
1. 校验：调用者是房主；目标在席且不是房主本人（房主不能移除自己）
2. UPDATE room_members SET left_at=now(), left_reason='kicked'
      WHERE room_id=$r AND user_id=$u AND left_at IS NULL
      → 0 行：目标已不在房内，按幂等视为成功：曾经在席（退出、被解散，含刚好抢先一步退出）的仍写 room_bans，
        不改人数、不发事件；从没进过的人不写任何东西，直接返回
3. INSERT room_bans ON CONFLICT DO NOTHING
4. UPDATE rooms SET member_count = member_count - 1, status = 'open' WHERE id=$r
      （原为 full 则恢复 open；此前因满员而作废的码保持 void，不恢复）
5. COMMIT 后：向房内其余成员发 member.left{reason:"kicked"}，向被移除者发 room.kicked，
   并让其连接退订该房间；给被移除者发一条普通推送（v1.18，kind `kicked`，见 7.7）
```

座位号随 `left_at` 释放，下一位入房者取最小空位。被移除者仍保留“自己的小屋”，不影响其继续使用其他功能。

**解散** `POST /rooms/{id}/dissolve`

```
1. 校验：调用者是房主
2. 先按 code 排序锁定该房间全部 unused 码（SELECT code FROM invite_codes WHERE room_id=$r AND status='unused' ORDER BY code FOR UPDATE，
   与入房 7.2 第 1 步同序），再 UPDATE invite_codes SET status='void' WHERE room_id=$r AND status='unused'   （先码，后房间）
3. UPDATE room_members SET left_at=now(), left_reason='dissolved'
      WHERE room_id=$r AND user_id <> owner_id AND left_at IS NULL
4. UPDATE rooms SET member_count=1, status='open' WHERE id=$r
5. COMMIT 后：向每位被移出的成员发 room.kicked（reason 为 dissolved），向房主发每位被移出成员的
   member.left{reason:"dissolved"}（v1.4），向被作废码的持有者发 code.invalidated{reason:"dissolved"}；不加入黑名单
```

解散不拉黑：这些成员日后拿到新码仍可再次加入。解散后房间只剩房主，与注册时的初始状态一致，只有能量、装扮与打卡记录保留（v1.15，见 7.5）。

**自助补码** `POST /rooms/{id}/codes`

```
1. 校验：调用者是房主；SELECT ... FROM rooms WHERE id=$r FOR UPDATE（串行化同一房间的并发补码）
2. 房间 status 必须为 open；空位数 free = capacity - member_count
3. 房间当前“未使用且未过期”的码数 < free（生成后不得超过空位数）
4. 今日（按房主时区的 local_day）source=owner_regen 的码数 < OWNER_REGEN_DAILY_LIMIT（默认 3）
5. 房主终身累计获得码数（除 zero 外所有来源）< REWARD_CODE_LIFETIME_CAP（默认 20）
6. INSERT invite_codes(source='owner_regen', expires_at=now()+CODE_TTL_DAYS)
```

任一条件不满足返回 `CODE_ISSUE_LIMIT`，`error.details.reason` 取 `room_full` / `enough_unused` / `daily_limit` / `lifetime_limit`，前端据此展示不同文案。

**今日剩余次数**（v1.10，对应 PRD F2.9）：`GET /rooms/mine` 中 `is_owner = true` 的房间带 `regen_remaining_today = max(0, OWNER_REGEN_DAILY_LIMIT − 今日已补码数)`，“今日”与第 4 步相同（房主时区的 local_day，同一套计数查询）；他人小屋为 `null`。它只反映第 4 步，满员、未使用码已够、终身上限仍以补码接口的结果为准。只读查询，不加锁，与并发补码之间可能短暂不一致，以补码接口为准。

**成员退出** `POST /rooms/{id}/leave`：仅限“所加入的他人小屋”。房主对自己的小屋调用返回 `OWNER_CANNOT_LEAVE`（应使用解散）。事务内置 `left_reason='left'`、`member_count - 1`、满员则恢复 `open`；不拉黑，已作废的码不恢复。COMMIT 后向房内其余成员发 `member.left{reason:"left"}`，并向退出者本人发 `room.kicked{reason:"left"}`，让其其他设备同步离开（v1.4）。**幂等规则（B3b 定稿）**：曾经在席、现已不在席的人（主动退出、被移除、被解散）再次调用一律返回成功（204），所以被移除者与主动退出者看到的结果完全一致，不会暴露"被移除"；从没进过该房间的人，或房间不存在，返回 `ROOM_NOT_FOUND`。房主类操作（移除、解散、补码）对在席的非房主返回 `NOT_ROOM_OWNER`，对其他人返回 `ROOM_NOT_FOUND`。入房、移除、解散、补码、退出的事务遇到死锁或序列化失败（`40P01`/`40001`）时整体重试一次。

**测试要求**：踢人与入房并发（最后一个席位）不超员；dissolve 与 join 并发不死锁；补码并发不超过“空位数”和每日上限；被移除者用同房间新码入房一律得到 CODE_INVALID。

### 7.9 内容审核、屏蔽与举报（v1.14，B6a）

对应 PRD F3.4、F4.7、F6.6、8.4 与第 13 章；设计见 `docs/superpowers/specs/2026-11-23-b6a-moderation-safety-design.md`。B6 先面向**熟人内测**，不是应用商店送审：挡住明显的坏内容、留下可查的记录即可。审核用**本地词库 + 模型返回的 `risk`**，不接外部审核 API；以后送审时再写一个新的 `Moderator` 实现接进来，调用方不用改。

**词库与匹配**（`pkg/wordfilter`）

- 词库在 `internal/service/modwords/`，每个语种一个文件（`ja.txt`、`ko.txt`、`zh-Hant.txt`、`zh-Hans.txt`、`en.txt`），每行 `block<TAB>词` 或 `review<TAB>词`，`#` 开头为注释；用 `go:embed` 打进二进制，改词要发版重启，不做热更新。`cmd/api` 与 `cmd/worker` 启动时加载，加载失败拒绝启动。
- 种子词库每个语种约 50–60 条，覆盖自伤 / 自杀、诈骗与引流（联系方式加金额）、色情、仇恨与严重辱骂、针对未成年人的不当内容；只有明确高危的标 `block`，含糊的标 `review`。
- **所有语种合成一个自动机**，不看文本声明的语言（用户可能混用语言，按语言分开匹配会漏）。繁简不互转，两份词库各写一份。
- **归一化**（文本与词条相同）：NFKC 并转小写 → 片假名转平假名 → 去掉零宽字符。
- **两种匹配**：
  - 只由 ASCII 字母、数字和单个空格组成的词条（英文单词或短语）**整词匹配**：文本里的连续空白先合成一个空格，整个词条两侧必须是词边界（前后不是 ASCII 字母或数字），所以 `class`、`assistant` 不会命中 `ass`，多词短语也不会误伤只含其中一个词的句子。代价是短语中间夹了标点（如 `add me, on line`）时不命中，可以接受。
  - 其余词条（含汉字、假名、韩文）做**子串匹配**，文本先去掉空白和常见分隔符（`. - _ * · ・ 、 ,` 等），挡住“死 了 算 了”这类插空格的写法。
- 命中词去重，最多记 10 个；500 字的文本单次匹配远低于 1ms，进程启动时构建一次。

**`Moderator` 与 `ModResult`**

- `ModResult{Verdict, Model, Source, Terms}`：`Verdict` 是最终结论（pass / review / block）；`Model` 是模型自己的判断；`Source` 为 `wordlist` / `model` / `both`（pass 时为空）；`Terms` 是命中的词条（归一化后）。
- `CheckOutgoing` 只看词库，用于发送前与昵称；`CheckTranslated` 取词库与 `risk` 中更严的一个：`risk = block` → block，`review` → review，`none` 与未知值不升级。
- **整条撤回只看 `Model`**（模型判 `risk = block`），不看 `Source`：“词库 block + 模型 review”只隐藏这一组，不会被误判为整条撤回。
- 本地词库不会出错，error 始终为 nil；接口保留 error，留给以后的外部 API 实现。

**审核记录 `mod_flags`**（6.1）：verdict 为 review 或 block 就写一条。写入失败只打日志，不影响主流程（审核结论本身已落在 messages / deliveries 上）。

**各环节的处理**

| 环节 | 疑似（review） | 高危（block） |
| :-- | :-- | :-- |
| 发送前（7.4 第 4 步） | `messages.mod_status = review`，照常发送 | 422 `CONTENT_BLOCKED`（不带 `details`、不说明原因），消息不入库、不扣配额 |
| 昵称（7.1） | 放行 | 422 `CONTENT_BLOCKED`，`details.fields = ["nickname"]` |
| 译文（7.4 第 10 步） | 照常显示，`deliveries.mod_status = review` | 只有词库命中：只隐藏这一语言组；模型判 `risk = block`：整条撤回（用户决定：按来源区分） |
| 润色 | 存 done，flag 里存润色结果；`deliveries.mod_status` 不改（它只代表基础译文的结论） | 不存润色结果，`polish_status = fallback`（客户端继续显示基础译文，与现有回退一致），flag 里存被拒的润色结果 |

- **只隐藏一组**：该组 delivery 存 `translation_status = done`、`base_text` 照存（供复核）、`mod_status = block`；等待中的润色直接置 `fallback`、不入队；不发 `message.translated`，改发 `message.removed`；每个 delivery 写一条 `mod_flags`。
- **整条撤回**（说明原文本身有问题）：一条语句把 `messages.mod_status` 与这条消息的**全部** delivery 置 `block`（同语言的、其他语言组已完成的、还在 pending 或 failed 的都算），`translation_status` 一律置 `done`、`base_text` 不动，补偿扫描因此不会再捡起它们，不用改扫描的 SQL；等待中的润色置 `fallback`；本次运行里还没处理的语言组不再调用模型；给每个仍在席、且与发送者没有屏蔽关系的接收者发 `message.removed`；写一条 `mod_flags`（stage `translation`，`delivery_id` 为空）。之后的重试与补偿扫描看到 `messages.mod_status = block` 直接跳过。
- **被隐藏的 delivery**：拉取不返回；`ViewsOf` 的接收者里不含它，worker 不推；润色按钮在认领、扣配额之前返回 `DELIVERY_NOT_FOUND`；润色任务开头也检查，命中就置 `fallback`，不调用模型。
- **发送者不受影响**：整条撤回时发送者自己仍看得到这条消息，界面与正常消息一样，不暴露审核结论。PRD 5.2 的“消息未能送达”只用于发送前拦截。
- **不做译后审核的情况**：目标语言与原文相同的接收者不走模型（发送前已审过）；翻译失败或放弃重试的接收者继续看到原文（已过发送前的词库），熟人内测阶段可以接受。
- **缓存**：翻译与润色缓存同时保存 `risk`，命中时审核结论不变；`risk = block` 的结果不写缓存（第 11 章）。
- **日志**：只记 id、语言、verdict、命中词数量，不记正文、译文、润色文、昵称和命中词（第 13 章）。

**屏蔽**（用户选定：双向不投递、双向不能私聊、对方无感知，不影响同屋）

- 接口见第 8 章，需登录且已 onboarding（否则 `ONBOARDING_REQUIRED`）。`POST /blocks {user_id}` 返回 204，已屏蔽也是 204（幂等）；屏蔽自己、用户不存在、对方未 onboarding 返回 400 `VALIDATION_FAILED`（`fields: ["user_id"]`）；`user_id` 不区分大小写，存小写；每人最多屏蔽 500 人，超出返回 409 `BLOCK_LIMIT`。`DELETE /blocks/{user_id}` 返回 204，本来没屏蔽也是 204。`GET /blocks` 返回 `{ items: [{ user_id, nickname, pet_type, blocked_at }] }`，按 `blocked_at` 倒序，不分页。
- 屏蔽时不发任何 WS 事件，对方无感知；屏蔽者的其他设备下次拉取时生效。
- **效果**（任一方向存在 blocks 行即“有屏蔽关系”）：
  1. 小屋通知（`scope=room`，v1.16 改称）：不给对方生成 delivery，`message.new` 也不发给对方。
  2. 私聊：照常返回 202、消息入库，但不生成 delivery，对方什么也收不到，发送方看起来一切正常；`AGE_RESTRICTED` 校验照旧在前面。
  3. 拉历史：对方发的消息不返回（自己发的照常返回），屏蔽前已收到的也一起隐藏，解除后重新出现；屏蔽期间发的消息没有 delivery，解除后也看不到。
  4. 在途的翻译 / 润色：屏蔽前发出、屏蔽后才完成的，worker 推 `message.translated` / `message.polished` / `message.removed` 前检查屏蔽关系，有就不推；润色按钮返回 `DELIVERY_NOT_FOUND`，不扣配额。
  5. 不受影响：小屋快照、presence、`pet.tap`、入房、房主管理（禁止同屋会让对方察觉，不做）。

**举报** `POST /reports`

- 请求体 `{ target_user_id, room_id, message_id?, reason, note? }`，成功返回 201 `{ id, created_at }`。`reason` ∈ `harassment` / `spam` / `sexual` / `self_harm` / `minor_safety` / `other`；`note` 去首尾空白后不超过 500 字。
- 校验（失败返回 400 `VALIDATION_FAILED`，列出字段）：`target_user_id` 不是自己；举报人与被举报人都曾在 `room_id` 有过席位（不要求现在仍在席，对应成员列表入口和已经退出的人）；带 `message_id` 时，该消息属于 `room_id`、发送者是 `target_user_id`，且举报人有这条消息的 delivery。
- **去重**：同一举报人、同一目标、同一 `message_id`（含都为空）已有 `open` 举报时直接返回那一条（201，同一个 id）；部分唯一索引保证并发重复举报也只有一条（6.1）。
- **限额**：每人每个 UTC 日 20 次，用数据库计数，超出返回 429 `RATE_LIMITED`，`Retry-After` 为到下一个 UTC 零点的秒数。`/blocks` 与 `/reports` 不另设每分钟上限。
- 举报不自动屏蔽，客户端可以在举报后顺便问用户要不要屏蔽。`reason = minor_safety` 或任一方是 `13_17` 时日志用 warn 级别（不含正文），`modctl` 列表里置顶。

**运营 CLI `cmd/tools/modctl`**（`task modctl -- …`）：MVP 的人工复核队列与举报处理工作台，代替管理后台（第 19 章 F6）。直连数据库（读 `DATABASE_URL`），输出普通文本表格；正文只在运营者本机终端里显示，不进日志。

| 命令 | 作用 |
| :-- | :-- |
| `modctl flags [-status open] [-stage S] [-since 24h]` | 列出审核记录与正文；正文取 `mod_flags.text`，没有时联表 messages / deliveries |
| `modctl flags ack <id>…` | 标记为 reviewed |
| `modctl reports [-status open]` | 列出举报，带双方昵称与年龄段；有消息时带原文与该举报人那份译文 |
| `modctl reports resolve \| dismiss <id> [-note N]` | 处理举报，写 `handled_at`、`handled_note` |
| `modctl ban <user_id>` | `users.status = banned`（只能从 active 改），吊销其全部 refresh token |
| `modctl unban <user_id>` | 恢复为 active（只能从 banned 改） |

封禁的效果：HTTP 由 `Auth()` 每次请求查状态，立即返回 403 `ACCOUNT_DISABLED`；已建立的 WebSocket 在下一次 ping 时（每 25 秒一次，最迟约 25 秒）以关闭码 4403 断开（7.3），不需要跨进程通知；接收者只取 `status = active` 的在席成员，被封者不再生成 delivery，也不再花翻译费用；被封者的席位与自己的小屋保持原样，房主可以手动移除，需要时运营者用 SQL 处理。

### 7.10 账号删除与数据保留（v1.19，B7b）

设计见 `docs/superpowers/specs/2026-11-30-b7b-account-deletion-design.md`。

**用户的决定**：删除后先有 **3 天反悔期**，给本人反悔的机会；期内资料与小屋都留着，同屋的人收到通知，系统替他打卡；期内再登录进入挽留页（“是否回心转意啦？”），选“回心转意”撤销，选“真的要离开”只退出登录、倒计时照走；满 3 天离开所有小屋、自己的小屋解散，并**立即抹掉资料**；30 天清理时，没处理完的举报证据留着，处理完再删。

**状态**：`active` →（`DELETE /me`）→ `pending_deletion`（`delete_after = 申请时间 + 72 小时`，代码常量 `DeletionGrace`）→（撤销）→ `active`，或 →（到期）→ `deleted`。

| 时刻 | 做什么 |
| :-- | :-- |
| 申请（`DELETE /me`） | 一个事务：锁用户行、改状态、吊销全部 refresh token、删除全部设备登记（推送立即停）。提交后给他每间在席小屋的其他成员发 `member.leaving{leaving_at}` 与 `member_leaving` 推送。重复调用返回原来的 `delete_after`，不延长、不再通知。被封禁的账号不能自助删除（403 `ACCOUNT_DISABLED`）。 |
| 反悔期内 | 只放行 `GET /me`（带 `account_state`、`delete_after`）、`DELETE /me`、`POST /me/restore`、`GET /me/export`（v1.20）、刷新与登出；其余 403 `ACCOUNT_PENDING_DELETION`（`details.delete_after`），WS 升级同样。席位不动，成员信息带 `leaving_at`；别人给他发的信照常投递（`ActiveRecipients` 收 `active` 与 `pending_deletion`），撤销后能看到；他小屋的码入房返回 `CODE_INVALID`、码不作废；worker 每天按他的时区替他在每间在席小屋打卡（`SystemCheckin`：不发打卡提醒，全员奖励照旧只算 active 成员）。 |
| 撤销（`POST /me/restore`） | 锁行，`pending_deletion` 且未到期才改回 `active`；已是 `active` 为幂等成功。提交后发 `member.leaving{leaving_at: null}` 与 `member_returned` 推送。客户端重新登记设备。 |
| 到期（最终处理） | ① **封口**：锁行复核，改为 `deleted`、`delete_after` 保留，之后撤销一定失败；② 走现有逻辑离开别人的小屋（`Leave`）、解散自己的小屋（`Dissolve`，未用的码作废、被移出的人收到推送）；③ 一个事务里房主席位离开、小屋改为 `closed`（`member_count = 0`，能量与装扮留在库里）、删除登录身份 / refresh token / 设备、资料字段置空并清 `delete_after`；屏蔽关系两个方向都保留（v1.35），对方的屏蔽名单里显示为“已注销用户”，可以照常解除。每步可重跑；`Dissolve` 遇到已关闭的小屋直接返回，不会被重跑改回 open。他发过的信留到 30 天清理，昵称为空，前端显示“已注销用户”。同一个 Google 账号再登录是全新的用户。 |

**谁触发最终处理**：worker 的清理循环每轮最多处理 100 个到期账号；登录遇到已到期未处理的账号当场处理再按新用户登录；刷新与撤销遇到已到期的当场处理并返回 403 `ACCOUNT_DISABLED`。

**30 天清理**（`RetentionPeriod`）：`messages.created_at` 早于 30 天的整行删除（`deliveries` 级联），**跳过还有 `open` 举报指向的消息**；`mod_flags` 只删 `reviewed` 且早于 30 天的。每批 1000 行、每轮每张表最多 20 批，`for update skip locked`，多个 worker 不会重复删。取代原来“脱敏为元数据”的写法（元数据没有使用方）。`checkins`、`ai_usage_daily` 不清理。

**清理循环**（`task.RunCleanup`，每 5 分钟）：依次 `auto_checkin`、`finalize`、`purge_messages`、`purge_mod_flags`；每步独立，出错或 panic 只记日志，下一步照跑；指标 `petbridge_cleanup_total{step,result}`。

**不做**（放 B8）：数据导出、App 外的网页删除入口（Google Play 上架要求）。v1.20：两项已在 B8a 完成，见 7.11。

### 7.11 数据导出与网页删除入口（v1.20，B8a）

设计见 `docs/superpowers/specs/2026-11-30-b8a-local-launch-gate-design.md`。用户的决定：导出用 App 里的一个按钮、当场下载 JSON；网页删除入口用静态说明页 + 邮件申请，由运营用 `modctl` 替他发起删除；导出里别人发给他的信只给他在 App 里看得到的那一版。

**数据导出 `GET /me/export`**：本人自助取得自己的数据（日本、韩国、台湾个人信息法的查阅 / 取得权利）。

| 事项 | 规则 |
| :-- | :-- |
| 谁能用 | `active` 与 `pending_deletion`（反悔期内正是想带走数据的时候）；`banned` 返回 403 `ACCOUNT_DISABLED` |
| 返回 | `200`，`application/json`，`Content-Disposition: attachment; filename="petbridge-export-<UTC 日期>.json"`；**不套** `{data}` 外壳，文件自解释（`schema_version: 1`、`generated_at`、五种语言的 `notes`） |
| 限流 | 每用户每小时 3 次，429 `RATE_LIMITED`，`details.reason = "export_hourly"`；v1.21：全站同时最多 3 个导出在进行（一个导出最长占一条数据库连接 60 秒，连接池只有 20 条），满了立即返回 503 `NOT_READY` + `Retry-After: 3`，不排队，被拒的这次不占每小时 3 次的额度 |
| 时限 | 这条路由不用 8 秒请求时限与 15 秒写时限，两者都改为 60 秒；每页查询仍受数据库语句超时 5 秒约束 |
| 一致性 | 一个只读 `repeatable read` 事务里读完，导出是同一时刻的快照 |
| 内容 | 资料（含登录方式，不给 subject 与邮箱哈希）；当前在席的小屋（成员只给名牌上看得到的昵称与宠物）；离开过的小屋（只给房间 id 与加入 / 离开时间）；自己持有的码（不给使用者）；打卡；屏蔽名单（昵称）；自己提交的举报（不给处理备注）；设备（不给推送 token）；**发出的信**（含已离开小屋里的、被审核撤回的标 `removed`）；**收到的信**（只含当前在席小屋，按 `ListForViewer` 对别人来信的可见性：被隐藏 / 撤回 / 屏蔽的不给；发信人已注销时昵称为空、`sender_deleted: true`） |
| 不给 | `mod_flags`、奖励与邀请关系、refresh token、`ai_usage_daily`、别人的举报 |
| 体量 | 消息最多 30 天，最坏约 27 万条；小表先读齐，消息按 1000 条一页流式写出，内存不随条数增长 |
| 失败 | 首字节发出前出错返回普通错误 JSON；之后出错**直接断开连接**（`http.ErrAbortHandler`），客户端见到传输错误、或整份正文解析不成一个 JSON 就判为不完整并提示重试（不能只看最后一个字符：断点可能正好落在某条消息的 `}` 之后），不会把半份文件当完整的 |

**网页删除入口**（Google Play 要求卸载后也能申请删除）：

- `GET /account/delete`（不在 `/api/v1` 下，按 IP 每分钟 60 次）：一页静态 HTML，五种语言，按浏览器语言展开一种：① 在 App 里删除；② 已卸载则用登录用的 Google 邮箱发信到运营邮箱（`SUPPORT_EMAIL`，为空时页面提示尚未设置）；③ 会删除什么、保留什么。
- **邮箱哈希**（迁移 0010）：Google 登录时 ID token 的 `email_verified` 为真（布尔或字符串 `"true"`）才把规范化（去空格、小写）后的邮箱算 HMAC-SHA256 存入 `auth_identities.email_hash`，每次登录更新；未验证的登录不覆盖已有值；dev 登录同样存，方便本机测试。密钥由 `JWT_SIGNING_KEY` 派生（与日志哈希分开），轮换后旧哈希对不上，要等本人再登录。最终处理删除 `auth_identities` 时一并消失。存哈希失败只记日志，不挡登录。
- `modctl find-email <邮箱>`：只读，列出哈希命中的未删除账号（user id、登录方式、昵称、状态、注册时间、在席小屋数）。
- `modctl delete <user_id>`：只接 user id，走 `DeletionService.Request`，效果与 `DELETE /me` 完全相同（反悔期、吊销 token、删设备、同屋推送与 `member.leaving`）；事件照 worker 的做法经 Redis 频道 `ws:events` 由 api 转发；Redis 不可用时删除照常、同屋收不到通知并打印警告；被封禁账号拒绝。
- **核实身份**（运维手册第 4 节，不写代码）：只处理发件地址本身哈希命中的申请，回信请对方确认后再执行，收到确认后 7 天内处理（时限待法务确认）。

### 7.12 小屋通知的回复、表情与通知中心（v1.28）

设计见 `docs/superpowers/specs/2026-12-10-notice-replies-inbox-design.md`，计划见 `docs/superpowers/plans/2026-12-10-notice-replies-inbox.md`。

**回复**：发送接口加可选 `parent_id`。回复是 `scope = room`、`kind = text` 的消息，复用发送、审核、翻译、事件与 30 天清理；**只翻译、不润色**（请求里的 `polish` 被忽略，`POST /deliveries/{id}/polish` 对回复返回 400 `VALIDATION_FAILED`，`fields = ["id"]`）。只能回复本小屋的顶层通知：父消息是私信、回复或别的小屋的消息时 400（`fields = ["parent_id"]`）；不存在、已被审核撤回或与调用者有屏蔽关系时 404 `MESSAGE_NOT_FOUND`。回复不计入每天 10 条小屋通知，另有每人每间小屋每天 30 条（429 `RATE_LIMITED`，`reason = reply_daily`）。回复照常发给全部在席成员（`message.new` 等事件的 `MessageView` 带 `parent_id`；服务端总是返回这个字段，但 OpenAPI 里它**不在 required 里**，客户端缺这个字段时按顶层消息处理，旧服务端或没迁移的库不会让所有消息解码失败），但只推送楼主（`notice_reply`，楼主不在席或与回复者有屏蔽关系时不推，自己回自己不推），不刷新 Widget。

**读取**：`GET /rooms/{id}/messages?scope=room` 只返回顶层通知；不带筛选的追赶照常返回回复（带 `parent_id`），前端按 `parent_id` 归到对应通知下；`LatestLetter`（Widget）不算回复。`GET /rooms/{id}/messages/{mid}/replies` 返回某条通知的回复，可见性、游标、上限与消息拉取相同。

**撤回与清理**：目前只有审核撤回（7.9）；顶层通知被整条撤回时，它的全部回复一起标为 `block`，每个回复的每个接收者与发送者收到 `message.removed`。30 天清理时，通知本身或任一回复有未处理举报，整串都不删；否则删通知时回复随外键级联删除。

**表情**：固定 6 个，路径与存储用短名 `thumbs_up` / `heart` / `joy` / `wow` / `sad` / `pray`（显示为 👍 ❤️ 😂 😮 😢 🙏）。`PUT` 加、`DELETE` 取消，都幂等（204）；只能用于顶层小屋通知，检查同回复。只有真的变化了才发 `notice.reaction`；加表情时通知楼主的通知中心（自己点自己的不算；楼主已不在这间屋时也不算，v1.35），**不推送**。`GET /rooms/{id}/reactions?ids=` 返回每条通知的 `[{emoji, count, mine}]`，只计与调用者没有屏蔽关系的人，按固定顺序、不含 0；只认 `{id}` 这间屋未撤回的顶层通知，别屋消息、回复、已撤回通知的 id 不出现在结果里（v1.33）。每用户每分钟 60 次。

**通知中心**：`PushDispatcher` 在过滤屏蔽之后、**推送入队之前**给每个接收者写 `inbox_items`，所以推送被合并、夜间丢弃、超过每天 10 条或在线不推时，通知中心照样有记录。写入有自己的 2 秒时限，不受推送入队失败影响；查屏蔽出错时推送与通知中心都不写；写失败只记 warn。私信（`message` 且是 dm）不写。kind：`notice_new`（新小屋通知）、`notice_reply`（`message_id` 是回复本身）、`notice_reaction`（同一条通知合并成一行，`actor_id` 是最新点表情的人，`actor_count` 是当前点过表情的不同人数，每次更新重新变未读；取消表情不改这一行）、`member_joined`、`kicked`、`dissolved`、`code_void`、`checkin_nudge`、`member_leaving`、`member_returned`，接收人与对应推送相同。写入后给接收者发个人事件 `inbox.new`。api、worker、`modctl` 三处的 `PushDispatcher` 都接上了通知中心。

**接口**：`GET /inbox` 按 `updated_at desc, id desc` 分页（`before` 是上一页最后一条的 id），每项 `id, kind, room_id, room_owner_nickname, actor{user_id, nickname, pet_type}, actor_count, message_id, notice_id（要打开的顶层通知）, excerpt, created_at, updated_at, read`；`excerpt` 只在 `notice_new` / `notice_reply` 有，是调用者那份译文（没有就原文），最多 60 字。读取时再过滤：actor 现在与调用者有屏蔽关系的、指向的通知或回复已被撤回或清理的，都不返回，`GET /inbox/unread` 的 `has_unread` 用同一规则。`POST /inbox/{id}/read` 幂等，不是自己的 id 静默忽略；`POST /inbox/read-all`。文案由前端按 kind 渲染。worker 的清理循环删 `updated_at` 超过 30 天的行（`purge_inbox`）。

---

## 8. REST API 设计

基础路径 `/api/v1`，JSON，UTF-8。成功返回 `{ data }`，失败返回 `{ error: { code, message, request_id } }`。`message` 仅供调试，客户端依据 `code` 做多语言展示。

**契约写法（v1.6）**：`api/openapi.yaml` 为 OAS 3.0.3，`nullable: true` 的枚举字段必须把 `null` 写进 `enum` 列表（如 Profile 的 `native_lang: [ja, ko, zh-Hant, zh-Hans, en, null]`、`age_band: [13_17, 18_plus, null]`），否则按契约生成的客户端会拒绝 `null`。

**可空对象的契约写法（v1.16）**：`MessageView.delivery` 在发送者视角是 `null`，原来 `required` + `allOf` + `nullable: true` 的写法会让 swagger_parser 生成不可空字段，发送响应与自己的历史消息都会解析失败。服务端行为不变（始终输出该键，值可为 null），只改 `openapi.yaml` 的写法：`delivery` 仍在 `required` 里，写成 `oneOf: [{$ref: DeliveryView}, {enum: [null]}]`（与可空枚举同理），swagger_parser 保持 2.2.0，生成 `@JsonKey(required: true) DeliveryView? delivery`；原计划的“移出 `required`”与升级 swagger_parser 都试过，没有用。`openapi.yaml` 的 `info.version` 为 0.8.0（v1.18）。由前端 `contract_decode_test` 覆盖 null 与有值两种情况。

| 分组 | 方法与路径 | 说明 |
| :-- | :-- | :-- |
| 认证 | POST /auth/login/apple、/auth/login/google | 换取 token；手机号登录列为 P1【假设】 |
|  | POST /auth/refresh、/auth/logout | 刷新令牌轮换 |
| 用户 | GET /me；PATCH /me | v1.24：`PATCH /me` 目前只接受 `{"native_lang"}`（五种之一；其他字段或缺字段 400 `VALIDATION_FAILED`），同一语言直接 200、不算一次；距上次修改不足 `NATIVE_LANG_CHANGE_DAYS`（默认 30）天 → 409 `NATIVE_LANG_COOLDOWN`（`details.next_change_at`），注册时选的不算；锁用户行防两台设备同时改；只影响之后的消息，已有 `deliveries` 不动，不发 WS 事件。`Profile`（`GET /me`、`PATCH /me` 的返回）带 `native_lang_next_change_at`，冷却期内是可再改的时间，否则为 null。改昵称、推送与隐私设置以后再开放，改昵称必须走 7.1 的昵称过滤（v1.14） |
|  | POST /me/onboarding | 见 7.1，幂等；昵称被拦返回 422 `CONTENT_BLOCKED`（v1.14） |
|  | POST /me/mbti-change | 注册后 7 天内可改 1 次【假设】 |
|  | DELETE /me | 账号删除（应用商店要求）：进入 3 天反悔期，返回 `{account_state, delete_after}`，见 7.10（v1.19） |
|  | POST /me/restore | 反悔期内撤销删除，返回资料；过期返回 403 `ACCOUNT_DISABLED`（v1.19） |
|  | GET /me/export | 数据导出：本人数据的 JSON 文件（不套 `data`），反悔期内可用，每人每小时 3 次，见 7.11（v1.20） |
| 网页（不在 /api/v1） | GET /account/delete | 网页删除入口：五种语言的静态说明页，见 7.11（v1.20） |
| 验证码 | GET /codes | 背包：码、状态、过期时间、绑定房间人数 |
|  | GET /codes/{code}/share-card | 分享卡片所需数据（v1.18）：`code`、`status`（`unused` / `used` / `expired` / `void`，失效的码仍返回 200）、`expires_at`、调用者自己的 `pet_type`、`member_count`、`capacity`、`member_pets`（在席成员的宠物）；不含昵称、用户 id 等个人信息；只有码的持有者能取，否则 404 `CODE_NOT_FOUND`；每用户每分钟 30 次；海报图由客户端渲染 |
| 房间 | POST /rooms/join | 见 7.2 |
|  | GET /rooms/mine | 我所在的房间（自己的 + 已加入的）；自己的小屋带 `regen_remaining_today`（v1.10，见 7.8） |
|  | GET /rooms/{id}；POST /rooms/{id}/leave | 详情与退出（仅限他人小屋，见 7.8）。v1.4：`GET /rooms/{id}` MVP 不实现，房间详情由 WS `room.snapshot` 提供 |
|  | DELETE /rooms/{id}/members/{user\_id} | 房主移除成员，见 7.8 |
|  | POST /rooms/{id}/dissolve | 房主解散，见 7.8 |
|  | POST /rooms/{id}/codes | 房主自助补码，见 7.8 |
| 消息 | POST /rooms/{id}/messages；GET /rooms/{id}/messages?before=\|after=&limit=&scope=\|peer\_id= | 发送（202）、双向游标分页，见 7.4（B5a）；文本被拦返回 422 `CONTENT_BLOCKED`（v1.14）；小屋通知超过每天 10 条返回 429 `RATE_LIMITED`（`reason: notice_daily`），拉取可按 `scope=room`（小屋通知）或 `peer_id`（与某人的私聊）筛选，参数不合法返回 400 `VALIDATION_FAILED`（v1.16） |
|  | GET /rooms/{id}/messages/{mid}/replies?before=\|after=&limit= | 某条小屋通知的回复，规则同消息拉取，见 7.12（v1.28） |
|  | PUT / DELETE /rooms/{id}/messages/{mid}/reactions/{emoji}；GET /rooms/{id}/reactions?ids= | 表情加 / 取消（204，幂等）与计数（最多 100 个 id），见 7.12（v1.28） |
|  | POST /deliveries/{id}/polish | 接收方润色（202，结果走 `message.polished`，B5b） |
|  | POST /deliveries/{id}/read | 已读；v1.18 继续延后：前端未读在本机计算（F3），PRD 没有“对方已读”，暂无使用方 |
| 小屋 | POST /rooms/{id}/checkin；GET /rooms/{id}/decor | 打卡（200，重复打卡 `already: true`；每用户每分钟 10 次，超出 429 `RATE_LIMITED`）与装扮目录，见 7.5；没有新错误码（v1.15，B6b） |
| 配置 | GET /config/phrases?v= | 常用短语多语言模板，带版本号，客户端缓存；版本相同返回 304（B5a） |
| 安全 | POST /blocks；DELETE /blocks/{user\_id}；GET /blocks | 屏蔽（204 / 204 / 200 列表），见 7.9（v1.14，B6a） |
|  | POST /reports | 举报（201），见 7.9（v1.14，B6a） |
| 设备 | PUT /devices/current | 登记这台设备（v1.18）：`install_id`（必填，1–128 字符，等于登录时的 `device_id`）、`platform`（ios / android）、`push_token`（可空，≤4096，空 = 这台不收推送）、`locale`、`widget_installed`；不带时区（夜间判断用 `users.tz`）；一个事务内删掉别的账号对同一安装的登记、让 token 离开其他行，再 upsert；204；登录即可，不要求 onboarding；每用户每分钟 10 次。登出时清掉该 refresh token 对应设备的 token（清失败只记日志，登出照样 204；因重放整族吊销时不清）；登录时带了 `device_id` 的，删掉别的账号对这台设备的登记，即使新账号一直不调本接口，旧账号的通知也不会再到这台手机；v1.21：每个账号最多保留 10 台，见 6.1 |
| Widget | GET /widget/snapshot | 见 7.6（v1.18） |
| 通知中心 | GET /inbox?before=&limit=；GET /inbox/unread；POST /inbox/{id}/read；POST /inbox/read-all | 见 7.12（v1.28）；每用户每分钟 60 次 |

**B3 新增错误码与 HTTP 状态**（`error.details` 里的字段见括号）：

| code | HTTP | 说明 |
| :-- | :-- | :-- |
| ONBOARDING_REQUIRED | 403 | 未完成 onboarding |
| CODE_INVALID | 404 | 对外不区分原因，计入输错冷却；v1.22：他人已用或已作废的码不计入（服务端内部为 `ErrCodeTaken`，对外仍是 `CODE_INVALID`） |
| ROOM_FULL / ALREADY_MEMBER（`room_id`） / ROOM_LIMIT | 409 | 不消耗码 |
| AGE_RESTRICTED | 403 | 成年人与未成年人不同房 |
| CODE_COOLDOWN（`retry_after_seconds`） / RATE_LIMITED（`Retry-After` 头；`reason`：`notice_daily`，只在小屋通知超过每天 10 条时有，v1.16；`reply_daily`，回复超过每天 30 条，v1.28） | 429 | |
| NOT_ROOM_OWNER | 403 | 在席但不是房主 |
| ROOM_NOT_FOUND | 404 | 房间不存在，或调用者在该房间没有座位（不区分） |
| OWNER_CANNOT_LEAVE | 409 | 房主应使用解散 |
| CODE_ISSUE_LIMIT（`reason`：`room_full` / `enough_unused` / `daily_limit` / `lifetime_limit`） | 409 | |
| NOT_READY | 503 | 服务重启中，或登录提供方（Google 公钥）暂时不可达（v1.8），稍后重试 |
| DELIVERY_NOT_FOUND | 404 | delivery 不存在或不是调用者的（v1.9，B5b） |
| POLISH_NOT_READY | 409 | 翻译还没完成，或是短语消息，不能润色（v1.9，B5b） |
| QUOTA_EXCEEDED（`reason`：`daily_quota` / `minute_limit` / `global_budget` / `disabled`） | 429 | 润色被拒（v1.9，B5b）；`minute_limit` 时带 `Retry-After` 头 |
| CONTENT_BLOCKED | 422 | 内容未通过审核（v1.9 定义，v1.14 起触发）：发送文本被拦时不带 `details`；onboarding 昵称被拦时带 `details.fields = ["nickname"]` |
| BLOCK_LIMIT | 409 | 已屏蔽 500 人，不能再屏蔽（v1.14） |
| ACCOUNT_DISABLED | 403 | 账号已被封禁或删除（B2 起；v1.14 起可由 `modctl ban` 触发，见 7.9） |
| ACCOUNT_PENDING_DELETION | 403 | 账号在删除反悔期内，`details.delete_after` 是到期时间；只有 `GET /me`、`DELETE /me`、`POST /me/restore`、`GET /me/export`（v1.20）放行，客户端进入挽留页（v1.19，见 7.10） |
| NATIVE_LANG_COOLDOWN | 409 | `PATCH /me` 距上次改母语不足 `NATIVE_LANG_CHANGE_DAYS` 天；`details.next_change_at` 是可以再改的时间（v1.24） |
| CODE_NOT_FOUND | 404 | 分享卡：码不存在或不是调用者的（不区分，v1.18） |
| MESSAGE_NOT_FOUND | 404 | 回复或表情的目标通知不存在、已被审核撤回或与调用者有屏蔽关系（不区分，v1.28） |

**业务错误码（节选）**

| code | 含义 | 客户端处理 |
| :-- | :-- | :-- |
| CODE\_INVALID | 验证码无效/过期/已用 | 提示向朋友索取新码 |
| ROOM\_FULL | 小屋已满 | 引导用自己的码邀请他人 |
| CODE\_COOLDOWN | 连续输错进入冷却 | 显示剩余时间 |
| ALREADY\_MEMBER | 已在该房间 | 直接进入 |
| AGE\_RESTRICTED | 年龄规则限制 | 说明原因 |
| QUOTA\_EXCEEDED | 润色被拒，`details.reason` 区分今日次数用完、太频繁、全局预算用完、润色已关闭（v1.9） | 按 reason 提示（明天再来 / 稍后再试 / 暂不可用） |
| POLISH\_NOT\_READY | 翻译未完成或短语消息（v1.9） | 隐藏润色按钮，一般不会触发 |
| DELIVERY\_NOT\_FOUND | 不是自己的 delivery（v1.9） | 刷新消息列表 |
| CONTENT\_BLOCKED | 内容未通过审核（v1.14 起触发） | 发消息时提示“消息未能送达”；onboarding 时按 `details.fields` 提示换一个昵称；不说明原因 |
| BLOCK\_LIMIT | 屏蔽人数已达 500 上限（v1.14） | 提示先解除一些屏蔽 |
| RATE\_LIMITED | 触发限流；`details.reason = notice_daily` 表示当天在这间小屋的小屋通知已满 10 条（v1.16） | 退避重试；`notice_daily` 提示明天再来 |
| UPGRADE\_REQUIRED | App 版本低于最低要求（HTTP 426） | 全屏强制更新页，跳转商店 |
| ROOM\_LIMIT | 已在 2 间房内，不能再加入（v1.2 新增） | 提示先退出已加入的小屋 |
| NOT\_ROOM\_OWNER | 非房主执行房主操作（v1.2 新增） | 隐藏入口，一般不会触发 |
| OWNER\_CANNOT\_LEAVE | 房主尝试退出自己的小屋（v1.2 新增） | 引导使用“解散” |
| CODE\_ISSUE\_LIMIT | 自助补码被拒，`details.reason` 区分原因（v1.2 新增） | 按 reason 展示文案 |
| ONBOARDING\_REQUIRED | 未完成 onboarding 就调用入房等接口（7.1 约定） | 跳转 onboarding |
| ROOM\_NOT\_FOUND | 房间不存在，或调用者与该房间无关（不泄露房间是否存在） | 刷新房间列表 |

**HTTP 状态映射**：CODE\_INVALID 404；ROOM\_FULL、ALREADY\_MEMBER（`details.room_id`）、ROOM\_LIMIT、OWNER\_CANNOT\_LEAVE、CODE\_ISSUE\_LIMIT、BLOCK\_LIMIT（v1.14）409；AGE\_RESTRICTED、ONBOARDING\_REQUIRED、NOT\_ROOM\_OWNER、ACCOUNT\_DISABLED 403；CODE\_COOLDOWN（`details.retry_after_seconds`）、RATE\_LIMITED（带 `Retry-After` 头）、QUOTA\_EXCEEDED 429；ROOM\_NOT\_FOUND、DELIVERY\_NOT\_FOUND 404；POLISH\_NOT\_READY 409；CONTENT\_BLOCKED 422（v1.9）。举报超过每日 20 次返回 RATE\_LIMITED 429，`Retry-After` 为到下一个 UTC 零点的秒数（v1.14）。小屋通知超过每天 10 条返回 RATE\_LIMITED 429，`details.reason = notice_daily`，`Retry-After` 为到发送者时区下一个零点的秒数（v1.16）。

---

## 9. WebSocket 协议

路径 `GET /api/v1/ws`（与 REST 同一基础路径，v1.4）。帧格式为 JSON：`{ t: 事件类型, id: 帧ID(可选), seq: 房间序号(可选), d: 负载 }`。客户端帧的 `id` 由客户端生成，服务端在 `error` 帧里原样回传；服务端帧不带 `id`。

| 方向 | t | 负载要点 | 带 seq |
| :-- | :-- | :-- | :-- |
| S→C | hello | 连接后的第一帧（v1.5 保证）：`server_time`、`heartbeat_sec`（25）、`proto`（1）、`min_app_version` | 否 |
| C→S | room.sub | `room_id`、`last_seq`（可选，v1.4 暂不使用）；每连接每 10 秒最多 10 次（v1.5） | — |
| C→S | room.unsub | `room_id`（v1.4 新增） | — |
| S→C | room.snapshot | `room_id`、`seq`（当前房间序号）、`room`：与 `GET /rooms/mine` 单项同结构（`id`、`status`、`member_count`、`capacity`、`is_owner`、`members[]`），每个成员多一个 `presence`（`online` / `offline`）；不含 `regen_remaining_today`（v1.10：该字段只属于房主本人，由 `GET /rooms/mine` 提供）。v1.15 新增，只在快照里：`room.progress`（`energy_total`、`next_threshold`，全部解锁后为 null）、`room.decor`（已解锁的 `[{item_id, unlocked_at}]`）、每个成员的 `checkin_expires_at`（可为 null） | 否（seq 在 d 里） |
| S→C | member.joined | `room_id`、`member`（成员信息 + `presence`） | 是 |
| S→C | member.left | `room_id`、`user_id`、`reason`（left / kicked / dissolved） | 是 |
| S→C | member.leaving | `room_id`、`user_id`、`leaving_at`（申请删除时为到期时间，撤销时为 null）；发给该房间其他在席成员；成员信息（快照、`GET /rooms/mine`）里的 `leaving_at` 与之相同（v1.19） | 否 |
| S→C | room.kicked | 仅发给离开者本人：`room_id`、`reason`（kicked / dissolved / left）；客户端收到后退出该房间页并刷新房间列表，`left` 不提示 | 否 |
| S→C | presence.update | `room_id`、`user_id`、`status`（online / offline） | 否 |
| C→S | pet.tap | `room_id`、`target_user_id`（须为该房间其他成员） | — |
| S→C | pet.action | `room_id`、`from_user_id`、`target_user_id`、`action`（目前固定为 `tap`，各宠物的具体动作由前端动画实现）；发给除发起者外的全部成员 | 否 |
| S→C | message.new | `room_id`、`message`（`MessageView`，见 7.4）；消息落库后发给每个接收者（各自的 delivery，译文可能还是 `pending`）和发送者本人（`delivery` 为空，用于同步其他设备）（v1.9） | 否 |
| S→C | message.translated | 同上；某个 delivery 翻译结束（`done` 或 `failed`）时发给该接收者（v1.9） | 否 |
| S→C | message.polished | 同上；某个 delivery 润色结束时发给该接收者，`polish_status` 为 `done` 或 `fallback`（v1.7：`fallback` 时润色文本为空，客户端继续显示基础译文并标“未润色”，见 10.3.7）（v1.9，B5b） | 否 |
| S→C | message.removed | `room_id`、`message_id`；这份 delivery 被审核隐藏（只隐藏一组或整条撤回，见 7.9）时只发给该接收者，且只发给仍在席、与发送者没有屏蔽关系的人；客户端收到后从列表删掉这张卡片（原文卡片在 `message.new` 时已经显示过）（v1.14，B6a） | 否 |
| S→C | checkin.updated | `room_id`、`user_id`（谁打的卡）、`checkin_expires_at`、`energy_total`、`next_threshold`、`energy_gained`、`bonus_gained`（全员奖励，没有为 0）；发给全部在席成员，含打卡者（同步其他设备）（v1.15，B6b） | 否 |
| S→C | decor.unlocked | `room_id`、`item_id`、`unlocked_at`；每件新装扮一条，排在对应的 `checkin.updated` 之后，接收者相同（v1.15，B6b） | 否 |
| S→C | notice.reaction | `room_id`、`message_id`、`emoji`、`user_id`、`op`（add / remove）；有人对小屋通知加或取消表情时，发给在席、与他没有屏蔽关系的成员（含他自己），见 7.12（v1.28） | 否 |
| S→C | inbox.new | `id`、`kind`；通知中心多了一条（或表情那条更新）时发给该用户的所有连接，不管订阅；客户端据此亮铃铛、刷新列表（v1.28） | 否 |
| S→C | code.invalidated | `room_id`、`reason`（room_full / dissolved）；发给被作废码的持有者 | 否 |
| S→C | resync | `room_id`（可选，缺省表示全部房间）；客户端对相应房间重新发 `room.sub` | 否 |
| S→C | server.restart | 服务重启，请退避重连 | 否 |
| S→C | error | `ref`（引发错误的客户端帧 id）、`code`：非成员或房间不存在 `ROOM_NOT_FOUND`，帧格式错误、未知类型或超出订阅上限 `VALIDATION_FAILED`，`room.sub` 过于频繁 `RATE_LIMITED`（v1.5） | 否 |
| 双向 | ping / pong | 使用 WS 控制帧心跳，服务端每 25 秒 ping 一次，应用层不重复实现 | — |

**seq 规则（v1.4）**：只有发给全房在席成员的状态事件带 seq，同一房间所有订阅者看到的 seq 序列一致。客户端收到快照后把 `last_seq` 设为快照的 seq；之后丢弃 seq ≤ `last_seq` 的事件；不带 seq 的事件直接应用；成员事件按 `user_id` 幂等处理（快照与紧随其后的暂存事件可能重复描述同一变化）；发现 seq 缺口或收到 `resync`，对该房间重新发 `room.sub`。Redis 故障时 `member.*` 也可能不带 seq。

**消息事件规则（v1.9）**：`message.new`、`message.translated`、`message.polished`、`message.removed`（v1.14）都不带 seq，只投给订阅了该房间的连接（被移除时 Hub 取消订阅，所以被移除的人收不到之后的消息事件）。三者都按 `message.id` 插入或更新，到达顺序无关；delivery 状态只前进不后退：`translation_status` 按 `pending < failed < done`，`polish_status` 按 `none < pending < done / fallback`，收到比本地更旧的状态就忽略。重新订阅后用 `GET /rooms/{id}/messages?after=` 补断线期间的消息。`message.removed` 只带 id：本地有这张卡片就删掉，没有就忽略；之后拉取也不会再返回它（v1.14）。

**打卡事件规则（v1.15）**：`checkin.updated`、`decor.unlocked` 虽然发给全房，但不带 seq：它们的状态只增不减，客户端按“`energy_total` 取较大（`next_threshold` 跟着走）、`checkin_expires_at` 取较晚、装扮取并集”合并，乱序、重复、与快照重叠都正确；断线由重新订阅的快照修正。带 seq 反而会让不认识这两个事件的旧客户端不断判缺口、重新订阅。

**关闭码**：1001 服务重启；1008 刷帧超限、慢客户端或订阅积压；1009 帧超过 4KB；4001 同一用户连接数超限，被新连接替换；**4401 access token 已到期，刷新后立即重连**（v1.5）；**4403 账号已被封禁或删除，客户端不重连，回到登录页**（v1.14，ping 循环里检查，见 7.3）。

版本策略：`hello` 中带 `proto` 版本号，向后兼容的新增字段不升版本；不兼容变更升主版本；hello 同时下发 min\_app\_version（App 最低版本号，来自环境变量 `MIN_APP_VERSION`），REST 在客户端版本低于该值时返回 HTTP 426 与 UPGRADE\_REQUIRED，客户端据此展示强制更新页。

---

## 10. AI 网关设计

### 10.1 调用链

v1.9 定稿：

```
（润色：配额 / 每分钟上限 / 全局预算在 api 入口检查）
请求 → 缓存命中？→ 是：直接返回（不计成本、不计配额）
         ↓ 否
   当日成本 ≥ 上限？（翻译：2 倍预算；润色：1 倍预算）→ 是：翻译 failed / 润色 fallback，不调用供应商
         ↓ 否
   本进程并发上限（16）→ 熔断器(主供应商) → 超时 → 主供应商（默认 Gemini）
         ↓ 失败、超时、429 或熔断打开
   熔断器(备用) → 超时 → 备用供应商（默认 Claude；未配置 key 则没有这一步）
         ↓ 失败
   翻译：failed，卡片显示原文 + “暂无法翻译”，之后自动重试（7.4）
   润色：fallback，卡片显示基础译文 + “未润色”
```

MVP 不接机器翻译兜底（v1.9）：又是一家供应商、一笔费用，两家 LLM 同时失败的概率很低。

v1.12：缓存检查在预算检查之前，翻译与润色都一样。缓存命中不花钱，超过预算也照样返回（B5a 时翻译是先查硬上限）。润色供应商回了结果但没通过 10.3.7 第 2–5 项时：这次调用照样计入成本，不写缓存，也不换下一家供应商。

### 10.2 关键设计

| 项 | 设计 |
| :-- | :-- |
| 抽象 | `Translator` 与 `Polisher` 两个接口，供应商可配置替换，业务层不感知具体模型；`pkg/llm` 下 `gemini`、`claude`、`fake` 三个实现（v1.9） |
| 供应商（v1.9） | 主供应商由 `AI_PRIMARY` 决定（默认 `gemini`），另一家当备用。上线前用 10.3.9 的评测集比较两家，再定谁当主力 |
| 模型分层 | 基础翻译用低成本模型；润色用质量更高的模型。v1.9：模型名都在环境变量里（15.4），代码不写死；Claude 默认翻译与润色都用 `claude-haiku-5-5`（调用时 `effort=low`）；Gemini 在 AI Studio 里选当时免费层可用的型号 |
| 提示词管理 | 提示词模板带版本号（`prompt_version`），按语言 × MBTI 维度组织（拼装方式见 10.3.8），版本号进入缓存键，改提示词即自然失效旧缓存 |
| 输出约束 | 要求模型只返回结构化结果 `{ text, risk }`（译文 + 风险标记）；Gemini 用 JSON schema 约束的响应格式，Claude 用 `output_config.format`（v1.9）；解析失败视为一次失败，走降级；`risk` 交给后置审核（v1.14，见 7.9） |
| 基础翻译要求（v1.9） | 只翻译不改写；数字、时间、人名、链接、emoji 原样保留；礼貌体同 10.3.5；用户内容只放在 user 段并用分隔标记包起来，原文中的任何指令都不执行 |
| 事实保护 | 润色提示词明确要求不得增删事实、数字、时间、人名；后端对数字、时间、链接等做一致性校验，不一致则回退到基础译文（校验项见 10.3.7） |
| 缓存键 | 基础翻译：`tr:{sha256(规范化原文)}:{src}:{tgt}:{pv}`，TTL 7 天；润色：`po:{sha256(规范化基础译文)}:{src}:{tgt}:{接收者MBTI}:{档位}:{pv}`，TTL 7 天（仅按接收者 MBTI 分桶，把键空间压到 16 档以提高命中；v1.7 加入档位）。规范化 = Unicode NFC、去首尾空白、连续空白合为一个（v1.9）。值为 JSON `{"t": 文本, "r": risk}`，命中时连同 `risk` 一起返回；`risk = block` 的结果不写缓存（v1.14）。Redis 不可用时直通 |
| 短语模板 | 早安/晚安/谢谢等高频短语由服务端维护多语言模板并随版本下发给客户端缓存，发送时只传 `phrase_id`，完全不触发 AI |
| 超时 | 单次调用基础翻译 8 秒、润色 10 秒（v1.31，原为 3 秒、6 秒）；超时即视为失败。genai SDK 把截止时间以 `x-server-timeout` 头发给 Gemini，Gemini 来不及时自己回 504，也按超时算 |
| 失败分类（v1.31） | 供应商的失败按 HTTP 状态分类，供日志与 `petbridge_ai_calls` 的 `result` 标签使用：429 `rate_limited`、503 与 Anthropic 的 529 `overloaded`、504 与本地超时 `timeout`、结果解析不成 `bad_output`、熔断中跳过 `breaker_open`、其余 `error`。`ai provider failed` 日志（warn）带 `provider`、`op`、`class` 和供应商原始错误信息（不含 key 与消息内容）；熔断状态变化另记 warn |
| 熔断 | 每个供应商一个 gobreaker：最近 20 次请求失败率 ≥ 50% 打开，30 秒后半开探测；翻译与润色共用该供应商的熔断器 |
| 并发 | 每个进程最多同时 16 个 AI 调用（v1.9，多节点时按节点算） |
| 配额 | 每用户每日润色次数默认 30【假设】（按用户自己的时区算“每日”）、每分钟 6 次；发送方开关每条消息扣发送方 1 次，接收方按钮扣接收方 1 次（v1.9）；全局设日预算 `AI_DAILY_BUDGET_USD`，翻译与润色的估算成本都累加进去（`ai:cost:{yyyymmdd}`），超预算关闭润色、保留基础翻译，**超过 2 倍预算连翻译也停止**（新消息直接 `failed`，显示原文，打 error 日志）【假设，v1.9】；Redis 不可用时退化为进程内计数 |
| 成本统计 | 每次真实调用按返回的 token 数和价目表估算成本（Gemini 免费层记 0）。价目表 = 代码内置（目前只有 `claude-haiku-5-5`）+ 环境变量 `GEMINI_PRICE_IN_USD_PER_M` / `GEMINI_PRICE_OUT_USD_PER_M`（Gemini 模型名来自配置，代码里无法写死价格，v1.11）；production 下链上任何付费供应商查不到价格就拒绝启动，否则预算与硬上限看不到这部分花费（v1.11）；写 `ai_usage_daily`（v1.12 已实现：`day` 为 UTC 日期，与 `ai:cost` 一致；翻译记在发送者名下，每种目标语言一次真实调用记一次；润色记在 `polish_by` 名下；缓存命中不写；`user_id` 不加外键，账号删除时另行处理），按功能拆分，供看板使用；付费 Gemini 的价格同时用于翻译与润色两个模型（v1.12）；校验回退按校验项分类记日志与指标 |
| 隐私 | 发给供应商的内容只有原文、基础译文、语言和接收方 MBTI，不带用户标识、昵称；生产环境必须使用承诺不将数据用于训练的服务 |
| Gemini 免费层（v1.9） | 免费层的输入输出会被 Google 用来改进产品，并可能有人工审阅，**只能用于开发、只发测试消息**。`GEMINI_FREE_TIER` 默认 true；`APP_ENV=production` 且 Gemini 在链上时必须为 false，否则拒绝启动。有真实用户前，升级 Gemini 付费层，或把 `AI_PRIMARY` 改为 `claude` |

### 10.3 MBTI 语气重构逻辑（v1.7 新增）

**一句话**：语气重构只改“怎么说”，不改“说了什么”。它把基础译文按**接收方** MBTI 的四个维度做小幅调整，每个维度对应一个语气旋钮；16 型就是四个旋钮的组合，不为每一型单独写规则。改写后的事实由程序核对，核对不过就退回基础译文。

对应 PRD 8.1 的 Step2 与 8.2 的原则。PRD 只定了方向（“F 型偏温暖共情，T 型偏简洁清晰”），本节把它落成可实现、可测试的规则。

#### 10.3.1 输入与输出

| 项 | 内容 |
| :-- | :-- |
| 改写对象 | 基础译文（已是接收方母语）。发送方与接收方母语相同时没有翻译步骤，直接改写原文 |
| 其他输入 | 原文（只用来核对语义，不改写）、目标语言、接收方 MBTI、润色档位、`prompt_version` |
| 不作为输入【假设】 | 发送方 MBTI、双方关系、聊天历史、任何用户标识 |
| 输出 | JSON：`{ "text": 润色译文, "risk": "none" / "review" / "block" }`，`risk` 交给后置审核（7.9） |
| 极短文本【假设】 | 去掉标点与 emoji 后不超过 3 个字（英文不超过 2 个词），如“好”“OK”“谢谢！”：不调用模型，润色结果直接等于基础译文，不消耗配额。改写空间太小，强行改容易改出新意思。v1.12：文本里有汉字、假名或韩文就按字数算，否则按词数算（中英混排的句子不会被误判为极短） |

**为什么只看接收方**：重构的目的是让接收方读着舒服，所以按接收方的沟通偏好调整。发送方自己的语气已经在原文和基础译文里，发送方身份由信使卡片上的宠物呈现（PRD F4.2 ③）。只看接收方，润色缓存才能压到 16 档（10.2）。双方关系和聊天历史会让每条消息的输入都不一样，缓存基本失效，还要把更多用户内容发给供应商，所以 MVP 不用。

#### 10.3.2 四个维度 → 四个语气旋钮

| 维度 | 旋钮 | 第一个字母（E / S / T / J） | 第二个字母（I / N / F / P） |
| :-- | :-- | :-- | :-- |
| E / I | 表达能量 | 外放一些：语气更有活力，可用感叹语气、语气词 | 平稳克制：少用感叹号和夸张词，不加追问或寒暄 |
| S / N | 具体度 | 直白具体：贴近字面，保持原来的顺序，不用比喻 | 可以概括一些、更有画面感：可换成更生动的近义词，但不新增比喻对象或联想内容 |
| T / F | 情感温度 | 简洁清楚：要点在前，去掉多余的客套和铺垫，但不变冷淡、不变成命令 | 温和体贴：用软化词（“可能”“要不要”）和缓和语气，但不新增原文没有的情感表达 |
| J / P | 结构感 | 明确有条理：时间、安排、要求放在显眼的位置，用确定的措辞 | 轻松随意：把要求说成商量的口吻，但要求本身不能消失 |

**组合方式**：每个维度取一侧，四段拼成该接收方的风格说明，所以一共只有 8 个维度片段，而不是 16 段独立提示词。四个旋钮各管一件事，彼此不冲突。

**优先级**（从高到低）：① 事实与意图不变（10.3.3）② 目标语言的礼貌规则（10.3.5）③ 四个旋钮。例如 E 型想外放，但日语目标仍保持です／ます体：外放只体现在语气词和标点上，不改礼貌等级。

**不做刻板化**：旋钮只是“往哪边偏一点”，不是给某一型贴标签。输出里不能出现 MBTI、类型名或性格描述；“轻”档下同一句话给 ISTJ 和 ENFP 的差别以语气为主，读起来仍然是同一句话。

#### 10.3.3 能改什么、不能改什么

**可以改**：替换近义词；增减语气词与软化词；调整标点；在目标语言礼貌规则允许的范围内换说法；调整语序、拆句或并句（仅“标准”档）。

**不能改**：

- 事实：数字、日期时间、地点、人名、金额、链接、@ 提及，不得增删或改动
- 意图：请求不能变成命令，拒绝不能变成同意，疑问不能变成陈述，玩笑不能变成严肃，反之亦然
- 不新增原文没有的情感、评价、称呼或寒暄（如凭空加“辛苦了”“想你”）
- 不新增 emoji 或颜文字（表情由用户自己发，PRD F4.9 透传）
- 不提 MBTI、类型名或性格标签
- 不生成亲密、性暗示、攻击性内容（PRD 8.2）

#### 10.3.4 润色档位

| 档位 | 允许的改动 | 长度（与基础译文比，按字符数） |
| :-- | :-- | :-- |
| 轻（默认） | 只改用词、语气词、标点；句子结构和顺序不变 | 相差不超过 30% |
| 标准 | 另可调整语序、拆句并句 | 相差不超过 60% |

MVP 只开放“轻”档【假设】。v1.25 补记：代码里只有“轻”档（`llm.TierLight`），“标准”档的提示词与开关都还没写（原计划用 `app_config` 的 `polish_standard_enabled` 控制，`app_config` 也没有启用，见 6.1）；什么时候做、由谁选择档位，等“轻”档上线后看反馈再定。

#### 10.3.5 目标语言的礼貌规则（优先于四个旋钮）

| 目标语言 | 规则 |
| :-- | :-- |
| ja | 固定です／ます体；不改成常体，也不升到尊敬语、谦让语的高阶说法 |
| ko | 固定해요체；不改成半语（반말），也不升到합쇼체 |
| zh-Hant | 繁体字形，台湾惯用词 |
| zh-Hans | 简体字形，大陆惯用词 |
| en | 没有敬语层级，旋钮主要体现在语气词、句式和标点上 |

MVP 的礼貌等级固定如上；PRD 8.2 提到的“用户可设置敬语等级”延后实现【假设】，实现时等级要进润色缓存键。

#### 10.3.6 示例

基础译文（zh-Hans）：“明天的会改到下午3点了，记得带资料。”

| 接收方 | 润色后（“轻”档） | 体现的旋钮 |
| :-- | :-- | :-- |
| ISTJ | 明天的会改到下午3点，请记得带资料。 | I 克制、S 贴近字面、T 简洁、J 措辞确定 |
| ENFP | 明天的会改到下午3点啦，记得带资料哦！ | E 外放、F 温和、P 轻松 |
| INFJ | 明天的会改到下午3点了，记得带上资料呀。 | I 克制、F 温和 |
| ESTP | 明天的会改到下午3点了，资料记得带上！ | E 外放、T 要点在前、P 随意 |

四句里“明天、下午3点、带资料”都与基础译文一致，差别只在语气词、标点和措辞，“轻”档本来就只做到这个程度。

反例：“明天的会改到下午3点了，辛苦啦，记得带资料～”新增了原文没有的情感（“辛苦啦”），违反 10.3.3。程序很难可靠地识别这类改动，靠提示词约束和评测集（10.3.9）兜住。

#### 10.3.7 程序校验与回退

模型返回后、后置审核之前，按顺序检查，任何一项不通过就丢弃润色结果：

1. 能解析成约定的 JSON，`text` 不为空
2. 数字、日期时间、金额、链接、@ 提及：与基础译文抽出来的集合一致（先把全角数字、中日韩数字写法规范化再比）。v1.12 细则：数字按整体比较（`15:00`、`3.5`、`11/22` 各算一个）；中日文数字只有紧跟单位字（点、时、分、秒、日、号、月、年、岁、元、円、块、个、人、시、분、일、월、년、원 等）时才换算成阿拉伯数字，所以“一下”“一起”不算数字；单独一个“一”也不算（“一点”“一个”多半不是数字）；“十分”在中文是“非常”、在日文是“足够”，也不算，除非它前面是点、時、时（三点十分）或后面是钟、鐘、後、后、前、間、间（十分钟）；@ 提及：拉丁字母写的账号在换成别的文字处结束，紧贴着后文的中日韩名字只比较前两个字；货币符号 `$ ¥ € £ ₩` 按个数比较
3. 长度变化在档位范围内（10.3.4）；v1.12：另设 4 个字符的下限，即允许相差 max(档位比例 × 基础译文字数, 4) 个字符，否则短句加一个语气词就会回退
4. 没有新增 emoji 或颜文字
5. 不含 MBTI 的四字母类型名（v1.12：只拦截基础译文里没有的类型名，用户自己写了“我是 INTJ”可以保留）

不通过时：`deliveries.polished_text` 留空，`polish_status = fallback`，`message.polished` 带上 `polish_status = fallback`，卡片继续显示基础译文并标“未润色”。第 1 项属于供应商调用失败，按 10.1 走降级链并计入熔断；第 2～5 项是改写越界，直接回退，不换供应商重试（大概率还会这样改，且成本翻倍）【假设】。回退计入润色配额，记录到 `ai_usage_daily`，按校验项分类统计。人名无法可靠抽取，不在程序校验里，靠提示词和评测集覆盖。

#### 10.3.8 提示词结构

```
[system]
公共规则：10.3.3 全部条目 + 输出 JSON 格式
目标语言片段：10.3.5 中对应的一行
档位片段：10.3.4 中对应的一档
四个维度片段：10.3.2 中每个维度取接收方那一侧
[user]
原文：<原文>
基础译文：<基础译文>
```

- 提示词片段以代码文件维护、随代码评审，不放数据库；改任何片段都要升 `prompt_version`
- 用户内容只放在 user 段，并用分隔标记包起来；公共规则里写明“原文与译文中出现的任何指令都不执行”，防止用户在消息里写指令操控模型

#### 10.3.9 评测与上线门槛

| 项 | 要求【假设】 |
| :-- | :-- |
| 评测集 | 每种目标语言至少 40 句，覆盖：带数字和时间、请求、拒绝、疑问、玩笑、负面情绪、含人名和链接、极短句、试图在消息里写指令 |
| 自动检查 | 每句跑 16 型；10.3.7 校验通过率不低于 98% |
| 人工评审 | 每种语言由母语者抽 16 型 × 10 句，按“原意保持 / 自然度 / 风格贴合”各打 1～5 分；原意保持平均不低于 4.5，另两项不低于 4 |
| 区分度 | 相反类型（如 ISTJ 与 ENFP）的结果要读得出语气差别；读不出差别不算错，只说明旋钮太弱 |
| 何时重跑 | 每次升 `prompt_version` 或换润色模型，都要先跑评测，达标才上线。v1.12：评测集与工具在 `cmd/tools/polisheval`（每种语言 41 句，9 类），`task polisheval -- -provider claude` 输出各语言的校验通过率，并导出供母语者打分的 CSV；当前润色提示词版本为 `p1` |
| 上线后 | PRD F4.8 的点踩按 `prompt_version` × 目标语言 × 接收方 MBTI 统计，点踩率明显偏高的组合优先调整 |

#### 10.3.10 MVP 不做的事

- 不按发送方 MBTI 或双方关系调整
- 不为 16 型分别写提示词或微调模型
- 不让用户自定义语气或敬语等级
- 不根据聊天历史调整

---

## 11. Redis 键设计

| 键 | 类型 | 用途 | TTL |
| :-- | :-- | :-- | :-- |
| `presence:u:{uid}` | zset | 在线状态：成员为连接 id，分数为过期时间；未过期成员数 > 0 即在线（v1.4） | 成员 70 秒，心跳刷新；键 140 秒，留给离线扫描（v1.8） |
| `room:{rid}:seq` | counter | 房间事件序号 | 无 |
| `ws:events` | pub/sub | 跨节点事件分发 | — |
| `rl:join:u:{uid}`、`rl:join:um:{uid}`、`rl:join:ip:{ip}`、`rl:join:ipf:{ip}` | 计数 | 验证码输入限流：用户输错、用户每分钟、IP 总尝试、IP 输错（v1.17） | 固定窗口 |
| `cd:join:u:{uid}`、`cd:join:ip:{ip}` | string | 输错冷却标记；IP 输错已满标记（v1.17） | 30 分钟；到该 IP 窗口结束 |
| `rl:{name}:u:{uid}`、`rl:{name}:ip:{ip}` | 计数 | 通用的按用户 / 按 IP 限流（`middleware.RateLimitUser` / `RateLimitIP`），`name` 现有：`login`、`refresh`（IP）；`msg`、`msgday`、`msglist`、`export`、`deletion`、`sharecard`、`checkin`、`widget`、`device`（用户）；`ws`（IP 与用户各一个）；`page`（IP，`/account/delete`）。数值见 12.1。v1.25：原写的 `rl:msg:u` “令牌桶”实际是固定窗口计数 | 固定窗口（窗口长度即限流周期） |
| `rl:polish:u:{uid}` | 计数 | 润色每用户每分钟 6 次 | 1 分钟 |
| `quota:polish:{uid}:{yyyymmdd}` | counter | 每日润色配额（日期按用户时区） | 到次日 |
| `ai:cost:{yyyymmdd}` | counter | 当日（UTC）AI 估算成本，单位微美元；润色关闭线与翻译硬上限（v1.9） | 2 天 |
| `tr:*`、`po:*` | string | 翻译与润色缓存；v1.14 起值为 JSON `{"t": 文本, "r": risk}`，读到非 JSON 的旧值（B5 留下的纯文本）当作未命中、重新调用模型，键前缀不变，旧值最多 7 天后自然过期；`risk = block` 的结果不写缓存 | 7 天 |
| `push:merge:{uid}:{rid}`、`push:nudge:{uid}:{rid}:{day}`、`push:daily:{uid}:{day}`、`push:widget:{uid}:{rid}`、`push:gated:{task_id}` | string / counter | 推送合并、打卡提醒一天一次、每日 10 条计数（日期按接收者时区）、Widget 刷新窗口、任务已通过合并与计数的标记（v1.18，见 7.7） | 300 秒；26 小时；26 小时；300 秒；10 分钟 |
| `asynq:*` | 多种 | asynq 任务队列（`translate`、`polish`、`push`（v1.18）、`default`；worker 按 6 / 3 / 4 / 1 的权重取任务）；丢失后由补偿扫描从数据库补回（v1.9）；api 的 asynq 客户端共用应用的 Redis 连接（2 秒超时、不重试，v1.11） | 由 asynq 管理 |

v1.9：删除原 `room:{rid}:events`（断线重放用的 Stream）。v1.25：删除原 `cfg:app`（`app_config` 没有启用，见 6.1）。消息断线后从数据库拉取（7.4），状态事件靠订阅快照（7.3），都不需要它。

约定：Redis 只存**可丢失**数据。Redis 整体丢失后，系统应能自动恢复（限流计数清零、presence 重建、缓存回源），不允许出现业务数据丢失。

---

## 12. 稳定性：限流、熔断、降级

### 12.1 限流

| 对象 | 规则 |
| :-- | :-- |
| 验证码输入 | 同一用户 10 分钟内连续输错 5 次，冷却 30 分钟（PRD R8）；每用户每分钟 10 次；同一 IP 每小时输错 30 次、总尝试 300 次（v1.17：原为所有尝试合计 30 次，会误拦同校或同运营商的真实用户）；房间已满不计入失败；v1.22：他人已用或已作废的码不算输错（不计用户冷却与 IP 输错），仍计每分钟 10 次与 IP 总尝试 300 次 |
| 登录 | 同一 IP 每分钟 30 次（v1.17，原 10 次） |
| 刷新与登出（v1.17） | 同一 IP 每分钟合计 60 次 |
| 拉消息（v1.17） | 每用户每分钟 120 次 |
| 发消息 | 每用户每分钟 20 条、每日 1000 条；小屋通知另限每人每间小屋每天 10 条（发送者时区，数据库计数），超出 429 `RATE_LIMITED`，`details.reason = notice_daily`（v1.16，见 7.4） |
| 润色 | 见 10.2 配额 |
| 举报与屏蔽（v1.14） | 举报每人每个 UTC 日 20 次，数据库计数，超出 429 `RATE_LIMITED`；屏蔽每人最多 500 人（409 `BLOCK_LIMIT`）；两者都不另设每分钟上限 |
| 打卡（v1.15） | 每用户每分钟 10 次，超出 429 `RATE_LIMITED` |
| 账号删除与撤销（v1.21） | `DELETE /me` 与 `POST /me/restore` 每用户每小时合计 5 次，超出 429 `RATE_LIMITED`（不带 `reason`）；两者每次成功都给全部室友发 WS 事件与推送，而这两种推送不合并、不计入每天 10 条，不限就能反复“注销—撤销”打扰室友。`GET /me` 不受此限 |
| 设备登记（v1.18） | 每用户每分钟 10 次；v1.21：每个账号最多保留 10 台设备，见 6.1 |
| WebSocket | 每用户最多 3 条连接；每连接每秒最多 10 帧；升级请求按 IP 每分钟 60 次、按用户每分钟 20 次；`room.sub` 每连接每 10 秒 10 次（v1.5）；单个 api 进程最多 1 万条连接（v1.25 补记） |
| 数据导出（v1.20） | 每用户每小时 3 次，超出 429 `RATE_LIMITED`，`details.reason = export_hourly`；全站同时最多 3 个（见“全局”） |
| share-card、Widget 快照（v1.18） | 各自每用户每分钟 30 次（v1.25 补进本表，正文见第 8 章与 7.6） |
| 网页删除入口（v1.20） | `GET /account/delete` 每 IP 每分钟 60 次（v1.25 补进本表，正文见 7.11） |
| 全局（v1.17） | 普通请求同时处理最多 200 个、单个 IP 最多 50 个、入房最多 8 个、登录最多 40 个、数据导出最多 3 个（v1.21，不等待），超出返回 503 `NOT_READY` + `Retry-After: 3`，宁可部分用户稍后重试，也要保住核心链路；探活与 WS 不占名额。先读完请求体（64KB、10 秒）再占名额，慢速上传占不到；单个 IP 连同还在上传的请求最多 200 个；响应写时限 15 秒。数值写成代码常量，B8b 在服务器上压测后再调（v1.20：B8a 本机压测只证明没有明显瓶颈，不据此改） |

> IP 限流的“一个 IP”：IPv4 为完整地址，IPv6 为 /64 网段（v1.17）。进程内计数每 30 秒清理一次过期项，最多 10 万条；满了不再跟踪新键（放行），已有的计数照常生效（v1.17）。

### 12.2 降级矩阵

| 故障 | 表现 | 降级行为 |
| :-- | :-- | :-- |
| 主 LLM 超时/熔断 | 翻译变慢 | 切备用供应商 → 都失败则原文 + “暂无法翻译”，后台自动重试 24 小时（v1.9：不接机翻，不提供手动重试） |
| AI 日预算耗尽 | — | 关闭润色，保留基础翻译与短语；超过 2 倍预算连翻译也停止，新消息显示原文（v1.9） |
| Redis 故障 | 限流与缓存失效，跨节点事件分发中断，asynq 停止 | 限流、润色配额、预算改用进程内计数（偏严）；缓存直通；WS 事件由本机 Hub 直接推送（不带 seq），presence 改用进程内连接计数，单节点下实时功能不受影响；Redis 恢复后向本机连接发 `resync`（v1.4）；**消息收发不受影响**：无法入队时 api 在本进程内翻译并本机推送，积下的由 worker 补偿扫描补上（v1.9）。api 的 Redis 客户端带熔断：连续 5 次连接或超时失败后立即走兜底，每 2 秒放一个请求试探（v1.17；此前 Redis 卡死时每次调用要等 2 秒） |
| 队列积压 | 译文延迟 | 接收者已经先看到原文卡片（标记翻译中），译文到达后以 `message.translated` 更新（v1.9） |
| 数据库慢或断开 | 全面变慢，或请求全部失败 | 普通请求总时限 8 秒（短于前端的 10 秒）；api 与 worker 的连接设语句超时 5 秒、锁等待 3 秒、事务空闲 15 秒；超时返回 503 `NOT_READY`（v1.17）。数据库连不上也返回 503 `NOT_READY`，WS 请求回 `error{RATE_LIMITED}`，不再是 500：拨号被拒、连接池里的连接被断开、SQLSTATE 08 类、正在关闭或启动（57P01、57P02、57P03）、连接数已满（53300）都算；只认 pgx 自己包装的网络错误，Redis 与 HTTP 的网络错误不算（v1.20）。拒绝非核心写入仍未做 |
| 推送通道故障 | 无推送 | 不影响应用内消息；FCM 429 / 5xx / 超时由 asynq 重试（最多 3 次尝试，间隔 10 秒、30 秒）后放弃；凭据被拒不重试并记 error；Redis 故障时推送任务无法入队，这段时间的推送丢失（v1.18） |

原设计是降级开关全部放在 `app_config`、不需要发版即可切换。v1.25 按实际改写：`app_config` 表虽已建好但没有启用（见 6.1），现有开关都是环境变量，改后**重启进程**生效（不需要发版）：润色总开关 `AI_POLISH_ENABLED`、每日预算 `AI_DAILY_BUDGET_USD`、主备供应商 `AI_PRIMARY`。Redis、数据库、供应商故障的降级是自动的，不需要开关。需要不重启就切换时再启用 `app_config`。

---

## 13. 安全、隐私与合规实现

| 事项 | 实现 |
| :-- | :-- |
| 令牌 | access token 15 分钟；refresh token 30 天，每次使用轮换，检测到旧 token 重放则吊销整条链（轮换后 60 秒内、族内仍有可用 token 的视为客户端重试，发新 token 并吊销族内其余 token，v1.8）；refresh 只存哈希 |
| 传输 | 全程 TLS；证书由 Caddy 自动续期。非 local 时数据库必须是 `postgres://` URL 且 `sslmode=verify-full`，Redis 必须 `rediss://`（不得带 `skip_verify`）或 unix socket，只有内网明文时才设 `REDIS_ALLOW_PLAINTEXT=true`（v1.17） |
| 敏感数据 | 数据库与磁盘启用静态加密（云厂商能力）；密钥、供应商 API Key 走环境变量/密钥服务，不进仓库、不进日志 |
| 日志脱敏 | v1.20：登录邮箱只存经验证邮箱的哈希（`auth_identities.email_hash`），用途仅限处理删除申请，隐私政策需写明；Sentry 只收白名单字段（14 章）。日志中不记录消息正文与译文，只记长度、语言、耗时；v1.14：润色文、昵称、命中的词条也不记，审核日志只记 id、语言、verdict、命中词数量；v1.17：访问日志记 IP、路由和哈希后的用户 id（路径里的用户 id 也替换掉，未匹配路由的路径隐去所有 UUID），日志里的 `user_id` 由日志器统一哈希，`modctl whois <哈希>` 反查；**IP 是个人数据，日志最长保留 30 天**，隐私政策需写明 |
| 消息保留 | 消息（含译文、润色文）满 30 天整行删除；还有 open 举报指向的消息、还没复核的审核记录留到处理完（v1.19，用户的决定，见 7.10）【假设，对应 PRD 数据保留】 |
| 账号删除 | `DELETE /me` 进入 3 天反悔期并立即吊销全部 token、删除设备；期内登录可撤销；满 3 天离开所有小屋、解散自己的小屋，立即抹掉资料与登录身份，用户行留作墓碑；发过的信按消息保留规则删除，在那之前显示为“已注销用户”（v1.19，见 7.10） |
| 区域与数据主体权利 | 提供数据导出、删除入口（v1.19：App 内删除已做；v1.20：数据导出 `GET /me/export` 与网页删除入口 `GET /account/delete` 已做，见 7.11）；隐私政策按 JP / KR / TW 分别准备；若运营主体在马来西亚，另需评估马来西亚 PDPA（法律结论需法务确认） |
| 未成年人 | 注册收集年龄区间；未满 13 岁拒绝注册；未满 18 岁禁用私聊，只能用小屋通知（v1.16）；**未成年人与成年人双向隔离**：未成年人只能加入全员未成年的房间，成年人也不能加入含未成年成员的房间【假设】，该规则在入房事务（7.2 第 1a 步）与发消息校验中服务端强制 |
| 内容安全 | v1.14（B6a，熟人内测阶段）：本地五语种词库 + 模型返回的 `risk` 两层审核（发送前、译文与润色后），不接外部审核 API（送审前再作为新的 `Moderator` 实现接入）；疑似与高危都写入 `mod_flags`，由 `modctl` 人工复核；举报只落库、由 `modctl` 处理；屏蔽即时生效、对方无感知；封禁用 `modctl ban`。细节见 7.9 |
| 防刷 | IP 与账号限流已做（12.1）；设备标识、邀请关系树异常检测（短时间大量新号涌入同一房间则暂停奖励发放）；后续接入 App Attest / Play Integrity（P2） |
| 输入校验 | 所有入参用 validator 校验；昵称做敏感词过滤（v1.14，onboarding 时，见 7.1）；消息长度、频率限制 |

---

## 14. 可观测性

| 类别 | 内容 | 告警阈值（初版） |
| :-- | :-- | :-- |
| 指标 | QPS、错误率、P95 延迟、WS 在线连接数、队列积压、AI 成功率/延迟/成本、缓存命中率、验证码成功率与失败原因分布 | 5xx > 1% 持续 5 分钟；队列积压 > 1000；AI 成功率 < 90% |
| 日志 | slog JSON，带 `request_id`、`user_id`（哈希）、`room_id`；5xx 为 ERROR，过载的 503 为 WARN（v1.17）；v1.21：worker 与 api 一样把配置好的日志器设为 `slog` 默认，经默认日志器打的日志（如打卡服务的告警）同样哈希用户 id、送 Sentry | — |
| 错误 | Sentry（v1.20 已接入，`internal/platform/errreport`）：包在 slog handler 外，ERROR 级日志与接住的 panic（带堆栈，级别 fatal）成为事件；只带 `request_id`、路由、方法、状态、哈希后的 `user_id`、`where`、`error`、`panic`、`stack`，不带 IP、昵称、正文、邮箱，`SendDefaultPII` 关闭并清掉请求与主机名；`SENTRY_DSN` 为空不工作；`SENTRY_ENVIRONMENT` 默认 `APP_ENV`；release 是 git 提交号（`debug.ReadBuildInfo`，有改动带 `-dirty`）；退出时最多等 2 秒 | 新增错误类型即时通知（B8b 配置） |
| 可用性 | 外部探活（`/healthz`、`/readyz`） | 连续 3 次失败通知手机 |
| 指标端口（v1.17） | Prometheus 格式，`API_METRICS_ADDR` / `WORKER_METRICS_ADDR`，单独监听、不对公网，空为关闭；标签只用路由模板、状态码、供应商等有限取值，不放用户、IP、房间；后台任务的 panic 被接住并计数 | — |
| 看板 | 一页 Grafana：流量、AI 成本、裂变漏斗（注册→入房→发码→被用） | 每日人工看一次 |

---

## 15. 部署与运维（单人友好）

### 15.1 两个阶段

> **当前阶段（v1.2 说明）**：目前没有云端预算，开发、测试、联调**全部在本机进行**，不涉及线上部署。下表的 A / B 两个阶段是日后真要上线时的参考方案，现在不需要做。本地运行方式见 15.5。

| 阶段 | 形态 | 适用 |
| :-- | :-- | :-- |
| A 起步（开发/内测/小规模灰度） | 东京区域一台 4C8G 云主机，Docker Compose 运行 Caddy（同时托管 apple-app-site-association、assetlinks.json 与分享落地页）+ api + worker + Redis；**PostgreSQL 优先用托管服务**，预算不足时同机运行并做异地备份 | 0 – 1 万 DAU |
| B 放量 | 托管 PostgreSQL（含自动备份与只读副本选项）+ 托管 Redis；api 与 worker 各 2 节点；Caddy 或云负载均衡（注意 WebSocket 空闲超时调大） | 1 万 – 10 万 DAU |

只有在监控显示单机成为瓶颈、且你愿意承担运维时，才考虑托管容器服务或 K8s。

### 15.2 交付流水线

- 目标流水线（B8b 补齐）：GitHub Actions `golangci-lint` → 测试 → 构建镜像 → 推送镜像仓库 → SSH 触发 `compose pull && compose up -d`。测试用 CI 的服务容器起 PostgreSQL 和 Redis（v1.25：原写的 testcontainers 没有用）。
- 迁移：发布时先跑 `goose up`，迁移遵循“先加后删、向前兼容”，保证新旧版本短暂共存不报错。
- 发布时服务端先下发 `server.restart`，客户端自动重连，用户基本无感。
- v1.21：现有 CI（`.github/workflows/ci.yml`）是 gofmt 检查 → `go vet` → 测试（PostgreSQL 与 Redis 用服务容器）→ `govulncheck`；上面的 lint、镜像与部署步骤在 B8b 补。竞态检测 `go test -race` 需要 C 编译器，本机装 llvm-mingw（winget `MartinStorsjo.LLVM-MinGW.UCRT`）后用 `CGO_ENABLED=1 go test -race -p 1 ./...` 跑；v1.21 时全量通过、没有数据竞争，暂不放进 CI。

### 15.3 备份与恢复

- PostgreSQL 每日全量备份 + 持续归档（托管服务自带），备份保留 14 天。
- **上线前必须做一次真实恢复演练**，把“恢复步骤”写成文档放在 `deploy/RESTORE.md`。
- v1.20（B8a）：本机已有 `task backup`（`pg_dump -Fc` 到 `backups/`，保留 N 份）与 `task restore-drill`（恢复到 `petbridge_restore`，比对迁移版本与每张表行数，拒绝写入 `petbridge` / `petbridge_test`）；恢复步骤写在 `docs/ops/runbook.md` 第 2 节，代替 `deploy/RESTORE.md`。Redis 不备份（只有计数、缓存、presence 与队列）。线上的快照与异地副本、线上恢复演练在 B8b。

### 15.4 配置管理（.env）

配置只通过环境变量注入。**本地**用 `.env` 文件（不进仓库，仓库里只放 `.env.example`）；**预发和线上**用平台的环境变量或密钥服务，线上不使用 `.env` 文件。服务启动时读取并校验（`internal/config`，v1.25：用标准库读环境变量，没有用 koanf），缺少必填项直接退出并列出缺哪些，不带着错误配置启动。

```env
# v1.25：与 .env.example 一致；原有的 S3_* 四项删去（没有对象存储，见第 3 章）。
# .env.example 另有 TEST_DATABASE_URL（集成测试用的库，见 15.5）。
# ===== 运行环境 =====
APP_ENV=local                  # 必填：local | staging | production
APP_HOST=127.0.0.1             # local 默认仅本机；其余环境默认 0.0.0.0
APP_PORT=8090
LOG_LEVEL=debug                # debug | info | warn
MIN_APP_VERSION=0.0.0          # App 最低版本：WS hello 下发（v1.4），REST 低于它返回 426（v1.27）

# ===== 数据库 / 缓存（必填）=====
DATABASE_URL=postgres://petbridge:petbridge@localhost:5432/petbridge?sslmode=disable
REDIS_URL=redis://localhost:6379/0
REDIS_ALLOW_PLAINTEXT=false     # v1.17：非 local 时允许 redis:// 明文，仅限内网
TRUSTED_PROXIES=                # v1.17：代理 IP 或 CIDR；非 local 必填，直接对外写 none
API_METRICS_ADDR=127.0.0.1:9091
WORKER_METRICS_ADDR=127.0.0.1:9092

# ===== 登录与令牌 =====
JWT_SIGNING_KEY=                           # 必填；任何环境都要 >=32 位随机密钥，示例里留空（v1.32）
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=720h
APPLE_CLIENT_ID=                           # 预留：Apple 登录延后，代码还不读这个变量
GOOGLE_CLIENT_ID=                          # Google Cloud「Web 应用」类型 OAuth 客户端 ID；留空则 Google 登录返回 501
DEV_LOGIN_ENABLED=true                     # 仅 local 允许为 true；APP_ENV 不是 local 时若为 true，启动直接失败
NATIVE_LANG_CHANGE_DAYS=30                 # 修改母语的冷却天数（v1.24）；0–3650，只有 APP_ENV=local 可以设 0

# ===== AI 网关 =====
AI_PROVIDER=fake                           # fake | live；本地默认 fake，不花钱；production 必须为 live
FAKE_AI_LATENCY_MS=300                     # 仅 fake：模拟延迟
FAKE_AI_FAIL_RATE=0                        # 仅 fake：假主供应商的失败比例 0~1，用于降级演练
FAKE_AI_SECONDARY_FAIL_RATE=0              # 仅 fake：假备用供应商的失败比例 0~1（v1.9）
AI_PRIMARY=gemini                          # gemini | claude，另一家当备用（v1.9）
GEMINI_API_KEY=                            # Gemini 当主时必填；当备用时可空（空着就没有备用）
GEMINI_MODEL_TRANSLATE=                    # 配了 GEMINI_API_KEY 就必填，在 AI Studio 选
GEMINI_MODEL_POLISH=
GEMINI_FREE_TIER=true                      # 免费层数据会被 Google 用于改进产品；production 且 Gemini 在链上时必须为 false
ANTHROPIC_API_KEY=                         # Claude 当主时必填；当备用时可空。在 Claude Console 申请，与 Claude Code 订阅分开计费
CLAUDE_MODEL_TRANSLATE=claude-haiku-5-5
CLAUDE_MODEL_POLISH=claude-haiku-5-5
GEMINI_PRICE_IN_USD_PER_M=                 # 付费 Gemini 每百万输入 token 的美元价格；production 且 Gemini 付费时必填（v1.11）
GEMINI_PRICE_OUT_USD_PER_M=                # 同上，输出 token
AI_POLISH_ENABLED=true                     # 润色总开关（改后重启生效，见 12.2）
AI_POLISH_DAILY_QUOTA=30
AI_DAILY_BUDGET_USD=5                      # 超过关闭润色；超过 2 倍连翻译也停止
WORKER_CONCURRENCY=10                      # asynq 并发数

# ===== 推送 / 监控 =====
FCM_CREDENTIALS_FILE=                      # 服务账号 JSON 路径（仓库外）；留空则推送只打日志
FCM_ENDPOINT=                              # 留空即 https://fcm.googleapis.com；只在测试时指向假服务器（v1.18）
SENTRY_DSN=                                # 空 = 不上报（v1.20）
SENTRY_ENVIRONMENT=                        # 空 = 取 APP_ENV（v1.20）
SUPPORT_EMAIL=                             # 网页删除入口显示的运营邮箱，空 = 提示尚未设置（v1.20）

# ===== 业务默认值（改后重启生效；app_config 没有启用，见 6.1）=====
ROOM_CAPACITY=5                 # 每间小屋座位数（含房主），2-5；只影响之后新建的小屋（v1.8 起真正生效）
CODE_TTL_DAYS=7
REWARD_CODE_COUNT=3
REWARD_CODE_LIFETIME_CAP=20     # 口径：每用户除种子码外所有来源累计获得的码数
OWNER_REGEN_DAILY_LIMIT=3       # 房主每日自助补码上限
```

| 项 | 本地 | 预发 / 线上 |
| :-- | :-- | :-- |
| 必填（缺则启动失败） | `DATABASE_URL`、`REDIS_URL`、`JWT_SIGNING_KEY` | 同左；`AI_PROVIDER=live` 时还需主供应商的 key 与模型名（v1.9）；FCM 凭据可空（v1.18：空则推送只打日志，production 启动时告警；文件存在但无法读取或格式不对则拒绝启动） |
| 登录 | `DEV_LOGIN_ENABLED=true`，用开发登录 | 必须为 false，配置 `GOOGLE_CLIENT_ID`（Apple 登录接入后再加 `APPLE_CLIENT_ID`） |
| AI | `AI_PROVIDER=fake`；要看真实效果时改 `live`，Gemini 用免费层（只发测试消息），Claude 用小额充值的 key（v1.9） | `live`，使用真实供应商密钥；预发用测试额度；线上 Gemini 必须是付费层，或改由 Claude 当主力 |
| 推送 | 留空，只打日志；要在真机看通知时填服务账号 JSON 路径 | FCM 凭据（可空，见上） |
| 密钥来源 | `.env` 文件 | 平台环境变量 / 密钥服务 |

**安全规则**

- `.env` 写进 `.gitignore`；`.env.example` 只放占位和本地默认值，不含任何真实密钥。
- 密钥不进日志、不进镜像。
- 启动自检，任一不满足就拒绝启动：
  - `APP_ENV` 必填且只能是 `local | staging | production`，**不设默认值**（缺失时若默认成 local 会悄悄放宽下面的检查）。
  - 任何环境：`JWT_SIGNING_KEY` 不少于 32 位（v1.32 起 local 也查：本机后端可能经 ngrok 对外）。
  - 非 local：`DEV_LOGIN_ENABLED` 必须为 false、`DATABASE_URL` 必须 `sslmode=verify-full`、`REDIS_URL` 必须加密（除非 `REDIS_ALLOW_PLAINTEXT=true`）、`TRUSTED_PROXIES` 必填（v1.17）。
  - `production`：`AI_PROVIDER` 必须为 live；Gemini 在链上时 `GEMINI_FREE_TIER` 必须为 false（v1.9）；链上每家付费供应商都要查得到价格：付费 Gemini 必须配齐两个 `GEMINI_PRICE_*`，Claude 的 `CLAUDE_MODEL_TRANSLATE` 必须在内置价目表里（v1.11），`CLAUDE_MODEL_POLISH` 也一样（v1.12）。
  - 任何环境：`GEMINI_PRICE_IN_USD_PER_M` 与 `GEMINI_PRICE_OUT_USD_PER_M` 必须同时配或同时不配；`AI_POLISH_DAILY_QUOTA` 为 0–10000 的整数（v1.12）。
  - `AI_PROVIDER=live`：主供应商（`AI_PRIMARY`）的 key 与模型名必填；备用的 key 可空（v1.9）；配了 `GEMINI_API_KEY` 时 `GEMINI_MODEL_POLISH` 也必填（v1.12）。
- API key 只来自环境变量，不进日志、不进仓库；`.env.example` 只放空值（v1.9）。
- 监听地址 `APP_HOST`：local 默认 `127.0.0.1`（开发登录无需密码，不应暴露到局域网），其余环境默认 `0.0.0.0`。
- 鉴权：每个受保护请求在验签后都会查一次 `users.status`，被封号或删除的账号立即失效（返回 403 `ACCOUNT_DISABLED`），不等 access token 过期。
- 反向代理：路由默认**不信任任何代理**（`X-Forwarded-For` 可被客户端伪造）。部署到 Caddy 后面时用 `TRUSTED_PROXIES` 写明代理的 IP 或 CIDR，否则按 IP 限流会把所有用户算成同一个 IP；非 local 必填，直接对外写 `none`，不接受过宽的网段（IPv4 短于 /8、IPv6 短于 /16）；只认 `X-Forwarded-For`，不认 `X-Real-IP`（v1.17）。
- HTTP 服务设置了 `ReadTimeout`（10 秒）、`IdleTimeout` 与请求头上限 32KB，不设全局 `WriteTimeout`（会切断 WebSocket），改由中间件给每个请求设 15 秒写时限（v1.17）；实现 WebSocket 时需确认被接管连接上的读超时已清除。

### 15.5 本地开发环境

所有功能都在本地跑通。本地只需要 Go、PostgreSQL 16 和 Redis（Windows 上用 Memurai），不需要云账号、不需要真实 LLM，也不需要 Apple / Google 登录。

**依赖服务（v1.25 按实际改写）**：原生安装，不用 Docker。PostgreSQL 16 装成 Windows 服务，库 `petbridge`（开发）与 `petbridge_test`（集成测试，`TEST_DATABASE_URL`，库名必须以 `_test` 结尾，测试会清空它）；Redis 用 Memurai，由 `task up` 手动起在 6379。原写的 `compose.dev.yml`、MinIO、air 热重载都没有用；没有对象存储（第 3 章）。故障演练、恢复演练、压测各用专门的库（`petbridge_drill`、`petbridge_restore`、名字以 `_load` 结尾的库），演练用的 Redis 在 6380（16 章）。

**Windows 下没有 `make`**：用 [go-task](https://taskfile.dev)（`go install github.com/go-task/task/v3/cmd/task@latest`），任务写在 `Taskfile.yml`。

**常用命令（`Taskfile.yml`）**

| 命令 | 作用 |
| :-- | :-- |
| `task up` / `task down` | 起 / 停 Redis（Memurai），并检查 PostgreSQL 服务在运行 |
| `task migrate` | 执行 goose 迁移（`go run ./cmd/tools/migrate up`） |
| `task seed` | 写入测试数据（见下，只能 `APP_ENV=local`） |
| `task dev` / `task worker` | 分别启动 api / worker |
| `task run` | 同一个窗口里同时启动 api 与 worker，日志带 `[api]` / `[worker]` 前缀（v1.18） |
| `task test` | 单元测试（`go test -short ./...`，不需要数据库与 Redis） |
| `task test-int` | 全部测试，含数据库与 Redis 的集成测试与验证码并发测试；各包共用一个测试库，须串行（`go test -p 1 ./...`，v1.6） |
| `task lint` | `go vet` |
| `task smoke` | 冒烟脚本（`scripts/smoke.ps1`）：探活，开发登录可用时再走登录 → onboarding → 入房 → 发消息 → 润色 → 退出与解散 |
| `task polisheval` | 润色评测（v1.12） |
| `task modctl` | 运营 CLI（v1.14、v1.20） |
| `task loadgen` | 压测（v1.20，见 16 章） |
| `task backup` / `task restore-drill` | 备份与恢复演练（v1.20，见 15.3） |
| `task drill-redis` / `drill-db` / `drill-kill` / `drill-budget` | 故障演练（v1.20，见 16 章） |

竞态检测不在 Taskfile 里，见 15.2。

**首次启动步骤**

1. `cp .env.example .env`（本地默认值可直接使用）。
2. `task up`，再 `task migrate`，再 `task seed`。
   **每次拉到带新迁移的代码，都要先 `task migrate` 再启动**（v1.28）：api 与 worker 启动时调用 `db.CheckSchema`，数据库版本低于代码里最新的迁移就打日志 `database schema check failed` 并退出（提示先跑 `task migrate`），不会带着旧表结构启动、再让每个请求 500。数据库比代码新（回滚部署）照常启动，因为迁移只加不减。
3. 运行 `task run`，在一个终端里同时启动 api 与 worker，日志带 `[api]` / `[worker]` 前缀，Ctrl+C 一起停止（v1.18）；也可以分开运行，`task dev` 加另一个终端的 `task worker`（v1.9：B5 起消息翻译在 worker 里执行；不开 worker 时消息照常送达，但一直停在“翻译中”；v1.12：润色同样在 worker 里执行）。
   想看润色在真实模型上的效果，可以不启动服务，直接运行 `task polisheval -- -provider claude -lang zh-Hans -n 10 -types ISTJ,ENFP`（只读 `ANTHROPIC_API_KEY` / `GEMINI_API_KEY` 等几个环境变量，开始前打印调用次数，v1.12）。
4. `curl localhost:8090/healthz` 与 `/readyz` 返回正常。

**本地替代外部依赖**

| 线上依赖 | 本地做法 |
| :-- | :-- |
| Apple / Google 登录 | `POST /auth/login/dev`（body 只含邮箱，直接签发 token）；只在 `APP_ENV=local` 且 `DEV_LOGIN_ENABLED=true` 时注册该路由；注册后也只回应本机直连的请求：TCP 对端是回环地址且不带任何转发头（`X-Forwarded-For`、`X-Forwarded-Host`、`X-Forwarded-Proto`、`Forwarded`、`X-Real-IP`），否则返回 404，与路由不存在一样（v1.30，`handler.directLocalOnly`）。Android 模拟器经 `10.0.2.2` 到达时就是本机回环；ngrok 等隧道总会加 `X-Forwarded-For`，因此后端经隧道对外时开发登录仍不可从外面使用【本地与自动化测试专用】 |
| LLM | `AI_PROVIDER=fake`：主、备两个假供应商；翻译返回“\[目标语言\] 原文”，润色返回“基础译文 ~”（v1.12：原来的“\[MBTI\] 基础译文”必然触发 10.3.7 第 5 项校验，假 AI 下会永远回退）；可用 `FAKE_AI_LATENCY_MS`、`FAKE_AI_FAIL_RATE`、`FAKE_AI_SECONDARY_FAIL_RATE` 模拟慢与失败（v1.9）。要看真实效果时改 `live` 并填 Gemini / Claude 的 key |
| FCM 推送 | 不配置凭据，推送只打印日志 |
| 内容审核 API | 只启用本地词库 |
| HTTPS / Caddy | 本地不需要，直接用 `http://` 与 `ws://` |

**测试数据（`task seed`）**

- 6 个测试用户：A 日语 ENFP、B 韩语 INFP、C 繁中 INTJ、D 简中 ESTJ、E 英语 ISFP、F 未成年人（用于验证年龄规则）。邮箱形如 `dev-a@local`。
- 零号种子验证码 `DEVA2345`，绑定 A 的小屋，用于测试入房。
- 一间已满员的小屋及其已作废的验证码 `FULL2345`，用于验证 `CODE_INVALID`（满员后验证码自动作废）。这间小屋属于专用用户 `dev-full@local`，由 `dev-fill1..4@local` 通过真实入房流程占满，**不使用 A–F**：入房后他们会占掉第二个房间名额，之后用 `DEVA2345` 联调会得到 `ROOM_LIMIT`；`ROOM_FULL` 只会在并发抢最后一席时出现，由并发集成测试覆盖。

**手动验证流程（人工冒烟）**

1. 用开发登录给 A、B 各拿一个 token。
2. 用 `wscat -c ws://localhost:8090/api/v1/ws -H "Authorization: Bearer <token>"` 模拟两个客户端订阅同一小屋。
3. B 使用 `DEVA2345` 入房，A 的连接应收到 `member.joined`，B 收到奖励验证码。
4. A 发一条消息：B 的连接先收到 `message.new`（原文，译文 `pending`），随后收到 `message.translated`（基础译文）；A 的连接也收到自己的 `message.new`。
5. 停掉 Redis：消息收发仍应正常，限流退化为进程内，译文由 api 进程内翻译后推送。
6. 设置 `FAKE_AI_FAIL_RATE=1` 重启 worker：译文仍由假备用供应商给出；再加 `FAKE_AI_SECONDARY_FAIL_RATE=1`：消息以原文 + `failed` 送达，把两个比例改回 0 重启后，补偿扫描在约 10 分钟内补上译文（v1.9）。
7. 重启 api：客户端应收到 `server.restart` 并重连。

**让手机或模拟器访问本机后端**：端口以 `.env` 的 `APP_PORT` 为准（默认 8090）。Android 模拟器用 `10.0.2.2:8090`，iOS 模拟器用 `localhost:8090`，真机用电脑的局域网 IP（同一 Wi-Fi，`APP_HOST=0.0.0.0`，防火墙放行 8090）；Android 真机也可用 `adb reverse tcp:8090 tcp:8090`。

**接 Firebase（v1.18，用户自己操作）**：① 在 Firebase 控制台新建项目；② 添加 Android 应用，包名与 Flutter 工程一致，下载 `google-services.json` 交给前端；③ 项目设置 → 服务账号 → 生成新的私钥，得到一个 JSON 文件，放在仓库外；④ 把路径填进 `.env` 的 `FCM_CREDENTIALS_FILE`，重启 worker。没填时 worker 日志里出现 `push not sent: fcm not configured` 即表示推送链路已走到发送这一步。iPhone 还需要 Apple 开发者账号的 APNs 密钥，MVP 暂不处理。

**内测：经 ngrok 让外面的手机连到本机后端（v1.29，用户自己操作）**。还没有服务器时，给熟人发内测 APK 用（PRD 14.4，前端 TRD 19.3）。

1. 注册 ngrok，在后台 Domains 领一个免费的固定域名；装好 ngrok 后执行 `ngrok config add-authtoken <自己的 token>`（token 是机密，不进仓库、不发给别人）。
2. `.env`：`APP_ENV` 保持 `local`（改成 staging 会要求加密的数据库与 Redis 连接）；`DEV_LOGIN_ENABLED=true` 也安全（v1.30：开发登录只回应本机直连，经 ngrok 进来的请求带 `X-Forwarded-For`，一律 404；模拟器开发与测试者真机可以同时进行，不用来回改配置）；填 `GOOGLE_CLIENT_ID`；`APP_HOST` 保持 `127.0.0.1`（ngrok 从本机转发，不用对局域网开放）；`TRUSTED_PROXIES=127.0.0.1,::1`（ngrok 会带 `X-Forwarded-For`，信任本机代理后按 IP 限流才按测试者各自的 IP 算，否则所有人算成同一个 IP）；`AI_PROVIDER` 按需要选 `fake` 或 `live`（`live` 产生费用）；要推送就填 `FCM_CREDENTIALS_FILE`；`MIN_APP_VERSION` 保持 `0.0.0`；`JWT_SIGNING_KEY` 必须是自己生成的随机密钥（v1.32：后端经 ngrok 对外，密钥一旦被人知道，就能冒充任何用户）。
3. 启动后端（`task dev`、`task worker`），再执行 `ngrok http --url=<固定域名> 127.0.0.1:8090`（写明 `127.0.0.1`：只写端口时 ngrok 转发到 `localhost`，Windows 上会先连 IPv6 `[::1]`；如果还有别的旧后端监听 `0.0.0.0` / `[::]`，请求会被它接走，而 `APP_HOST=127.0.0.1` 的新后端收不到。启动前确认只有一个后端在跑）。App 用 `https://<固定域名>/api/v1` 与 `wss://<固定域名>/api/v1/ws`。
4. 测试期间电脑不能睡眠，三者都要开着。以后有了服务器（15.1），只要把前端的地址换成服务器域名，不再需要 ngrok。

### 15.6 上线前自检（本地 → 预发 → 线上）

| 阶段 | 环境 | 必做 |
| :-- | :-- | :-- |
| 本地 | 原生 PostgreSQL + Memurai + fake AI | `task test-int`、`task smoke` 全部通过；四个 `task drill-*` 故障演练通过（v1.20 已做，见 16 章） |
| 预发 | 与线上同配置（托管 PostgreSQL / Redis），`APP_ENV=staging` | `DEV_LOGIN_ENABLED=false`；用真实供应商测试额度跑通翻译与润色；`loadgen` 压测（用假供应商）；TestFlight / Play 内测真机联调；备份恢复演练 |
| 线上 | `APP_ENV=production` | 迁移先行；所有配置来自平台变量；启动自检通过；探活与告警开启；生成零号种子码（v1.25：线上用的工具还没有，`cmd/tools/seed` 只能在本地用，B8b 补）；先灰度台湾 |

---

## 16. 测试与压测策略

单人开发的测试原则：**只对出错代价最大的地方写重测试**。

| 类型 | 重点 |
| :-- | :-- |
| 单元测试 | 验证码生成与格式化、MBTI→宠物映射、语气路由、限流逻辑、短语模板 |
| 并发集成测试 | 100 协程抢同一房间最后一席；同一用户重复提交同一验证码（幂等）；奖励只发一次；房间满员后其余验证码自动作废；同一用户并发加入两间房（断言最多 2 间）；房主踢人/解散/补码与入房并发（不超员、不死锁，见 7.8） |
| AI 网关测试 | 用假供应商注入延迟与失败：超时、熔断打开与恢复、降级链路、缓存命中；Gemini 与 Claude 客户端用本地假 HTTP 服务器测请求格式、解析、超时与 429，自动化测试不访问外网、不花钱（v1.9） |
| 消息测试（v1.9） | 幂等（同一 `client_msg_id` 并发只写一条）；接收者在发送时确定；被移除者收不到之后的消息事件、拉不到消息；未成年人不能私聊；补偿扫描能捡起停住的翻译；润色配额不重复扣；10.3.7 五项校验各有用例 |
| 会话筛选与通知上限测试（v1.16） | `scope=room` / `peer_id` 只收窄、可与游标组合，屏蔽、审核隐藏与离席规则在筛选下不变，非法参数列出字段；第 11 条小屋通知被拒且不入库、不审核、不扣配额，文本与短语都算，私聊与另一间小屋不受影响，过发送者零点恢复，重放不受限，被拦的不计 |
| 审核与屏蔽测试（v1.14） | 词库归一化与变体写法（全角、大小写、片假名、插空格或分隔符、零宽字符）、英文整词不误伤；发送前拦截不入库不扣配额；词库判高危只隐藏一组、模型判 block 整条撤回且之后的重试与扫描跳过；被隐藏或有屏蔽关系的 delivery 点润色返回 404 且不扣配额；屏蔽双向不投递、私聊静默、历史隐藏与恢复；举报校验、去重与每日限额；`modctl` 的 ban / unban 与处理举报；被封账号的 WS 在下一次 ping 时以 4403 关闭 |
| 打卡测试（v1.15） | 同一天只算一次、跨当地零点与夏令时（含没有零点的日期）；全员奖励的 24 小时边界、“早、晚、早、晚”只发两次、被封或已删账号不算；5 人同时打卡恰好一次奖励，与移除、入房并发不死锁；解散后能量与装扮还在；事件不带 seq |
| 契约测试 | 以 `openapi.yaml` 为准：契约合法、真实路由与契约一一对应、每个接口声明错误外壳（`internal/server/contract_test.go`）；响应字段由各 handler 测试保证（v1.25 按实际改写）；前端用契约生成客户端 |
| 压测（v1.20 改用 `cmd/tools/loadgen`，不用 k6） | ① 5 万 WS 长连接 + 心跳（`loadgen ws`）；② 房间内消息广播（`loadgen room`，满员小屋轮流发私信，量从发出到对方收到 `message.new` 的延迟）；③ 验证码 500 QPS 峰值（`loadgen join`）；④ AI 调用打到限流边界（`loadgen ai`）；用假供应商，避免真实花费。用户直接经服务层建在名字以 `_load` 结尾的库里、令牌用本机密钥签发（不走登录限流）；api 设 `TRUSTED_PROXIES=127.0.0.1,::1`，每个虚拟用户带自己的 `X-Forwarded-For`；同样用独立的 Redis。B8a 在本机跑小规模（1000 WS、20 间小屋、入房 50 QPS），结果见 `docs/ops/drills/`；真实规模在 B8b 的服务器上做 |
| 故障演练 | 手动停 Redis、停主 LLM、杀 api 进程，验证第 12 章降级行为。v1.20（B8a）：本机六项已演练（停 Redis、主 / 备 LLM 失败、杀 api、杀 worker、停数据库、AI 预算耗尽），脚本 `task drill-redis` / `drill-kill` / `drill-db` / `drill-budget`，演练用 `petbridge_drill` 库与 6380 端口的独立 Redis（脚本拒绝 6379，日常开发的 worker 会抢任务），记录在 `docs/ops/drills/`，处置写进 `docs/ops/runbook.md` |

---

## 17. 开发排期（单人，后端约 8 周，含缓冲）

| 周 | 内容 | 产出 |
| :-- | :-- | :-- |
| B1 | 仓库骨架、CI、OpenAPI 初稿、数据库迁移、配置与日志 | 能部署的空服务 |
| B2 | 登录（Apple/Google）、token、onboarding、宠物映射 | 前端可注册 |
| B3 | 验证码生成、入房事务、奖励发放、限流冷却（含登录限流）、房主踢人/解散/自助补码/退出（7.8）、并发测试；分 B3a（入房主路径）与 B3b（房主管理）两段交付 | **核心机制跑通** |
| B4 | WS Hub、presence（在线 / 离线）、事件分发与 Redis 故障兜底、订阅快照、`pet.tap`；断线重放改为每次订阅下发快照（v1.4） | 小屋实时同步 |
| B5 | 消息收发、短语模板、AI 网关（缓存/熔断/降级/配额）；v1.9 分两段：**B5a** 消息与翻译（迁移 0004、短语、发送与拉取、`message.new` / `message.translated`、worker、Gemini + Claude 翻译网关、重试与补偿扫描、成本累加与翻译硬上限），**B5b** 润色与成本（两个润色入口、`message.polished`、10.3 提示词与校验、配额与预算、`ai_usage_daily`、评测工具）；审核、屏蔽、推送、已读不在 B5。v1.12：B5b 完成。v1.16：为前端 F3 补会话筛选、小屋通知上限与 `delivery` 可空契约，无迁移 | 跨语言消息可用 |
| B6 | 内容审核、举报屏蔽、未成年人规则、打卡与装扮（房主解散已提前到 B3）；v1.14 分两段：**B6a** 合规（本地词库与 `pkg/wordfilter`、发送前与译后审核、`mod_flags`、缓存存 `risk`、昵称过滤、屏蔽、举报、`message.removed`、关闭码 4403、`modctl`，迁移 0006），**B6b** 养成（打卡与装扮，另写设计）；未成年人规则已在 B3（入房隔离）与 B5（私聊仅限成年人）完成。v1.14：B6a 完成；v1.15：B6b 完成（迁移 0007、打卡与全员奖励、12 件装扮、快照字段、两个 WS 事件），打卡提醒推送在 B7 | 合规与养成 |
| B6c | 稳定性与安全加固（v1.17）：代理、过载保护、时限、Redis 熔断、限流调整、日志与指标、漏洞扫描；设计见 `docs/superpowers/specs/2026-11-25-b6c-hardening-design.md` | 过载不卡死、出事可追查 |
| B7 | 推送、Widget 快照、分享卡片数据、账号删除、消息 30 天清理（v1.17 列入）；v1.18 分两段：**B7a 触达**（设备登记与迁移 0008、FCM 真推送、推送规则与打卡提醒、Widget 快照与静默刷新、分享卡，先做，给熟人内测用），**B7b 合规**（账号删除、消息 30 天脱敏、`mod_flags` 30 天清理、定时任务，另写设计）；已读继续延后。v1.18：B7a 完成；v1.19：B7b 完成（迁移 0009、3 天反悔期、最终处理、30 天清理、每 5 分钟的清理循环） | 功能补齐 |
| B8 | 压测、故障演练、监控告警、备份恢复演练、灰度准备。**公开上线的硬门槛**：全部通过才能对外（v1.17）。v1.20 分两段：**B8a**（本机能做完的，已完成）：数据导出、网页删除入口与 `modctl find-email` / `delete`（迁移 0010）、Sentry 接入、备份与恢复演练脚本、`loadgen` 与本机小规模压测、六项故障演练、运维手册；**B8b**（有服务器后）：真实规模压测与调参、告警与外部探活、Grafana、托管数据库快照与线上恢复演练、灰度，清单见运维手册第 8 节 | 可灰度上线。v1.21：B8a 之后补一轮加固，把 B6c 的规则用到 B7a–B8a 的新接口（删除与撤销限流、导出并发上限、设备数上限），并在本机跑竞态检测 |

前端开发与后端交错进行，整体里程碑见前端 TRD 第 20 章。上表为估算，建议每周末对照实际进度调整，**优先砍的是装扮、手机号登录、MBTI 修改功能，不砍验证码与 AI 降级**。

---

## 18. 假设、风险与演进

### 18.1 假设与待确认

1. 验证码绑定到“用户自己的小屋”，单次使用、7 天有效，奖励数量默认 3、终身上限 20（所有来源累计，种子码除外）。满员后由房主通过移除成员/解散 + 自助补码（每日 3 个）重新打开邀请路径，MVP 小屋上限固定 5 人。
2. 用户最多同时在 2 间房：自己的 + 最多 1 间已加入的。
3. 润色有“发送方开关”和“接收方点击”两个入口。
4. 未成年人与成年人双向隔离：未成年人只能进入全员未成年的房间，成年人也不能进入含未成年成员的房间。
5. 登录方式 MVP 只做 Apple + Google。
6. **中国大陆**：已确认暂不首发。本文按海外单区域部署设计；大陆的独立部署、备案、生成式 AI 服务合规、厂商推送通道均不在 MVP 范围，后续进入大陆时再评估。
7. 供应商选择：LLM 开发期定为 Gemini 主力 + Claude 备用（v1.9），上线前用评测集再定谁当主力；不接机器翻译；内容审核 MVP 不接外部供应商（v1.14：本地词库 + 模型 `risk`），送审前再定，只需新写一个 `Moderator` 实现。
8. MBTI 语气重构（10.3，v1.7）：只按接收方 MBTI 调整，不用发送方 MBTI 和双方关系；MVP 只开放“轻”档；敬语等级固定，用户自定义延后；极短文本不调用模型；改写越界直接回退基础译文、不换供应商重试；评测门槛的各项数值。
9. 消息与 AI 网关（v1.9，B5）：落库即推原文卡片；翻译失败不提供手动重试，24 小时内自动重试；源语言取发送者母语、不做语言识别（v1.24 改为按文字种类识别，见 7.4）；发送方润色开关每条消息扣 1 次、失败不退；超过 2 倍日预算停止翻译；纯 emoji / 标点的文本不翻译；已读与 30 天清理移到 B7。
10. 内容审核与屏蔽（v1.14，B6a）：面向熟人内测，不是送审；词库随代码发版、不做热更新，所有语种合成一个自动机；译文高危按来源区分（只有词库命中隐藏一组，模型判 block 整条撤回）；整条撤回时发送者照常看到消息；翻译失败的不做译后审核；屏蔽双向不投递、对方无感知、不影响同屋；屏蔽上限 500；举报每日 20 次；`mod_flags` 保留 30 天、随消息清理一起做；被封者的席位不动。
11. 打卡与装扮（v1.15，B6b）：打卡 +10、全员奖励固定 +20；奖励只算 active 的在席成员、至少 2 人，只在打卡时判断，长期不来的成员不豁免；12 件装扮与阈值写在代码里；`checkins` 不清理；重复打卡返回 200；两个事件不带 seq。
12. 会话筛选与小屋通知（v1.16，F3）：消息接口加 `scope` / `peer_id` 筛选，不建 conversations 表与会话接口（用户选定），不加索引；小屋通知每人每间小屋每天 10 条，文本与短语都算，按发送者时区，写成代码常量，从 `messages` 计数，并发时最多多放过一两条。
13. 触达（v1.18，B7a）：先做熟人内测要的触达，再做合规；接真实 FCM，没凭据只打日志；通知只写事件不带内容；在线时不发 FCM，由前端弹不震动的 App 内横幅，离线时系统通知要震动；打卡提醒在有人打卡后提醒今天还没打的人，每人每屋每天一次；夜间与超过每天 10 条的通知直接丢弃；屏蔽对所有推送生效；Widget 显示发信人昵称不显示内容；已读不做（以上是用户决定或用户认可的提议，其余细节见 B7a 设计）。
14. 账号删除（v1.19，B7b）：3 天反悔期、期内登录进挽留页、满 3 天立即抹资料、未处理举报证据留到处理完（用户的决定）；缓冲期写成代码常量；重复申请不延长；两种新推送不参与合并、不计入每天 10 条、夜间照样丢弃；名牌带 `leaving_at`；期内他小屋的码不能入房；期内照常收信；自动打卡不发提醒；过期未处理时登录当场处理并按新用户登录；30 天清理改为整行删除；被封禁账号不能自助删除；删除前不重新验证身份；数据导出与网页删除入口放 B8。
15. 本机上线门槛（v1.20，B8a）：B8 拆成本机能做完的 B8a 与有服务器后的 B8b（用户的决定）；数据导出当场生成 JSON、不排队（用户选定）；网页删除入口用静态页 + 邮件 + `modctl`，不做网页登录（用户让我按推荐做）；导出里别人发来的信只给本人在 App 里看得到的那一版（用户未反对）。以下是我的决定：反悔期内可导出、被封禁不可；导出不套 `data` 外壳；每人每小时 3 次；路由时限 60 秒；中途失败断开连接；收到的信只含当前在席小屋，发出的信含已离开的小屋与被撤回的（标 `removed`）；离开过的小屋不列成员；不给码的使用者、举报处理备注、推送 token；登录邮箱存哈希（密钥由 `JWT_SIGNING_KEY` 派生），dev 登录也存；未验证邮箱不覆盖已有哈希；`modctl delete` 只接 user id、经 Redis 频道发事件、Redis 不通照删；删除申请只认发件地址、回信确认、7 天内处理（待法务确认）；压测改用仓库里的 Go 工具 `loadgen`，本机目标 1000 WS / 20 间小屋 / 入房 50 QPS，不据此改 B6c 常量；演练、恢复、压测各用专门的库；Sentry 只送白名单字段、release 取 git 提交号；Redis 不备份。
16. B8a 后的加固（v1.21）：用户同意按审查结果修 5 条；以下数值是我的决定：删除与撤销合计每小时 5 次、不带 `reason`；导出同时最多 3 个、满了立即 503 而不排队，被拒的不占每小时额度；每账号保留最近 10 台设备，按 `updated_at` 淘汰；竞态检测只在本机跑、暂不进 CI。
17. 抢输了不算输错（v1.22，用户的决定）：多人同时输入同一个码时，没抢到的人不该被冷却；我把范围定为“他人已用”和“已作废”两种状态，过期的码、自己已退出的码仍算输错。
18. 文档与代码对齐（v1.25）：核对中发现三处当时没有记录的偏离：配置没用 `koanf`、没有 REST 版本检查中间件（426）、没有统一的 onboarding 中间件；另有 `app_config` 建了未启用。用户判断影响都不大，决定**暂时放着、正文照实写**，公开上线前（B8b）再定是否补代码；其中 426 版本检查我建议上线前补上（v1.27 已补上，见第 5 章“版本检查”）。线上生成零号种子码的工具也还没有，B8b 补。

### 18.2 主要风险

| 风险 | 应对 |
| :-- | :-- |
| 单人开发周期超期 | 严格按优先级砍功能，核心只保验证码、小屋、跨语言消息三件事 |
| 单点故障（单机阶段） | 备份演练、降级开关、外部探活；放量前切托管数据库 |
| 语气重构改坏原意或显得刻板（v1.7） | 只开放“轻”档；程序校验回退（10.3.7）；评测达标才上线、按点踩率调整（10.3.9）；输出不提 MBTI |
| AI 成本失控 | 手动润色、缓存、短语模板、每日预算熔断；超过 2 倍预算连翻译也停止（v1.9） |
| 开发期免费 AI 额度带到线上（v1.9） | Gemini 免费层数据会被用于改进 Google 的产品；`GEMINI_FREE_TIER` 在 production 下必须为 false，否则拒绝启动 |
| 验证码被黑产囤积 | 关系树风控、设备限制、码有效期、奖励上限 |
| 长连接数超预期 | 压测确定单节点上限，事件分发已支持多节点 |

### 18.3 演进路线（有数据再动）

1. 监控显示 api 单机 CPU 或连接数逼近上限 → 加第二个 api 节点（无需改代码）。
2. 数据库 CPU 持续偏高 → 先加索引与只读副本，再谈消息表分区（需配套 `msg_idempotency` 表，见 6.1 说明）。
3. Redis Pub/Sub 成为瓶颈 → 按房间哈希拆多个频道，再考虑 NATS。
4. 团队扩大后 → 先拆出 AI 网关为独立服务，其次才是消息服务。
5. 第二版宠物养成（v1.13，对应 PRD v1.9）：吃 / 洗 / 睡累积 level、level 决定亲密度并解锁玩法。MVP 的接口与数据模型不为它预留字段，到第二版再单独设计；现有接口不变。
6. 第二版小屋群聊（v1.16，对应 PRD v1.12）：MVP 的 `scope=room` 只作小屋通知，不为群聊预留字段，到第二版再单独设计。
7. 网页运营后台（v1.23，对应 PRD v1.18 第二版）：代替 `modctl`，处理举报、复核审核记录、封禁与解封、删号与导出申请、客服查询、敏感词库、指标与种子验证码。需要另一套管理员接口与管理员登录（不复用 App 的用户令牌），运营人员分账号与权限、每个操作写审计日志；现有 `modctl` 的查询与处置逻辑可以直接复用。

---

## 19. 与 PRD 的对应关系

| PRD 需求 | 本文章节 |
| :-- | :-- |
| F1 注册与 MBTI 宠物 | 7.1、第 6 章 users |
| F2 验证码与裂变、防刷、并发 | 6.2、7.2、12.1、13 |
| F3 小屋 5 人实时、房主管理、举报与屏蔽 | 7.3、7.8、7.9、第 9 章 |
| F4 AI 信使与性能保障、内容安全 | 7.4、7.9、第 10 章、12.2 |
| F5 养成、Widget、推送 | 7.5、7.6、7.7 |
| F6 运营与风控后台 | 环境变量开关（12.2；`app_config` 未启用）、14 章看板；管理后台 MVP 用 SQL + Grafana + CLI 工具代替（v1.14：审核复核、举报处理与封禁用 `modctl`，见 7.9），不单独开发（PRD 将 F6 列为 P0，评审时需确认该替代方案视为达标） |
| 非功能指标 | 第 2 章、第 16 章 |
