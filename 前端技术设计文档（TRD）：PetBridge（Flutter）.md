# 前端技术设计文档（TRD）：PetBridge（Flutter）

| 项目 | 内容 |
| :-- | :-- |
| 版本 | v1.32（草案，待自评审）<br>• v1.32 较 v1.31：首页退出确认：`HomeShell` 外包 `PopScope(canPop: false)`，在四个 Tab 上按返回键（根导航已无可退）时弹出 `showExitDialog`（`home/presentation/exit_dialog.dart`：用户自己的宠物坐在卡片顶上，弹出与点击时播放撒娇动作，宠物口吻文案，主按钮“再陪我一会”、次按钮“下次见”），选“下次见”才 `SystemNavigator.pop()`；Tab 之上的页面按返回键照旧只关闭该页（6.2）；新文案 4 条；对齐 PRD v1.26 与后端 TRD v1.34。<br>• v1.31 较 v1.30：后端开发登录只回应本机直连（模拟器经 `10.0.2.2`），经 ngrok 的请求一律 404；模拟器（`env/dev_android.json`，开发登录）与内测真机（`env/tester.json`，Google 登录）可以连同一个后端同时使用，切换场景不再改后端 `.env`（19.5）；前端代码不变；对齐 PRD v1.25 与后端 TRD v1.30。<br>• v1.30 较 v1.29：内测 APK（19.3）：release 改用正式签名密钥（`android/key.properties`，不进仓库，模板 `android/key.properties.example`；没有这个文件时退回 debug 密钥并告警）；新增测试包环境文件 `env/tester.json`（模板 `env/tester.example.json`，后端经 ngrok 的 https / wss 地址，`DEV_LOGIN` 为 false）；APK 用 GitHub Release 的固定链接分发（标签不带 `+`），也可用 Firebase App Distribution；测试期间不调高 `MIN_APP_VERSION`；对齐 PRD v1.24 与后端 TRD v1.29。<br>• v1.29 较 v1.28：小屋通知的回复与表情、通知中心（11.10）：回复存成 `ReplyConversation`（会话键 `reply:<通知 id>`，本地库不升版本），通知卡片下面有表情栏与回复区，新页面 `/room/:id/notice/:messageId/replies`；表情由 `reactionsProvider` 按需拉取、`notice.reaction` 实时更新、`room.snapshot` 后重拉；聊天页右上角铃铛与通知中心 `/inbox`（`inboxUnreadProvider`、`inboxProvider`、`inbox.new`）；新文案 25 条；重新生成 `lib/gen`（`parent_id` 可选，缺了按顶层消息）；`/inbox` 加进 redirect 放行列表；点表情失败弹提示；对齐 PRD v1.23 与后端 TRD v1.28。<br>• v1.28 较 v1.27：前端功能全部完成后，按代码重新核对全文并改写“骨架”章节：第 3 章技术选型（没有用 `freezed`、`riverpod_generator`、`lottie`、`alchemist`；补 `material_ui`、`gal` 等；深链、CI、集成测试标为未做）、4.1 架构图、4.2 分层（没有 `models/`）、4.3 跨 feature 引用规则按现状放宽（用户决定）、4.5 时序图、第 5 章目录结构整段重写、6.1 会话五态、6.2 补两条路由、第 7 章 provider 表、8.1 拦截器链按实际顺序重写、第 12 章 drift 表名、15.2 深链标为未做、19.2–19.5 测试 / 发布 / 环境配置按现状改写、新增 21.1 第 18 条；不改代码、不改接口；对齐 PRD v1.22 与后端 TRD v1.27。<br>• v1.27 较 v1.26：F6 上线准备定稿并实现：强制更新页（WS `hello` 版本不兼容或 REST 426 时盖住整个 App，跳 Play 商店）、所有 REST 请求带 `X-App-Version`（版本取自安装包，删掉编译期 `APP_VERSION`）；崩溃上报改用 Firebase Crashlytics（不用 Sentry），release 版的组件构建失败时显示兜底界面；埋点用 Firebase Analytics，`core/analytics` 封装 16 个事件，设置页加“分享使用数据”开关（默认开）；性能检查无需改代码；对齐 PRD v1.22 与后端 TRD v1.27。<br>• v1.26 较 v1.25：F5b Android 桌面 Widget 定稿并实现：Jetpack Glance 原生排版 + 由 `PetPainter` 导出的宠物图（17 套睁眼 / 闭眼与地毯，进仓库）；Dart 端把快照算成排好字的 `WidgetView` 交给 `home_widget`；前台 `WidgetSync`（2 秒防抖、两次请求至少隔 10 秒、ETag）与后台 `widget.refresh`（只用现有 access token，不续期）；`widget_installed` 回到前台时上报；设置页加 Widget 隐私模式；点 Widget 进对应小屋；第 14 章重写，10.3、11.0、11.9、12、15.1 相应修改；对齐 PRD v1.21，后端接口不变。<br>• v1.25 较 v1.24：F5a 推送与「我的」改版定稿并实现：接入 FCM（安装 ID、登录带 `X-Device-ID`、`PUT /devices/current` 的上报时机与去重、`push_token` 用空字符串表示不收推送）、推送权限的应用内说明（居中弹窗，第一次加入小屋、第一次分享验证码、已在别人小屋的老用户进小屋页时各问一次，只问一次）、点通知跳转（冷启动等会话就绪）、前台 App 内横幅（白色浮卡，3 秒收起，正在看的页面不弹）；「我的」改为个人资料页（宠物名片 + 资料），设置移到 `/home/me/settings`（新增推送开关、导出我的数据）；挽留页可导出；接口不变，对齐 PRD v1.20，后端 TRD 不受影响。F5b（Widget、Widget 隐私模式、`widget.refresh`）与深链待做。<br>• v1.24 较 v1.23：设置里可以改母语（`/home/me/native-language`，30 天一次，冷却期只读）；接收方卡片的“原文”一栏在原文语言不是自己母语时写成“原文 · 英语”；新错误码文案 `NATIVE_LANG_COOLDOWN`；对齐 PRD v1.19 与后端 TRD v1.24。<br>• v1.23 较 v1.22：润色译文与基础译文（或原文）相同时不显示“润色”一栏；基础译文是极短文本时不显示“让 AI 润色”按钮（规则同后端 TRD 10.3.1）；接口不变，PRD 与后端 TRD 不受影响。<br>• v1.22 较 v1.21：未读改为“他人在我最后一次发言之后发来、最近 7 天内、且晚于已读位置的消息”，不再用首次同步的基线，登出期间或重装前收到的未回复消息也会亮红点；接口不变，PRD 与后端 TRD 不受影响。<br>• v1.21 较 v1.20：F4b 定稿并实现：举报与屏蔽的入口（长按别人的宠物或消息、私聊右上角菜单）、举报页、屏蔽后私聊保留会话并把输入框换成提示条；「我的」改为设置页（界面语言、母语只显示、屏蔽列表、隐私政策与用户协议、退出登录、删除账号）；删除账号与挽留页（只有重新登录才进挽留页，已登录的其他设备回登录页）；名牌“即将离开”与“已注销用户”；分享海报改用 share-card 并加一排成员宠物；隐私政策与用户协议用 `PRIVACY_URL` / `TERMS_URL` 配置、登录页加同意说明；对齐 PRD v1.18 与后端 TRD v1.23。<br>• v1.20 较 v1.19：对齐后端 TRD v1.21 的加固：删除账号与“回心转意”每小时合计 5 次，429 时提示稍后再试（11.7）；数据导出全站同时最多 3 个，503 `NOT_READY` 时提示稍后再试、不自动重试（11.8）；PRD 不变（仍对齐 v1.16）。实现在 F5。<br>• v1.19 较 v1.18：对齐后端 TRD v1.20 的 B8a：设置页新增“导出我的数据”（`GET /me/export` 下载 JSON 文件后交给系统分享 / 保存，挽留页也可导出，下载不完整判失败、提示重试，429 `export_hourly` 文案），App 外的网页删除入口地址写进设置与隐私政策说明（11.8）；对齐 PRD v1.16。实现在 F5。<br>• v1.18 较 v1.17：F4a 打卡与装扮定稿：能量行放在小屋顶栏正下方（能量条 + 打卡按钮），成员头上的已打卡勾，串灯与相框换位置、藤编篮与毛线球画在宠物前面，自己打卡撒彩纸、解锁新装扮弹卡片再归位（最多连弹 3 张，只在看着这间小屋时弹），装扮页的顶部一行与剪影，新增 `celebrations` 流与 `hello.server_time` 时钟偏移；接口不变，PRD 与后端 TRD 不受影响。<br>• v1.17 较 v1.16：对齐后端 TRD v1.19 的 B7b 合规：删除账号进入 3 天反悔期，新增挽留页（“是否回心转意啦？”）与 `ACCOUNT_PENDING_DELETION` 处理，名牌“即将离开”标记（`leaving_at` 与 WS `member.leaving`），发信人昵称为空时显示“已注销用户”，两种新推送 `member_leaving` / `member_returned`；对齐 PRD v1.15。实现在 F4 / F5。<br>• v1.16 较 v1.15：对齐后端 TRD v1.18 的 B7a 触达：第 15 章推送按后端已落地的规则重写（单一开震动渠道 `messages`、token 上报与 `install_id`、前台不震动的 App 内横幅、点击跳转、`widget.refresh`）；第 14 章写明 Widget 数据来自 `GET /widget/snapshot`、显示发信人昵称不显示内容；分享海报可用 `GET /codes/{code}/share-card`；对齐 PRD v1.14。实现在 F5。<br>• v1.15 较 v1.14：对齐后端 TRD v1.17 的 B6c 加固：过载与超时返回 503 `NOT_READY`，按现有规则处理，不改代码；对齐 PRD v1.13。<br>• v1.14 较 v1.13：F3 聊天设计定稿：聊天 Tab 改为会话列表，私聊（每个成员一个会话）与小屋通知（公告板）分开，真正的群聊放第二版；补消息改用 `sync_cursor` 并对账，本地库每用户一个文件，重试统一由 outbox 负责（不加 `IdempotencyInterceptor` / `RetryInterceptor`，不引入 `connectivity_plus`），F3 拆为 F3a / F3b；对齐后端 TRD v1.16 与 PRD v1.12。<br>• v1.13 较 v1.12：对齐后端 TRD v1.15 的 B6b 打卡与装扮：快照带能量、装扮与打卡状态，`checkin.updated` / `decor.unlocked` 不带 seq、按只增不减合并，装扮改为代码绘制，11.5 重写并定下五语种文案；对齐 PRD v1.11。<br>• v1.12 较 v1.11：对齐后端 TRD v1.14 的 B6a 内容审核、举报与屏蔽：`CONTENT_BLOCKED` 分发消息与昵称两种文案，新增 `BLOCK_LIMIT` 文案，处理新事件 `message.removed`（删掉卡片），关闭码 4403 不重连、回到登录页，写明屏蔽与举报的接口约定和举报原因枚举；对齐 PRD v1.10。<br>• v1.11 较 v1.10：F2 设计定稿：宠物由 Rive 改为代码绘制（`PetPainter` + `PetSpec`，MVP 姿态 `idle` / `sleep` / `cute`）；场景放在小屋 Tab、不做 `/room/:id`；删除规则 7（`last_seq` 不写 prefs），`roomControllerProvider` 改为 `roomLiveProvider`；前后台改为 `paused` 立即断开；新增 `WS_URL` 与真机环境文件；名牌国旗标识延后；对齐 PRD v1.9 与后端 TRD v1.13。<br>• v1.10 较 v1.9：F1 设计定稿：验证码输入页、背包、分享海报（保存与系统分享）、小屋 Tab 先用成员列表占位；`solo` / `inRoom` 由房间数据派生、不并进会话；背包显示今日剩余补码次数；房主管理与退出小屋移到 F2。<br>• v1.9 较 v1.8：对齐后端 TRD v1.9 的 B5 消息协议：原文卡片先到、译文与润色另发事件，消息事件按 id 插入或更新、状态只前进，重连后用 `after` 补消息，翻译失败不提供手动重试，润色改为异步、新增错误码文案。<br>• v1.8 较 v1.7：刷新 token 失败只在服务端拒绝时登出，两个 token 存在同一个键里一次写入，新增 `NOT_READY` 文案。<br>• v1.7 较 v1.6：对齐后端 TRD v1.7 的 MBTI 语气重构规则，信使卡片处理润色回退（“未润色”）。<br>• v1.6 较 v1.5：F0 联调后补齐实现细节：界面语言的取值顺序、启动时网络失败可重试、Google 取消与无账号不报错、设备时区回落、可空枚举的契约写法。<br>• v1.5 较 v1.4：对齐后端 TRD v1.5 的 WebSocket 加固：处理关闭码 4401、升级 429 / 503 与 `room.sub` 限流。<br>• v1.4 较 v1.3：对齐后端 B4 的 WebSocket 协议，reducer 改为以订阅快照为准，presence 只有在线 / 离线、离线显示为睡觉。<br>• v1.3 较 v1.2：对齐 PRD v1.5 与后端 TRD v1.3，F0 登录与 onboarding 设计定稿，首页改为四个 Tab，契约生成改用 swagger_parser。 |
| 对应 PRD | 《跨国 MBTI 情感 AI 电子宠物 PRD v1.26》 |
| 配套文档 | 《后端 TRD（Go）v1.34》：REST 接口见其第 8 章，WebSocket 协议见其第 9 章，本文以其为准 |
| 技术栈 | Flutter 3.x 稳定版 / Dart 3 |
| 平台 | iOS 15+、Android 8+（竖屏，手机优先，不适配平板） |
| 开发模式 | **单人全栈开发**，选型以“一个人能长期维护”为第一约束 |

> **变更记录**：每个版本的变更说明见同目录《前端技术设计文档（TRD）变更记录》，新版本在最上面。
>
> 标记【假设】的是 PRD 没写清、由本文做出的设计决定，汇总在第 21 章。

---

## 1. 设计前提与原则

1. **契约驱动。** 前后端都是你一个人写，最容易错的是“字段对不上”。用 `openapi.yaml` 生成 Dart 客户端与模型，手写的网络代码只保留拦截器和 WebSocket。
2. **先跑通链路，再打磨视觉。** 16 只宠物的美术资源是最大的外部依赖，开发前期一律用**同一套占位宠物**，通过统一的动画接口（第 10 章）接入，美术到位后只替换资源，不改代码。
3. **服务端是真相来源。** 验证码是否有效、房间是否已满、能否润色，客户端只做格式预校验和展示，不推断业务结论。
4. **状态单向流动。** UI 只读状态，用户操作进入 controller，controller 调用 repository，结果回到状态。
5. **弱网优先。** 乐观更新 + 幂等重试 + 离线发送队列，网络抖动不应该让用户看到报错。
6. **原生代码最小化。** 只有桌面 Widget 和少量平台配置需要原生，其余都在 Dart 里完成。

---

## 2. 范围与平台策略

| 项 | 决定 |
| :-- | :-- |
| 设备 | 手机竖屏锁定；不做平板与横屏适配 |
| 主题 | MVP 仅亮色；暗色模式列为 P2 |
| 字体 | 使用系统字体，**不打包 CJK 字体**（省 10MB 以上体积）；按 Locale 自动选择简繁日韩字形 |
| 无障碍 | 支持系统字号缩放，范围限制在 0.8–1.3；核心控件语义标签齐全；对比度不低于 4.5:1 |
| 地区 | JP / KR / TW；中国大陆暂不首发，其推送与分发差异见第 15 章与第 21 章 |
| 语言 | 日、韩、繁中、简中、英，见第 13 章 |

---

## 3. 技术选型

| 层 | 选型 | 理由 / 备注 |
| :-- | :-- | :-- |
| 状态管理 | `flutter_riverpod`（3.x），provider 全部手写（`Provider`、`NotifierProvider` 等） | 依赖注入与状态一体，测试方便。v1.28：原写配合 `riverpod_generator`，实际没有用（代码里没有 `@riverpod`），`riverpod_annotation` / `riverpod_generator` 两个依赖还留在 `pubspec.yaml` 里，可以删 |
| 路由 | `go_router` | 声明式路由 + redirect 守卫，深链接天然支持 |
| 网络 | `dio` + OpenAPI 生成客户端（`swagger_parser` 生成 `retrofit` 接口与 `json_serializable` 模型，纯 Dart） | 与后端 `openapi.yaml` 同源，见第 8 章；不用 `openapi-generator`（依赖 Java，Windows 上配置麻烦）（v1.3） |
| 模型 | 接口 DTO 用生成代码；本地模型手写不可变类（`final` 字段 + 需要时手写 `copyWith`），联合类型用 Dart 3 的 `sealed class`（如 `Session`） | v1.28：原写本地模型用 `freezed`，实际一个 `@freezed` 都没有，`freezed` / `freezed_annotation` 依赖还留着，可以删 |
| WebSocket | `dart:io` 的 `WebSocket`（v1.11；原写 `web_socket_channel`） | 升级请求可带 `Authorization` 头，与后端约定一致；能直接拿到关闭码，不新增依赖 |
| 本地数据库 | `drift`（SQLite；v1.14：配合 `drift_dev`、`path_provider`，不用 `drift_flutter`，库文件用 `NativeDatabase.createInBackground` 在后台打开） | 消息缓存、离线发送队列；每个用户一个库（v1.14） |
| 轻量存储 | `shared_preferences` | 语言、开关 |
| 密钥存储 | `flutter_secure_storage` | access / refresh token |
| 动画 | **代码绘制 + Flutter 动画**（`CustomPainter` + `AnimationController`；宠物与小屋动效，v1.11 起不用 Rive）；没有用 `lottie`（v1.28） | 团队暂无美术，16 只宠物先全部用代码画（`PetPainter` + `PetSpec`），不新增依赖、不依赖外部资源；正式美术到位后可替换，`PetView` 接口不变 |
| 小屋渲染 | Flutter 原生 `Stack` + `CustomPainter`，**不引入游戏引擎** | 同屏最多 5 只宠物，原生足够；`flame` 仅在后续出现镜头、粒子系统时评估 |
| 国际化 | `flutter_localizations` + `intl`（ARB，`gen-l10n`） | 官方方案 |
| 登录 | `google_sign_in`（v7）；Apple 登录以后用 `sign_in_with_apple` | 与后端一致，MVP 只做这两种；Google 的 `serverClientId` 用 Web 客户端 ID（与后端 `GOOGLE_CLIENT_ID` 相同）；Apple 登录只做了按钮（`APPLE_LOGIN_ENABLED=false` 时提示“即将开放”），`sign_in_with_apple` 还没装（v1.28 补记），上架 iOS 前补齐 |
| 时区 | `flutter_timezone` | 取设备 IANA 时区名，提交 onboarding 的 `tz` |
| 推送 | `firebase_messaging` + `flutter_local_notifications` | 见第 15 章 |
| 深链接 | 计划用 `app_links`（Universal Links / App Links） | **还没做**（v1.28 补记，见 15.2）：依赖没装，`/j/{code}` 链接打不开 App；现在靠验证码输入页识别粘贴的链接或验证码 |
| 分享 | `share_plus` + `RepaintBoundary` 截图；保存到相册用 `gal` | 海报图生成，调用系统分享面板 |
| 二维码 | `qr_flutter` | 海报上的邀请二维码 |
| Widget 桥接 | `home_widget`（v1.26：0.10）+ Android Jetpack Glance（1.2）；iOS WidgetKit 以后做 | 见第 14 章 |
| 监控 | `firebase_crashlytics`；`firebase_analytics`（v1.27：不用 Sentry / PostHog，与推送共用 Firebase 项目） | 崩溃与埋点 |
| 测试 | `flutter_test`（golden 用自带的 `matchesGoldenFile`）、`mocktail`、`fake_async` | 见第 19 章。v1.28：原写的 `alchemist` 没有用；`integration_test` 还没建 |
| 静态检查 | `very_good_analysis` | 严一点的 lint，单人开发更需要 |
| 界面组件（v1.28 补进本表） | `material_ui`（Material 组件，代替 `package:flutter/material.dart`，本地化见第 13 章） | 全部页面都从它取组件 |
| 其他平台能力（v1.28 补进本表） | `package_info_plus`（读安装包版本，强制更新比较用）、`permission_handler`（通知权限）、`url_launcher`（隐私政策、商店页）、`path_provider`（聊天库文件位置） | — |
| CI / 分发 | 计划：GitHub Actions 跑测试；Codemagic 或 Fastlane 负责签名与分发到 TestFlight / Play 内测 | **都还没建**（v1.28 补记）：前端仓库没有 CI，测试与 `flutter analyze` 在本机跑，打包与上传崩溃符号手动做（19.3）；v1.30：内测 APK 手动打包，用 GitHub Release 的固定链接分发（19.3） |

**刻意不选**：Bloc（对单人而言样板偏多）、GetX（可维护性差）、自写网络层（已有契约生成）、Unity / Flame 做小屋（体积与复杂度不划算）。

---

## 4. 总体架构

### 4.1 系统总览

```mermaid
flowchart TB
    subgraph Device["设备（Flutter App）"]
        direction TB

        subgraph Pres["presentation 层（View）"]
            Pages["Pages / Widgets\nauth · onboarding · room · chat · invite\nsafety · settings · push · home"]
            Shared["shared/widgets\n按钮 · 错误文案 · 出错兜底 · 强制更新页"]
            PetView["PetView / RoomScene\n代码绘制宠物 + Stack 场景"]
        end

        subgraph App["application 层（ViewModel，Riverpod）"]
            Session["sessionControllerProvider\n会话（Session，含 Me）"]
            Ctrl["Controllers / Notifiers\nrooms · roomLive · chat · codes · join · checkin\nblocks · export · push · widget"]
            Reducer["reduceRoom（room_reducer.dart）\nWS 事件 → 房间 / presence 状态"]
            Coord["RealtimeCoordinator\n持有 WsClient · 转发 message.* 与快照信号"]
            ChatS["ChatSync / ChatSender（v1.14）\n只写本地库"]
        end

        subgraph Data["data 层（Model）"]
            Repo["Repositories\n（各 feature 的 data/）"]
            Gen["lib/gen\nOpenAPI 生成的 retrofit 客户端 + DTO"]
            Mapper["DTO → 本地不可变模型（手写类）"]
            ChatDb["features/chat/data\ndrift（messages / outbox / room_sync / conversations / phrases），每用户一个库"]
        end

        subgraph Core["core 层（基础设施）"]
            Net["network\ndio · 拦截器链 · 令牌续期 · AppFailure"]
            RT["realtime\nWsClient · 重连退避 · 帧模型"]
            Store["storage\nsecure · prefs · 安装 ID"]
            Infra["l10n · analytics · monitoring\napp_version · upgrade_required · clock"]
        end

        Router["app/router\ngo_router + redirect 守卫"]
        Config["config\nenv · constants · 错误码"]
        Native["原生桥接\nhome_widget · FCM · 本地通知 · share_plus · gal"]
    end

    subgraph Remote["后端与第三方"]
        REST["REST /api/v1\n（后端 TRD 第 8 章）"]
        WSS["WSS /ws\n（后端 TRD 第 9 章）"]
        FCM["FCM（iOS 经 APNs）"]
        IDP["Google 登录（Apple 延后）"]
        WidgetExt["原生 Widget\nAndroid Glance（iOS 以后做）"]
        FB["Firebase\nCrashlytics · Analytics"]
    end

    Pages --> Ctrl
    Pages --> Shared
    Pages --> PetView
    Router -->|"redirect 只读"| Session
    Pages -.->|"watch"| Session
    Ctrl --> Repo
    Ctrl --> Session
    Reducer --> Ctrl
    Repo --> Gen --> Net
    Repo --> Mapper
    Repo --> Store
    Repo --> ChatDb
    Net -->|"HTTPS"| REST
    RT -->|"WSS + Authorization"| WSS
    RT -->|"events 流"| Coord
    Coord -->|"状态事件"| Reducer
    ChatS -.->|"订阅"| Coord
    ChatS --> Repo
    Ctrl -->|"订阅 / 发送 pet.tap"| RT
    Ctrl --> Native
    Native --> FCM
    Native --> WidgetExt
    Ctrl -->|"登录"| IDP
    Config --> Net
    Config --> RT
    Infra --> FB
```

v1.28：图按代码更新：会话由 `sessionControllerProvider` 提供（没有单独的 `meProvider`）；reducer 是 `features/room/application/room_reducer.dart` 里的纯函数 `reduceRoom`，由 `RealtimeCoordinator` 调用；本地模型是手写类，不用 freezed；补上 Firebase Crashlytics / Analytics；深链（`app_links`）还没做，从原生桥接里去掉。

**读图要点：**

- **数据只往一个方向流**：用户操作 → Controller → Repository → 网络 / 本地库；结果回到 Controller 的状态，Widget 只 `watch`。WS 事件不直接碰页面：由 `RealtimeCoordinator` 接收，状态事件经 `reduceRoom` 更新 `roomLiveProvider`，聊天消息由 `ChatSync` 订阅后写本地库，页面只订阅本地库（v1.14）。
- **`sessionControllerProvider` 是路由的唯一依据**：`go_router` 的 `redirect` 只读取它（见 6.1），保证页面不会在不合法状态下被打开。
- **契约驱动**：`lib/gen` 由后端 `api/openapi.yaml` 生成，不手改；Repository 是唯一知道 DTO 的地方，往上只暴露本地不可变模型。
- **服务端是真相来源**：验证码是否有效、房间是否已满、能否润色，客户端只做格式预校验和展示。

### 4.2 分层职责

| 层 | 目录 | 职责 | 不允许做的事 |
| :-- | :-- | :-- | :-- |
| 入口与装配 | `lib/main.dart`、`lib/app/`（只有一个入口，v1.28） | 读环境配置、初始化 Firebase 与 Crashlytics、读安装包版本与分析开关、挂载 `ProviderScope` 与 `MaterialApp.router`、主题、路由 | 不含业务逻辑 |
| presentation | `features/*/presentation/` | 页面与 Widget；只 `watch` provider、转发用户操作；表单本地校验（格式预校验） | 不直接调用网络、数据库、WS；不做业务判断 |
| application | `features/*/application/` | Riverpod Notifier / Controller（ViewModel）：持有界面状态、处理用户操作、编排 Repository；生成幂等键（`client_msg_id`） | 不 import Flutter UI 包；不直接使用 dio |
| data | `features/*/data/` | Repository：调用生成的 API 客户端与 drift，DTO ↔ 本地模型转换 | 不含界面状态；不依赖 presentation |
| model | 就近写在用到它的 `application/`（如 `auth/application/session.dart`、`room/application/room.dart`）；`features/widget/domain/` 放 Widget 的视图模型 | 手写的不可变本地模型、`sealed class`、枚举（v1.28：没有任何 `models/` 目录，也不用 freezed） | 不含 I/O |
| core | `core/` | 与业务无关的基础设施：dio、拦截器与令牌续期、WsClient、secure / prefs / 安装 ID、l10n、analytics、Crashlytics（`monitoring/`）、安装包版本与强制更新状态、时钟、打开外部链接；`core/db` 只放 `uuid_v7.dart`，drift 库在 `features/chat/data`（v1.14） | 不 import `features/*` |
| shared | `shared/widgets/` | 跨 feature 复用的通用 Widget（按钮、错误文案、出错兜底、强制更新页）；v1.28：没有 `shared/models/`、`shared/providers/` | 原则上不 import `features/*`；例外见 4.3 |
| config | `config/` | 环境变量封装（`--dart-define-from-file`）、常量、错误码枚举 | 业务代码不绕过它直接读 `String.fromEnvironment` |
| gen | `gen/` | OpenAPI 生成代码（`tool/gen_api.ps1` 重新生成） | 不手改；v1.28：没有 CI，改契约后手动重新生成并提交 |

### 4.3 依赖规则（单向）

```mermaid
flowchart LR
    P["presentation"] --> A["application"]
    A --> D["data"]
    D --> C["core"]
    A -.-> M["models"]
    D -.-> M
    P -.-> M
    P --> S["shared"]
    A --> S
    D --> G["gen"]
    C --> CFG["config"]
```

- 依赖方向：`presentation → application → data → core`；`models` 与 `config` 被各层引用，自身不引用上层。
- **feature 之间的引用（v1.28 按实际改写）**：
  - **application 层**：可以读其他 feature 公开的 provider。例如 `chat` 读 `room` 的 `roomsProvider`，`push` 读 `room` 的 `roomLiveProvider`。
  - **presentation 层**：可以复用其他 feature 的展示组件。最常见的是 `pet/presentation` 的 `PetView`、`pet_catalog`（几乎每个页面都画宠物），其次是 `chat` 用 `room` 的成员名字与小屋名、`safety` 的举报屏蔽菜单。原规则“不 import 对方的 presentation”没有遵守，按现状放宽为允许（目前约 60 处，其中只有一处来自页面文件：设置页的语言选择复用 `onboarding/presentation/pages/lang_page.dart` 里的语言名表 `kLanguageNames`）。
  - **data 层**：原则上不 import 其他 feature 的 `data/`，要用时通过对方的 provider。现有 6 处例外：`push → widget/data` 2 处（`device_registrar` 问 `HomeWidgetSink` 有没有装 Widget；`push_taps` 用 Widget 的点击记录，与推送点击走同一套跳转）、`push → chat/data`（在线横幅用 `ChatRepository` 解析消息帧）、`settings → push/data`（设置页的推送开关读系统权限）、`safety → chat/data`（屏蔽后用 `ChatStore` 删掉对方的本地消息）、`invite → room/data`（入房响应复用 `room` 的成员转换函数 `membersFrom`）。都不影响运行，以后有空再改成走 provider 或移到共用位置。
- `core` 不 import `features/*`。`shared` 原则上也不 import，例外是 `shared/widgets/force_update_page.dart`：它画宠物（`pet`）并读会话（`auth`），因为强制更新页盖在所有路由之上，放在任何一个 feature 里都不合适。
- 跨 feature 的实时编排在 `features/room/application/`：`RealtimeCoordinator`（`realtime_coordinator.dart`）持有 WsClient，状态事件交给纯函数 `reduceRoom`（`room_reducer.dart`）更新 `roomLiveProvider`，`message.*` 帧与快照信号转给 `ChatSync` / `ChatSender`（v1.14），在线横幅与 Widget 也订阅它的流。v1.28：原写的 `app/event_reducer/room_event_reducer.dart` 与类名 `RoomEventReducer` 不存在。

### 4.4 架构模式：MVVM（单向数据流）

本项目不使用 MVC（Flutter 的声明式 Widget 不需要 Controller 手动更新界面），也不引入完整的 Clean Architecture（会多出 domain 层与 UseCase，一个人维护样板过多）。对应关系如下：

| MVVM 角色 | 本项目对应 | 说明 |
| :-- | :-- | :-- |
| View | `presentation`：页面与 Widget | 只读状态，转发用户操作 |
| ViewModel | `application`：Riverpod 的 Notifier / Controller | 持有界面状态、处理用户操作、调用 Repository；目录名沿用 `application`，需要时也可改叫 `viewmodel` |
| Model | `data` + `models`：Repository、生成的 API 客户端、drift、不可变本地模型 | 数据来源与持久化，向上输出不可变模型；WsClient 在 `core/realtime`，由 application 层订阅 |

复杂业务逻辑出现时，再把它从 ViewModel 抽成独立的 domain 层，MVP 阶段不预先设计。v1.28：唯一叫 `domain/` 的目录是 `features/widget/domain/`，里面只是 Widget 的视图模型与导出图名（纯数据、无 I/O），因为它要同时给前台 isolate 与 FCM 后台 isolate 用，不是一层业务逻辑。

### 4.5 三条关键链路（跨层调用示意）

**① 启动与会话判定（决定路由去向，详见第 6 章）**

```mermaid
sequenceDiagram
    participant M as main.dart
    participant Sp as SplashPage
    participant Auth as sessionController
    participant Me as GET /me
    participant Rooms as roomsProvider
    participant Sess as Session
    participant R as go_router

    M->>Sp: 启动（初始化 Firebase / Crashlytics / ProviderScope）
    Sp->>Auth: 从 secure storage 读 token
    alt 无 token
        Auth-->>Sess: unauthenticated
    else 有 token
        Auth->>Me: GET /me
        Me-->>Sess: onboarded？
        alt 未完成 onboarding
            Sess-->>R: needsOnboarding
        else 已完成
            Auth->>Rooms: GET /rooms/mine
            Note over Auth: 同时连接 WS 并订阅自己的小屋（solo 也连接）
            Rooms-->>Sess: 任一房间 member_count > 1 ? inRoom : solo
        end
    end
    Sess-->>R: redirect 读取会话状态，跳转 /login、/onboarding/* 或 /home
```

**② 发送消息（乐观更新 + outbox 幂等重试，详见 11.4 与第 12 章；v1.14 按 F3 设计修改）**

```mermaid
sequenceDiagram
    participant UI as ChatInputBar
    participant C as ChatSender
    participant O as 本地库（drift：消息 + outbox）
    participant Repo as ChatRepository
    participant API as 生成客户端 + dio 拦截器链
    participant WS as WsClient
    participant Sync as ChatSync

    UI->>C: send(会话, text, polish)
    C->>C: 生成 client_msg_id
    C->>O: 写 outbox；列表立即以「发送中」上屏（页面只订阅本地库）
    C->>Repo: send(...)（每个会话同时只发一条）
    Repo->>API: POST /rooms/{id}/messages（幂等以请求体 client_msg_id 为准）
    alt 成功 202
        API-->>C: MessageView（发送者视角，含 message.id；polish_requested=false 时提示润色次数已用完）
        C->>O: 删 outbox、写消息，按 client_msg_id 把本地气泡换成服务端消息
    else 网络错误 / 超时 / 5xx / NOT_READY（不加 REST 层自动重试）
        API-->>C: F3a 标记 failed，点按重试；F3b 保持待发送，WS ready 或回到前台时补发，累计 3 次失败标记 failed
        Note over C,O: 重试与补发都沿用原 client_msg_id
    else 429 / 422 / 403 等业务错误
        API-->>C: 标记失败，能否重试按第 12 章的结果表
    end
    Note over WS,Sync: 接收者：先收到 message.new（原文，翻译中），再收到 message.translated（译文）（v1.9）
    WS-->>Sync: message.* 帧流
    Sync->>O: 按 message.id 插入或更新，状态只前进（第 7 章规则 10）
    O-->>UI: 信使卡片刷新
```

**③ WebSocket 事件入站（详见第 7、9 章）**

```mermaid
sequenceDiagram
    participant WS as WsClient（core/realtime）
    participant Coord as RealtimeCoordinator
    participant Red as reduceRoom（room/application）
    participant RoomC as roomLive
    participant ChatS as ChatSync（v1.14）
    participant Rooms as roomsProvider
    participant Sess as sessionControllerProvider

    Note over Coord,ChatS: ChatSync 订阅 coordinator 的 message.* 帧流与快照流，reducer 不碰聊天（v1.14）
    WS->>Coord: events（状态事件带 seq）
    alt room.snapshot
        Coord->>Red: 快照
        Red->>RoomC: 整体替换房间状态 · last_seq = 快照 seq
        Coord-->>ChatS: 该房间收到快照 → 补消息（第 7 章规则 11）
    end
    Coord->>Red: 状态事件（message.* 除外）
    Red->>Red: seq ≤ last_seq 丢弃；无 seq 直接应用；缺口 < 20 先缓冲，超时仍缺口或收到 resync → 重新 room.sub
    alt member.joined / member.left / presence.update
        Red->>RoomC: 更新成员、presence
        Red->>Rooms: member_count 变化
        Rooms->>Sess: 重新派生 solo / inRoom
    else checkin.updated / decor.unlocked（不带 seq，v1.13）
        Red->>RoomC: 合并能量、打卡状态、装扮（第 7 章规则 12）
    else message.new / message.translated / message.polished / message.removed
        Coord-->>ChatS: 转发仍在列表中的房间的消息帧
        ChatS->>ChatS: 按 message.id 插入、更新或删除消息，写本地库（v1.9，见第 7 章规则 10）
    else pet.action
        Red->>RoomC: 在对应座位播放互动动画
    else room.kicked（不依赖 seq，收到即处理；reason=left 时不提示）
        Red->>Rooms: 移除该房间 · 取消订阅 · 清本地缓存与实时状态
        Rooms->>Sess: 可能退回 solo
    else 未知事件类型
        Red->>Red: 忽略，不报错（向前兼容）
    end
```

### 4.6 子系统解耦说明

- **实时通道与页面解耦**：`WsClient` 只暴露 `connectionState` 与 `events` 两个流，页面不接触 WS；房间页销毁只取消对应房间订阅，不关闭连接（连接是会话级的）。
- **宠物绘制与调用方解耦**（v1.11）：`PetView` 只认 `pet_type` 与 `pose`，16 只宠物由 `PetPainter` 按 `PetSpec` 绘制（见第 10 章）；正式美术到位后只替换 `PetView` 内部实现，调用方不改。
- **桌面 Widget 与主应用解耦**：`widget_bridge` 只负责把状态写入共享存储并触发刷新，原生 Widget 独立渲染，不运行 Flutter 代码（见第 14 章）。
- **埋点与业务解耦**：业务代码只调 `core/analytics` 的封装，不直接依赖具体 SDK（见 19.1）。
- **环境配置与业务解耦**：环境差异只出现在 `config/env.dart`，业务代码不读取 `String.fromEnvironment`（见 19.4）。

---

## 5. 项目目录结构（feature-first，feature 内分层）

在 feature-first 的基础上，每个 feature 内部再按 `data / application / presentation / models` 分层，对应 MVVM 的 Model / ViewModel / View；全局公共部分拆成 `config`、`core`、`shared`、`gen`。下表给出与常见前端工程分层的对应关系，便于对照：

| 常见前端分层 | 本项目对应 | 说明 |
| :-- | :-- | :-- |
| `api/` | `features/*/data/` + `gen/` + `core/network/` | 接口由 OpenAPI 生成（`gen/`），Repository 在各 feature 的 `data/`，dio 与拦截器在 `core/network/` |
| `assets/` | `assets/` | ARB 与短语模板（宠物与装扮由代码绘制，v1.11 起无 Rive 资源，v1.13 起无装扮资源；v1.28：没有图片资源，Widget 用的图在 Android 的 `res/` 里） |
| `components/` | `shared/widgets/` | 跨业务复用的通用 UI 组件；仅某 feature 使用的组件放该 feature 的 `presentation/widgets/` |
| `config/` | `config/` | 环境变量、常量、错误码枚举 |
| `hooks/` / `composables/` | `features/*/application/` | Flutter 没有 hooks 概念，对应 Riverpod 的 provider 与 Notifier |
| `models/` / `types/` | 各 feature 的 `application/`（就近放） | 手写不可变类（v1.28：没有 `models/` 目录，不用 freezed） |
| `pages/` / `views/` | `features/*/presentation/pages/` | 页面级 Widget，按业务模块划分 |
| `router/` | `app/router/` | `go_router` 路由表、redirect 守卫 |
| `store/` / `services/` | `features/*/application/` + `core/storage/` | 状态在 Controller；令牌、prefs、安装 ID 在 `core/storage/`，聊天库在 `features/chat/data/` |
| `utils/` | 就近放 | v1.28：没有 `core/utils/`；纯函数放在用到它的文件里（如验证码格式在 `invite/application/invite_code.dart`），通用的放 `core/`（如 `clock.dart`） |
| `main.ts` / `App.tsx` | `main.dart` + `app/app.dart` | 入口与根组件 |

v1.28：下面的目录树按代码重写。原写的 `main_*.dart`、`app/router/deep_link.dart`、`app/event_reducer/`、`config/constants.dart`、`core/utils/`、`core/realtime/ws_event.dart` 与 `reconnect_policy.dart`、`core/network/interceptors/` 里的 log 拦截器文件、`shared/models/`、`shared/providers/`、`shared/widgets` 里的 loading / skeleton / empty_view / confirm_sheet / toast、各 feature 的 `models/`、`pet/application/pet_registry.dart`、`features/widget_bridge/`、`assets/images/`、`assets/pets/`、`integration_test/`、`tool/gen_api.sh` 都不存在。`lib/gen/` 与 `core/l10n/` 是生成代码，逐个文件不列；测试文件不列。

```
petbridge/
├── lib/
│   ├── main.dart                         # 入口：调用 bootstrap（只有这一个入口，没有 flavor）
│   ├── app/                              # 应用装配（不含业务）
│   │   ├── app.dart                      # MaterialApp.router、主题、locale、本地化代理
│   │   ├── bootstrap.dart                # runApp 前：Firebase、Crashlytics、安装包版本、分析开关；挂 ProviderScope 与登出钩子
│   │   ├── analytics_user_props.dart     # 分析的用户属性（env、ui_lang、native_lang）
│   │   ├── crash_user_sync.dart          # 把登录用户 id 同步给 Crashlytics
│   │   ├── router/
│   │   │   ├── app_router.dart           # GoRouter 与 redirect（只读会话）
│   │   │   └── routes.dart               # 路由路径常量（对应 6.2）
│   │   └── theme/app_theme.dart          # 颜色、字号（限制缩放 0.8–1.3）、组件主题
│   ├── config/
│   │   ├── env.dart                      # --dart-define-from-file 的统一读取入口（19.4）
│   │   ├── error_codes.dart              # 后端错误码 → 本地化文案
│   │   └── legal_links.dart              # 隐私政策与用户协议链接
│   ├── core/                             # 与业务无关的基础设施（不 import features/*）
│   │   ├── app_version.dart              # 读安装包版本（package_info_plus）
│   │   ├── upgrade_required.dart         # 强制更新状态（打开后到进程结束都不撤销）
│   │   ├── clock.dart                    # 可注入的时钟
│   │   ├── network/
│   │   │   ├── dio_client.dart           # dio 实例、超时、拦截器顺序（8.1）
│   │   │   ├── token_refresher.dart      # 单飞刷新令牌
│   │   │   ├── app_failure.dart          # AppFailure(code, retryAfter?, requestId)
│   │   │   └── interceptors/             # app_version、device_id、auth、error_map、account_state
│   │   ├── monitoring/                   # crash_reporter（Crashlytics 封装）、crash_report_interceptor
│   │   ├── analytics/                    # 埋点封装、事件定义、开关、Firebase 实现（19.1）
│   │   ├── realtime/
│   │   │   ├── ws_client.dart            # 连接状态机、心跳、订阅；只暴露 connectionState / events
│   │   │   ├── ws_transport.dart         # dart:io WebSocket 的薄封装（测试可替换）
│   │   │   ├── ws_frame.dart             # 帧模型（对应后端 TRD 第 9 章）
│   │   │   └── backoff.dart              # 1–30 秒退避 + 抖动
│   │   ├── storage/
│   │   │   ├── secure_store.dart         # access / refresh token
│   │   │   ├── prefs_store.dart          # 语言、开关等
│   │   │   └── install_id.dart           # 安装 ID（v1.25）
│   │   ├── platform/open_link.dart       # 打开外部链接（url_launcher）
│   │   ├── db/uuid_v7.dart               # UUIDv7 id 与时间换算（v1.14；drift 库在 features/chat/data）
│   │   └── l10n/                         # gen-l10n 生成的本地化类
│   ├── shared/
│   │   └── widgets/                      # app_button、error_text、error_fallback（出错兜底）、force_update_page（强制更新页）
│   ├── features/
│   │   ├── auth/                         # 会话、登录、挽留页
│   │   │   ├── application/              #   session.dart（Session 与 Me）、session_controller.dart
│   │   │   ├── data/                     #   auth_repository.dart、google_auth.dart
│   │   │   └── presentation/             #   splash、login、come_back、consent_line
│   │   ├── onboarding/                   # 语言、MBTI、测试、宠物揭晓、昵称与年龄
│   │   │   ├── application/              #   onboarding_controller、quiz、nickname、ui_locale、locale_resolver
│   │   │   ├── data/                     #   onboarding_repository.dart
│   │   │   └── presentation/             #   onboarding_scaffold、quiz_texts · pages/(lang、mbti、quiz、quiz_result、reveal、profile、too_young)
│   │   ├── pet/                          # 宠物绘制（第 10 章），全局复用的展示组件
│   │   │   └── presentation/             #   pet_view、pet_painter、pet_spec、pet_catalog
│   │   ├── invite/                       # 背包、验证码输入、分享海报
│   │   │   ├── application/              #   codes、codes_provider、join_controller、invite_code、remaining、share_card、share_card_provider
│   │   │   ├── data/                     #   invite_repository、poster_sink（保存与分享海报）
│   │   │   └── presentation/             #   bag_tab、join_page、share_page · widgets/(code_field、code_tile、poster_canvas)
│   │   ├── room/                         # 小屋场景、成员、presence、打卡、装扮、房主管理、实时编排
│   │   │   ├── application/              #   realtime_coordinator（WsClient、roomLiveProvider）、room_reducer（reduceRoom）、rooms_provider、room、room_view、room_admin、checkin_controller、celebration、decor_catalog_provider、decor_ids
│   │   │   ├── data/                     #   room_repository.dart
│   │   │   └── presentation/             #   room_tab、room_scene、room_backdrop、room_top_bar、energy_row、member_sheet、room_manage_page 等 · decor/(decor_layer、decor_art、decor_page、confetti_burst、decor_names)
│   │   ├── chat/                         # 会话列表、私聊、小屋通知、信使卡片、短语（v1.14）
│   │   │   ├── application/              #   chat_sync、chat_sender、message_merge、chat_message、conversation、conversation_list、conversation_entries、unread、phrases_provider
│   │   │   ├── data/                     #   chat_database（drift，每用户一个库）、chat_store、chat_repository
│   │   │   └── presentation/             #   chat_tab、dm_page、notice_page、chat_route_guard、sender_name · widgets/(courier_card、own_bubble、notice_card、message_list、input_bar、phrase_bar、polish_button、polish_toggle 等)
│   │   ├── safety/                       # 举报、屏蔽
│   │   │   ├── application/              #   blocks、report_reason
│   │   │   ├── data/                     #   safety_repository
│   │   │   └── presentation/             #   report_page、person_sheet、safety_actions、blocked_bar
│   │   ├── settings/                     # 设置、屏蔽列表、修改母语、导出数据、删除账号
│   │   │   ├── application/              #   export_controller
│   │   │   ├── data/                     #   export_repository
│   │   │   └── presentation/             #   settings_page、blocked_list_page、native_language_page、language_sheet、export_data、delete_account
│   │   ├── push/                         # 推送（v1.25）：设备登记、权限说明、点击跳转、App 内横幅
│   │   │   ├── application/              #   device_registrar、push_startup、push_status、push_taps、in_app_banner、widget_added
│   │   │   ├── data/                     #   device_repository、push_platform（FCM 与本地通知）
│   │   │   └── presentation/             #   push_prompt、in_app_banner_view
│   │   ├── widget/                       # 桌面 Widget 的 Dart 部分（v1.26；原写 widget_bridge）
│   │   │   ├── domain/                   #   widget_view（Widget 视图模型）、widget_art（导出图名）
│   │   │   ├── application/              #   widget_driver（前台刷新）、widget_sync、widget_privacy
│   │   │   ├── data/                     #   widget_snapshot_source、widget_cache、widget_sink（home_widget）、widget_launches
│   │   │   └── background/               #   widget_background（FCM 后台 isolate 里的 widget.refresh）
│   │   └── home/                         # 底部 Tab 容器与「我的」
│   │       └── presentation/             #   home_shell、me_tab
│   └── gen/                              # OpenAPI 生成的 retrofit 客户端与 DTO（不手改）
├── assets/
│   ├── l10n/                             # ARB（en、ja、ko、zh、zh_Hans、zh_Hant；zh 是 gen-l10n 要求的基础文件）
│   └── phrases/phrases.json              # 随包的短语模板兜底版本
├── android/                              # 含 Glance Widget（app/src/main/kotlin/.../widget/）与 Widget 图（res/drawable-nodpi/）
├── ios/                                  # 还没有 Widget Extension
├── env/                                  # dev_android.json、local.example.json（入库）；local.json（不入库）
├── test/                                 # 与 lib/ 同构；另有 test/helpers/、test/gen/（契约解码）、test/tool/；golden 图放各目录的 goldens/
├── tool/                                 # gen_api.ps1（重新生成 lib/gen）、gen_widget_strings.dart（从 ARB 生成 Widget 原生端的两条字符串）、export_widget_art_test.dart（导出 Widget 用的宠物图）
├── swagger_parser.yaml · l10n.yaml · analysis_options.yaml
└── docs/superpowers/                     # 各阶段的设计（specs/）与实现计划（plans/）
```

目录约定：

- **feature 内按需建目录**：不是每个 feature 都需要 `data / application / presentation` 三个子目录（如 `pet`、`home` 只有 `presentation/`），没有内容就不建空目录；`widget` 另有 `domain/` 与 `background/`（见 4.4）。
- **page 私有的组件放在自己 feature 的 `presentation/widgets/`**，只有被两个以上 feature 使用时才上移到 `shared/widgets/`，避免 `shared` 变成杂物间。
- **models 就近放置**：模型放在用到它的 `application/`；被多个 feature 用的模型也留在原 feature，别人通过 import 它的 `application/` 使用（v1.28：目前没有 `models/` 与 `shared/models/`）。
- **生成代码隔离**：`gen/` 与 `core/l10n/` 下的生成文件不手改；没有 CI，改了契约或 ARB 后手动重新生成并一起提交（v1.28）。
- **测试目录与 `lib/` 同构**，便于一眼找到对应的测试。

---

## 6. 路由与会话状态

### 6.1 会话状态机

路由由**一个 `sessionControllerProvider`** 决定，它综合令牌与 onboarding 完成度；`solo` / `inRoom` 由房间数据派生，不并进会话（v1.10）：

```
unauthenticated ──登录成功──► needsOnboarding ──完成──► solo ◄──────────► inRoom
                                                         （单人模式）  任一在席房间成员数 > 1 时进入
                                                                       全部房间成员数都回到 1 时退回
```

`solo` 与 `inRoom` **不是单向迁移，而是由房间数据派生的两个状态**：

- **`inRoom` 的判定**：`roomsProvider` 里存在任一在席房间，其 `member_count > 1`。这涵盖两种情况：① 自己用码加入了他人的小屋；② **别人加入了自己的小屋**（v1.1 漏了这种情况）。
- **回到 `solo`**：自己退出他人小屋、被房主移除、房主解散，且自己的小屋也只剩自己一人时。
- `solo`：只显示个人页与单只宠物，小屋入口置灰并提示“输入验证码解锁”，与 PRD 的单人状态一致。
- `inRoom`：首页展示小屋场景；自己的小屋与已加入的小屋可切换【假设最多 2 间】。
- **WebSocket 在完成 onboarding 后即连接，`solo` 状态也连接**，并订阅自己所有在席房间（自己的小屋 + 已加入的小屋，v1.4 写明），这样别人加入时能实时收到 `member.joined` 并从 `solo` 切换到 `inRoom`。App 回到前台时额外调用一次 `GET /rooms/mine` 校正，防止错过事件。
- `go_router` 的 `redirect` 只读取 `sessionControllerProvider`，保证页面不会在不合法状态下被打开。
- **会话有五态**（v1.28 按实际改写；v1.17 起多了反悔期）：`SessionUnknown`（启动中）/ `SessionUnauthenticated` / `SessionNeedsOnboarding` / `SessionReady` / `SessionPendingDeletion`（`sealed class Session`，在 `features/auth/application/session.dart`；`Ready` 与 `PendingDeletion` 带 `Me`，即 `/me` 的资料，没有单独的 `meProvider`）；`PendingDeletion` 只能停在 `/come-back`。`solo` / `inRoom` **不拆进会话**（v1.10）：由 `roomModeProvider` 从 `roomsProvider` 派生，小屋 Tab 据此切换显示；两者可去的页面相同，redirect 只看 `ready`。`ready` 能去的路径是**白名单**（`redirectFor`：`/home` 及其子路径、`/join`、`/report`、`/inbox`、`/room/` 开头、`/share/` 开头），其余一律回 `/home`；新增顶层页面时必须同时加进白名单并补 `redirect_test`（v1.29：`/inbox` 漏加过，点铃铛会被送回首页）。这样 `/rooms/mine` 失败或变慢都不影响登录与进入首页。
- **房间数据的刷新时机**（v1.10）：F1 还没有 WebSocket，`roomsProvider` 在进入 `ready`（登录、恢复会话、完成 onboarding）、入房成功、App 回到前台、小屋 Tab 下拉刷新时拉 `GET /rooms/mine`；刷新失败保留旧数据。F2 起再由 WS 事件实时更新。
- **启动恢复会话**（v1.6）：有令牌时拉 `/me`；网络错误或 5xx 时保留令牌、停在 `unknown` 并带上错误，启动页显示错误文案与“重试”；其他失败（如刷新令牌失效）清除令牌，进入 `unauthenticated`。

### 6.2 路由表

| 路径 | 页面 | 说明 |
| :-- | :-- | :-- |
| `/splash` | 启动页 | 读令牌、拉 `/me`、决定去向；网络失败时显示“重试”（v1.6） |
| `/login` | 登录 | Apple / Google；用户取消或设备上没有 Google 账号时静默留在本页，其他失败显示 `err_GOOGLE_SIGN_IN_FAILED`（v1.6） |
| `/onboarding/lang` | 语言选择 | 默认跟随系统语言 |
| `/onboarding/mbti` | MBTI 选择 | 16 型网格；“不确定”进入测试 |
| `/onboarding/quiz` | 极简测试 | 见 11.1 |
| `/onboarding/quiz/result` | 测试结果（v1.28 补进本表） | 显示测出的 MBTI，确认后去宠物揭晓 |
| `/onboarding/reveal` | 宠物揭晓 | 出生动画 + 性格文案 |
| `/onboarding/profile` | 昵称与年龄区间 | 年龄门槛校验 |
| `/onboarding/too-young` | 未满 13 岁说明 | 只提供“退出登录”，不提交资料 |
| `/home` | 底部 Tab 容器 | 小屋 / 聊天 / 背包 / 我的（v1.3 起场景与聊天分为两个 Tab）。v1.32：在四个 Tab 上按返回键不直接退出，`HomeShell` 的 `PopScope(canPop: false)` 弹出带用户宠物的退出确认框（`exit_dialog.dart`），选“下次见”才 `SystemNavigator.pop()`；Tab 之上的页面先由所在导航器关闭，不经过此框 |
| ~~`/room/:id`~~ | ~~小屋~~ | v1.11 不单独做：场景直接放在 `/home` 的“小屋”Tab（F1 已如此）；聊天在“聊天”Tab |
| `/home/chat` | 聊天 Tab：会话列表 | v1.14 替换占位页：小屋通知置顶，每个成员一行私聊，见 11.4 |
| ~~`/room/:id/chat`~~ | ~~聊天~~ | v1.14 取消，由下面两个详情页取代 |
| `/room/:id/notice` | 小屋通知 | 全屏，不带底部导航（v1.14） |
| `/room/:id/dm/:userId` | 与某成员的私聊 | 全屏，不带底部导航（v1.14）。两个详情页进入时，该房间不在我的房间列表、对方是自己、或自己是未成年人（`ageBand != '18_plus'`）进私聊：返回 `/home/chat`；房间列表加载失败且没有旧数据时显示错误与重试，不当作“房间不存在” |
| `/room/:id/notice/:messageId/replies` | 某条小屋通知的全部回复（v1.29） | 全屏，顶部是原通知，见 11.10 |
| `/inbox` | 通知中心（v1.29） | 全屏，从聊天页右上角铃铛进入，见 11.10；在 redirect 白名单里 |
| `/room/:id/decor` | 装扮页（v1.28 补进本表，F4a 已实现） | 全屏，见 11.5 |
| `/room/:id/manage` | 房主管理 | 仅自己的小屋可进入：成员移除、解散，见 11.6（v1.11 保留，F2b 实现；进入时若该房间不是自己的则直接返回小屋 Tab） |
| `/home/bag` | 背包 Tab | v1.10 按实际路径改（原写 `/codes`） |
| `/share/:code` | 分享海报 | 全屏；`:code` 先用正则校验（v1.10，原写 `/codes/share/:code`） |
| `/join` | 输入验证码 | 全屏；可带 `?code=` 预填，参数先用正则校验；成功态在同一页显示；从外部深链打开还没做（v1.28） |
| `/home/me` | 我的 Tab = 个人资料页（v1.25；v1.21 曾是设置页） | 见 11.9 |
| `/home/me/settings` | 设置（v1.25） | 全屏，从「我的」右上角齿轮进入；见 11.9 |
| `/home/me/blocks` | 屏蔽列表（v1.21） | 全屏 |
| `/home/me/native-language` | 修改母语（v1.24） | 全屏 |
| `/report` | 举报 | 从宠物或消息长按、私聊右上角菜单进入；`?target=&room=&message=`，参数不是 UUID 时直接返回（v1.21） |
| `/come-back` | 挽留页（v1.21） | 会话为 `SessionPendingDeletion` 时只能停在这里，见 11.7 |

深链接：计划 `https://<域名>/j/{code}` → `/join?code={code}`，入参先用正则校验，不合法直接忽略。v1.28：**深链还没做**（见 15.2），外部链接打不开 App；`/join` 路由本身已支持 `?code=` 预填，验证码输入页也能识别粘贴进来的整条分享链接。

---

## 7. 状态管理设计

| Provider | 作用 | 数据来源 |
| :-- | :-- | :-- |
| `sessionControllerProvider` | 会话（6.1 的五态，`Ready` / `PendingDeletion` 带 `Me`）、登录、登出、恢复会话；路由只读它（v1.28：原写的 `authControllerProvider`、`meProvider`、`sessionControllerProvider` 三个合成了这一个） | 登录 API + secure storage + `GET /me`（v1.10 起不含房间） |
| `roomsProvider` | 我的房间列表 | `GET /rooms/mine`（按 6.1 的时机刷新）+ WS 事件（F2 起） |
| `roomModeProvider` / `selectedRoomProvider` | `solo` / `inRoom`；小屋 Tab 当前显示哪一间（v1.10） | 由 `roomsProvider` 派生；选中项只存内存 |
| `roomLiveProvider(roomId)` | 房间成员、presence（v1.11 由 `roomControllerProvider` 改名；F2 只含这两项，F4 再加能量、已解锁装扮与每个成员的 `checkin_expires_at`，v1.13）；打卡庆祝与解锁这类一次性时刻不进状态，另走 coordinator 的 `celebrations(roomId)` 流（v1.18） | 快照 + WS 事件 reducer |
| `chatSyncProvider` | 消息入库、补消息（规则 10、11）；由 `PetBridgeApp` 保持存活，不看聊天页时也能更新未读（v1.14，取代 `chatControllerProvider(roomId)`） | coordinator 的 `message.*` 帧流与快照流 + REST |
| `chatSenderProvider` | outbox、发送、重试（第 12 章，v1.14） | drift + REST |
| `conversationListProvider(roomId)` / `conversationEntriesProvider(会话)` | 会话列表、某个会话的消息与未发出的气泡（v1.14） | drift |
| `codesProvider` | 背包验证码、生成验证码 | `GET /codes`、`POST /rooms/{id}/codes` + `code.invalidated` |
| `joinControllerProvider` | 验证码输入流程、冷却与限流倒计时（App 生命周期内保留，v1.10） | `POST /rooms/join` |
| `phrasesProvider` | 短语模板（带版本；v1.14 由 `phraseTemplatesProvider` 改名） | 随包兜底 + `GET /config/phrases` |
| `uiLocaleProvider` | 界面语言（母语读会话里的 `Me`，没有单独的 `nativeLangProvider`，v1.28） | prefs + `/me` |
| `wsClientProvider` / `realtimeCoordinatorProvider` | WebSocket 单例与实时编排（都在 `room/application/realtime_coordinator.dart`） | 完成 onboarding 后即连接（含 `solo`，用于接收“有人加入我的小屋”） |
| `checkinControllerProvider` | 打卡（F4a） | `POST /rooms/{id}/checkin` |
| `blocksProvider` | 屏蔽列表（F4b） | `/blocks` |
| `exportControllerProvider` | 数据导出（F5a） | `GET /me/export` |
| `deviceRegistrarProvider` / `pushStatusProvider` / `inAppBannerProvider` / `pushTapRouterProvider` | 设备登记、推送开关与权限、App 内横幅、推送与 Widget 点击跳转（F5a，15.1） | `PUT /devices/current` + FCM + 实时帧 |
| `widgetDriverProvider` / `widgetPrivacyProvider` | Widget 前台刷新、隐私模式（F5b，第 14 章） | `GET /widget/snapshot` + prefs |
| `analyticsProvider` / `analyticsEnabledProvider` | 埋点与“分享使用数据”开关（F6，19.1） | Firebase Analytics + prefs |
| `appVersionProvider` / `upgradeRequiredProvider` | 安装包版本、是否已要求强制更新（F6） | `package_info_plus`；REST 426 与 WS hello |

**事件 reducer 规则**（`reduceRoom`，`features/room/application/room_reducer.dart`，纯函数，必须有单元测试；v1.28：原写类名 `RoomEventReducer`）：

1. 收到 `room.snapshot`：用快照**整体替换**该房间状态（成员、座位、presence，以及 v1.13 的能量、装扮、打卡状态），并把 `last_seq` **设为**快照的 `seq`，不取较大值（Redis 重启后服务端 seq 会从头开始）（v1.4）。
2. 带 `seq` 的事件（目前是 `member.joined`、`member.left`）：`seq ≤ last_seq` 直接丢弃，否则应用并更新 `last_seq`。缺口小于 20 时先缓冲、短暂等待；超时仍有缺口，对该房间重新发 `room.sub` 拿新快照（v1.4：不再拉 `GET /rooms/{id}`）。
3. 不带 `seq` 的事件（`presence.update`、`pet.action`、`checkin.updated`、`decor.unlocked`、`room.kicked`、`code.invalidated`，以及服务端 Redis 故障时的 `member.*`）收到即应用，不改 `last_seq`（v1.4）。
4. 成员事件按 `user_id` **幂等**：`member.joined` 是“有则覆盖、无则加入”，`member.left` 是“有则删除、无则忽略”。快照与紧随其后的事件可能重复描述同一变化，必须幂等（v1.4）。
5. 收到 `resync`：对 `room_id` 指定的房间（缺省为全部已订阅房间）重新发 `room.sub`（v1.4）。
6. 不认识的事件类型**忽略而不是报错**，保证向前兼容。
7. ~~每次 `last_seq` 变化写入 prefs~~（v1.11 删除）：`last_seq` 只存内存。服务端 v1.4 起不使用客户端的 `last_seq`，每次订阅都给快照，写 prefs 没有用处。其余规则编号不变。
8. 收到 `room.kicked`（被房主移除、房间被解散，或自己在另一台设备上退出 `reason=left`）：取消该房间订阅，从 `roomsProvider` 移除，清除该房间的实时状态与本地聊天数据（消息、outbox、游标、未读，v1.14），并重新计算会话状态（可能退回 `solo`）；该事件不依赖 `seq`，收到即处理。`left` 不弹提示，其余只提示“你已离开该小屋”。
9. 收到 `error` 帧：按 `ref` 找到对应的客户端帧；`room.sub` 得到 `ROOM_NOT_FOUND` 时，按房间已不存在处理（同规则 8，但不提示）（v1.4）。
10. **消息事件与合并**（v1.9；v1.14 按 F3 设计重写）：`message.new`、`message.translated`、`message.polished` 都不带 seq，负载都是完整的 `MessageView`，由 coordinator 转发给 `ChatSync` 入库（只转发仍在房间列表里的房间）。合并是纯函数，必须有单元测试：
    - **按 `message.id` 插入或更新**，与到达顺序无关（`message.translated` 可能比 `message.new` 先到）；所有来源（REST 拉取、WS、发送响应）都走同一个合并。
    - **状态只前进**：`translation_status` 按 `pending < failed < done`，`polish_status` 按 `none < pending < done / fallback`。两个状态分别判断，较旧的一侧不覆盖较新的一侧（连同 `base_text` / `polished_text`）。
    - **自己的消息**：发送者本人的视图带 `client_msg_id`、`delivery` 为 null，用 `client_msg_id` 把 outbox 里的本地气泡换成服务端消息；别的设备发的直接插入。
    - **归属**：`scope = room` → 小屋通知；`scope = dm` → 与“不是我的那一方”的私聊。两者绝不进同一个列表。
    - **撤回**（v1.12）：`message.removed`（后端 TRD v1.14，不带 seq）负载只有 `room_id`、`message_id`，表示这条消息对自己已被审核隐藏；从列表和本地库删掉这张卡片，本地没有就忽略。之后同一 id 的 `message.new` / `message.translated` / `message.polished` 一般不会再来，万一迟到也不再插入（记住已删除的 id，App 生命周期内有效），拉取也不会再返回它。
11. **补消息**（v1.9；v1.14 重写）：原来只写“用本地最新消息 id 补”，有三个漏洞：补消息途中先来了实时消息，会让“最新 id”跳过中间那段；并发写入可能让较小的 id 晚出现；断线期间的译文更新和撤回不会作为新消息返回。现在的规则：
    - **游标**：每间房在 drift 存一个 `sync_cursor`。只有补消息的分页、或已补完之后的实时消息能推进它；连接断开或收到 `resync` 后、以及补消息进行中，实时消息只入库、不推进；App 启动后在第一次补完之前同样不推进。
    - **时机与请求**：每次收到该房间的 `room.snapshot`（包括断线重连、`resync`、seq 缺口引起的重新订阅）都补一次：`GET /rooms/{id}/messages?after=`，混合接口、不加筛选，`limit=100`，`has_more` 为 true 就继续。
    - **起点**取以下两者中较早的：`sync_cursor` 的时间往前 10 秒；最近 24 小时内仍未定的消息（翻译 `pending` / `failed`，或润色 `pending`）中最早的一条再往前 1 毫秒。起点是按 UUIDv7 时间位拼出的 id（随机位全 0），服务端只要求它是 UUID。
    - **对账**：一次补消息完整成功后，本地已有、落在该范围内、接口却没返回的他人消息，删掉（被撤回或被屏蔽）。范围的上界取“最后一页的最新 id”与“发出请求时本地最新 id”中较大的一个；补消息期间新到的 id 不参与；中途失败不删。
    - **一次提交**：所有分页先全部取回、放在内存里，再在**一个事务**里一次写入，对账与游标（含未读基线 `baseline`）也在同一事务里推进；只写一部分会留下没人补的空洞（游标与未定消息都已越过它）。本地没有、且本地历史在它前面可能有空洞的消息，它的旧 `message.translated` / `message.polished` 事件不入库，先放在内存里，等某一页或 `message.new` 带来这个 id 时合并进去。
    - **首次**（该房间没有游标）：取混合最新一页 100 条，游标与基线（`room_sync.baseline`，v1.22 起不再用于未读，仅保留字段）都设为最新一条；空列表则记“已同步、无消息”，之后的补消息从头取。若本地已有消息（实时到的或自己发的），继续往前翻页，直到翻到本地最旧的一条为止：往前翻页是从本地最旧一条开始的，不会看到它后面的空洞。
    - **打开会话**：拉该会话（`scope=room` 或 `peer_id`）最新一页 30 条入库，并按这一页覆盖的范围对账；每个会话记录“是否已到最早一条”。`sync_cursor` 之前的部分是连续的，之后可能因补消息失败而有空洞，所以该房间补消息还没完成时，打开会话先触发一次补消息，再允许往前翻。
    - **并发与失败**：同一房间同时只跑一个补消息；期间又收到快照，跑完再补一次。失败静默，等下一次快照，或打开会话时再试。
    - **信号**（v1.14，实现时定下）：coordinator 只向 `ChatSync` 与 `ChatSender` 提供一条 `ChatSignal` 流，按发生顺序有三种：`ChatFrame`（`message.*` 帧，只转发仍在房间列表里的房间）、`RoomSynced(roomId)`（该房间的快照到达；**只在 socket 为 ready 时才发**，旧连接留下的快照不算）、`RoomsStale(roomId)`（此后该房间的帧可能漏收，直到下一次 `RoomSynced`；`roomId` 为 `null` 表示全部房间）。socket 由 ready 变为非 ready、收到不带 `room_id` 的 `resync`，发 `RoomsStale(null)`；收到某房间的 `resync` 发该房间的 `RoomsStale`；`room.sub` 收到 `error{INTERNAL}` 发该房间的 `RoomsStale` 并 1 秒后重订（与 `RATE_LIMITED` 一样）。
12. **打卡事件**（v1.13）：`checkin.updated`、`decor.unlocked` 不带 seq，与打卡的 REST 响应一起，叠加到当前状态上：`energy_total` 取较大值，`next_threshold` 跟着较大的那份走；`checkin_expires_at` 按成员取较晚的；装扮按 `item_id` 取并集，不认识的 `item_id` 忽略（不绘制）。快照照旧整体替换，不走合并。`member.joined` 不带 `checkin_expires_at`（当作没打过，成员已在列表里时保留原值）。v1.18：合并时由 coordinator 判定庆祝：快照、自己的 `checkin.updated`（含另一台设备打的卡）都不产生庆祝；他人的 `checkin.updated` 产生“他人打卡”；装扮只有合并前本地集合里没有、且认识的那件才产生“解锁”，REST 响应与事件谁先到都只产生一次。

---

## 8. 网络层

### 8.1 拦截器链（按顺序）

v1.28 按实际改写，顺序见 `core/network/dio_client.dart`：

| 拦截器 | 职责 |
| :-- | :-- |
| `AppVersionInterceptor` | 每个请求带 `X-App-Version`（安装包版本）；任何响应是 HTTP 426 时打开强制更新页（v1.27） |
| `DeviceIdInterceptor` | 只在登录请求（`/auth/login/*`）上带 `X-Device-ID`（安装 ID），有安装 ID 时才挂（v1.25） |
| `AuthInterceptor` | 附加 access token；收到 401 时**单飞刷新**（`TokenRefresher`）：多个并发请求共享同一次 refresh，成功后重放。服务端拒绝刷新（400 / 401 / 403）时清空 token、结束会话（不算登出，不删本地库，见第 12 章，v1.14）并回到登录页；网络错误或 5xx 时保留 token，原请求以该失败（如 `NETWORK`）报错，之后再刷新（v1.8） |
| `ErrorMapInterceptor` | 把 `{error:{code}}` 映射为 `AppFailure(code, retryAfter?)`，UI 只认 `code` |
| `CrashReportInterceptor` | 把 5xx 与读不懂的错误报给 Crashlytics（带 `request_id`、`code`、`status`）；断网与 4xx 业务错误不报（v1.27） |
| `AccountStateInterceptor` | 收到 403 `ACCOUNT_PENDING_DELETION`（另一台设备申请了删号）时结束会话；错误照样交给调用方（v1.17） |
| `LogInterceptor`（dio 自带） | 只在 debug 构建挂；不记录请求体与响应体 |
| ~~`IdempotencyInterceptor`~~ | v1.14 取消：发消息的幂等以请求体里的 `client_msg_id` 为准（1–64 个字母、数字、`-`、`_`，v1.9），由发送方生成，重试沿用原值；服务端不读 `Idempotency-Key` 头 |
| ~~`RetryInterceptor`~~ | v1.14 取消：REST 层不自动重试，发消息的重试由 outbox 统一负责（第 12 章），两层重试会让失败计数失真 |

### 8.2 约定

- 超时：连接 5 秒、接收 10 秒。v1.9：润色改为异步（`POST /deliveries/{id}/polish` 立即返回 202，结果走 `message.polished`），不再需要单独放宽超时。
- 错误码映射到本地化文案：`err.CODE_INVALID`、`err.ROOM_FULL` 等，文案放 ARB，**不显示服务端 `message`**。503 `NOT_READY`（服务重启、登录提供方暂时不可达；v1.15：服务过载或处理超过 8 秒）显示 `err_NOT_READY`“服务暂时不可用，请稍后重试”（v1.8）。v1.9 新增：`QUOTA_EXCEEDED` 按 `details.reason` 分四条文案（`daily_quota` 今天的润色次数用完了，明天再来；`minute_limit` 太频繁，稍后再试；`global_budget` / `disabled` 润色暂时不可用）；`POLISH_NOT_READY`、`DELIVERY_NOT_FOUND` 一般不会出现，落到通用文案并刷新消息；`CONTENT_BLOCKED` 显示“消息未能送达”。v1.12（对齐后端 TRD v1.14）：`CONTENT_BLOCKED` 分两种，不说明原因：发消息时（不带 `details`）气泡标“消息未能送达”，**不提供重试**（同一条重发仍会被拦），也不自动重试；onboarding 时（`details.fields = ["nickname"]`）在昵称框下显示“这个昵称不能使用，请换一个”，停在昵称页。`BLOCK_LIMIT`（409，已屏蔽 500 人）显示“屏蔽人数已达上限，请先解除一些屏蔽”。举报超过每日次数返回 `RATE_LIMITED`，提示“今天的举报次数已用完，明天再试”。v1.14 新增（F3 聊天，对齐后端 TRD v1.16）：发消息的 `RATE_LIMITED` 分两种，`details.reason = notice_daily` 提示“今天在这间小屋的通知已经发满了，明天再来”，没有 `reason` 提示“发得太快了，稍后再试”；私聊的 `AGE_RESTRICTED` 用独立文案 `chat_dm_restricted`“未成年人与成年人之间不能私聊”，不沿用入房那条；`QUOTA_EXCEEDED` 的 `global_budget` 与 `disabled` 共用一条，`minute_limit` 提示“太频繁了，稍后再试”；`POLISH_NOT_READY`、`DELIVERY_NOT_FOUND` 用通用文案并重新拉该会话最新一页。实现上（`lib/config/error_codes.dart`）：`CONTENT_BLOCKED` 的 `details` 带 `fields` 且含 `nickname` → `onb_nickname_err_server`，不带 `fields`（发消息被拦）→ `chat_undelivered`，带 `fields` 但不含 `nickname` → 通用文案；`QUOTA_EXCEEDED` 按 `details.reason`：`daily_quota` → 明天再来，`minute_limit` → 稍后再试，`global_budget`、`disabled`、其他或缺失 → 润色暂时不可用。
- `request_id` 随错误上报到 Crashlytics（自定义键 `request_id`、`code`、`status`），便于和后端日志对上。只报 5xx 与读不懂的错误；断网（`NETWORK`）与 4xx 业务错误不报（v1.27，`CrashReportInterceptor`）。
- 每个 REST 请求带 `X-App-Version`（`AppVersionInterceptor`，放在拦截器最前面）；任何响应是 HTTP 426 时打开强制更新页（v1.27）。
- 契约生成：用 `swagger_parser` 从后端仓库的 `api/openapi.yaml` 生成 `lib/gen/`（`tool/gen_api.ps1`，即 `dart run swagger_parser` + `dart run build_runner build`）；没有 CI，改了契约后手动生成并提交（v1.28）。
- 可空枚举（v1.6）：openapi 3.0.3 里 `nullable: true` 的枚举字段必须把 `null` 写进 `enum` 列表（如 Profile 的 `native_lang`、`age_band`），否则生成的模型遇到 `null` 解析失败，未 onboarding 用户的 `/me` 会报错；`contract_decode_test` 覆盖这种情况。
- 可空对象（v1.14）：`MessageView.delivery` 在发送者视角是 `null`，仍留在 `required` 里（服务端始终输出该键，值可为 null）。写法是 `oneOf: [{$ref: DeliveryView}, {enum: [null]}]`（与可空枚举同理，把 `null` 写进 `enum`），不用 `allOf` + `nullable: true`：swagger_parser 2.2.0 对后者生成不可空字段，对前者生成 `@JsonKey(required: true) DeliveryView? delivery`。原计划的“把 `delivery` 移出 `required`、仍不行再升级 swagger_parser”试过，都没有用，swagger_parser 保持 2.2.0；`openapi.yaml` 的 `info.version` 为 0.7.0（写法见后端 TRD 第 8 章）；`contract_decode_test` 覆盖 null 与有值两种情况。
- 启用的拦截器见 8.1（v1.28 按实际改写；原写“只启用 Auth、ErrorMap、Log 三个”已过时）；`IdempotencyInterceptor` 与 `RetryInterceptor` 不加（v1.14，原因见 8.1）。

---

## 9. WebSocket 客户端

### 9.1 连接状态机

```
disconnected ─► connecting ─► connected ─(收到 hello)─► ready ─(room.sub 成功)─► subscribed
      ▲              │ 失败            │ 断开
      └──── 退避等待 ◄┴──────────────────┘
```

### 9.2 关键策略

| 项 | 策略 |
| :-- | :-- |
| 鉴权 | 升级请求头带 `Authorization: Bearer <access>`；token 即将过期（< 60 秒）先刷新再连；收到关闭码 **4401**（token 到期）先刷新 token 再立即重连，不走退避（v1.5） |
| 心跳 | 使用连接层 `pingInterval`（25 秒，与服务端 `hello` 下发值一致）；应用层不重复实现心跳 |
| 重连退避 | 1、2、4、8、16、30 秒，叠加 0–30% 抖动；连接稳定超过 60 秒后重置退避 |
| 前后台（v1.11） | 应用进入后台（`AppLifecycleState.paused`）**立即**断开（close 1000），让同屋的人马上看到自己的宠物睡着，对齐 PRD F3.2“离开 App 时立即睡着”（原写“后台 30 秒后断开”与 PRD 冲突，按 PRD）；下拉通知栏等引起的 `inactive` 不断开；回到前台（`resumed`）立即重连、清退避，并对所有房间重新 `room.sub`（不带 `last_seq`，服务端每次订阅都给快照） |
| `resync` | 对相应房间重新发 `room.sub`，用新快照覆盖本地状态（v1.4：不再拉 `GET /rooms/{id}`）；收到快照后补消息（v1.9；起点与对账见第 7 章规则 11，v1.14） |
| `server.restart` | 随机等待 1–10 秒再重连，避免服务重启时所有客户端同时涌入；升级返回 503 `NOT_READY` 时同样处理（v1.5） |
| 限流（v1.5） | 升级返回 429 `RATE_LIMITED` 时按 `Retry-After` 等待；`room.sub` 收到 `error{RATE_LIMITED}` 时 1 秒后再订阅；收到 `error{INTERNAL}`（服务端已取消该订阅）时同样 1 秒后重订，并先向聊天发 `RoomsStale`（v1.14）；缺口或 `resync` 引起的重新订阅要合并，同一房间 1 秒内不重复发 |
| 协议版本 | `hello.proto` 高于客户端支持的主版本，或 `hello.min_app_version` 高于当前 App 版本，或 REST 返回 HTTP 426 `UPGRADE_REQUIRED` → 停止重连并弹出强制更新页（接口约定见后端 TRD 第 8、9 章）。F2 只解析这两个值、不兼容时停止重连并记日志；强制更新页放到 F6（v1.11）。v1.27：只有这两种 WS 情况与 REST 426 打开强制更新页（`upgradeRequiredProvider`，打开后到进程结束都不撤销）；升级 403、关闭码 4001 / 4403 不打开。版本取自安装包（`package_info_plus`），不再用编译期 `APP_VERSION` |
| 不重连的情形（v1.11） | 关闭码 **4001**（被同账号更新的连接替换）不重连；升级返回 **403 `ONBOARDING_REQUIRED`** 不重连。v1.12：关闭码 **4403**（账号已被封禁或删除，服务端在 ping 时检查）不重连，清空 token、回到登录页并提示“账号已停用”，与 REST 返回 403 `ACCOUNT_DISABLED` 的处理相同。其余关闭码按上表退避重连 |
| 发送 | 仅 `pet.tap` 等轻量事件走 WS；消息发送与润色走 REST，保证幂等与可重试 |
| 状态指示 | 断线超过 3 秒才显示“正在重连”提示，避免闪烁 |
| 服务器时钟（v1.18） | 每次 `hello` 记下 `server_time − 本地时间` 作为偏移，只存内存，没收到 `hello` 时为 0；判断打卡是否已过期（`checkin_expires_at`）一律用“本地时间 + 偏移” |

### 9.3 与 UI 的关系

`WsClient` 只暴露两个流：`connectionState` 与 `events`。**页面不接触 WS**，只观察 provider。房间页销毁时不关闭连接（连接是会话级的），只取消对应房间的订阅。

---

## 10. 小屋渲染与宠物动画

### 10.1 场景结构

```
RoomScene（固定比例容器，RepaintBoundary）
├── 背景层：墙、窗、置物架、木地板、地毯（`CustomPainter` 绘制，v1.11；原写房间底图 WebP）
├── 装扮层：已解锁装扮（按 item_id 在预设锚点用 `CustomPainter` 绘制，v1.13）
├── 宠物层：最多 5 个座位锚点（seat_no 1–5 → 固定坐标）
│     └── PetView(pet_type, pose) + 名牌（👑 + 昵称；国旗角标延后，见 11.4）
└── 特效层：打招呼、打卡完成、装扮解锁的一次性动画
```

- 座位坐标用**相对比例**定义，适配不同屏幕宽高比；座位 1（房主）在中间偏前。
- 点击宠物：本地**立即播放**互动动画（乐观；自己的宠物也播放，但只在本地、不发 `pet.tap`），同时通过 WS 发送 `pet.tap{room_id, target_user_id}`；收到他人的 `pet.action` 时在 `target_user_id` 的座位播放（服务端不会把 `pet.action` 发回给发起者）。
- 在线状态（v1.4）：成员 `presence` 为 `offline` 时 `PetView` 的 `pose=sleep`（睡觉），`online` 时回到 `idle`（v1.11：`mood` 数值改为 `pose`）；收到 `presence.update` 立即切换，所以用户回到 App 时同屋的人马上看到他的宠物醒来。

### 10.2 宠物绘制统一接口（解耦美术与代码，v1.11 由 Rive 改为代码绘制）

团队暂无美术，16 只宠物全部用代码画，调用方只认 `PetView`，将来换成正式美术时不改调用方：

| 项 | 约定 |
| :-- | :-- |
| 组件 | `PetView(petType, pose, size)`：`pose` 可选，默认 `idle`；内部持有 `AnimationController`；F0 揭晓页、F1 分享海报的调用不用改（海报里只画静态，不播放动画） |
| 绘制 | 一个 `PetPainter`（`CustomPainter`）按 `PetSpec` 画，画布 200×200 逻辑坐标。`PetSpec` 含：身体族（`mammal` / `bird` / `fish`）、主色、浅色、深色、耳朵、尾巴、脸部花纹、头顶配件；16 只各一份 |
| 画风 | 圆滚滚 Q 版，同一套身体比例，靠颜色 / 耳朵 / 尾巴 / 花纹区分，**无描边** |
| 姿态 | MVP 三种：`idle`（轻微呼吸，睁眼）、`sleep`（闭眼、慢呼吸、头顶飘 z、略降饱和度）、`cute`（大眼、跳一下并歪头、冒爱心，约 1.2 秒后回到当前状态；同一只宠物动画进行中再触发则从头重播）。第二版加入 `eat`、`wash`（养成，见 PRD v1.9）；F2 不画 |
| 专属动作 | MBTI 专属打招呼（`greet`）与递送、打卡庆祝动画随后续功能（F3、F4）再加；F2 的轻触反应统一为 `cute` |
| 替换 | 正式美术到位后替换 `PetView` 内部实现（可改回 Rive 或位图），`PetView` 的参数不变 |

**加载策略**：没有外部资源，不需要加载与释放。

**性能预算**：同屏动画不超过 5 个；每只宠物外层一个 `RepaintBoundary`；应用进入后台或页面不可见时用 `TickerMode` 关闭动画；中低端 Android 真机（如骁龙 6 系列）保持 60fps，整体内存低于 250MB。

### 10.3 美术资源规范（正式美术到位前先定）

- 16 只宠物 × 3 个姿态（待机 / 睡觉 / 卖萌；第二版再加吃 / 洗）。正式美术到位前全程代码绘制；到位后沿用 `PetView` 接口替换。
- 桌面 Widget 用静态图（v1.26：每只 × 睁眼 / 闭眼两种，加一套未知类型用的默认外观和一张地毯，见第 14 章）：Widget 不能跑 Flutter 动画；由 `PetPainter` 离屏渲染导出（`tool/export_widget_art_test.dart`），正式美术到位后重新导出。
- 装扮 12 件，由代码绘制（v1.13，原写 WebP），与背景用同一套设计画布与锚点；解锁前的剪影由同一套绘制填单色得到。目录与建议位置见 11.5。
- 资源体积：宠物由代码绘制，**不占资源体积**（原预算“单个 `.riv` 小于 200KB、总资源 3MB”改为只含 Widget 静态图，总计仍控制在 3MB 以内，v1.13 起装扮也不占）。

---

## 11. 核心页面设计要点

### 11.0 界面总览与线框大纲

以下为各核心页面的**低保真线框大纲**，只定义信息层级与主要交互，不规定视觉细节；视觉稿出来后以设计稿为准，线框仅用于对齐功能范围与组件拆分。竖屏手机，宽度按相对比例适配。

**页面导航关系**

```mermaid
flowchart LR
    Splash["启动页 /splash"] --> Login["登录 /login"]
    Login --> OnbLang["语言 /onboarding/lang"]
    OnbLang --> OnbMbti["MBTI /onboarding/mbti"]
    OnbMbti -->|"我不确定"| OnbQuiz["极简测试 /onboarding/quiz"]
    OnbQuiz --> OnbMbti
    OnbMbti --> Reveal["宠物揭晓 /onboarding/reveal"]
    Reveal --> Profile["昵称与年龄 /onboarding/profile"]
    Profile --> Home["首页 /home"]
    Splash -->|"已登录且已 onboarding"| Home

    subgraph Tabs["底部 Tab（/home）"]
        TabRoom["小屋"]
        TabChat["聊天 /home/chat（会话列表）"]
        TabCodes["背包 /home/bag"]
        TabMe["我的 /settings"]
    end
    Home --> Tabs
    TabRoom --> Room["小屋页 /room/:id"]
    TabChat --> Notice["小屋通知 /room/:id/notice"]
    TabChat --> Dm["私聊 /room/:id/dm/:userId"]
    Room --> Manage["房主管理 /room/:id/manage"]
    Room --> Report["举报 /report"]
    TabRoom --> Join["输入验证码 /join"]
    TabCodes --> Share["分享海报 /share/:code"]
    TabCodes --> Join
    TabMe --> Settings["设置 / 隐私 / 删除账号"]
```

**① 登录页**

```
┌──────────────────────────┐
│                          │
│        [ Logo / 宠物 ]    │
│        PetBridge         │
│     一句话产品定位文案      │
│                          │
│  [  Sign in with Apple ] │
│  [  Sign in with Google ]│
│                          │
│  《用户协议》《隐私政策》   │
└──────────────────────────┘
```

**② Onboarding（5 步，顶部进度条 + 返回）**

```
语言            MBTI               极简测试(4题)        宠物揭晓             昵称与年龄
┌────────┐   ┌────────────┐    ┌────────────┐    ┌────────────┐    ┌────────────┐
│ ○ 日本語 │   │ 16 型网格   │    │ 第 2 / 4 题 │    │  出生动画    │    │ 昵称 [____] │
│ ○ 한국어 │   │ [INTJ][INTP]│    │ 题干        │    │  [ 宠物 ]   │    │ 年龄区间    │
│ ● 繁中   │   │ [ENTJ]...  │    │ ( ) 选项 A  │    │  性格介绍    │    │ ( )13–17    │
│ ○ 简中   │   │ 或四维滑块  │    │ ( ) 选项 B  │    │             │    │ ( )18+      │
│ ○ English│   │ 我不确定 →  │    │             │    │ [ 继续 ]    │    │ [ 完成 ]    │
│ [ 继续 ] │   └────────────┘    └────────────┘    └────────────┘    └────────────┘
└────────┘
```

**③ 首页：底部 Tab 容器**

```
┌──────────────────────────┐
│ 状态栏 / 标题              │
├──────────────────────────┤
│                          │
│     当前 Tab 内容          │
│  小屋（solo 时：单只宠物    │
│  + “输入验证码解锁小屋”）   │
│                          │
├──────────────────────────┤
│ 小屋   聊天   背包   我的  │
└──────────────────────────┘
```

**④ 小屋 Tab 与聊天 Tab（核心页面；v1.3 起场景与聊天分为两个 Tab，顶部的房间切换两边共用；v1.14 聊天 Tab 改为会话列表）**

```
小屋 Tab                              聊天 Tab（/home/chat，会话列表）
┌──────────────────────────┐        ┌──────────────────────────┐
│ ← 小屋名/房间切换   ⋯ 设置  │        │ 我的小屋 ▾             • │
├──────────────────────────┤        ├──────────────────────────┤
│  ┌────────────────────┐  │        │ [公告] 小屋通知      (2) │
│  │ 背景 + 装扮层        │  │        │   Yuki：这周末一起上线吧 │
│  │  [宠物2]  [宠物1房主] │  │        │ [宠物] Yuki  09:10   (1) │
│  │  [宠物3]  [宠物4]    │  │        │   明天一起打卡吗？       │
│  └────────────────────┘  │        │ [宠物] Minjun            │
│  能量条 ▓▓▓▓░░   [打卡]   │        │   还没有消息             │
├──────────────────────────┤        ├──────────────────────────┤
│ 小屋   聊天   背包   我的  │        │ 小屋   聊天③  背包   我的│
└──────────────────────────┘        └──────────────────────────┘
⋯：房主 → 管理；成员 → 退出小屋        solo 且选中自己的小屋时显示“邀请朋友后就能在这里聊天”
```

会话列表点进去是两个全屏详情页（不带底部导航，v1.14）：

```
私聊 /room/:id/dm/:userId             小屋通知 /room/:id/notice
┌──────────────────────────┐        ┌──────────────────────────┐
│ ← Yuki                   │        │ ← 小屋通知               │
├──────────────────────────┤        ├──────────────────────────┤
│ ┌ 信使卡片 ──────────┐   │        │ ┌ 公告卡片 ────────────┐ │
│ │ [宠物] Yuki  09:10 │   │        │ │ [宠物] Yuki  09:10   │ │
│ │ 译文               │   │        │ │ 译文                 │ │
│ │ 润色 | 译文 | 原文 │   │        │ │ 译文 | 原文          │ │
│ │ [让 AI 润色]       │   │        │ └──────────────────────┘ │
│ └────────────────────┘   │        │ ┌ 公告卡片 ────────────┐ │
│         ┌ 自己的气泡 ──┐ │        │ │ [宠物] 我  09:12     │ │
│         │ 原文         │ │        │ │ 原文                 │ │
│         │ 发送中       │ │        │ │ 发送失败，点按重试   │ │
│         └──────────────┘ │        │ └──────────────────────┘ │
├──────────────────────────┤        ├──────────────────────────┤
│ 常用短语： 早安 晚安 …   │        │ 常用短语： 早安 晚安 …   │
│ [润色○][对Yuki说…] [发送]│        │ [润色○][发通知…]   [发送]│
└──────────────────────────┘        └──────────────────────────┘
左右排列，只有双方看得到              整宽公告卡片，全屋看得到，没有左右气泡和回复
```

**⑤ 验证码输入页**

```
输入态                                成功态（同一页，v1.10）
┌──────────────────────────┐        ┌──────────────────────────┐
│ ←  输入验证码              │        │       欢迎入住！           │
│                          │        │  你加入了 {房主昵称}的小屋   │
│     [ XXXX - XXXX ]      │        │  ┌ 礼盒 ─────────────┐   │  有奖励码时才显示
│     [ 粘贴 ]              │        │  │ 你获得了 1 个新验证码 │   │
│     （错误/冷却倒计时文案）   │        │  │    YYYY-YYYY       │   │
│                          │        │  └────────────────────┘   │
│     [   加入小屋   ]       │        │  [ 去分享 ]  [ 去小屋看看 ] │
└──────────────────────────┘        └──────────────────────────┘
自动大写、去空格与连字符；不自动读取剪贴板；格式不合法时按钮不可点
```

**⑥ 背包与分享海报**

```
背包（/home/bag）                     分享海报（离屏 1080×1440 导出）
┌──────────────────────────┐    ┌──────────────────────┐
│ 背包            输入验证码  │    │      [ 宠物形象 ]      │
│ ┌──────────────────────┐ │    │   XXXX-XXXX           │
│ │ XXXX-XXXX  未使用      │ │    │   小屋 2 / 5 人        │
│ │ 小屋 2/5  还剩 6 天 [分享]│ │    │   [ 邀请二维码 ]       │
│ ├──────────────────────┤ │    └──────────────────────┘
│ │ YYYY-YYYY  已使用      │ │    [ 保存到相册 ] [ 系统分享 ]
│ └──────────────────────┘ │
│ [ 生成验证码 ]（房主，未满）  │
│ 今天还可以生成 2 次          │
└──────────────────────────┘
```

**⑦ 房主管理页（`/room/:id/manage`，仅自己的小屋）**

```
┌──────────────────────────┐
│ ←  管理小屋                │
│ 成员                       │
│  🐱 昵称A       [移除]     │  → 二次确认弹窗
│  🐶 昵称B       [移除]     │
│ ─────────────────────── │
│ [ 解散小屋 ]（红色，二次确认）│
└──────────────────────────┘
```

**⑧ 我的（个人资料）与设置**（v1.25）

```
我的                         ⚙ → 设置
┌──────────────────────────┐   ┌──────────────────────────┐
│ ┌──────────────────────┐ │   │ 语言：界面语言             │
│ │      宠物（80）        │ │   │ 通知：推送通知 [开关]       │
│ │        昵称            │ │   │ 安全与隐私：屏蔽列表        │
│ │  [MBTI] [宠物名]       │ │   │   隐私政策 · 用户协议       │
│ │  性格介绍（3 行，点开） │ │   │   导出我的数据             │
│ └──────────────────────┘ │   │ 账号：退出登录 / 删除账号    │
│ 资料：母语 › / 年龄段 / 时区│   │ 通知：Widget 隐私模式 [开关] │
└──────────────────────────┘   └──────────────────────────┘
```

**通用状态页（所有页面复用 `shared/widgets`）**：加载骨架屏、空态、断线“正在重连”顶部条（断线超过 3 秒才显示）、强制更新全屏页（`UPGRADE_REQUIRED`）、通用错误页（带重试）。

### 11.1 Onboarding

1. 语言：默认取系统语言，五选一，选中即切换界面语言并保存在本地。界面语言与“母语（翻译目标语言）”默认相同，设置里可分开【假设】。界面语言取值顺序（v1.6）：本地保存的选择 → `/me` 的 `native_lang` → 系统语言；退出登录清除本地选择，再次登录按 `native_lang` 恢复。
   进度条（v1.6）：共 5 步，语言 1、MBTI 2、测试与结果 3、揭晓 4、昵称与年龄 5；直接选 MBTI 时跳过第 3 步。
2. MBTI：16 型网格直选（F0 先不做四维滑块）；底部“我不确定”进入测试。
3. 极简测试：**4 题（每个 MBTI 维度 1 题，每题二选一）**，PRD v1.4 已同步；客户端本地计分，只提交结果。结果页显示 4 个字母，每个维度可点击翻转后再确认（PRD F1.3“可手动二次确认”），确认后回到 MBTI 页并选中结果。题目（v1.3 定稿，文案进 ARB）：

   | 维度 | 题目 | A | B |
   | :-- | :-- | :-- | :-- |
   | E / I | 忙了一周，周末你更想… | 约朋友出去热闹一下（E） | 自己待着充电（I） |
   | S / N | 朋友跟你讲一部新电影，你更想知道… | 讲了什么、谁演的（S） | 它想表达什么（N） |
   | T / F | 朋友做了个不太好的决定来问你，你会… | 直接分析哪里有问题（T） | 先照顾他的感受（F） |
   | J / P | 出去旅行，你通常… | 提前排好行程（J） | 到了再看心情（P） |

4. 宠物揭晓：出生动画 + 该宠物的性格介绍（五语种文案，16 × 5 共 80 条，进 ARB）。揭晓在提交之前，宠物由客户端按 MBTI 本地查 `pet_type`（与后端 `internal/service/pet.go` 映射一致，单测核对 16 个 slug 与 openapi 枚举相同）；资源按 `pet_type` 命名。F0 用占位宠物。
5. 昵称与年龄：昵称去首尾空格后 1–20 字、无控制字符（敏感词由服务端判定：被拦返回 422 `CONTENT_BLOCKED`、`details.fields = ["nickname"]`，文案见 8.2，v1.12）；年龄三选一：未满 13 岁 / 13–17 岁 / 18 岁以上。选“未满 13 岁”进入 `/onboarding/too-young` 说明页，只提供“退出登录”，不提交；13–17 岁给出提示（私聊关闭等限制）。提交的 `tz` 取设备 IANA 时区；设备返回的不是 IANA 名（不含 `/`，如模拟器的 `GMT`）时提交 `UTC`（v1.6）。
6. 完成后调用 `POST /me/onboarding`（幂等，失败可原样重试）。
7. **权限不在首启就弹**：推送权限延迟到“首次加入小屋或首次分享验证码”之后，用一个应用内说明弹窗做预授权。

### 11.2 验证码输入页

- 8 位输入，自动转大写、去空格与连字符，展示为 `XXXX-XXXX`；格式不合法时按钮不可点（只做格式预校验，字符集 32 个）。
- 提供明确的\*\*“粘贴”按钮\*\*，不在页面打开时自动读取剪贴板（iOS 会弹粘贴提示，体验差且易引起审核疑问）。
- 粘贴的内容若是分享链接（含 `/j/{code}`），取出链接里的码再规范化（v1.10）。
- 结果处理：成功 → 同一页切到成功态，入房动画 + 奖励验证码揭晓（礼盒动效）+ 引导分享；`rewards` 为空（例如同一房间的奖励已领过）时不显示礼盒；成功后刷新 `roomsProvider` 与 `codesProvider`。`ROOM_FULL`、`CODE_INVALID`、`ALREADY_MEMBER`（v1.10：附“去小屋看看”，按 `details.room_id` 选中该房间）、`AGE_RESTRICTED`、`ROOM_LIMIT`（已在 2 间房内，提示先退出已加入的小屋）各有独立文案；`CODE_COOLDOWN` 按 `details.retry_after_seconds` 显示倒计时并禁用输入；`RATE_LIMITED` 按 `Retry-After` 响应头同样处理（v1.10，网络层把它写进 `details.retry_after_seconds`）。
- 冷却与限流的倒计时在 App 生命周期内保留，离开页面再回来仍然有效；已输入的内容在离开页面时清空（v1.10）。
- 失败不清空已输入内容，便于用户修改。

### 11.3 背包与分享海报

- 背包列表：验证码、状态（未使用 / 已使用 / 已过期 / 已作废——满员与房主解散都会作废，对应后端 `void`）、绑定小屋的当前人数（PRD F2.4）、剩余有效期（≥1 天显示天数，不足 1 天显示小时，不足 1 小时显示“即将过期”，v1.10）；未使用的显示“分享”。右上角提供“输入验证码”入口（v1.10）。
- 生成验证码（PRD F2.9，v1.10）：按钮下方显示“今天还可以生成 N 次”，取自 `GET /rooms/mine` 中自己小屋的 `regen_remaining_today`；为 0 或小屋满员时置灰。其余拒绝原因（`enough_unused`、`lifetime_limit`）前端无法提前知道，按 11.6 中 `CODE_ISSUE_LIMIT` 的规则提示。
- 海报：离屏构建 1080×1440 的 Widget，`RepaintBoundary.toImage` 导出 PNG，含宠物形象、验证码、房间人数进度、二维码（`https://<域名>/j/{code}`）；字体使用系统字体，确保导出前已完成布局。海报数据可从 `GET /codes/{code}/share-card` 一次取得（v1.16，后端 TRD 第 8 章：码、状态、自己的宠物、人数与容量、在席成员的宠物，不含昵称）；码已失效时显示“这张码已失效”而不是海报。v1.21（F4b 实现）：海报只用 share-card 的数据画；自己的宠物放大到约 130，下面一排 `capacity − 1` 个位置：先放其他成员的宠物（`member_pets` 去掉一个与自己相同的类型，不认识的类型画成虚线框），其余画虚线空位框；下面一行小字（有其他成员时“已经住进来的小伙伴”，没有时“还空着 n 个位置”）；人数改为“{count}/{capacity} · 还差 n 个位置”。`status` 不是 `unused` 或 404 `CODE_NOT_FOUND` 都显示“这张码已失效”。
- 保存（PRD F2.5，v1.10）：用 `gal` 写入系统相册；Android 10 及以上不需要权限，Android 8–9 需要 `WRITE_EXTERNAL_STORAGE`（`maxSdkVersion="28"`），用户拒绝时提示需要相册权限。
- 分享：调用系统分享面板（`share_plus`），同时附带文本与链接；**不接入 X / Instagram / 小红书各自的 SDK**【假设】，系统面板已覆盖，省去大量适配与审核成本。

### 11.4 小屋与聊天

- 场景在“小屋”Tab，聊天在“聊天”Tab（v1.3 起分开，原“上半场景、下半聊天”作废）；两个 Tab 共用顶部的房间切换，切到哪间房两边一起变。
- **F1 的小屋 Tab 先用成员列表占位**（v1.10）：`solo` 时显示自己的宠物与“输入验证码”入口；`inRoom` 时显示房间成员（`PetView` 小图、昵称、房主标签，按 `seat_no` 排列）与剩余空位，自己的小屋未满时有“邀请朋友”入口跳到背包；在两间房里时顶部可切换。接口没有房间名，标题为“我的小屋”或“{房主昵称}的小屋”（昵称为空时“朋友的小屋”）。F2 把列表换成场景并加入管理 / 退出入口（v1.11 细化见下）。
- **F2 的小屋场景**（v1.11，详细设计见 `docs/superpowers/specs/2026-11-23-f2-realtime-room-design.md`）：
  - **场景**：占小屋 Tab 除底栏外的全部区域，暖色木屋（墙、窗、置物架、木地板、地毯）；5 个座位用相对比例定位（脚底中心）：1 号（房主）(50%, 88%) 宽 32%，2 / 3 号 (21%, 79%) / (79%, 79%) 宽 28%，4 / 5 号 (33%, 65%) / (67%, 65%) 宽 24%（后排略小）。场景没有列表，去掉下拉刷新；F1 的“回到前台刷新 `roomsProvider`”保留。
  - **名牌**：宠物下方白色胶囊，房主前缀 👑 + 昵称（昵称为空用宠物名）；离线时略淡。**名牌的母语国旗标识（PRD F3.4）延后：F2 不显示，PRD 条文不变**。
  - **空位**：虚线软垫；自己的小屋的空位显示“＋ 邀请”，点了去背包；他人小屋的空位只有软垫。
  - **顶部**：左侧房间切换胶囊（如“我的小屋 ▾ 4/5”，两间房时可点切换）；右侧 `⋯` 菜单：自己的小屋 → “管理小屋”，他人小屋 → “退出小屋”。
  - **solo 卡片**：自己的小屋只有自己、且不在他人小屋时，场景下方显示卡片“小屋里只有你一个人”，按钮“输入验证码”“邀请朋友”。
  - **轻触**：点他人宠物 → 本地立即 `cute` 并发 `pet.tap`；点自己的宠物 → 只在本地 `cute`；离线（睡觉）的宠物也能点，点完回到睡觉。同一目标 500ms 内、整条连接每秒最多发 2 次 `pet.tap`，超出只在本地播放。
  - **长按**：自己的小屋里长按他人宠物 → 底部弹层“移除出小屋”（见 11.6；v1.21 起改为举报与屏蔽，移除只在管理页）；长按自己，或在他人小屋长按别人，F2 不弹菜单（举报屏蔽放 F4）。
  - **重连提示**：连接非 `ready` 持续 3 秒以上显示“正在重连…”，回到 `ready` 立即隐藏；切后台期间不算。
  - **快照前**：快照到达前用 `roomsProvider` 里的成员，presence 视为未知、画 `idle`，避免一进来全员“睡着再醒”。
- **聊天**（v1.14 按 F3 设计重写，详细设计见 `docs/superpowers/specs/2026-11-25-f3-chat-design.md`；分 F3a、F3b 两段，见第 20 章）。MVP 没有群聊（第二版），只有两种会话：
  - **私聊**：每个同屋成员一个单独会话，只有双方看得到。会话属于某间小屋，和同一个人同屋两间时是两个独立会话。
  - **小屋通知**：全屋消息（`scope=room`）的公告板，成员都能发，没有回复；每人每间小屋每天 10 条，文本与短语都算，超出由服务端拒绝（后端 TRD 7.4）。
- **会话列表**（聊天 Tab，v1.14）：
  - 顶部沿用小屋切换，与小屋 Tab 共用选中的小屋；另一间小屋有未读时显示圆点（F3b）。
  - 小屋通知置顶；下面是当前在席的其他成员，有消息的按最后一条时间倒序，没消息的按座位号排在后面。宠物离线时用 `sleep` 姿态；昵称为空用宠物名。
  - 预览只有一行：自己发的显示“我：原文”，别人发的显示译文，没译好显示原文；小屋通知带发送者昵称。
  - 未成年人只有“小屋通知”一行，没有私聊入口。判断条件为 `ageBand != '18_plus'`，为空或未知值也没有私聊，进私聊路由退回 `/home/chat`。
  - `solo` 且选中的是自己的小屋：显示“邀请朋友后就能在这里聊天”与“邀请朋友”“输入验证码”按钮；小屋通知里有历史时仍可进入查看。只有自己时不能发通知，输入栏置灰并说明。
  - 房间列表加载中 / 失败：与小屋 Tab 相同的加载与重试。不显示在线圆点、已读与“正在输入”。
- **详情页**（v1.14）：私聊页左右排列，对方是信使卡片，自己是右侧气泡，标题为对方昵称；小屋通知页是公告板，所有人都是整宽卡片，自己的标“我”。
  - 旧在上、新在下，打开时停在最新；按天插入日期分隔，每条显示时分（本地时区）。
  - 滚到顶拉该会话更早的一页：`before=<该会话本地最旧 id>` 加 `scope=room` 或 `peer_id`，每页 30 条，到头为止；服务端返回的 `items` 一律从旧到新。
  - 新消息到达：停在底部时自动滚动；正在看上面时显示“有新消息”按钮，不抢滚动位置。
  - 对方离开小屋：私聊行从列表消失；若正停在私聊页，显示“TA 已离开这间小屋”，停用输入，历史可看，对方重新加入后恢复。只有房间视图已加载、且成员里没有对方时才停用输入（房间还没加载时不当作对方已离开）。
  - 停在详情页时自己被移出 / 小屋被解散：`HomeShell` 订阅 `room.kicked` 的通知，当前路径在 `/room/<该房间>/` 之下就 `router.go` 到 `/home/chat`，关掉该房间的所有页面，并弹**一条** SnackBar“你已离开该小屋”（见 11.6；自己在本机退出不提示）；`ChatRouteGuard` 发现房间不在列表里时也退回 `/home/chat`（兜底）。
- **输入栏**：母语输入，去首尾空白后 1–500 字，按 Unicode 字符计（Dart `runes`，与服务端一致），超出不能发送并显示超出字数；发送只靠按钮，回车换行；发送后清空；草稿按会话保存在内存里，离开页面不丢，离开该小屋（房间不在列表里）或换用户时清掉，杀进程不保留。
  - **常用短语**（F3b）：输入框上方横向 8 个，显示我的母语文字（缺则英文），点一下立即发送 `phrase_id`，不经 AI、不审核，500 毫秒内的第二次点击忽略；小屋通知页同样可用，计入每天 10 条。数据先用已缓存的，没有就用随包 `assets/phrases/phrases.json`，再用 `GET /config/phrases?v=` 更新：每个用户每次运行只取一次；304 按 `status == 304` 处理（生成的客户端把它当错误抛出），保留现有的一本，任何失败也保留现有的。随包文件是后端 `internal/service/phrases.go` 的手工拷贝（现为 version 2），后端改短语时两边必须同步。
  - **“AI 润色”开关**（F3b）：默认关，只影响文本，离开页面恢复为关。
- **发送**：点发送即写 outbox 并以“发送中”上屏，结果处理、重试与补发见第 12 章。打开了“AI 润色”开关、但响应里 `polish_requested=false` 时，轻提示“今天的润色次数用完了”，消息照常发出（v1.9）。
- 私聊（v1.9）：只能发给同一小屋的其他在席成员，双方都必须成年；服务端对未成年人私聊返回 `AGE_RESTRICTED`，文案用 `chat_dm_restricted`（8.2）。
- **信使卡片**（`CourierCard`）：
  - 头部为发送者的宠物（`PetView`）、名字与时间；名字取**该成员当前的显示名**（仍在房间里时），其次是消息自带的昵称，再其次宠物名，最后是通用词，所以改过昵称的成员显示新名字（v1.14）；创建时间在最近 15 秒内的卡片播放一次约 400ms 的递送动画，更早的（历史、补回的）不播放，系统开启“减少动态效果”时不播放（v1.14）；
  - 正文默认显示（v1.14）：`polish_status=done` → 润色译文；否则 `translation_status=done` → 基础译文；否则原文。有润色时可在润色 / 译文 / 原文间切换，只有译文时在译文 / 原文间切换；源语言等于目标语言或译文与原文相同时：有润色就在润色 / 原文间切换（默认显示润色），没有润色就只显示原文、不显示切换；短语消息不显示切换。v1.24：原文的语言（`src_lang`，后端按文字识别）不等于自己的母语（delivery 的 `target_lang`）时，“原文”一栏写成“原文 · {语言名}”，语言名用界面语言写（ARB `lang_name_*`），放不下时省略号截断；没有切换按钮的卡片和自己发的消息不加。v1.23：润色译文与当前对照的文字（有翻译时是基础译文，没有翻译时是原文）完全相同时，当作没有润色：不显示“润色”一栏，默认显示也不选它（极短文本服务端直接把基础译文当润色结果，后端 TRD 10.3.1）。切换完全在本地、不保存；
  - “让 AI 润色”按钮（F3b）只在 `kind=text`、`translation_status=done`、`polish_status=none`、且基础译文不是极短文本时显示（v1.23：极短文本的判定与后端 TRD 10.3.1 相同，去掉标点、符号与 emoji 后，含汉字、假名或韩文的不超过 3 个字，否则不超过 2 个词；这类文本服务端不调用模型，点了也不会变，代码 `tooShortToPolish` 须与后端 `llm.TooShortToPolish` 同步）；点击后立即显示加载并禁止连点，调用 `POST /deliveries/{id}/polish`，立即返回 202，返回后以服务端视图为准（v1.14；一般为加载态 `polish_status=pending`），结果由 `message.polished` 事件更新（v1.9）。失败时按钮恢复，文案见 8.2（v1.14）。发送方打开了润色开关的消息，卡片一到就是 `pending`，不显示按钮；
  - `message.polished` 的 `polish_status` 为 `fallback` 时（v1.7），润色结果没通过服务端校验：保持显示基础译文，润色一栏标“未润色”，不再显示“让 AI 润色”按钮（同一条再点大概率还是同样结果）；
  - 卡片状态（v1.9）：`translation_status=pending` 显示原文 + 译文骨架屏（“翻译中”）；`failed` 显示原文 + “暂无法翻译”标记，**没有重试按钮**，服务端会在 24 小时内自动重试，成功后以 `message.translated` 自动换成译文；`done` 显示基础译文。同语言与短语消息到达时就是 `done`。
- **未读**（v1.14）：每个会话存 `last_read_id`，未读 = 他人发来（自己的不计）、id 同时大于以下三者的消息数，最多显示 99+：该会话的 `last_read_id`、自己在该会话里最新一条消息、7 天前（v1.22）。所以登出期间、换机或重装前收到而自己还没回的消息也算未读；自己回过话的旧消息不算，7 天前的不算。私聊只计**当前在席成员**的会话（已离开成员的私聊不进合计），小屋通知照常计，未成年人没有私聊未读。已读只在三个条件同时满足时记：App 在前台（resumed）、该页面在路由栈顶、用户在列表底部；用户往上翻看、出现“有新消息”按钮时不标已读，滚回底部后才标，切后台不算。显示在会话行、底部“聊天”图标（两间小屋合计）、小屋切换上的圆点（另一间有未读）。只存本机，不同步到其他设备。
- 长按宠物或消息：举报 / 屏蔽（F4；F2 的长按行为见上文场景一节）。
- **屏蔽与举报的接口约定**（v1.12，对齐后端 TRD v1.14 的 7.9；F4 实现）：
  - 屏蔽：`POST /blocks {user_id}` 返回 204，已屏蔽也是 204；`DELETE /blocks/{user_id}` 返回 204；`GET /blocks` 返回 `{ items: [{ user_id, nickname, pet_type, blocked_at }] }`（新的在前、不分页），用于“我的 → 屏蔽列表”页，可在列表里解除。屏蔽后对方的消息从列表里消失（服务端拉取不再返回，屏蔽前收到的也一起隐藏），屏蔽成功后刷新该房间消息；解除后重新拉取即恢复。对方无感知，同屋、宠物与在线状态照常显示。
  - 举报：`POST /reports { target_user_id, room_id, message_id?, reason, note? }` 返回 201 `{ id, created_at }`；从宠物长按（只带 `target_user_id`、`room_id`）或消息长按（再带 `message_id`）进入 `/report`。`reason` 六选一：`harassment` 骚扰、`spam` 广告或诈骗、`sexual` 色情、`self_harm` 自伤、`minor_safety` 未成年人安全、`other` 其他；`note` 选填，去首尾空白后不超过 500 字。重复举报同一人同一条消息返回同一条，前端照常显示“已收到举报”；每人每天 20 次。举报成功后询问“要不要同时屏蔽 TA”，选是再调 `POST /blocks`。
  - 自己的宠物和自己的消息不显示举报 / 屏蔽入口。
  - **入口与界面**（v1.21，F4b 实现）：所有人都能长按别人的宠物（以前只有房主），底部菜单标题“昵称 · 宠物名”，行为“举报”“屏蔽 TA”（已屏蔽时为“解除屏蔽”）；房主也一样，长按菜单里**不再有**“移除出小屋”，移除成员只在管理小屋页（用户决定：同一个按钮只留一处）；长按别人的私聊卡片或小屋通知，第一行为“举报这条消息”；私聊页右上角 `⋮` 也有“举报”“屏蔽 TA / 解除屏蔽”（这里举报不带消息）。屏蔽先确认，解除不确认。举报页的原因默认不选，补充说明按 Unicode 字符数计（与后端一致）。举报成功后，未屏蔽的人弹“已收到举报，要不要同时屏蔽 TA？”，已屏蔽的人只弹“好”；屏蔽失败也关闭举报页。
  - **屏蔽状态**（v1.21）：以 `GET /blocks` 为准（`blocksProvider`，登录就绪后拉一次，不自动重试，失败时一律当作没有屏蔽）。屏蔽成功后删掉本地库里对方发的全部消息；私聊页的输入栏换成提示条“你已屏蔽 TA，互相收不到消息 · 解除屏蔽”，会话列表那一行预览为“已屏蔽”、不显示未读。解除后对与对方同在的每间小屋：删掉同步游标、与对方的私聊和小屋通知的本地记录，再补一次消息，旧消息重新出现。

### 11.5 打卡与装扮

v1.13 重写，F4 实现；规则见后端 TRD 7.5。

- **状态来源**：`room.snapshot` 的 `progress`、`decor`、成员的 `checkin_expires_at`（原写的 `GET /rooms/{id}` 不实现），加上 REST 响应与两个 WS 事件，合并规则见第 7 章规则 12。第一份快照到达前不显示能量条与打卡按钮；WS 断开时按钮仍可用（走 REST），按响应更新。
- **能量行**（v1.18）：顶栏正下方一行，左右边距与顶栏相同；“正在重连”胶囊移到它下面。左边是白色胶囊：⚡、进度条、`{能量}/{下一个门槛} ›`，全部解锁时进度条满格、文字为 `{能量} ✓ ›`；整块可点，进入装扮页。进度条比例为 `energy_total / next_threshold`（不按门槛分段，前端不需要门槛表）。右边是打卡按钮。solo 与他人小屋同样显示。
- **打卡按钮**：按小屋、每天一次。现在 < 自己的 `checkin_expires_at` 时显示“今天已打卡”并置灰，过了这个时刻恢复，不需要事件；时间用 `hello.server_time` 校正。`POST /rooms/{id}/checkin` 重复调用返回 200、`already: true`，超时重试与连点不用特殊处理。
- **勾**：成员现在 < `checkin_expires_at` 时宠物头部右上方亮绿色圆底白勾（直径约为宠物宽度的 0.2，画在宠物之上、名牌之下；离线的成员同样显示）。新亮起的勾弹一下，打开小屋时已有的勾不弹（v1.18）。过了到期时刻勾自动消失、按钮自动恢复：按房间里最早的到期时刻设定时器。全员奖励按 24 小时窗口另算，界面**不解释规则**，只在 `bonus_gained > 0` 时提示一句（自己打卡看响应，别人打卡看事件）。
- **动画**：自己打卡的庆祝动画只由 REST 响应触发（`already` 为 false 时）；收到 `user_id` 是自己的 `checkin.updated` 只更新数值。别人打卡：亮勾、能量条增长。解锁动画只由 REST 响应的 `unlocked` 与 `decor.unlocked` 触发，且那一件此前不在本地集合里才播（响应与事件带来同一件不重复播）；快照里的装扮直接显示，不播动画，打开 App 或重连时不会重播。
  - **自己打卡**（v1.18）：按钮立即变灰；自己的宠物跳一下（复用 `cute`）、勾弹出；宠物身边撒 7 片彩纸（约 1.2 秒）；能量条约 400ms 补间到新值；底部弹“小屋能量 +{n}”，有全员奖励时紧接着再弹“大家都打卡了！小屋能量 +{n}”。别人打卡不撒彩纸，有全员奖励时同样弹奖励提示。
  - **解锁新装扮**（v1.18）：场景与能量行盖上 30% 黑色遮罩（不盖底栏），中间弹出白色卡片（“解锁了新装扮”、装扮大图、名称），停约 2 秒后缩小飞到墙上的位置，同时这件装扮出现；卡片落位前场景里不画它；点遮罩或卡片可提前结束等待。自己打卡又刚好解锁时先播完彩纸再弹卡片。一次来好几件时卡片一张接一张，最多 3 张，其余直接出现。只在正在看这间小屋时弹（小屋 Tab 在前、上面没有盖着别的页面、App 在前台），否则装扮直接出现，事后不补弹，也不改弹提示。解锁不另弹 SnackBar。
  - **减少动态效果**（v1.18）：不跳、不撒彩纸、不弹卡片，勾与能量条直接到新值；提示照常弹，解锁改弹“解锁了新装扮：{name}”。
- **装扮列表页**（`/room/:id/decor`）：点能量行的胶囊进入，`GET /rooms/{id}/decor`（失败不自动重试，显示错误与“重试”；`ROOM_NOT_FOUND` 回到小屋 Tab）。顶部一行“⚡ 小屋能量 {n} · 下一件在 {m} 解锁”（全部解锁时“… · 装扮已全部解锁”）；下面三列网格按门槛顺序，已解锁的画彩色装扮与名称，未解锁的画同一图形的灰色剪影、名称变灰、下面一行“能量达到 {n} 解锁”；接口返回不认识的 `item_id` 跳过。页面打开期间该房间解锁了新装扮，重新拉一次接口（v1.18）。
- **失败**：`ROOM_NOT_FOUND` 按小屋已不存在处理；`RATE_LIMITED` 与网络错误走通用提示。
- **建议位置**：`wall_clock` 窗户右侧墙面；`picture_frame` 左上墙面、植物架上方（v1.18：避开能量行）；`floor_lamp` 左后墙角；`string_lights` 窗帘杆下方，从窗户左上角下垂到窗户中间再到右上角（v1.18：原写墙面顶部横向，会被能量行挡住）；`potted_tree` 右后墙角；`wall_map` 窗户下方墙面；`woven_basket` 前排左下角；`bookshelf` 右侧墙面下部；`mailbox` 后墙根中右；`yarn_ball` 前排右下角；`record_player` 后墙根左侧；`wind_chime` 窗帘杆右端。装扮与木屋背景画在同一张 270×470 设计画布上；`woven_basket`、`yarn_ball` 画在宠物之上、名牌之下，其余 10 件画在背景之上、宠物之下；装扮不接收点击（v1.18）。坐标与画法见 `docs/superpowers/specs/2026-11-30-f4a-checkin-decor-design.md` 5.3。

文案（ARB，装扮名称也只在前端）：

| 用途 | zh-Hans | zh-Hant | ja | ko | en |
| :-- | :-- | :-- | :-- | :-- | :-- |
| 打卡按钮 | 打卡 | 打卡 | チェックイン | 출석하기 | Check in |
| 已打卡 | 今天已打卡 | 今天已打卡 | 今日はチェックイン済み | 오늘 출석 완료 | Checked in today |
| 打卡成功 | 小屋能量 +{n} | 小屋能量 +{n} | おうちエネルギー +{n} | 하우스 에너지 +{n} | House energy +{n} |
| 全员奖励 | 大家都打卡了！小屋能量 +{n} | 大家都打卡了！小屋能量 +{n} | みんなチェックイン完了！おうちエネルギー +{n} | 모두 출석했어요! 하우스 에너지 +{n} | Everyone checked in! House energy +{n} |
| 解锁 | 解锁了新装扮：{name} | 解鎖了新裝扮：{name} | 新しい飾りを手に入れました：{name} | 새 장식을 얻었어요: {name} | New decoration: {name} |
| 装扮页标题 | 小屋装扮 | 小屋裝扮 | おうちの飾り | 하우스 장식 | Decorations |
| 未解锁 | 能量达到 {n} 解锁 | 能量達到 {n} 解鎖 | エネルギー {n} で解放 | 에너지 {n}에 열려요 | Unlocks at {n} energy |
| 全部解锁 | 装扮已全部解锁 | 裝扮已全部解鎖 | すべての飾りを集めました | 모든 장식을 모았어요 | All decorations unlocked |
| 无障碍标签 | {name}今天已打卡 | {name}今天已打卡 | {name}さんは今日チェックイン済み | {name}님 오늘 출석 완료 | {name} checked in today |
| 解锁卡片小字（v1.18） | 解锁了新装扮 | 解鎖了新裝扮 | 新しい飾り | 새 장식 | New decoration |
| 装扮页顶部（v1.18） | 小屋能量 {n} · 下一件在 {m} 解锁 | 小屋能量 {n} · 下一件在 {m} 解鎖 | おうちエネルギー {n} · 次は {m} で解放 | 하우스 에너지 {n} · 다음 장식은 {m}에 열려요 | House energy {n} · next at {m} |
| 装扮页顶部，全部解锁（v1.18） | 小屋能量 {n} · 装扮已全部解锁 | 小屋能量 {n} · 裝扮已全部解鎖 | おうちエネルギー {n} · すべての飾りを集めました | 하우스 에너지 {n} · 모든 장식을 모았어요 | House energy {n} · all decorations unlocked |
| 能量行读屏（v1.18） | 小屋能量 {n}，下一件装扮在 {m} 解锁 | 小屋能量 {n}，下一件裝扮在 {m} 解鎖 | おうちエネルギー {n}、次の飾りは {m} で解放 | 하우스 에너지 {n}, 다음 장식은 {m}에 열려요 | House energy {n}, next decoration at {m} |
| 能量行读屏，全部解锁（v1.18） | 小屋能量 {n}，装扮已全部解锁 | 小屋能量 {n}，裝扮已全部解鎖 | おうちエネルギー {n}、すべての飾りを集めました | 하우스 에너지 {n}, 모든 장식을 모았어요 | House energy {n}, all decorations unlocked |

装扮名称：

| item_id | zh-Hans | zh-Hant | ja | ko | en |
| :-- | :-- | :-- | :-- | :-- | :-- |
| `wall_clock` | 挂钟 | 掛鐘 | 掛け時計 | 벽시계 | Wall clock |
| `picture_frame` | 相框 | 相框 | フォトフレーム | 액자 | Picture frame |
| `floor_lamp` | 落地灯 | 落地燈 | フロアランプ | 스탠드 조명 | Floor lamp |
| `string_lights` | 串灯 | 串燈 | ストリングライト | 줄조명 | String lights |
| `potted_tree` | 盆栽小树 | 盆栽小樹 | 鉢植えの木 | 화분 나무 | Potted tree |
| `wall_map` | 世界地图 | 世界地圖 | 世界地図 | 세계 지도 | World map |
| `woven_basket` | 藤编篮 | 藤編籃 | 編みかご | 바구니 | Woven basket |
| `bookshelf` | 小书架 | 小書架 | 小さな本棚 | 작은 책장 | Bookshelf |
| `mailbox` | 小邮筒 | 小郵筒 | 小さなポスト | 작은 우체통 | Mailbox |
| `yarn_ball` | 毛线球 | 毛線球 | 毛糸玉 | 털실 뭉치 | Yarn ball |
| `record_player` | 唱片机 | 唱片機 | レコードプレーヤー | 턴테이블 | Record player |
| `wind_chime` | 风铃 | 風鈴 | 風鈴 | 풍경 | Wind chime |

### 11.6 房主管理（v1.2 新增，对应 PRD R10/R11、后端 TRD 7.8）

**可见性**：以下入口只在**自己的小屋**（`room.owner_id == me`）出现；他人小屋里的成员只看到“退出小屋”。前端隐藏入口只是体验优化，权限以服务端 `NOT_ROOM_OWNER` 为准。

| 功能 | 入口与交互 | 接口 / 事件 |
| :-- | :-- | :-- |
| 移除成员 | 管理小屋页的成员列表 → “移除出小屋”（v1.21 起长按宠物不再有这一项） → 二次确认弹窗（说明对方将无法再加入此小屋）；成功后该座位播放离开动画 | `DELETE /rooms/{id}/members/{user_id}`；幂等，重复提交按成功处理；其他成员收到 `member.left{reason:kicked}` |
| 解散 | `/room/:id/manage` → “解散小屋” → 二次确认（说明将移出所有成员并作废未使用的验证码）；成功后回到仅自己一人的小屋 | `POST /rooms/{id}/dissolve` |
| 自助补码 | 背包页在小屋未满时显示“生成验证码”按钮；成功后新码出现在列表顶部并可直接分享；满员时按钮置灰并提示“先腾出空位” | `POST /rooms/{id}/codes`；失败按 `details.reason` 展示：`room_full`、`enough_unused`（已有足够的未使用验证码）、`daily_limit`（今日次数已用完）、`lifetime_limit` |
| 退出小屋 | 仅他人小屋显示；房主在自己的小屋里**不显示**“退出”，只显示“解散” | `POST /rooms/{id}/leave`；若误触发 `OWNER_CANNOT_LEAVE`，提示使用“解散” |

**F2b 的实现形式**（v1.11）：房主长按他人宠物弹底部弹层“移除出小屋”并二次确认（v1.21 起取消，长按只剩举报与屏蔽，移除只在管理页）；`⋯` 菜单 → `/room/:id/manage`（标题“管理小屋”，成员列表，非房主行右侧“移除”，底部红色“解散小屋”，只有自己一人时置灰）；他人小屋的 `⋯` → “退出小屋”并二次确认。成功后刷新 `roomsProvider`（解散同时刷新 `codesProvider`），退出后选中自己的小屋。错误：`NOT_ROOM_OWNER`、`OWNER_CANNOT_LEAVE`、`ROOM_NOT_FOUND`（按已离开处理）与网络错误用 SnackBar 提示，文案进 ARB。

**被移除一方的体验**：收到 `room.kicked` 后（见第 7 章 reducer 规则 8），若正停留在该房间页则退回首页（停在私聊页或小屋通知页则退回聊天 Tab `/home/chat`，v1.14）并弹轻量提示“你已离开该小屋”；**不展示被移除还是被解散的区别，也不展示操作者**，避免冲突升级。若随后用同房间的新码重试入房，会得到 `CODE_INVALID`，文案保持“验证码已失效”，不暗示被拉黑。

---

### 11.7 账号删除与挽留页（v1.17，对应 PRD F1.8、后端 TRD 7.10）

- **删除入口**：设置 → 删除账号 → 二次确认，确认框写明“3 天内重新登录可以撤销；3 天后资料会被抹掉，无法恢复”。确认后调 `DELETE /me`，成功后走登出钩子清空本地全部数据（聊天库、prefs、secure storage），回到登录页。服务端已吊销全部 refresh token，不必再调登出。
- **进入挽留页**（v1.21 改）：`DELETE /me` 会吊销全部 refresh token，所以**只有重新登录后**才会进挽留页：登录后加载的 `GET /me` 返回 `account_state = pending_deletion` 时，会话变为 `SessionPendingDeletion`，路由只能停在 `/come-back`；`delete_after` 用来显示剩余时间（取不到按 72 小时）。挽留页期间不连 WS、不同步聊天、不登记设备。
- **已登录的其他设备**（v1.21）：任何接口返回 403 `ACCOUNT_PENDING_DELETION`，或 WS 以 4403 关闭，都按会话过期处理：清掉 token、**保留**聊天库，回登录页并提示“账号已申请删除，3 天内重新登录可以撤销”（4403 提示“账号已停用或已申请删除”）。正在删号的设备以自己的清理为准，不受这条影响；已经回到登录页后再到的 403 也不再换提示。
- **删号后的清理**（v1.21）：与退出登录相同（Google 登出、prefs、secure storage、本地聊天库），只是不调 `POST /auth/logout`；登录页提示同上。挽留页点“回心转意”返回 403 `ACCOUNT_DISABLED` 时，账号已被抹掉，同样清掉本机全部数据，提示“账号已删除”。
- **挽留页**：标题“是否回心转意啦？”，显示“还剩 X 天 X 小时”；两个按钮：
  - “回心转意”→ `POST /me/restore`，成功后按正常登录继续（含 `PUT /devices/current`、连 WS、拉房间）；返回 403 `ACCOUNT_DISABLED` 表示已过期，按“账号已停用”处理。
  - “真的要放手离开了吗？”→ 二次确认后 `POST /auth/logout`，回登录页，倒计时照走。
  - 文案以 zh-Hans 为准，其余语种在 F 阶段定。
- **名牌“即将离开”**：成员信息（`GET /rooms/mine`、快照、`member.joined`）的 `leaving_at` 非空时，名牌上标“即将离开”；收到 WS `member.leaving` 按 `user_id` 更新这个字段（`leaving_at` 为 null 就去掉标记）。App 在前台时收到它弹 App 内横幅（同第 15 章规则），文案与推送相同。
- **限流**（v1.20）：`DELETE /me` 与 `POST /me/restore` 每用户每小时合计 5 次，超出返回 429 `RATE_LIMITED`（不带 `reason`）：提示“操作太频繁了，请稍后再试”，按 `Retry-After` 之后才能再点；在挽留页时停在挽留页，不登出。正常使用碰不到这个上限。
- **已注销用户**：消息的发信人昵称为 null 时显示“已注销用户 / 已註銷用戶 / 退会したユーザー / 탈퇴한 사용자 / Deleted user”。v1.21：只在发信人不在当前成员里、消息自带的昵称也为 null 时才用它，不再回落到宠物名；本机已缓存的旧消息保留拉取时的昵称，直到 30 天清理（用户决定，不要求后端加信号）。
- **“即将离开”的位置**（v1.21）：小屋名牌上写在昵称下面的第二行（名牌太窄），管理小屋页与私聊标题写在名字后面；快照会整体替换成员，错过 `member.leaving{leaving_at: null}` 也会在下次订阅时纠正。收到 `member.leaving` 的 App 内横幅与推送横幅一起放 F5。

### 11.8 数据导出与网页删除入口（v1.19，对应 PRD F1.8、F1.9、后端 TRD 7.11）

- **入口**：设置 → 导出我的数据；挽留页（11.7）两个按钮下面放一个“导出我的数据”文字按钮（反悔期内后端放行 `GET /me/export`）。
- **流程**：点击后显示进行中（按钮转圈，不可重复点）；调 `GET /me/export`，接收超时设 70 秒（后端这条路由的时限是 60 秒，普通请求的 10 秒在这里不适用）；响应**不套** `{data}`，整个正文就是文件，按原样写到临时目录的 `petbridge-export-<日期>.json`（文件名取 `Content-Disposition`，取不到就用当天日期），再交给系统分享面板，由用户选择保存到“文件”、云盘或发给自己。不解析、不在 App 里展示内容，也不上传到任何地方。
- **判定失败**：HTTP 非 200、连接中途断开，或者整份正文解析不成一个 JSON 对象（后端中途出错时会直接断开连接；不能只看最后一个字符是不是 `}`，断点可能正好落在某条消息的 `}` 之后），都算失败，删掉临时文件，提示“导出没有完成，请稍后重试”。
- **错误文案**：429 `RATE_LIMITED` 且 `details.reason = export_hourly` → “导出太频繁了，请一小时后再试”；403 `ACCOUNT_DISABLED` 按现有的“账号已停用”处理；503 `NOT_READY`（v1.20：全站同时最多 3 个导出，满了后端立即拒绝、不排队）→ “导出的人有点多，请稍后再试”，不自动重试；其他错误用通用文案。文案以 zh-Hans 为准，其余语种在 F 阶段定。
- **网页删除入口**：设置 → 删除账号的说明里、以及隐私政策页，写明卸载后也能在网页 `https://<正式域名>/account/delete` 申请删除（地址在 B8b 部署时确定，写进 `--dart-define`，开发期可以不显示）。App 内删除流程（11.7）不变。

### 11.9 设置页与隐私政策、用户协议（v1.21，F4b）

- 「我的」Tab 是个人资料页（v1.25，用户选的效果图 A“宠物名片”）：标题栏右上角齿轮进 `/home/me/settings`。上面一张浅橙底（`#FBE3C4`）圆角名片：自己的宠物（idle，80）、昵称、MBTI 与宠物名两个标签、宠物性格介绍（onboarding 揭晓时的同一段，最多 3 行，点名片展开 / 收起；宠物类型不认识时不显示宠物、宠物名与介绍）。下面“资料”一组：母语（行尾“语言名 ›”，冷却期内标题下多一行“{日期} 后可再改”，点开进 `/home/me/native-language`）、年龄段（只读，13–17 / 18 岁以上）、时区（只读，显示 IANA 原名，过长省略）。资料为空的行不显示。后端目前只开放改母语；以后开放改昵称、MBTI，就在这里加入口。
- 设置页 `/home/me/settings`（v1.25）从上到下：语言（界面语言：五选一，立即切换）；通知（推送通知开关，见 15.1）；安全与隐私（屏蔽列表，显示人数；隐私政策、用户协议，用系统浏览器打开；导出我的数据，见 11.8，进行中行尾转圈、不可重复点）；账号（退出登录，先确认；删除账号，红字，见 11.7）。母语属于资料，放在「我的」；界面语言是 App 的偏好，留在设置。
- 修改母语 `/home/me/native-language`（v1.24）：五种语言，当前的打勾；选另一种先弹确认框（“改成{语言}？之后收到的消息会翻译成{语言}，之前的消息不变。30 天后才能再改。”），确认后 `PATCH /me`，用返回的资料更新会话并返回上一页。`me.nativeLangNextChangeAt` 不为空时整页只读、底部写“{日期} 之后可再改”；仍收到 409 `NATIVE_LANG_COOLDOWN`（另一台设备刚改过）时提示带日期的错误文案并重新拉 `/me`；其他错误只提示。**界面语言不跟着变**（每个用户首次登录时都已存下界面语言）。日期按界面语言、本地时区显示。
- 屏蔽列表 `/home/me/blocks`：新屏蔽的在前，昵称为空写“已注销用户”；“解除”立即生效，3 秒内可撤销（撤销即重新屏蔽）；空列表、加载失败（带重试）各有显示。
- 隐私政策与用户协议的网址来自 `PRIVACY_URL`、`TERMS_URL`（第 18 章），为空时对应的设置行不显示；登录页按钮下面一行“登录即表示同意《用户协议》《隐私政策》”，哪个为空就去掉哪一段，两个都空整行不显示。
- 推送开关与导出我的数据在 F5a（v1.25）加入；Widget 隐私模式在 F5b（v1.26）加到“通知”一组，推送开关下面：副标题“桌面小组件不显示昵称”，默认关，是这台设备的设置，登出不清；切换后 Widget 立刻用缓存重画，不联网。

### 11.10 小屋通知的回复、表情与通知中心（v1.29，对应 PRD F4.10、F4.11、F5.7、后端 TRD 7.12）

设计见后端仓库 `docs/superpowers/specs/2026-12-10-notice-replies-inbox-design.md`。

- **回复的存放**：回复的 `MessageView.parent_id` 不为空，解码成 `ReplyConversation(roomId, parentId)`，会话键 `reply:<通知 id>`（不可能与对方用户 id 撞上）。本地库不加列、不升版本：小屋通知页、未读数、聊天列表预览都只看自己的会话键，所以不会把回复当成通知；`watchLast` 与 `watchUnread` 明确排除 `reply:%`。按 `scope=room` 回翻通知时对账只碰 `room` 这个键，不会误删回复；整间房的追赶（不带筛选）照常把回复带下来。`ChatRepository.list(conversation: ReplyConversation)` 读 `/messages/{mid}/replies`，发送时带 `parent_id`、`polish` 恒为 false。`parent_id` 在契约里是可选字段：缺了就当顶层消息（私信照旧、`room` 进通知板），所以服务端少这个字段时不会让所有消息解码失败、发送显示“未发送”。
- **通知卡片**：正文下面先是表情栏，再是回复区。回复区显示最新 2 条（`watchReplySummary`：名字 + 自己那份译文，没有就原文），超过 2 条显示“查看全部 N 条回复”进回复页；“回复”按钮点了才展开输入框（没有润色开关），一个人在小屋时不能回复。回复页顶部是原通知卡片，下面是回复列表（复用 `MessageList` 与 `NoticeCard`，可切换译文 / 原文，没有润色按钮），底部输入框。
- **表情**：`reactionsProvider(roomId)` 按通知 id 存 `[Reaction(emoji, count, mine)]`，卡片出现时拉取（`GET /rooms/{id}/reactions`，每次最多 100 个），点了先改界面、失败退回并弹 SnackBar 说明原因（`localizedError`，读不懂的错误用 `err_UNKNOWN`），不再悄悄退回看起来像按钮坏了；`notice.reaction` 实时加减，自己那条回声只校正“我点过”不重复计数；收到该房间的 `room.snapshot` 后把拉过的 id 重拉一遍（事件不带 seq，断线期间的会丢）。表情栏只显示有人点过的表情和一个“添加表情”按钮，按钮弹出固定 6 个。帧从 `realtimeFramesProvider`（WS 客户端的 `frames`）直接取，不经过 `RealtimeCoordinator`。
- **发送提示**：429 `reply_daily` 弹“今天在这间小屋的回复已经发满了”；`MESSAGE_NOT_FOUND`（通知已不在）是终态，不能重试。回复不弹 App 内横幅（楼主靠推送与通知中心知道）。
- **通知中心**：聊天页顶栏右侧铃铛，`inboxUnreadProvider` 为真时带红点（不显示数字）：启动时与回到前台时问 `GET /inbox/unread`，收到 `inbox.new` 置真，标已读后再问一次。`/inbox` 页（`inboxProvider`）按时间倒序列出，滚到底再拉下一页，收到 `inbox.new` 重新拉；列表逐条解码，读不懂的 kind 跳过。未读行有浅色底与右侧红点，已读行普通样式；右上角“全部已读”。每行：actor 宠物头像、按 kind 的文案（表情多人时“mimi 等 3 人对你的通知点了表情”）、摘录（新通知与回复才有）、“小屋名 · 时间”（自己的小屋用“我的小屋”，别人的用房主昵称，同现有 `ownerRoomTitle`）。点一行先标已读再跳转：回复 → 回复页；新通知、表情 → 小屋通知页（还不会滚到那一条）；进小屋、打卡、注销 / 回来 → 选中那间小屋回首页；被移出、解散、邀请码失效不跳转；通知类而小屋已不在我的列表时提示“该通知已不存在”。

## 12. 本地存储与离线

| 存储 | 内容 | 说明 |
| :-- | :-- | :-- |
| `flutter_secure_storage` | access / refresh token | 两者以 JSON 存在同一个键 `auth_tokens`，一次写入，不会只写一半（v1.8；旧版的 `access_token` / `refresh_token` 两个键首次读取时迁移）。Keychain / Keystore，卸载重装不保证保留 |
| `shared_preferences` | UI 语言、推送开关、Widget 隐私模式、onboarding 完成标记；v1.26：Widget 的快照缓存、ETag、拉取时间与别人小屋的房主昵称（按用户，登出清掉） | 轻量键值（v1.14：短语版本随 `phrases_cache` 存在 drift）；Widget 实际读的 `widget_view` 由 `home_widget` 存在它自己的 SharedPreferences |
| `drift`（SQLite） | 表 `messages`、`outbox`、`room_sync`（每间房的 `sync_cursor`）、`conversations`（每个会话的读取位置与“是否已到最早一条”）、`phrases`（短语与版本）（v1.14；v1.28 按实际表名改写，原写 `messages_cache`、`phrases_cache`） | 每个用户一个库（v1.14），见下 |

**消息缓存**：每个用户一个数据库文件，互不可见（v1.14）。按 `room_id + message_id` 存最近 30 天，进入会话时先读本地渲染，让界面秒开；页面只订阅本地库，WS 事件、REST 拉取与发送响应都只写库（v1.14）。消息 id 是 UUIDv7，按 id 排序即按时间排序（v1.9）。所有来源走同一个“按 id 插入或更新、状态只前进”的合并逻辑（第 7 章规则 10），补消息用每间房的 `sync_cursor`，不再用“本地最新消息 id”（第 7 章规则 11，v1.14）。除消息外，库里还存每间房的 `sync_cursor`、每个会话的 `last_read_id` 与“是否已到最早一条”（v1.14）。

**清理**（v1.14）：打开数据库时删除 30 天前的消息；离开小屋（被移出、解散、退出）时删除该房间的消息、outbox、游标与未读。数据库文件为 `<应用支持目录>/chat/<用户 id>.sqlite`（`path_provider`）。Android 备份排除整个 `chat/` 目录：`res/xml/backup_rules.xml`（Android 11 及以下）与 `res/xml/data_extraction_rules.xml`（Android 12 及以上，云备份与设备迁移两处都排除），聊天内容既不上云备份，也不随换机复制。

**离线发送队列（outbox）**：

1. 发送时先入队（`client_msg_id`、房间与会话、内容、状态 = pending），气泡显示“发送中”。`client_msg_id` 由 `Random.secure` 生成，128 位、32 位小写十六进制，不是 UUID（v1.14）。
2. 在线则立即发 REST；成功后删 outbox、写消息。每个会话同时只发一条，按先后顺序，前一条失败不阻塞后一条（v1.14）。
3. 离线或失败：暂时性失败（网络错误、超时、5xx、`NOT_READY`）保持待发送（`queued`），按时间顺序补发；补发的时机有四个：**App 启动、回到前台、该房间收到 `RoomSynced`、该会话有新的发送**。`UNAUTHORIZED`（会话结束）也保持待发送、且不计次数，同一用户再登录后继续。不引入 `connectivity_plus`，与 F2 不监听网络变化的做法一致（v1.14）。
4. 失败次数只计暂时性失败（`NETWORK`、`NOT_READY`、状态码 ≥ 500），且只计**不是由用户新发一条消息触发**的那次补发（新发送顺带带出的旧消息，失败不计次数）；累计 3 次 → 标记 failed，在列表中显示重试入口。手动重试与自动补发都**沿用原 `client_msg_id`**，服务端幂等保证不重复；手动重试把次数清零，并且本次运行内不受第 5 条的 24 小时限制（v1.14）。
5. 单条消息停留超过 24 小时，补发时标记 failed（错误码 `NETWORK`，原因 `expired`）、不自动发出，避免“过期消息”突然发出去；可以手动重试（v1.14）。
6. App 启动时把上次停在“发送中”的改回“待发送”并补发（v1.14）。能否手动重试（`canRetry`）：状态为 failed，且错误码不是 `AGE_RESTRICTED`、`VALIDATION_FAILED`、`ROOM_NOT_FOUND`；被拦（`CONTENT_BLOCKED`）的不可重试。失败与被拦的气泡可以删除。

**发送结果**（v1.14）：

| 结果 | 处理 |
| :-- | :-- |
| 202 | 完成。开了润色但 `polish_requested=false`：轻提示“今天的润色次数用完了” |
| 网络错误、超时、5xx、`NOT_READY` | 保持待发送，按上面第 3、4、5 条自动补发；累计 3 次标 failed、可重试 |
| `RATE_LIMITED`（无 `reason`） | 失败，可重试；“发得太快了，稍后再试” |
| `RATE_LIMITED`（`notice_daily`） | 失败，可重试（第二天有效）；“今天在这间小屋的通知已经发满了，明天再来” |
| `CONTENT_BLOCKED` | “消息未能送达”，不可重试，不说明原因 |
| `AGE_RESTRICTED` | 失败，不可重试；“未成年人与成年人之间不能私聊” |
| `VALIDATION_FAILED`（含 `to_user_id`） | 失败，不可重试；“TA 已离开这间小屋” |
| `ROOM_NOT_FOUND` | 失败，不可重试；刷新房间列表，该房间不在列表里时其聊天数据随之删除 |
| 401 刷新失败（`UNAUTHORIZED`） | 会话结束；保持待发送、不计次数，同一用户再登录后继续 |

**登出**（账号删除做时走同一个钩子）：清空 secure storage 与 prefs，然后 `SessionController.logout` 调用 `onLogoutProvider` 钩子，`bootstrap.dart` 把它接到 `ChatDatabases.delete`：关闭该用户的数据库并删除文件（含 `-wal`、`-shm`、`-journal`，会等进行中的写入结束；含 outbox）。会话过期（刷新令牌失效）不算登出，数据库保留；换一个用户登录时用另一个文件，所以**上一个用户的文件会一直留在这台设备上，直到那个用户自己登出**，隐私说明里要如实写明（v1.14）。

---

## 13. 多语言（i18n）

| 项 | 决定 |
| :-- | :-- |
| 语言 | `ja`、`ko`、`zh-Hant`（台湾）、`zh-Hans`（简体）、`en`；用 `Locale.fromSubtags` 区分简繁，避免字形串用 |
| 文案 | ARB 文件 + `gen-l10n`；key 按功能分组：`onb.*`、`room.*`、`err.*`、`pet.*` |
| 组件本地化 | 界面组件来自 `material_ui`，本地化代理用 `AppLocalizations.delegate` + `material_ui` 的 `GlobalMaterialLocalizations.delegates`，不用 `gen-l10n` 默认带的 `flutter_localizations` 代理（后者 `material_ui` 读不到，非英文下顶部栏报错）（v1.6） |
| 宠物文案 | 16 型 × 5 语言 = 80 条性格介绍，与专属打招呼文案一起放 `pet.*` |
| 错误码 | 每个后端 `code` 对应 `err.{CODE}`，缺失时回落到通用文案 |
| 复数与日期 | 使用 `intl` 的 ICU 复数；日期按用户时区与 Locale 格式化 |
| 界面语言 vs 母语 | 界面语言只影响本地展示；**母语**决定翻译目标语言，修改受后端“30 天一次”限制 |
| 字体 | 系统字体；`Text` 显式传 Locale 以保证简繁字形正确 |
| 布局 | 日韩文案较长，所有控件禁止写死宽度；原计划每次发版跑一遍五语言 golden 截图，v1.28：还没有这组 golden，长文案靠 widget 测试与手测 |
| 翻译流程 | 英文为源语言，日/韩/繁中先用 AI 初译再人工校对关键流程（onboarding、验证码、隐私与举报），其余可迭代 |

---

## 14. 桌面 Widget（原生部分，风险最高）

v1.26 按 F5b 设计（`docs/superpowers/specs/2026-12-07-f5b-widget-design.md`）重写并实现。先做 Android 中号一种尺寸，iOS（WidgetKit、`privacySensitive`）以后做。

### 14.1 架构

```
Flutter（前台，或 FCM 后台 isolate）
  WidgetSync ── GET /widget/snapshot（ETag）──► WidgetView（排好字、已套隐私模式与界面语言）
             └─ home_widget.saveWidgetData('widget_view') + updateWidget
Android
  PetWidgetReceiver（HomeWidgetGlanceWidgetReceiver）→ PetWidget（Glance）读 widget_view 排版
  点击 → MainActivity（home_widget 的启动 action，URI petbridge://widget?room=…）→ 进小屋
```

Dart 端决定一切（选哪种样子、名字回退、隐私模式、翻译、时间格式）；原生端只按 `state` 排版，读不懂或版本不对就按“未登录”画。

### 14.2 关键决定

| 项 | 决定 |
| :-- | :-- |
| 样子 | 与 App 一致的宠物、粉色地毯与白色名牌（用户决定）；背景随状态变化（用户决定，取代第一版的浅黄墙色）：快照里任一成员在线是白天（暖黄天空 + 太阳，深棕字），否则与“只有自己”“未登录”一样是夜晚（深蓝夜空 + 月亮星星，浅色字），`WidgetView.scene` 由 Dart 算好；天空图 `widget_sky_day` / `widget_sky_night` 480×300，按卡片比例裁剪。中号 4×2，不可拉伸，不自己定时刷新 |
| 四种样子 | 按快照选（用户决定）：未登录或注销反悔期 → 提示打开 App 登录；没有小屋或只有一间且屋里只有自己 → 自己的宠物打瞌睡、“等一个搭子”；一间有别人 → 地毯上画其他成员（在线睁眼、离线闭眼，最多 4 个）与名字，自己在最右边，底部一行“{昵称} 寄来一封信 · 时间”（没有信就不画这行）；两间 → 每间两行（用户选的排法 A）：第一行小屋名与“✉ {发信人} · 时间”（没有信写“暂无新信”），第二行最多 4 个成员小头像（22dp）、头像下写名字；不再写在线人数，更新时间在右下角。只有自己时宠物 84dp、更新时间在左上（右上是月亮） |
| 宠物图 | `tool/export_widget_art_test.dart` 用 `PetPainter` 导出 16 只 + 默认外观 × 睁眼 / 闭眼（192×192）、地毯与两张天空图，放 `res/drawable-nodpi/`，进仓库；`res/raw/widget_keep.xml` 防止发布版裁掉按名字取用的图 |
| 名字 | 与 App 一致：昵称 → 宠物名 → “朋友”；发信人已注销 → “已注销用户”；别人的小屋用 App 缓存的房主昵称命名，缓存里没有就叫“朋友的小屋”（快照没有房主字段） |
| 隐私模式 | 用户决定：所有昵称换成“搭子”，信只写“收到一封信”，别人的小屋一律“朋友的小屋”；宠物与在线状态照常。Widget 本来就不显示信的内容 |
| 时间 | 本地时间，今天写“HH:mm”，不是今天写“月/日”；右上角“{时间} 更新”是拿到快照（或 304）的时间 |
| 前台更新 | `WidgetDriver`：登录完成后一次；回到前台；房间列表变化；WS 的 `member.joined`、`member.left`、`member.leaving`、`presence.update`、`message.new`、`message.removed`；屏蔽列表变化。合并成 2 秒防抖，两次请求至少隔 10 秒（接口每分钟 30 次）。切换界面语言、隐私模式只用缓存重画，不联网。不管装没装 Widget 都写，刚拖出的 Widget 立刻有内容 |
| 后台更新 | `FirebaseMessaging.onBackgroundMessage` 只处理 `widget.refresh`：读 secure storage 的 access token，本地看 `exp`，剩不到 60 秒就放弃；用不带续期拦截器的 Dio 拉快照；401 / 403 / 网络错误只记日志，**不续期、不清令牌**（两个 isolate 同时用一个 refresh token 会被当成重放）。界面语言读 prefs，没有就用系统语言 |
| 关掉推送 | 关掉推送开关或没给通知权限时登记的是 `push_token: ""`，后端连 `widget.refresh` 也不发，这台设备的 Widget 只在打开 App 时更新（用户决定，不改后端） |
| 登出 | 登出、会话过期、进入注销反悔期 → 清掉快照缓存、ETag、房主昵称，Widget 改成“未登录”样子 |
| `widget_installed` | 每次登记时问 `home_widget` 有没有装；添加 / 移除 Widget 时 App 多半没开，所以以下次回到前台为准 |
| 点击 | 整张卡片（两间时每一行）打开 App，URI `petbridge://widget?room=<id>`；按推送点击的规则等会话就绪、房间列表加载完，房间还在就选中它进小屋，不在就去首页，未登录就丢掉；冷启动时推送点击优先 |
| 刷新预期 | 系统调度，不能承诺“实时”，Widget 上始终标注更新时间 |

### 14.3 和之前功能的对照

屏蔽（任一方向）的人发的信不出现在 Widget 上，他仍以宠物、名字、在线状态出现在同屋里，与 App 一致（后端快照与推送已过滤，前端在屏蔽 / 解除后重拉）；只举报不屏蔽什么都不变；审核撤回的信消失；未成年人只会看到小屋通知的信；被移除、解散后那间从 Widget 上消失；成员申请注销的“即将离开”标签不显示；打卡与装扮不显示。完整对照表见 F5b 设计 6.9。

> **工时提醒**：iOS 版仍需另一套原生代码与资源，做 iOS 时预留时间。

---

## 15. 推送与深度链接

### 15.1 推送

v1.16 按后端 TRD 7.7（B7a）重写，F5a 实现（v1.25 补充了实现约定，见本节末尾）。后端只在用户**不在线**（没有 WebSocket 连接，即 App 不在前台）时发 FCM。

- **通知渠道**：启动时创建一个渠道 `messages`（高重要性、开震动、有声音，遵守系统静音与勿扰）。后端所有通知都走这个渠道（取代原“三个渠道”的设想）。
- **token 上报**：拿到推送权限后取 FCM token，调用 `PUT /devices/current`，body 为 `install_id`、`platform`、`push_token`、`locale`（当前 UI 语言）、`widget_installed`；token 刷新、切换 UI 语言、推送开关变化、Widget 添加或移除时再调。`install_id` 用登录时传的 `device_id`；没有就生成一个持久化，并在下次登录时作为 `device_id` 传上去。设置里关掉推送 → 上报 `push_token: null`。登出时后端会清掉这台设备的 token，客户端不用另调接口。
- **请求权限的时机**：首次加入小屋或首次分享验证码之后，先弹应用内说明（预授权），用户同意后再触发系统弹窗；Android 13+ 需要 `POST_NOTIFICATIONS`。
- **前台提示**（用户决定）：App 在前台时，收到别人发的 `message.new`、`member.joined`、`checkin.updated`（别人打卡且自己今天在这间还没打）时，如果当前不在对应的会话或小屋页，从顶部滑出 App 内横幅，3 秒自动消失，**不震动**，不进通知栏，点击跳转。打卡横幅每间小屋每天最多一次。横幅文案与后端通知文案相同（后端 TRD 7.7 的表），按当前 UI 语言。
- **前台收到 FCM**：`onMessage` 收到的通知不展示（后端理论上不会在在线时发；时序竞争下收到了也忽略），只更新应用内状态。
- **点击跳转**：payload 的 `data.type` 与 `room_id`（私信另有 `peer_id`）：`message` 有 `peer_id` → 私聊页，否则 → 小屋通知页；`member_joined`、`checkin_nudge`、`member_leaving`、`member_returned`（v1.17）→ 小屋页；`kicked`、`dissolved`、`code_void` → 首页。
- **`widget.refresh`**：后台收到后拉 `GET /widget/snapshot`，写共享存储并刷新 Widget（第 14 章）。v1.26 实现约定：只在 FCM 后台 isolate 处理，只用现有 access token（剩不到 60 秒就放弃），不续期；关掉推送（`push_token: ""`）的设备收不到它。
- **`google-services.json`**：放在 `android/app/`，**不进仓库**（仓库公开，`.gitignore` 已排除），每台开发机从 Firebase 控制台下载。
- **本机联调**：手机与电脑同一 Wi-Fi，base URL 用电脑的局域网 IP（后端 `APP_HOST=0.0.0.0`）；要在真机看到通知，Android 需要 Firebase 项目的 `google-services.json`（后端 TRD 15.5）。
- **中国大陆 Android**：暂不首发；日后进入时 FCM 不可用，需要各厂商推送或聚合服务，**不在 MVP 范围**（与后端 18.1 第 6 条一致）。

**F5a 实现约定（v1.25，设计见 `docs/superpowers/specs/2026-12-05-f5a-push-me-design.md`）**

- **安装 ID**：首次需要时生成，存 prefs `install_id`，退出登录不清。只在登录请求（`/auth/login/dev|google|apple`）上带请求头 `X-Device-ID`，其他请求不带；F5a 之前登录的会话没有这个 ID，下次登录就对上，不强制重新登录。
- **设备登记**：登录后（含未完成 onboarding；反悔期内不登记）在 Firebase 初始化完成后上报一次，之后在 FCM token 刷新、界面语言变化、推送开关或系统权限变化时再报。500ms 内的多次触发合并成一次；与上次成功发出的内容相同就不发；失败只记日志、不提示、不自动重试，等下次触发。不收推送（开关关、没有系统权限、取不到 token）时 `push_token` 发空字符串（生成的模型会省掉 null）。`widget_installed` 在 F5b 之前固定为 false。
- **权限说明框**：居中弹窗（自己的宠物睡觉姿势、“朋友来信时叫醒你？”、说明只写谁做了什么不显示信的内容、“好的” / “以后再说”，点外面不关）。弹出前先写 prefs `push_prompt_shown`，每台安装最多一次；系统已授权时不弹、直接记为已问。触发：第一次加入小屋成功、分享页保存或分享海报之后、已在别人小屋（`inRoom`）的老用户进小屋页时。选“以后再说”之后只能在设置里打开。
- **推送开关**：prefs `push_enabled`（默认开）与系统权限组合成三种显示：开且有权限 → 开；关 → 关；开但系统不允许 → 开关显示关，下面写“系统里关掉了 PetBridge 的通知”和“去系统设置打开 ›”。拨开时系统还允许询问就弹系统框，否则打开本 App 的系统通知设置；回到前台时重查权限。开关只管系统推送，App 内横幅不受影响。
- **点击跳转**：后台点击与冷启动点击走同一套：会话就绪且房间列表加载完才跳，小屋还在列表里就先选中它；不在（被移除、解散）只去首页；会话变成未登录、挽留页或 onboarding 时丢弃。
- **App 内横幅**：只看实时帧（`member.joined`、`member.leaving`、`checkin.updated`、`message.new`），快照与补消息不弹。外观是效果图 A：状态栏下方左右 12 的白色圆角卡片（左边对方宠物，右边粗体昵称与一行文案），滑入、3 秒收起，向上划立即收起，点击选中小屋并打开对应页；新的替换旧的，不排队；减少动态效果时不滑动；出现时读屏播报文案。正在看的私聊、小屋通知页，或小屋 Tab 正选着这间小屋时不弹（信件横幅在小屋 Tab 照弹，因为小屋页不显示信）。`member.leaving` 的 `leaving_at` 为 null 时用“回心转意”文案。昵称缺失时写“搭子”。
- **Android 构建**：`compileSdk` 固定为 37（`flutter_local_notifications` 23 等依赖要求），`minSdk`、`targetSdk` 不变；开启 core library desugaring；通知小图标 `ic_stat_paw`（单色爪印），颜色 `#FF8A65`。FCM 仍用注册 token（`getToken` / `onTokenRefresh`）；`firebase_messaging` 17 推荐的 `register()` 给的是直发用的安装 ID，后端发不了。

### 15.2 深度链接与新用户安装

> **v1.28：深链还没有做。** `app_links` 没装，Android 的 App Links 与域名上的 `assetlinks.json` / `apple-app-site-association` 也都没配，点 `https://<域名>/j/{code}` 打不开 App。现在能用的是下表的“兜底”：海报上直接印验证码，验证码输入页可以粘贴验证码或整条分享链接（`invite_code.dart` 从链接里取出 `/j/` 后面的码），`/join?code=` 路由也已支持预填。下表是之后做深链时的方案，上线前再决定是否要做。

| 场景 | 方案 |
| :-- | :-- |
| 已安装用户点击分享链接 | Universal Links（iOS）/ App Links（Android）→ `/join?code=`；需要在域名上托管 `apple-app-site-association` 与 `assetlinks.json`（由后端 Caddy 提供） |
| 未安装用户点击链接 | 打开静态落地页（含商店跳转）；是否接入“延迟深度链接”归因服务（Branch / AppsFlyer OneLink）待定【假设】。注意 **Firebase Dynamic Links 已停止服务**，不要使用 |
| 兜底（必须有） | 新用户安装后，在验证码输入页提供“粘贴验证码”按钮，海报上直接显示验证码，保证即使没有深链也能入房 |
| 校验 | 所有链接入参用 `^[2-9A-HJ-NP-Z]{8}$` 校验后才使用 |

---

## 16. 性能与体积

| 指标 | 目标 |
| :-- | :-- |
| 冷启动到可交互 | 中端设备 ≤ 2 秒 |
| 安装包 | iOS ≤ 40MB；Android 使用 App Bundle，按 ABI 拆分，单设备下载 ≤ 30MB |
| 帧率 | 小屋场景 60fps（中低端 Android 真机验证） |
| 内存 | 小屋场景 ≤ 250MB |
| WS 重连后恢复 | ≤ 2 秒内状态一致 |

**手段**：

- 宠物（v1.11）与装扮（v1.13）由代码绘制，不占资源体积；不打包 CJK 字体；`--tree-shake-icons`。
- `const` 构造、`ref.watch(provider.select(...))` 精确订阅，避免大范围重建。
- 聊天列表使用 `ListView.builder`；动画层包 `RepaintBoundary`；图片使用 `cacheWidth/cacheHeight` 解码缩小。
- 启动路径只做必要初始化。v1.27：`runApp` 之前做 Firebase 初始化与 Crashlytics 挂钩（启动阶段的崩溃也要抓到）、读安装包版本、读“分享使用数据”开关（保证关掉后第一条事件都不发）；推送渠道、设备登记、Widget 同步在 `runApp` 之后。
- F6 代码检查（v1.27，未做真机测量）：每只宠物、装扮层与背景都有 `RepaintBoundary`；小屋动画在 App 进后台或小屋 Tab 不可见时停（`_OnScreen`：生命周期 + `TickerMode`）；消息列表用 `SliverChildBuilderDelegate` 懒构建；聊天 Tab 的会话列表行数很少（每间小屋不超过约 6 行），保留普通 `ListView`。没有发现需要改的地方。
- 使用 `flutter run --profile` + DevTools 在 **真机** 上测，不以模拟器为准；至少覆盖一台低端 Android。

---

## 17. 安全与隐私

| 事项 | 做法 |
| :-- | :-- |
| 令牌 | 仅存 secure storage；不写日志；登出清除 |
| 密钥 | 客户端不放任何 LLM 或第三方私钥，所有 AI 调用只走后端 |
| 传输 | 全程 HTTPS / WSS；证书固定（pinning）作为 P2，证书轮换成本高，先不做 |
| 混淆 | 发布构建使用 `--obfuscate --split-debug-info`，符号文件用 `firebase crashlytics:symbols:upload` 上传 Crashlytics（v1.27，见 19.3） |
| 深链/剪贴板 | 参数严格校验；不自动读剪贴板 |
| 日志 | release 不记录请求体、消息正文、验证码 |
| 分析 | 事件中不带消息内容、昵称、验证码、邮箱；不设分析用户 ID；用户可在设置中关闭分析（v1.27：“分享使用数据”，默认开，存本机 prefs，登出不清；关掉后封装层直接丢弃事件并关闭 SDK 收集）；崩溃报告不受这个开关控制，只记后端用户 ID；调试版不上报崩溃；若接入归因 SDK，评估 iOS ATT 与隐私清单影响 |
| 商店合规 | 填写 App Store 隐私营养标签与 Google Data Safety；**UGC 应用必须有举报、屏蔽、用户协议确认与联系方式**（Apple 审核指南对用户生成内容的要求），年龄分级按聊天功能如实选择 |
| 本地聊天数据（v1.14） | 每个用户一个 SQLite 文件（`<应用支持目录>/chat/<用户 id>.sqlite`），排除 Android 云备份与设备迁移；登出时删除。会话过期不删，之后换另一个用户登录时，上一个用户的文件仍留在设备上，直到该用户登出：隐私说明要如实写明 |
| 账号删除 | 设置内提供“删除账号”，二次确认后调用 `DELETE /me`，并清空本地全部数据（商店硬性要求）；v1.17：3 天反悔期与挽留页见 11.7；v1.19：App 外的网页删除入口见 11.8 |
| 数据导出（v1.19） | 设置内提供“导出我的数据”，下载 JSON 文件交给系统分享面板，见 11.8 |
| 审核账号 | 验证码只能通过 P2P 获得，**提交审核时必须在备注里提供一个有效的种子验证码和测试账号**，否则审核人员进不了小屋 |

---

## 18. 错误处理与降级体验

| 场景 | 体验 |
| :-- | :-- |
| 离线 | 不单独判断网络（不引入 `connectivity_plus`，v1.14），按下一行显示“重连中”；消息可发送并进入 outbox（自动补发）；已缓存内容可浏览 |
| WS 断线 | 3 秒后显示轻量“重连中”；自动重连与补消息；未发出的消息 F3b 起自动补发（v1.14） |
| 发送失败 | 消息气泡标“发送失败，点按重试”；不弹阻断式对话框；能否重试按第 12 章的结果表（v1.14） |
| 小屋通知当天已满 10 条（`RATE_LIMITED`，`reason=notice_daily`，v1.14） | 气泡标失败、可重试（第二天有效），提示“今天在这间小屋的通知已经发满了，明天再来”；私聊不受影响 |
| 私聊对方已离开小屋（v1.14） | 私聊页显示“TA 已离开这间小屋”，停用输入，历史可看 |
| 翻译中 | 卡片先显示原文，译文一栏为骨架屏（v1.9） |
| 翻译不可用 | 卡片显示原文 + “暂无法翻译”，不丢消息；不提供重试按钮，服务端自动重试，成功后卡片自动换成译文（v1.9） |
| 润色额度用尽 | 按钮置灰并提示“明天再来”（`QUOTA_EXCEEDED`，`reason=daily_quota`）；`minute_limit` 提示稍后再试，`global_budget` / `disabled` 提示润色暂时不可用（v1.9） |
| 发送时润色次数已用完 | 消息照常发出，轻提示“今天的润色次数用完了”（响应里 `polish_requested=false`，v1.9） |
| 润色被服务端回退（`polish_status = fallback`，v1.7） | 卡片显示基础译文，润色一栏标“未润色”，不弹提示、不提供重试 |
| 发送的内容被审核拦截（`CONTENT_BLOCKED`，v1.12） | 气泡标“消息未能送达”，不提供重试，不说明原因 |
| 收到 `message.removed`（v1.12） | 卡片直接消失，不弹提示 |
| 账号被停用（关闭码 4403 或 403 `ACCOUNT_DISABLED`，v1.12） | 清空 token，回到登录页并提示“账号已停用” |
| 账号在删除反悔期（403 `ACCOUNT_PENDING_DELETION`，或登录 / `GET /me` 的 `account_state = pending_deletion`，v1.17） | 不清 token，跳到挽留页（11.7）；WS 升级返回这个错误时不重连 |
| 数据导出失败或不完整（v1.19） | 删除临时文件，提示“导出没有完成，请稍后重试”；429 `export_hourly` 提示“导出太频繁了，请一小时后再试”；503 `NOT_READY` 提示“导出的人有点多，请稍后再试”（v1.20，11.8） |
| 验证码冷却 | 倒计时展示，输入框禁用 |
| 房间已满 | 友好提示，并提供“用我自己的验证码邀请朋友”入口 |
| 被房主移除 / 房间被解散 | 轻量提示“你已离开该小屋”，退回首页；不展示原因与操作者（见 11.6） |
| 自助补码被拒（`CODE_ISSUE_LIMIT`） | 按 `details.reason` 展示对应文案，按钮不进入加载死循环 |
| 服务繁忙（503/`RATE_LIMITED`） | Toast 提示并按 `Retry-After` 退避，不连续自动轰炸 |
| 房间不存在或已无关（`ROOM_NOT_FOUND`） | 刷新房间列表，退回首页 |
| 未完成 onboarding（`ONBOARDING_REQUIRED`） | 刷新 `/me`，会话回到 `needsOnboarding`，跳转 onboarding |
| 已在该房间（`ALREADY_MEMBER`） | 用 `details.room_id` 直接进入该房间 |
| 版本过旧 | 全屏强制更新页（v1.27：盖在路由外层，对话框也挡住；宠物闭眼打瞌睡 + “有新版本啦”），按钮先开 `market://`，打不开再开 Play 网页 |
| 未捕获异常 | 全局 `FlutterError.onError` / `PlatformDispatcher.onError` 上报 Crashlytics（v1.27）；release 版 `ErrorWidget.builder` 换成兜底组件“这里出了点问题 / 回到首页”，不出现灰块；调试版保留红屏 |

---

## 19. 埋点、测试与发布

### 19.1 埋点（与 PRD 12.3 对应）

`signup_complete`、`mbti_selected`、`quiz_started`、`code_issued`、`code_shared`（带渠道）、`code_entered_success/fail`（带失败原因）、`room_joined`、`message_sent`（带是否润色、是否短语）、`polish_toggled`、`original_viewed`、`pet_tapped`、`checkin_done`、`widget_added`、`push_permission_result`、`report_submitted`。统一在 `core/analytics` 封装，业务代码不直接依赖具体 SDK。

v1.27 参数与触发点（只在成功之后记，失败只记 `code_entered_fail`）：

| 事件 | 参数 | 何时 |
| :-- | :-- | :-- |
| `signup_complete` | `method`：google / dev / unknown（重启过） | onboarding 提交成功 |
| `mbti_selected` | `via`：picked / quiz | 同上，与 `signup_complete` 一起记 |
| `quiz_started` | — | MBTI 页点“不确定” |
| `code_issued` | `source`：auto（入房奖励码，每个一条）/ self（自助补码） | 拿到新码 |
| `code_shared` | `channel`：save / system_share | 保存成功；系统分享没被取消 |
| `code_entered_success` / `code_entered_fail` | 失败带 `reason`（错误码） | 输入验证码入房 |
| `room_joined` | `via`：code / own（自己的小屋从只有自己变成有人，两次刷新之间看到） | 入房成功 |
| `message_sent` | `kind`：dm / notice，`polished`，`phrase`（布尔，发给 Firebase 时转 1 / 0） | 服务端收下，离线补发也只记一次 |
| `polish_toggled` | `on` | 切换润色开关 |
| `original_viewed` | — | 卡片切到“原文” |
| `pet_tapped` | `own` | 点宠物（含被限流没发出去的） |
| `checkin_done` | — | 打卡成功 |
| `widget_added` | — | 桌面 Widget 由无到有（上次检查的结果存 prefs，App 关着时加的也算） |
| `push_permission_result` | `granted` | 系统权限框的结果 |
| `report_submitted` | `target`：message / user，`reason` | 举报提交成功 |

用户属性：`env`、`ui_lang`、`native_lang`。不设用户 ID，不记 MBTI。

### 19.2 测试策略

| 类型 | 重点 |
| :-- | :-- |
| 单元测试 | `reduceRoom`（去重、乱序、缺口、resync）、验证码格式化与校验、outbox 状态流转、会话状态机；v1.14：消息合并与会话归属、补消息（`sync_cursor`、对账、并发快照）、未读 |
| Widget / Golden | 信使卡片的各状态（翻译中、基础译文、已润色、原文、不可用）、验证码输入页的各错误态、分享海报、会话列表、私聊页与小屋通知页（v1.14）、五语言长文案溢出检查。F1 的 golden 只做分享海报（用测试字体，避免 Windows 与 CI 字体渲染不一致），其余用 widget 测试覆盖（v1.10）。v1.28 现状：golden 有分享海报、16 只宠物表、装扮（单件、未解锁、装扮页、全部摆出），图放在各测试目录的 `goldens/`；信使卡片、会话列表等用 widget 测试，没做 golden；五语言溢出检查还没有 |
| 集成测试 | 计划：`integration_test` 对本地后端（本机原生 PostgreSQL + Memurai，go-task 启动）跑通：登录 → onboarding → 入房 → 发消息 → 收到事件。v1.28：**还没建**，这条链路现在靠后端的 `task smoke` 加两台设备手测（19.5 联调清单） |
| 真机矩阵 | iPhone SE 与较新机型各一台；Android：一台低端机、一台主流机；每次发版手测核心流程 |
| 手动脚本 | 断网/弱网、杀进程重启、前后台切换、后端重启时重连 |

### 19.3 发布流程

- 三套环境：计划 `dev` / `staging` / `prod`，用 `--dart-define-from-file` 注入域名与开关，三个独立 Bundle ID 便于同机并存。v1.28 现状：只有一个入口 `main.dart`、一个包名 `io.github.jinheng0301.petbridge`，Android 没有配置 flavor，环境只靠 env 文件区分；staging / prod 的 env 文件、flavor 与各自的 Firebase 项目在有预发环境后再做。
- 版本号：语义化版本 + build number，写在 `pubspec.yaml` 的 `version`（v1.30：第一个内测包是 `1.0.0+2`）；没有 CI，发版时手动加。
- CI：计划 GitHub Actions 跑 `analyze` + 测试 + 契约生成无差异检查，打包签名交给 Codemagic / Fastlane，产出分发到 TestFlight 与 Play 内测轨道。v1.28：**都还没建**，`flutter analyze` 与 `flutter test` 在本机跑，打包、上传 Play 与崩溃符号都手动。
- 灰度：按地区逐步放量（先台湾，再日韩）；预留 1–7 天商店审核时间，**首次提审预计会被问及 UGC 与 AI 内容，提前准备好说明**。
- 强制更新：见 9.2 节与第 18 章，接口见后端 TRD 第 8、9 章。发版时 `pubspec.yaml` 的 `version` 就是比较用的版本号；后端 `MIN_APP_VERSION` 调高后，低于它的版本会被挡在强制更新页（v1.27）。
- 崩溃符号（v1.27，手动）：`flutter build appbundle --release --obfuscate --split-debug-info=build/symbols`，然后 `firebase crashlytics:symbols:upload --app=<Firebase Android App ID> build/symbols`。还没有自动化。
- 内测 APK（v1.30，没有上架、没有部署时让别人下载安装）：
  - **签名**：release 用正式密钥签名。`android/app/build.gradle.kts` 读 `android/key.properties`（`storeFile`、`storePassword`、`keyAlias`、`keyPassword`），该文件与 `.jks` 都不进仓库，模板是 `android/key.properties.example`。没有这个文件时退回 debug 密钥并在构建日志告警，这样的包不能发给测试者（换一台电脑签名就变，无法覆盖安装）。密钥与密码另外备份，丢了就发不出能覆盖安装的更新。
  - **SHA-1**：正式密钥的 SHA-1 要登记到 Google Cloud 的 Android OAuth 客户端（包名 `io.github.jinheng0301.petbridge`，debug 的那个保留）和 Firebase 项目设置，否则测试包里 Google 登录失败。以后上架 Play 并启用 Play 应用签名时，还要再登记 Play 的 SHA-1。
  - **后端地址**：后端仍在本机，经 ngrok 固定域名对外（后端 TRD 15.5）。release 包不允许明文流量，所以必须用 https / wss；地址写在 `env/tester.json`（19.4）。测试期间电脑、后端与 ngrok 都要开着。
  - **打包**：先把 `pubspec.yaml` 的 `version` 加一（每个新包都加，覆盖安装与强制更新都靠它），再执行 `flutter build apk --release --dart-define-from-file=env/tester.json --obfuscate --split-debug-info=build/symbols`，产物在 `build/app/outputs/flutter-apk/app-release.apk`，然后照上一条上传崩溃符号。
  - **分发**：主要用前端仓库的 GitHub Release（仓库公开，拿到链接的人都能下载）：`gh release create v<版本>-<build> <apk>`，附件名固定为 `PetBridge.apk`（上传前先把文件改成这个名字；`文件#名字` 只改显示名、不改文件名）。固定下载链接 `https://github.com/jinheng0301/PetBridge_frontend/releases/latest/download/PetBridge.apk` 永远指向最新一版。标签不能带 `+`（如 `v1.0.0+2`）：`latest` 跳转时不转义 `+`，GitHub 会把它读成空格而返回 404，所以写成 `v1.0.0-2`。只给特定的人时也可以用 Firebase App Distribution（填测试者邮箱，收到邀请与更新提醒）。测试者要允许“安装未知来源应用”，Play Protect 提示时选“仍然安装”。
  - **强制更新**：测试期间不调高后端 `MIN_APP_VERSION`。强制更新页的按钮跳 Play 商店，App 没上架时测试者会卡在那一页；要大家更新就直接发新包。

---

### 19.4 环境配置（`--dart-define-from-file`）

Flutter 没有 `.env` 机制，用 JSON 文件加 `--dart-define-from-file` 在构建时注入，代码里用 `String.fromEnvironment` 读取。统一封装在 `config/env.dart`，业务代码不直接读取。

| 文件 | 用途 | 入库 |
| :-- | :-- | :-- |
| `env/dev_android.json` | Android 模拟器连本机后端 | 是 |
| `env/dev_ios.json` | iOS 模拟器连本机后端（有 Mac 后再建） | 是 |
| `env/local.example.json` | 真机连电脑局域网 IP 的模板（`192.168.x.x` 占位，README 说明自行替换，v1.11） | 是 |
| `env/local.json` | 真机连电脑局域网 IP（每人不同；由 `env/local.example.json` 复制而来） | 否，已在 `.gitignore` |
| `env/tester.example.json` | 内测 APK 的模板（v1.30）：ngrok 的 https / wss 地址占位，`DEV_LOGIN` 为 false | 是 |
| `env/tester.json` | 内测 APK 实际用的地址（由 `env/tester.example.json` 复制而来，19.3） | 否，已在 `.gitignore` |
| `env/staging.json` | 预发（有预发环境后再建） | 是 |
| `env/prod.json` | 线上（上线前再建） | 是 |

F0 只有 `env/dev_android.json` 与 `env/local.json`，键随功能逐步加入（F2 起另有入库模板 `env/local.example.json`，v1.11）：

```json
{
  "ENV": "dev",
  "API_BASE_URL": "http://10.0.2.2:8090/api/v1",
  "GOOGLE_SERVER_CLIENT_ID": "234594731344-fkbbq90jse9giqlmlkrn3qgjn3om9c8r.apps.googleusercontent.com",
  "DEV_LOGIN": true,
  "APPLE_LOGIN_ENABLED": false,
  "SHARE_BASE_URL": "https://petbridge.example.com",
  "PRIVACY_URL": "",
  "TERMS_URL": ""
}
```

`SHARE_BASE_URL` 在 F1 加入，先用占位地址，上线前换成真实域名（v1.10）。`WS_URL` 在 F2 加入（v1.11）：模拟器 `ws://10.0.2.2:8090/api/v1/ws`（v1.4 起与 REST 同一基础路径），真机把 `API_BASE_URL` 与 `WS_URL` 的主机换成电脑的局域网 IP，后端需监听 `0.0.0.0`（后端 `.env` 设 `APP_HOST=0.0.0.0`）；debug 构建已允许明文 HTTP / WS。v1.28：`APP_VERSION` 已不用（v1.27 起版本取自安装包）；原计划的 `SENTRY_DSN`、`ANALYTICS_ENABLED` 不加：崩溃用 Crashlytics、配置在 `google-services.json`，分析开关在 App 设置里（17 章）。现有键就是下表这些，`env/dev_android.json` 全部都有。

| 键 | 含义 |
| :-- | :-- |
| `ENV` | dev / staging / prod，用于日志与埋点区分 |
| `API_BASE_URL`、`WS_URL` | 与后端 TRD 第 8、9 章的路径一致 |
| `SHARE_BASE_URL` | 分享海报二维码与深链的域名（上线前替换为真实域名） |
| `PRIVACY_URL`、`TERMS_URL` | 隐私政策与用户协议的网页（v1.21）；为空时设置页与登录页不显示对应链接，开发期留空 |
| `DEV_LOGIN` | 为 true 时登录页才出现“开发登录”入口；staging 与 prod 为 false，并用 `const bool.fromEnvironment` 让该分支在发布包里被剔除 |
| `GOOGLE_SERVER_CLIENT_ID` | Google OAuth **Web 客户端** ID（非机密），传给 `google_sign_in` 的 `serverClientId`，与后端 `GOOGLE_CLIENT_ID` 相同；Android 端另需在 Google Cloud 登记包名 `io.github.jinheng0301.petbridge` + 签名 SHA-1 的 Android 客户端 |
| `APPLE_LOGIN_ENABLED` | false 时 Apple 按钮点击只提示“即将开放” |

**规则**：客户端不放任何密钥（与第 17 章一致）。Google / Apple 登录用到的 Client ID 与 Firebase 配置文件属于平台工程配置，不是机密。计划按 flavor 放在各自目录（`google-services.json`、`GoogleService-Info.plist`），dev、staging、prod 使用不同的 Firebase 项目；v1.28 现状：只有一个 Firebase 项目，`android/app/google-services.json` 不进仓库（15.1），iOS 还没配。

### 19.5 本地开发与联调

先在本地和后端跑通，再进预发。

1. **启动后端**：按后端 TRD 15.5 执行 `task up`、`task migrate`、`task seed`、`task dev`（Windows 用 go-task）；测聊天还要另开 `task worker`，否则译文不会回来（v1.14，`AI_PROVIDER=fake`）。
2. **生成 API 客户端**：`dart run swagger_parser` 后 `dart run build_runner build`。
3. **启动 App**：

```
flutter run --dart-define-from-file=env/dev_android.json
flutter run -d <真机ID> --dart-define-from-file=env/local.json
```

4. **登录**：dev 构建的登录页有“开发登录”，输入种子邮箱（如 `dev-a@local`）即可，调用后端 `POST /auth/login/dev`，不需要 Apple / Google 账号。后端只回应本机直连的开发登录（v1.31），所以只有模拟器（`10.0.2.2`）能用；局域网真机（`env/local.json`）与经 ngrok 的内测包会收到 404，只能用 Google 登录。模拟器与内测真机可以同时连同一个后端，不用改后端 `.env`。
5. **多人联调**：开两个设备（Android 模拟器 + iOS 模拟器），分别登录种子用户 A、B；用种子验证码 `DEVA2345` 测试入房。

**本机后端地址**

| 运行位置 | 后端地址 | 备注 |
| :-- | :-- | :-- |
| Android 模拟器 | `http://10.0.2.2:8090` | 模拟器访问宿主机的固定地址；端口以后端 `.env` 的 `APP_PORT` 为准（默认 8090） |
| iOS 模拟器 | `http://localhost:8090` | 需要 Mac |
| 真机（同一 Wi-Fi） | `http://<电脑局域网 IP>:8090` | 后端监听 `0.0.0.0`，防火墙放行 8090 |
| Android 真机（USB） | 先执行 `adb reverse tcp:8090 tcp:8090`，再用 `http://localhost:8090` | 不依赖 Wi-Fi |

**明文流量**：本地后端是 `http` 与 `ws`，不是 `https` 与 `wss`。Android 只在 debug 的 manifest（`android/app/src/debug/AndroidManifest.xml`）里允许明文流量，profile 与 release 不允许（v1.28 按实际改写，原写“debug 与 profile”）；iOS 还没配，以后只在开发构建加本地网络例外。

**联调清单**

| 场景 | 怎么测 | 预期 |
| :-- | :-- | :-- |
| 入房 | 用 `DEVA2345` | 进入小屋，拿到奖励验证码 |
| 实时同步 | 两个设备同时在线 | 对方宠物的状态与点击动作立刻出现 |
| 跨语言消息 | 日语用户私聊韩语用户 | 先看到原文与“翻译中”，再变成译文，可切换原文；小屋通知和第三人那里看不到（v1.14） |
| 小屋通知（v1.14） | A 发小屋通知，当天发到第 11 条 | 其他人都收到公告卡片、各看自己母语的译文；第 11 条被拒并提示明天再来，私聊不受影响 |
| AI 降级 | 后端设置 `FAKE_AI_FAIL_RATE=1` | 卡片显示原文 + “暂无法翻译”，没有重试按钮；改回 0 并重启 worker 后自动换成译文（服务端约 10 分钟重试一次，v1.14） |
| 后台补消息（v1.14） | B 按 Home 键，A 连发 3 条，B 回到 App | 3 条都在、不重复，译文都已更新 |
| 断线重连 | 停后端或开飞行模式 | 3 秒后出现“重连中”，恢复后自动补消息；未发出的消息 F3b 起自动补发（v1.14） |
| 后端重启 | 重启 api | 客户端无感重连 |
| 离线发送 | 飞行模式下发送 | F3a：标“发送失败，点按重试”，重试后只有一条；F3b：显示“待发送”，恢复后自动补发，不重复，杀进程再打开仍在（v1.14） |
| 未成年人规则 | 用种子用户 F | 聊天 Tab 只有小屋通知，没有私聊入口；F 不能加入成年人的小屋，成年人也不能加入 F 的小屋 |
| 房主移除成员 | A 的小屋里 B 已入房，A 移除 B | B 的设备收到 `room.kicked` 并退回首页；B 用同一房间的新码入房得到 `CODE_INVALID` |
| 解散与补码 | A 的小屋满员后解散，再自助补码 | 其余成员全部被移出；A 可再生成验证码；超出每日上限时按原因显示文案 |
| 别人加入我的小屋 | B 用 A 的码入房，A 停留在单人页 | A 无需操作，自动从 `solo` 切换到 `inRoom` |
| 推送、Widget | 需要真机 | 推送用 FCM 控制台发测试消息；Widget 在模拟器可先测静态展示 |

**测试命令**：`flutter test` 跑单元、widget 与 golden 测试（改了 golden 用 `flutter test --update-goldens`）；`flutter analyze` 做静态检查。集成测试还没建（19.2）。

## 20. 开发排期与里程碑（单人，前后端交错，约 16 周）

| 周 | 后端（对应后端 TRD 第 17 章） | 前端 | 里程碑 |
| :-- | :-- | :-- | :-- |
| W1–2 | B1 骨架、B2 登录与 onboarding | F0 项目骨架、主题、i18n、网络层、契约生成、登录页（Google + 开发登录；Apple 只做按钮与接口层，v1.3 起延后），onboarding 全流程提前到此阶段 | 能登录并创建用户 |
| W3–4 | B3 验证码与入房事务 | F1 验证码输入、背包（含今日剩余补码次数）、分享海报（保存与系统分享）、小屋 Tab 成员列表（F2 换成场景）；onboarding 与占位宠物已在 F0 完成（v1.10） | **核心机制跑通（M1）** |
| W5–6 | B4 WS 与事件分发（订阅快照、presence 在线 / 离线、`pet.tap`） | F2 分两段（v1.11）：**F2a 实时与场景**——WsClient、reducer、小屋场景与座位、16 只代码绘制宠物、presence（离线显示为睡觉）、点宠物卖萌；**F2b 管理与退出**——房主管理（11.6）与退出小屋（v1.10 从 F1 移入）。验收设备：安卓模拟器 + 一台安卓真机，互相看到对方宠物上线、下线 | 多人实时可见（M2） |
| W7–8 | B5 消息与 AI 网关（v1.16 为 F3 补会话筛选、小屋通知上限与 `delivery` 可空契约） | F3 分两段（v1.14）：**F3a 会话与收发**——本地库与合并、补消息、会话列表、私聊页、小屋通知页、信使卡片、发送与手动重试；**F3b 增强**——离线自动补发、未读、常用短语、AI 润色（发送方开关与接收方按钮） | **跨语言消息可用（M3）** |
| W9–10 | B6 审核、举报、打卡装扮（后端 v1.14 拆为 B6a 合规、B6b 养成，v1.15 均已完成） | F4 打卡、装扮、举报屏蔽、设置、账号删除、分享海报 | 功能完整的内测版（M4） |
| W11–12 | B7 推送、Widget 快照（v1.16：B7a 触达已完成；v1.17：B7b 合规已完成） | F5 推送、深链、**Widget（iOS + Android）**；v1.25：F5a 推送已完成；v1.26：F5b Android Widget 已完成，iOS Widget 与深链待做 | 外部依赖对接完成 |
| W13–14 | B8 压测与演练 | F6 性能优化、真机兼容、埋点、替换正式美术资源；v1.27：强制更新、Crashlytics、Analytics 与开关已完成，性能代码检查无需改动，真机测量与正式美术待做 | 压测与性能达标 |
| W15 | 联调修复 | 内测（TestFlight / Play 内测），修 bug | 内测反馈清零 |
| W16 | 灰度准备 | 提审、灰度上线 | **灰度发布（M5）** |

**关键依赖**（v1.11 调整）：宠物已改为代码绘制（F2），不再依赖美术资源；正式美术与 Widget 的静态图（v1.26：34 张宠物图 + 地毯，由代码导出）仍可在 F6 替换（外包或采购），没有按时交付也不阻塞上线。

**砍功能顺序**（超期时）：暗色模式（已排除）→ MBTI 修改 → 手机号登录 → 装扮 → Widget 直连拉取 → 深度链接归因；**不砍**：验证码、小屋、跨语言消息、举报屏蔽、账号删除、降级体验。

---

## 21. 假设、风险与待确认

### 21.1 假设与待确认

1. 界面语言默认等于母语，设置中可分开。
2. ~~极简测试题数~~：**已确认并同步**，PRD v1.4 已改为 4 题（每维度 1 题）。
3. 小屋为 2D（Flutter + `CustomPainter` 代码绘制，v1.11 起不用 Rive），不使用 3D 或游戏引擎；3D 列为后续版本。
4. 分享只用系统分享面板 + 海报，不接入各社交平台 SDK。
5. Widget MVP 采用“App 写入 + 静默推送”，Widget 直连拉取列为 P1。
6. 延迟深度链接（Branch / AppsFlyer）是否接入待定；兜底是手动输入与粘贴按钮。
7. **强制更新机制已在后端补充**：后端 TRD 第 8 章增加 `UPGRADE_REQUIRED`（HTTP 426），第 9 章 `hello` 下发 `min_app_version`；客户端按 9.2 节与第 18 章的约定展示强制更新页。
8. 平台下限为 iOS 15+ / Android 8+，与 PRD 非功能指标一致。
9. 中国大陆暂不首发（已确认），其 Android 推送与分发不在 MVP 范围。
10. 美术资源规范（第 10.3 节）需先于美术开工与你确认，避免返工。
11. **Apple 登录延后**（v1.3）：目前没有 Mac 与 Apple 开发者账号，开发期只在 Android 上测试。App Store 要求提供第三方登录的 App 同时提供 Apple 登录，所以**上架 iOS 前必须补齐**，不能砍。
12. 宠物资源按 `pet_type`（如 `happy_shiba`）命名，而不是按 MBTI：后端 `MemberInfo` 只返回 `pet_type`（v1.3）。
13. **翻译失败不提供手动重试**（v1.9，对应 PRD v1.8）：服务端 24 小时内自动重试，卡片收到 `message.translated` 后自动换成译文；发送失败（outbox）的重试入口不受影响。
14. 已读状态（`POST /deliveries/{id}/read`）随 B7 / Widget 一起做（v1.9），F3b 的未读先在本地计算、只存本机（v1.14）；v1.16：B7a 没做已读，未读继续只在本机。
15. F3 聊天（v1.14，对应 PRD v1.12）：私聊按成员分会话、全屋消息放小屋通知、群聊放第二版（用户决定）；小屋通知每人每间小屋每天 10 条；会话属于小屋、不跨小屋合并；小屋通知页按旧到新排列；润色开关离开页面即复位；未读与草稿只在本机；不引入 `connectivity_plus`，不加 REST 层自动重试；聊天内容不上云备份。
16. 推送与 Widget（v1.16，对应后端 TRD v1.18 / PRD v1.14）：通知只写事件不带内容；离线时系统通知要震动，在线时弹不震动的 App 内横幅（不进通知栏）；Widget 显示发信人昵称不显示内容；已读状态仍不做，未读继续只在本机（用户决定或认可）。
17. F5b Widget（v1.26，对应 PRD v1.21）：先做 Android；样子与 App 小屋一致；隐私模式隐藏昵称；关掉推送的设备只在打开 App 时更新 Widget；后台刷新不续期令牌（用户决定或认可）。
18. 文档与代码对齐（v1.28）：前端功能全部完成后按代码核对全文。跨 feature 的引用规则没有遵守（presentation 约 60 处、data 6 处、`shared` 1 处），**用户决定按现状改文档**，不改代码（4.3）。另外照实记下还没做的：深链（15.2）、CI、集成测试、staging / prod 环境与 flavor（19.2、19.3）、Apple 登录依赖；`freezed` 与 `riverpod_generator` 两组依赖装了没用，可以删。

### 21.2 主要风险

| 风险 | 应对 |
| :-- | :-- |
| Widget 原生工作量被低估 | 独立排期 2 周，放在后期；先做“静态展示”，直连拉取留 P1 |
| 美术资源延期 | 全程占位宠物，统一动画接口，资源到位即替换 |
| iOS 后台 WS 被系统挂起 | 不依赖后台长连接，依赖推送 + 前台恢复时补发 |
| 低端 Android 掉帧 | 控制同屏动画数量，真机早测，必要时降级为静态宠物 |
| 商店审核卡 UGC / AI | 提前具备举报、屏蔽、协议、账号删除、审核账号与种子验证码 |
| 一人兼顾两端导致状态不同步 | 契约生成、后端的契约测试、联调用同一套本机环境（原生 PostgreSQL + Memurai）；前端 CI 还没有（v1.28） |

---

## 22. 与 PRD、后端 TRD 的对应关系

| PRD 需求 | 前端章节 | 依赖的后端章节 |
| :-- | :-- | :-- |
| F1 注册与 MBTI 宠物 | 6、11.1、10 | 7.1、第 8 章 |
| F2 验证码与裂变 | 11.2、11.3、15.2 | 7.2、12.1 |
| F3 小屋 5 人实时、房主管理、举报与屏蔽 | 9、10、11.4、11.6 | 7.3、7.8、7.9、第 9 章 |
| F4 AI 信使、内容安全 | 11.4、12（outbox）、18 | 7.4、7.9、第 10 章、12.2 |
| F5 养成、Widget、推送 | 11.5、14、15.1 | 7.5、7.6、7.7 |
| 多语言 | 13 | — |
| 非功能：实时、性能、兼容 | 9、16 | 第 2 章 |
