# 前端技术设计文档（TRD）变更记录：PetBridge（Flutter）

> 本文收录《前端技术设计文档（TRD）：PetBridge（Flutter）》每个版本的变更说明，新版本写在最上面。正文只描述当前设计；正文中的“（v1.x 新增）”等标记指向这里对应版本的说明。

---

## V1.32 变更说明

首页退出确认。对齐 PRD v1.26 与后端 TRD v1.34。

**用户的决定**：在四个主要页面要退回桌面时先弹框确认；框要生动可爱，配上用户自己的宠物。

**本文的改动**：版本格（对应 PRD v1.26、后端 TRD v1.34）；6.2 路由表 `/home` 一行。

**代码**：`HomeShell` 外包 `PopScope(canPop: false)`，`onPopInvokedWithResult` 在 `didPop == false` 时弹框（防重入）；新增 `lib/features/home/presentation/exit_dialog.dart`：`showGeneralDialog` 缩放弹入（`easeOutBack`），卡片 32 圆角，用户的 `PetView` 放在卡片顶上的圆形底座里，弹入后与每次点击时 `cuteTick` 加一；宠物未知时显示爪印图标；主按钮“再陪我一会”（`FilledButton`）、次按钮“下次见”，返回 true 时 `SystemNavigator.pop()`。新文案 `home_exit_title`、`home_exit_body`、`home_exit_stay`、`home_exit_leave`（五种语言）。测试：`home_shell_test.dart` 新增四个 Tab 各按一次返回都弹框并显示宠物、“再陪我一会”留下、“下次见”调用 `SystemNavigator.pop`、设置页按返回只关闭设置页。

---

## V1.31 变更说明

模拟器与内测真机同时使用。对齐 PRD v1.25 与后端 TRD v1.30。

**起因**：内测时后端 `.env` 关掉了开发登录（`DEV_LOGIN_ENABLED=false`），模拟器点“开发登录”收到 404（路由没注册），真机的 Google 登录正常；之前两种场景要来回改 `.env`。

**用户的决定**：真机和模拟器都要能正常使用；做法是后端的开发登录只回应本机直连的请求。

**本文的改动**：版本格（对应 PRD v1.25、后端 TRD v1.30）；19.5 第 4 条写明开发登录只在模拟器上可用。

**代码**：前端不改；README 的 B、C 两种场景改为同一份后端 `.env`、可同时进行。

---

## V1.30 变更说明

内测 APK：没有部署服务器时，把 Android 安装包发给别人安装。对齐 PRD v1.24 与后端 TRD v1.29。

**用户的决定**：现在没有部署服务器，也要能导出 APK 让别人下载；后端留在本机，经 ngrok 对外；要一个点开就能下载的链接，发布到前端仓库的 GitHub Release。

**本文的改动**：版本格（对应 PRD v1.24、后端 TRD v1.29）；第 3 章“CI / 分发”一行；19.3 新增“内测 APK”一条（签名、SHA-1 登记、后端地址、打包、分发、强制更新）；分发用 GitHub Release，附件固定叫 `PetBridge.apk`、标签不带 `+`（第一次发布用了 `v1.0.0+2`，`latest` 链接 404，已改为 `v1.0.0-2`）；19.4 环境文件表加 `env/tester.example.json`、`env/tester.json`。

**代码**：`android/app/build.gradle.kts` 的 release 读 `android/key.properties` 签名，没有该文件时退回 debug 密钥并在构建日志告警；新增模板 `android/key.properties.example`、`env/tester.example.json`；`.gitignore` 加 `env/tester.json`、`android/key.properties`、`*.jks`、`*.keystore`。

**我替用户定的（可推翻）**：没有 `key.properties` 时退回 debug 密钥而不是直接失败（本机 `flutter run --release` 不受影响）；测试包 `DEV_LOGIN` 为 false；`ENV` 仍写 `dev`（还没有 staging）；测试期间不调高 `MIN_APP_VERSION`。

---

## V1.29 变更说明

小屋通知的回复与表情、通知中心。设计见 `docs/superpowers/specs/2026-12-10-notice-replies-inbox-design.md`，计划见 `docs/superpowers/plans/2026-12-10-notice-replies-inbox.md`。对齐 PRD v1.23 与后端 TRD v1.28。

**用户的决定**：① 每条小屋通知下面可以回应楼主：点表情或打字回复。② 回复全屋公开，AI 只翻译、不润色。③ 固定 6 个表情（👍 ❤️ 😂 😮 😢 🙏）；有人回复时只推送给楼主。④ 加一个通知中心：聊天页右上角的铃铛，收集所有通知，**私信不进**；未读有底色和红点，已读后恢复普通样式；现有手机推送保留不变。⑤ 通知中心跨所有小屋、点一条就跳到对应地方并算已读、有“全部已读”、表情合并成一条、取消表情不删记录、保留 30 天、铃铛只显示红点、自己的动作不进自己的通知中心。⑥ 实现方式：回复复用消息管线（带 `parent_id`），通知中心在事件发生时写入记录（不在打开时临时拼）。

**本文的改动**：版本格；6.2 路由表新增 `/room/:id/notice/:messageId/replies` 与 `/inbox`；新增 11.10。

**代码**：重新生成 `lib/gen`（`parent_id`、表情、通知中心）；`ReplyConversation`（会话键 `reply:<通知 id>`）与 `ChatStore.watchReplySummary`、`watchLast` / `watchUnread` 排除回复；`ChatRepository` 读回复、发送带 `parent_id`；`SendNotice.replyDaily`，`MESSAGE_NOT_FOUND` 不可重试；`ReplySection`、`RepliesPage`；`reactionsProvider`、`ReactionRepository`、`ReactionBar`、`realtimeFramesProvider`；`features/inbox`（`InboxRepository`、`inboxUnreadProvider`、`inboxProvider`、`InboxPage`、`InboxBell`），聊天页顶栏加铃铛；新文案 25 条（五种语言）；测试夹具 `messageJson` 带 `parent_id`。

**我替用户定的（可推翻）**：回复不进本地库新列、不升 schema，靠会话键区分（对账不会误删回复）；回复不弹 App 内横幅；表情帧直接从 WS 客户端取、不改 `RealtimeCoordinator`；点新通知、表情只打开通知页，暂不滚到那一条；ja / ko 新文案待母语者检查。

**联调修正（2026-12-11）**：① 点铃铛被送回首页：`redirectFor` 对 `ready` 是白名单，`/inbox` 漏加，已补上并加 `redirect_test`（6.1、6.2）。② 重新生成 `lib/gen`：`MessageView.parent_id` 改为可选（后端契约同步修改），服务端缺这个字段时消息按顶层处理，不再整条解码失败、发送显示“未发送”（11.10；`contract_decode_test`、`chat_repository_test` 补用例）。③ 点表情被服务端拒绝时，界面退回的同时弹 SnackBar 说明原因（11.10；`reaction_bar_test`）。私聊的逻辑没有改动。

---

## V1.28 变更说明

前端功能（F0–F6）全部完成后，按代码重新核对全文，把一直停在早期计划的“骨架”章节改成现状，做法与后端 TRD v1.25 相同。只改文档：不改代码、不改接口，后端与 PRD 不用改。对齐 PRD v1.22 与后端 TRD v1.27。

**用户的决定**：跨 feature 的引用没有遵守 4.3 的规则，**按现状改文档**，不改代码。

**本文的改动**：

1. 版本格。
2. 第 3 章技术选型：provider 全部手写（没有用 `riverpod_generator`）；本地模型手写不可变类与 `sealed class`（没有用 `freezed`）；生成客户端是 `retrofit` + `json_serializable`；没有用 `lottie`、`alchemist`；`sign_in_with_apple` 与深链 `app_links` 还没装；CI / 分发还没建；补上 `material_ui`、`gal`、`package_info_plus`、`permission_handler`、`url_launcher`、`path_provider`、`fake_async`。
3. 4.1 架构图：会话改为 `sessionControllerProvider`，reducer 改为 `reduceRoom`，drift 表名按实际，补 Firebase，去掉 `app_links`。
4. 4.2 分层：只有一个入口 `main.dart`；没有 `models/` 目录，模型就近放在 `application/`；`core` 补 monitoring、安装 ID、版本与强制更新、时钟；`shared` 只有 `widgets/`；`gen` 没有 CI 校验。
5. 4.3 依赖规则按现状改写（见下）；实时编排在 `features/room/application/`（`RealtimeCoordinator` + `reduceRoom`），原写的 `app/event_reducer/`、`RoomEventReducer` 不存在。4.4 说明 `features/widget/domain/` 不是一层业务逻辑。4.5 两张时序图的参与者同步。
6. 第 5 章：对照表与目录树整段重写，按代码列出；新增 `features/push/`、`features/widget/`（原写 `widget_bridge`）；列出原写但不存在的文件与目录。
7. 6.1：会话是五态（多了 `SessionPendingDeletion`），`Me` 在会话里，没有 `meProvider`。6.2：补 `/onboarding/quiz/result`、`/room/:id/decor`；深链标为未做，`/join?code=` 预填已支持。
8. 第 7 章：provider 表改为实际名字（`sessionControllerProvider` 取代 `authControllerProvider` / `meProvider` / `sessionProvider`，没有 `nativeLangProvider`），补打卡、屏蔽、导出、推送、Widget、埋点、强制更新几组；reducer 规则标题改为 `reduceRoom`。
9. 8.1 拦截器表按实际顺序重写：`AppVersion → DeviceId → Auth → ErrorMap → CrashReport → AccountState → Log`；8.2 两条过时说明同步。
10. 第 12 章 drift 表名改为 `messages`、`outbox`、`room_sync`、`conversations`、`phrases`；第 13 章五语言 golden 标为还没有。
11. 15.2 开头说明深链还没做、现在靠哪些兜底。
12. 19.2 golden 现状、集成测试未建；19.3 只有一个入口与包名、没有 flavor 与 CI、版本号手动加；19.4 删去 `SENTRY_DSN`、`ANALYTICS_ENABLED` 与 `APP_VERSION` 的说法，Firebase 配置现状；19.5 明文流量只在 debug manifest、测试命令；21.2 一条风险的应对。
13. 21.1 新增第 18 条。

**跨 feature 引用的现状（4.3 原规则：feature 之间不 import 对方的 presentation 与 data，`shared` 不 import feature）**：

- presentation 约 60 处：大多是各处画宠物用的 `pet/presentation`（`PetView`、`pet_catalog`）；其次 `chat` 用 `room` 的成员名字、小屋名等组件 11 处，用 `safety` 的举报屏蔽菜单 5 处；只有一处来自页面文件（设置页用 `lang_page.dart` 的语言名表）。改为允许。
- data 6 处，作为例外逐条写进 4.3：`push → widget/data` 2 处、`push → chat/data`、`settings → push/data`、`safety → chat/data`、`invite → room/data`。
- `shared/widgets/force_update_page.dart` 引用 `auth` 与 `pet`，作为例外写明原因。

**照实记下还没做的**（不是这次的改动，只是不再写成“已有”）：深链；前端 CI；`integration_test`；staging / prod 的 env 文件、flavor 与各自的 Firebase 项目；Apple 登录依赖；iOS 的 Widget 与明文例外。

**我替用户定的（可推翻）**：`freezed`、`freezed_annotation`、`riverpod_annotation`、`riverpod_generator` 四个依赖装了没用，文档里写“可以删”，这次不动 `pubspec.yaml`；6 处 data 例外“以后有空再改成走 provider”，不排期。

---

## V1.27 变更说明

F6：上线准备，设计见 `docs/superpowers/specs/2026-12-08-f6-launch-readiness-design.md`，计划见 `docs/superpowers/plans/2026-12-08-f6-launch-readiness.md`。对齐 PRD v1.22 与后端 TRD v1.27（后端新增 REST 426）。

**用户的决定**：① 范围：强制更新、崩溃上报与兜底、埋点、性能（只改代码）。② 崩溃与埋点都用 Firebase（Crashlytics + Analytics），现在就接真实服务。③ 强制更新 WS 与 REST 426 两条路都做。④ “分享使用数据”默认开，不在首次打开时询问。

**本文的改动**：版本格与对应文档；技术栈“监控”行；入口与装配、启动时序与目录里的 Sentry 改为 Firebase / Crashlytics；9.x 网络层写明 `X-App-Version` 与崩溃上报规则；9.2“协议版本”一行；第 16 章启动路径与 F6 代码检查结论；第 17 章“混淆”“分析”两行；第 18 章“版本过旧”“未捕获异常”；19.1 事件参数表；19.3 版本号与崩溃符号上传；第 20 章 F6 状态。

**我替用户定的（可推翻）**：崩溃报告不受开关控制、记后端用户 ID；分析不设用户 ID；调试版不上报崩溃但发埋点（带 `env`）；强制更新页打开后不撤销，返回键只能关掉 App（盖在导航之上，`PopScope` 管不到，不需要）；没带版本号的请求后端放行；`mbti_selected` 在提交成功时记一次，不是每次点选；入房奖励码算 `code_issued` auto，首个码客户端看不到、不记；`report_submitted` 只分 message / user；`widget_added` 的上次状态存 prefs；Firebase 初始化失败时 App 照常启动，只是没有崩溃上报与埋点。

---

## V1.26 变更说明

F5b：Android 桌面 Widget，设计见 `docs/superpowers/specs/2026-12-07-f5b-widget-design.md`，计划见 `docs/superpowers/plans/2026-12-07-f5b-widget.md`。对齐 PRD v1.21，后端接口不变。

**用户的决定**：① Widget 的样子与 App 小屋一致。② 四种样子（单人、一间、两间、未登录）与两间时每间一行。③ 隐私模式隐藏所有昵称，宠物与在线状态照常。④ 点 Widget 进对应小屋。⑤ 后台刷新不续期令牌。⑥ 做法 A：原生 Glance 排版 + 预先导出的宠物图（不选“Flutter 把整张卡片画成图”，因为 App 没开时最不可靠）。⑦ 关掉推送的设备只在打开 App 时更新，不改后端。⑧ 与屏蔽、举报等之前的功能对得上。

**同日补充（外观第二版，用户在模拟器上看过第一版后决定）**：两间小屋时每行也画小头像并在头像下写名字（排法 A）；背景改为昼夜随状态变化（方案 2，没选“迷你小屋”“贴纸信纸”）。我定的：只有自己与未登录一律夜晚；两间时不再写在线人数；`WidgetView` 加 `scene` 字段（`v` 仍为 1，原生读不到按夜晚）。

**本文的改动**：第 3 章依赖表（`home_widget` 0.10、Glance 1.2）；10.3 Widget 静态图改为睁眼 / 闭眼两种；11.0 设置页线框；11.9 隐私模式；12 本地存储；第 14 章整章重写；15.1 `widget.refresh`；第 20 章排期；21.1 第 17 条。

**我替用户定的（可推翻）**：只导出睁眼 / 闭眼，不做“开心”姿态；前台也走快照接口，不用 App 内存拼；别人小屋的名字靠前台缓存的房主昵称，后台没有缓存时写“朋友的小屋”；`widget_installed` 以下次回到前台为准；前台防抖 2 秒、请求间隔至少 10 秒；导出的图进仓库；卡片不可拉伸；信的文案不说“新”；时间一律 24 小时制，不按语言区分；Widget 不显示“即将离开”、打卡与装扮。

---

## V1.25 变更说明

F5a：推送、个人资料页与设置页，设计见 `docs/superpowers/specs/2026-12-05-f5a-push-me-design.md`，计划见 `docs/superpowers/plans/2026-12-05-f5a-push-me.md`。F5 拆成 F5a（推送 + 「我的」与设置）和 F5b（Android 桌面 Widget）；深链等有真实域名再做。接口不变，对齐 PRD v1.20，后端 TRD 不受影响。

**用户的决定**：① App 内横幅用效果图 A（白色浮卡，左边对方宠物）。② 推送权限说明用效果图 A（居中弹窗）。③ 「我的」改为个人资料页（效果图 A“宠物名片”），原有设置搬到新开的设置页。④ 真机测试等前后端全部完成后统一做。

**本文的改动**：版本格与对应 PRD；路由表 `/home/me` 改为个人资料页、新增 `/home/me/settings`；11.0 线框⑧；11.8 挽留页导出入口的位置；11.9 「我的」与设置页重写；15.1 开头与“F5a 实现约定”一节（安装 ID 与 `X-Device-ID`、设备登记的时机与去重、空字符串 token、权限说明框、推送开关三种显示、点击跳转、App 内横幅、Android 构建）。

**我替用户定的（可推翻）**：横幅不受推送开关影响；老会话不强制重新登录补 `X-Device-ID`；已在别人小屋的老用户进小屋页时补问一次权限（只有自己小屋的不问）；横幅新的替换旧的、不排队；母语从设置挪到「我的」的资料组，界面语言留在设置；时区显示 IANA 原名；`/home/me/blocks`、`/home/me/native-language` 路径不变；设备登记失败不提示、不自动重试；信件横幅在小屋 Tab 照弹；`compileSdk` 改为 37。

---

## V1.24 变更说明

消息语言识别与修改母语，设计见 `docs/superpowers/specs/2026-12-03-message-language-detection-design.md`，计划见 `docs/superpowers/plans/2026-12-03-message-language-detection.md`。对齐 PRD v1.19 与后端 TRD v1.24。

**用户的决定**：① 翻译目标是接收方母语，界面语言只管按钮文字。② 设置里开放修改母语（解掉 F4b 的“即将开放”）。③ 卡片的“原文”标出原文语言。④ 润色强度不改。

**本文的改动**：版本格与表头；路由表新增 `/home/me/native-language`；11.4 卡片“原文 · 语言”；11.9 设置页的母语一行与修改母语页。

**我替用户定的（可推翻）**：改母语时界面语言不跟着变（现有代码里每个用户都已经存了界面语言，“没选过的人跟着变”这群人不存在）；冷却期整页只读，不等到提交才被拒；冷却期提示带日期；“原文 · 语言”的语言名用界面语言写；三栏放不下时语言名省略号截断。

---

## V1.23 变更说明

F3 润色显示修正。真机测试发现：发“hi”“eat shit”“weiweiwei”这类很短的消息，润色后文字和译文一模一样，卡片上却仍有“润色”一栏和“让 AI 润色”按钮，看起来像润色失败。查库确认是后端按 10.3.1 判为极短文本，不调用模型，直接把基础译文当作润色结果，后端行为正确。接口不变，PRD 与后端 TRD 不受影响。

**用户的决定**：修这两处显示。

**本文的改动**：11.4 卡片正文一条：润色译文与当前对照的文字相同时不显示“润色”一栏、默认不选它；“让 AI 润色”按钮一条：基础译文是极短文本时不显示。

**我替用户定的（可推翻）**：极短文本的规则在前端照抄一份（`tooShortToPolish`），不请后端在接口里加字段；两边改规则时必须同步。发送方打开润色开关的极短消息仍照常发出，开关不另做提示。

---

## V1.22 变更说明

F3 未读规则修正。真机测试发现：A 在 B 没登录时给 B 发私聊，B 登录后完全看不到提示（聊天 Tab 没有角标、小屋切换没有圆点），因为首次同步某间小屋时，同步前已有的消息一律按基线算作已读。接口不变，PRD 与后端 TRD 不受影响。

**用户的决定**：有人发信息给我、我没看到，就要亮红点；采用“我最后一次发言之后、别人发来的算未读”的规则。

**本文的改动**：11.4 “未读”一条改为：未读 = 他人发来、id 同时大于该会话 `last_read_id`、自己在该会话最新一条消息与 7 天前的消息数；补消息“首次”一条注明 `room_sync.baseline` 不再用于未读。

**我替用户定的（可推翻）**：只看最近 7 天（消息本身保留 30 天，避免重装后冒出一大片旧未读）；`baseline` 字段保留在本地库里不删，免得为它改数据库版本。

---

## V1.21 变更说明

F4b 定稿并实现：举报屏蔽、设置页、账号删除与挽留页、分享海报改用 share-card。设计见 `docs/superpowers/specs/2026-12-02-f4b-safety-settings-account-design.md`，效果图存档 `.superpowers/brainstorm/86-1796199321/content/`。对齐 PRD v1.18 与后端 TRD v1.23；接口不变。

**用户的决定**：① 范围用中间档：推送开关、Widget 隐私模式、导出我的数据放 F5。② 母语暂不可改，设置里只显示、标“即将开放”，等后端补修改接口。③ 隐私政策与用户协议用网址配置（`PRIVACY_URL`、`TERMS_URL`），为空不显示；登录页加同意说明。④ 屏蔽后私聊保留会话，输入框换成提示条。⑤ 海报加一排成员宠物（大宠物在上、成员一排在下、空位虚线框）。⑥ 已注销用户在本机缓存的旧消息保留旧昵称，不要求后端加信号。⑦ 举报处理继续用后端 `modctl`，网页运营后台列入第二版。⑧ 长按宠物的菜单里不放“移除出小屋”，移除成员只留在管理小屋页（同一个按钮只留一处）。

**本文的改动**：版本格与表头；路由表（`/home/me`、`/home/me/blocks`、`/report` 的参数、`/come-back`）；线框⑧；11.3 海报；11.4 举报屏蔽的入口与屏蔽状态；11.7 进入挽留页的条件改为只在重新登录后、已登录设备的处理、删号后的清理、已注销用户的判定、“即将离开”的位置；新增 11.9 设置页与隐私政策、用户协议；第 18 章环境变量新增 `PRIVACY_URL`、`TERMS_URL`。

**我替用户定的（可推翻）**：所有人都能长按别人的宠物；屏蔽先确认、解除不确认（屏蔽列表有 3 秒撤销）；举报页原因默认不选、参数不是 UUID 时直接返回、举报后屏蔽失败也关闭页面；退出登录也要确认；屏蔽名单以服务端为准、加载失败当作没屏蔽、不自动重试；解除屏蔽后重新拉对方的私聊与小屋通知；已登录的其他设备遇到删号保留聊天库；撤销时遇到 `ACCOUNT_DISABLED` 清掉本机数据；名牌上的“即将离开”写在第二行；收到 `member.leaving` 的 App 内横幅放 F5；界面语言按现有顺序（English、简体中文、繁體中文、日本語、한국어）。

---

## V1.20 变更说明

对齐后端 TRD v1.21 的加固；PRD 不变（仍对齐 v1.16）。实现在 F5。

**本文的改动**：表头对应后端 TRD v1.21；11.7 新增“限流”一条：`DELETE /me` 与 `POST /me/restore` 每小时合计 5 次，429 时提示“操作太频繁了，请稍后再试”，按 `Retry-After` 之后才能再点，挽留页停在原地；11.8 与错误处理表补导出的 503 `NOT_READY`：后端全站同时最多 3 个导出、不排队，提示“导出的人有点多，请稍后再试”，不自动重试。

**我替用户定的（可推翻）**：两条新文案“操作太频繁了，请稍后再试”“导出的人有点多，请稍后再试”（以 zh-Hans 为准，其余语种在 F 阶段定）；导出遇到 503 不自动重试，由用户再点。

---

## V1.19 变更说明

对齐后端 TRD v1.20 的 B8a 与 PRD v1.16；接口设计见后端仓库 `docs/superpowers/specs/2026-11-30-b8a-local-launch-gate-design.md`，实现在 F5。

**用户的决定**（来自 B8a）：① 数据导出用 App 里一个按钮当场下载，不排队、不另发下载链接。② App 外的网页删除入口用说明页加邮件申请，由运营核实后替用户发起删除（用户让我按推荐做）。③ 导出里别人寄来的信只给本人在 App 里看得到的那一版（用户未反对）。

**本文的改动**：新增 11.8 数据导出与网页删除入口；目录结构与路由表的 `settings` 加上导出；设置页示意图加“导出我的数据”；第 13 章合规表新增“数据导出”一行，“账号删除”一行补网页入口；错误处理表新增导出失败一行；表头对应 PRD v1.16、配套后端 TRD v1.20。

**我替用户定的（可推翻）**：挽留页也放导出按钮；接收超时 70 秒（后端时限 60 秒）；文件原样写入临时目录后交给系统分享面板，不在 App 里展示、不上传；传输中断或整份正文解析不成 JSON 算导出失败（不只看最后一个字符）；两条新文案“导出没有完成，请稍后重试”“导出太频繁了，请一小时后再试”（zh-Hans 为准）；网页删除入口的地址等 B8b 部署时再定，开发期可以不显示。

---

## V1.18 变更说明

配合 F4a 打卡与装扮的设计（`docs/superpowers/specs/2026-11-30-f4a-checkin-decor-design.md`），接口不变，PRD 与后端 TRD 不受影响。F4 分两段：**F4a 打卡与装扮**，**F4b 举报屏蔽、设置、账号删除、海报改用 share-card**。**用户的决定**（看效果图后定的）：① **能量行放在顶栏正下方**（能量条与打卡按钮并排），不挡宠物、场景不缩小。② 12 件装扮的画法与位置按效果图，**串灯改到窗帘杆下、相框放到植物架上方**，避开能量行。③ 自己打卡用**热闹的版本**：宠物跳、撒彩纸、弹“小屋能量 +10”。④ 解锁新装扮用**先展示再归位**：屏幕变暗、中间弹卡片约 2 秒，再飞到墙上，愿意为此打断一下正在看小屋的人。

**本文的改动**：11.5 新增能量行、勾的位置与弹出、动画细则（自己打卡、解锁卡片的排队与时机、减少动态效果）、装扮页细则、两件装扮的新位置与前景图层、5 条新文案；第 7 章 `roomLiveProvider` 一行与规则 12 补庆祝事件的判定（快照与自己的 `checkin.updated` 不产生庆祝）；9.2 加服务器时钟偏移一行。

**我替用户定的（可推翻）**：进度条按 `energy_total / next_threshold` 算，不分段；解锁卡片最多连弹 3 张；不在看这间小屋时不弹卡片、事后不补弹；点遮罩或卡片可提前结束；装扮页打开期间有新解锁就重新拉接口；勾的大小与位置；解锁时不另弹 SnackBar（减少动态效果时才弹）。

---

## V1.17 变更说明

对齐后端 TRD v1.19（B7b 合规）与 PRD v1.15，前端实现在 F4 / F5。**用户的决定**：① 删除后先有 **3 天反悔期**，目的是给本人反悔的机会；期内本人与所在的小屋都留着，同屋的人收到通知，系统替他打卡。② 满 3 天**离开所有小屋，自己的小屋解散**。③ 期内**系统记住他的资料**；再登录不自动撤销，而是进入挽留页（“是否回心转意啦？”）：“回心转意”撤销，“真的要放手离开了吗？”只**退出登录**、倒计时照走。④ 满 3 天**立即抹掉资料**（不再等 30 天）。⑤ 后端做法选“登录照常发 token，账号受限”。⑥ 30 天清理时，**没处理完的举报证据留着，处理完再删**。⑦ 用户同意了这些提议：删除时立即吊销 token、停推送；期内只替他打卡；撤销时同屋收到“回来了”；满 3 天后不可撤销，同一个登录账号再登录是新账号；解散按房主解散的规则；到期处理用数据库扫描。

**本文的改动**：新增 11.7 账号删除与挽留页（删除入口与确认文案、进入挽留页的三种信号、挽留页两个按钮、名牌“即将离开”、“已注销用户”五语种）；第 15 章点击跳转加 `member_leaving`、`member_returned`；第 17 章“账号删除”一行指向 11.7；第 18 章加 `ACCOUNT_PENDING_DELETION` 的处理；排期表写 B7b 已完成。

**实现者的决定**：挽留页期间不连 WS、不登记设备；删除成功后不再调登出（服务端已吊销 token）；挽留页其余语种的文案在 F 阶段定。

---

## V1.16 变更说明

对齐后端 TRD v1.18（B7a 触达）与 PRD v1.14，前端实现在 F5。**用户的决定**：① 通知只写事件，不带消息内容。② 不在 App 里时系统通知要震动；在 App 里但不在对应页面时，弹 App 内顶部横幅，3 秒消失、**不震动**、不进通知栏。③ Widget 显示最新一封信的发信人昵称和时间，不显示内容。④ 已读不做，未读继续只在本机。

**本文的改动**：⑤ 第 15 章按后端规则重写：一个开震动的通知渠道 `messages` 取代原来设想的三个渠道（后端所有通知都走它）；`PUT /devices/current` 的字段与上报时机，`install_id` 等于登录时的 `device_id`；关掉推送上报 `push_token: null`；`onMessage` 收到的通知不展示；点击按 `data.type` 跳转；打卡横幅每间小屋每天最多一次。⑥ 第 14 章：收到 `widget.refresh` 后拉 `GET /widget/snapshot`（带 `If-None-Match`）。⑦ 分享海报可用 `GET /codes/{code}/share-card` 取数据，码失效时显示“这张码已失效”。⑧ 21.1 已读一条补注、新增第 16 条。⑨ 之后补充：`google-services.json` 不进仓库（仓库公开），由 `.gitignore` 排除。

---

## V1.15 变更说明

对齐后端 TRD v1.17（B6c 稳定性与安全加固）与 PRD v1.13，**前端不改代码**：① 服务过载或处理超时时任何接口都可能返回 503 `NOT_READY` + `Retry-After`，沿用现有处理（8.2、第 12 章的发送结果表）；服务端请求时限 8 秒，短于前端的 10 秒接收超时，所以能收到 503。② 入房限流改为每用户每分钟 10 次、每 IP 每小时输错 30 次或总尝试 300 次，仍是 `RATE_LIMITED` + `Retry-After`。③ 刷新 token 可能得到 429，不结束会话。④ 拉消息每用户每分钟 120 次，补消息遇到时静默等下次。⑤ WS 订阅超时回 `error{RATE_LIMITED}`，沿用 1 秒后重订。

---

## V1.14 变更说明

F3 聊天设计定稿，对齐后端 TRD v1.16 与 PRD v1.12；设计见 `docs/superpowers/specs/2026-11-25-f3-chat-design.md`，计划见 `docs/superpowers/plans/2026-11-25-f3-chat.md`。**用户的决定**：① **私聊与小屋通知分开**（11.0、11.4）：每个成员一个单独会话，全屋消息放小屋通知（公告板），二者不混在同一个列表；聊天 Tab 改为会话列表。② **真正的群聊放第二版**。③ **会话历史**由后端消息接口按会话筛选（`scope=room` / `peer_id`）翻页。

**其余由实现者定下**：④ **路由**（6.2）：取消 `/room/:id/chat`，新增 `/room/:id/notice`、`/room/:id/dm/:userId` 两个全屏详情页。⑤ **合并规则**（第 7 章规则 10）：翻译与润色状态分别判断，按 `scope` 归入会话。⑥ **补消息**（第 7 章规则 11）：原来的“用本地最新消息 id 补”会漏消息、漏译文更新和撤回，改为每间房一个 `sync_cursor`、起点回看 10 秒与未定消息、补完后对账。⑦ **网络层**（8.1、8.2）：`IdempotencyInterceptor` / `RetryInterceptor` 不加，幂等以请求体 `client_msg_id` 为准，重试由 outbox 统一负责；新增 `notice_daily` 与 `chat_dm_restricted` 文案，写明可空对象的契约写法。⑧ **本地存储**（第 12 章）：每用户一个库，登出删除、会话过期不删；离开小屋删该房间全部聊天数据；不引入 `connectivity_plus`，补发时机为 WS ready 与回到前台；新增发送结果表；Android 自动备份排除该库。⑨ **未读、短语、润色**（11.4）：放 F3b，未读只存本机，润色开关离开页面即复位。⑩ **降级与联调**（第 18 章、19.5）：“AI 降级”一行去掉重试按钮（与 v1.9 一致），离线不单独判断，联调要另开 `task worker`，新增小屋通知与后台补消息两项。⑪ **排期**（第 20 章）：F3 拆为 F3a 会话与收发、F3b 增强。⑫ 4.3、4.5 的链路图、第 5 章目录、第 7 章 provider、11.6、19.2、21.1 同步更新；文首后端 TRD 版本写为 v1.16、PRD 写为 v1.12。

**实现后的修正**（v1.14 尚未发布，直接改在本版）：F3 做完后按代码订正：① **`MessageView.delivery`**（8.2）：“移出 `required`”与升级 swagger_parser 都没有用；实际写法是 `oneOf: [DeliveryView, enum [null]]` 且仍在 `required`，`openapi.yaml` 版本 0.7.0，swagger_parser 保持 2.2.0，生成 `@JsonKey(required: true) DeliveryView? delivery`。② **依赖**（第 2、12 章）：不用 `drift_flutter`，用 `drift` + `drift_dev` + `path_provider`，`NativeDatabase.createInBackground`，文件 `<应用支持目录>/chat/<用户 id>.sqlite`；备份排除是 `backup_rules.xml` 加 `data_extraction_rules.xml`，云备份与设备迁移都排除。③ **信号**（第 7 章规则 11、9.2）：coordinator 只有一条 `ChatSignal` 流（`ChatFrame`、`RoomSynced`、`RoomsStale`）；`RoomSynced` 只在 socket 为 ready 时发；ready 变为非 ready 与全局 `resync` 发 `RoomsStale(null)`；`room.sub` 的 `INTERNAL` 错误发 stale 并 1 秒后重订。④ **`client_msg_id`**：`Random.secure` 的 32 位小写十六进制，不是 UUID。⑤ **补消息**（规则 11）：所有分页取回后在一个事务里一次提交（含对账与游标）；旧的 `message.translated` / `message.polished` 在消息未知时先放内存、等某页带来 id 再合并；`room_sync` 有未读基线；首次同步时本地已有消息就往前翻到最旧一条；对账上界取最后一页最新 id 与发请求时本地最新 id 中较大者。⑥ **卡片**（11.4）：成员当前显示名优先于存下的昵称；同语言或译文与原文相同、有润色时显示润色 + 原文，没有润色时只显示原文。⑦ **outbox**（第 12 章）：启动、回到前台、`RoomSynced`、该会话新发送都补发；只有暂时性失败（`NETWORK`、`NOT_READY`、≥ 500）且不是新发送触发的补发才计次，满 3 次标 failed；`UNAUTHORIZED` 保持待发送、不计次；手动重试清零并免于本次运行的 24 小时过期；过期标 failed（`NETWORK`，原因 `expired`）可重试；`ROOM_NOT_FOUND` 刷新房间列表、不可重试；`canRetry` 排除 `AGE_RESTRICTED`、`VALIDATION_FAILED`、`ROOM_NOT_FOUND`。⑧ **未读**（11.4）：私聊只计当前在席成员；基线是首次同步的游标；只在 App 在前台、页面在栈顶、用户在底部时才标已读（往上翻、出现“有新消息”按钮时不标）。⑨ **错误映射**（8.2）：`CONTENT_BLOCKED` 带 `fields` 且含 `nickname` → `onb_nickname_err_server`，不带 `fields` → `chat_undelivered`（带 `fields` 但不含 `nickname` 落到通用文案）；`QUOTA_EXCEEDED` 按 `details.reason`，`global_budget`、`disabled`、其他都归“不可用”。⑩ **登出**（第 12、17 章）：`onLogoutProvider` 钩子接到 `ChatDatabases.delete`（等进行中的写入结束）；会话过期不删库，之后换用户登录会让上一个用户的文件留在设备上直到其登出，隐私说明里写明。⑪ **被移出**（11.4、11.6）：`HomeShell` 关掉该房间的页面（`go` 到 `/home/chat`）并弹一条 SnackBar；`ChatRouteGuard` 在房间不在列表时退回；私聊页只在房间视图已加载且没有对方时停用输入。⑫ **短语与界面细节**（11.4）：`GET /config/phrases` 的 304 按 `status == 304` 处理、保留现有的一本，每个用户每次运行只取一次；随包 `assets/phrases/phrases.json` 是后端 `phrases.go`（version 2）的手工拷贝，要保持同步；只有创建时间在最近 15 秒内的新到卡片播放动画；短语条 500 毫秒内忽略第二次点击；草稿按会话存在内存里，离开小屋时清掉。

---

## V1.13 变更说明

对齐后端 TRD v1.15 的 B6b（打卡与装扮）与 PRD v1.11；后端设计见 `docs/superpowers/specs/2026-11-25-b6b-checkin-decor-design.md`。界面在 F4 实现，本次只定接口约定、合并规则与文案。① **状态来源**（11.5）：改为 `room.snapshot` 的 `progress`、`decor`、`checkin_expires_at` 加 REST 响应与 WS 事件；原写的 `GET /rooms/{id}` 后端 v1.4 起就不实现。② **两个事件不带 seq**（4.5、第 7 章规则 3、新增规则 12）：能量取较大、打卡状态取较晚、装扮取并集；快照照旧整体替换。③ **装扮由代码绘制**（5、10.1、10.3、16）：没有美术资源，与宠物、背景一致，不再用 WebP，去掉 `assets/decor/`；剪影由同一套绘制填单色得到。④ **界面行为**（11.5）：打卡按钮与勾都只比较 `checkin_expires_at`，过零点不需要事件；全员奖励不解释规则，只在发奖励时提示；庆祝动画只由 REST 响应触发，解锁动画只由响应与 `decor.unlocked` 触发、快照不触发，避免重复播放；新增装扮列表页。⑤ **文案**（11.5）：九条界面文案与 12 件装扮名称，五种语言，写在 ARB。⑥ 8.2 去掉过时的“（B6 起才会出现）”；第 20 章排期注明后端 B6 完成；文首后端 TRD 版本写为 v1.15、PRD 写为 v1.11。

---

## V1.12 变更说明

对齐后端 TRD v1.14 的 B6a（内容审核、举报与屏蔽）与 PRD v1.10；后端设计见 `docs/superpowers/specs/2026-11-23-b6a-moderation-safety-design.md`。界面在 F4 实现，本次只定接口约定与处理规则。① **`CONTENT_BLOCKED` 两种文案**（8.2、11.1、第 18 章）：发消息被拦（不带 `details`）时气泡标“消息未能送达”，不提供重试、不自动重试（同一条重发仍会被拦），不说明原因，对应 PRD 5.2；onboarding 昵称被拦（`details.fields = ["nickname"]`）时在昵称框下提示“这个昵称不能使用，请换一个”，停在昵称页。新增 `BLOCK_LIMIT`（已屏蔽 500 人）与举报超过每日次数（`RATE_LIMITED`）的文案。② **新事件 `message.removed`**（第 7 章规则 10、第 18 章）：负载只有 `room_id`、`message_id`，表示这条消息对自己已被审核隐藏（只隐藏该语言组或整条撤回），从列表与本地缓存删掉卡片，不弹提示；原文卡片在 `message.new` 时已经显示过，所以这一步必须做。发送者自己不会收到，界面不暴露审核结论。③ **关闭码 4403 不重连**（9.2、第 18 章）：账号被封禁或删除，清空 token、回到登录页并提示“账号已停用”，与 REST 403 `ACCOUNT_DISABLED` 处理相同（后端计划自己拍板的决定第 5 条）。④ **屏蔽与举报的接口约定**（11.4）：`POST /blocks`、`DELETE /blocks/{user_id}`、`GET /blocks`（“我的 → 屏蔽列表”）；屏蔽双向生效、对方无感知、不影响同屋（用户选定的方案 2），屏蔽后刷新消息，对方的消息（含屏蔽前收到的）不再返回，解除后恢复。`POST /reports` 从宠物长按或消息长按进入，举报原因枚举为 `harassment` / `spam` / `sexual` / `self_harm` / `minor_safety` / `other`，`note` 选填且不超过 500 字，每人每天 20 次，重复举报返回同一条；举报后询问是否同时屏蔽（服务端不自动屏蔽）。⑤ 排期（第 20 章）注明后端 B6 拆为 B6a 合规、B6b 养成；第 22 章对应关系加上后端 7.9。⑥ 文首“配套文档”后端 TRD 版本写为 v1.14，“对应 PRD”写为 v1.10。

---

## V1.11 变更说明

F2（实时小屋、宠物绘制与房主管理）设计定稿，对齐 PRD v1.9 与后端 TRD v1.13；详细设计见 `docs/superpowers/specs/2026-11-23-f2-realtime-room-design.md`。后端接口不变。① **宠物由 Rive 改为代码绘制**（3、10.2、10.3、16）：团队暂无美术，16 只宠物用 `PetPainter` + `PetSpec` 画（圆滚滚 Q 版、同一套身体、无描边），MVP 姿态 `idle` / `sleep` / `cute`，第二版加 `eat` / `wash`（养成）；`PetView` 改为 `PetView(petType, pose, size)`，旧调用不用改；不再有 `.riv` 与资源体积预算，正式美术到位后可替换内部实现。WebSocket 也改用 `dart:io` 的 `WebSocket`，不新增依赖。② **不做 `/room/:id`**（6.2）：场景放在小屋 Tab，`/room/:id/manage` 保留。③ **第 7 章**：规则 7 删除（`last_seq` 只存内存，服务端每次订阅都给快照），其余规则编号不变；`roomControllerProvider` 改名 `roomLiveProvider`，F2 只含成员与 presence。④ **9.2**：前后台改为“`paused` 立即断开”，对齐 PRD F3.2“离开 App 时立即睡着”（原写“后台 30 秒后断开”与 PRD 冲突，按 PRD）；`4001` 与 `403 ONBOARDING_REQUIRED` 不重连；强制更新页放到 F6，F2 只停止重连并记日志。⑤ **11.4 / 11.6**：写入场景布局与座位比例、名牌、空位、⋯ 菜单、solo 卡片、轻触与长按弹层、重连提示、管理页；**名牌的母语国旗标识（PRD F3.4）延后，F2 不做**（用户决定，PRD 条文不变）。⑥ **19.4**：加入 `WS_URL` 与 `APP_VERSION`；真机环境文件仍用 `env/local.json`（已在 `.gitignore`），新增入库模板 `env/local.example.json`（局域网 IP 用 `192.168.x.x` 占位）。⑦ **第 20 章**：F2 分 F2a（实时与场景）与 F2b（管理与退出），验收设备为安卓模拟器 + 一台安卓真机。⑧ 顺带改正：11.6 引用 reducer 规则的编号由 5 改为 8（`room.kicked` 是规则 8）；文首“配套文档”后端 TRD 版本写为 v1.13。

---

## V1.10 变更说明

F1（验证码入房、背包与分享海报）设计定稿，对齐后端 TRD v1.10，PRD 不变；详细设计见 `docs/superpowers/specs/2026-11-21-f1-join-backpack-design.md`。① **排期调整**（第 20 章）：onboarding 与占位宠物已在 F0 完成，F1 改为验证码输入、背包、分享海报、小屋 Tab 成员列表；**房主管理（11.6）与退出小屋移到 F2**，与小屋场景一起做。② **`solo` / `inRoom` 不并进会话**（6.1、第 7 章）：会话保持四态，`solo` / `inRoom` 由 `roomsProvider` 派生的 `roomModeProvider` 给出；两者可去的页面相同，并进会话只会让启动等 `/rooms/mine`、并且要处理它失败时会话怎么办。F1 没有 WebSocket，房间数据在进入 `ready`、入房成功、回到前台、下拉刷新时拉取。③ **小屋 Tab 先用成员列表占位**（11.4）：入房结果要能直接看到；接口没有房间名，标题用“我的小屋”或“{房主昵称}的小屋”。④ **路由按实际路径改**（6.2、11.0）：背包 `/home/bag`，分享海报 `/share/:code`。⑤ **输码页细节**（11.0、11.2）：成功态在同一页，没有奖励码时不显示礼盒；`ALREADY_MEMBER` 可跳到该房间；`RATE_LIMITED` 按 `Retry-After` 倒计时；粘贴支持分享链接；冷却倒计时在 App 生命周期内保留。⑥ **背包与海报**（11.0、11.3）：显示绑定小屋人数与剩余有效期，右上角可进输码页；生成验证码显示今日剩余次数（后端 v1.10 新字段 `regen_remaining_today`），为 0 或满员时置灰；海报可保存到相册（`gal`，Android 8–9 需存储权限）与系统分享，对应 PRD F2.5、F2.9。⑦ `SHARE_BASE_URL` 在 F1 加入，先用占位地址（19.4）；F1 的 golden 只做分享海报（19.2）。

---

## V1.9 变更说明

对齐后端 TRD v1.9 的 B5 消息协议与 PRD v1.8。① **原文卡片先到**（4.5②、11.4、第 18 章）：接收者先收到 `message.new`（原文，译文 `pending`，卡片显示“翻译中”骨架屏），翻译结束收到新事件 `message.translated`，润色结束收到 `message.polished`。② **消息事件的 reducer 规则**（第 7 章规则 10）：三种事件都不带 seq，负载都是完整的 `MessageView`，按 `message.id` 插入或更新，与到达顺序无关；delivery 状态只前进不后退。发送者本人也会收到自己的 `message.new`（带 `client_msg_id`），用于替换 outbox 的本地气泡和同步其他设备。③ **重新订阅后补消息**（第 7 章规则 11、9.2、第 12 章）：每次收到 `room.snapshot` 都用 `GET /rooms/{id}/messages?after=<本地最新消息 id>` 补齐；拉取结果一律从旧到新，支持 `before` / `after` 双向翻页。④ **翻译失败不提供手动重试**（11.4、第 18 章、21.1）：卡片显示原文 + “暂无法翻译”，服务端 24 小时内自动重试，成功后自动换成译文。⑤ **润色改为异步**（8.2、11.4）：`POST /deliveries/{id}/polish` 立即返回 202，结果走 `message.polished`，取消原先放宽到 12 秒的超时；按钮只在文本消息、翻译完成、尚未润色时显示；发送时润色次数已用完（`polish_requested=false`）消息照常发出并轻提示。⑥ **新增错误码文案**（8.2）：`QUOTA_EXCEEDED` 按 `details.reason` 分四种，`POLISH_NOT_READY`、`DELIVERY_NOT_FOUND`、`CONTENT_BLOCKED`。⑦ 发消息的幂等以请求体 `client_msg_id` 为准（8.1）；未成年人不显示私聊入口（11.4）；已读延到 B7（21.1）。

---

## V1.8 变更说明

前后端代码审查发现的问题，对齐后端 TRD v1.8，PRD 不变。① **网络不好不再被登出**（8.1）：v1.7 的 `AuthInterceptor` 只要刷新失败就清空 token 并回到登录页，地铁里刷新超时或服务端回 5xx 都会把用户踢下线。现在只有服务端明确拒绝（400 / 401 / 403：`REFRESH_INVALID`、`REFRESH_REUSED`、`ACCOUNT_DISABLED` 等）才结束会话；网络错误与 5xx 保留 token，原请求以这次刷新的失败（如 `NETWORK`）报错，下一个请求或用户重试时再刷新。启动恢复会话时因此显示“可重试”，不会误回登录页。② **两个 token 一次写入**（8.1、第 12 章）：v1.7 分两次写 access 与 refresh，中间被杀会留下“新 access + 已作废的 refresh”，下次刷新被后端当成重放、整族吊销。现在两者以 JSON 存在同一个键 `auth_tokens` 里；旧版本的两个键在第一次读取时迁移并删除。配合后端 v1.8 的 60 秒重试宽限，刷新响应在路上丢失也不再导致登出。③ **新增 `err_NOT_READY` 文案**（8.2）：后端在服务重启或 Google 公钥暂时不可达时返回 503 `NOT_READY`，界面提示“服务暂时不可用，请稍后重试”，不再落到通用错误文案。

---

## V1.7 变更说明

对齐 PRD v1.7 与后端 TRD v1.7（新增 10.3 MBTI 语气重构逻辑）。语气怎么改完全由服务端决定，前端不实现任何 MBTI 改写规则，也不在界面上展示接收方的 MBTI。前端只有一处变化：`message.polished` 新增 `polish_status`（`done` / `fallback`）；`fallback` 表示润色结果没通过服务端校验，润色文本为空，信使卡片继续显示基础译文，“AI 润色译文”一栏标“未润色”且不再显示“让 AI 润色”按钮（11.4、第 18 章）。MVP 只有“轻”档润色，输入栏的“AI 润色”开关不变，不需要档位选择。

---

## V1.6 变更说明

F0 在模拟器上端到端联调后，补齐实现中定下的细节，与后端 TRD v1.6 同步，PRD 不变。① **界面语言的取值顺序**：本地保存的选择 → `/me` 的 `native_lang` → 系统语言；退出登录清除本地选择、回到系统语言，再次登录按 `native_lang` 恢复（11.1、第 13 章）。② **启动时恢复会话**：拉 `/me` 遇到网络错误或 5xx 时保留令牌，启动页显示错误文案与“重试”；其他失败（如刷新令牌失效）清除令牌、回登录页（6.1、6.2）。③ **Google 登录**：用户取消或设备上没有 Google 账号时静默留在登录页，不显示错误；其他失败显示 `err_GOOGLE_SIGN_IN_FAILED`（6.2）。④ 设备返回的时区不是 IANA 名（如模拟器的 `GMT`）时，onboarding 提交 `UTC`（11.1）。⑤ Onboarding 进度条共 5 步，测试与结果页算第 3 步，直接选 MBTI 时跳过第 3 步（11.1）。⑥ 契约约定：openapi 3.0.3 中可空的枚举字段必须把 `null` 写进枚举值，否则生成的模型解析不了未 onboarding 用户的 `/me`（8.2）。⑦ 界面组件库 `material_ui` 的本地化需用它自己的 `GlobalMaterialLocalizations.delegates`，不能用 `gen-l10n` 默认带的 `flutter_localizations` 代理，否则非英文下顶部栏报错（第 13 章）。

---

## V1.5 变更说明

对齐后端 TRD v1.5（B4 安全加固），PRD 不变。① 服务端在升级所用 access token 到期时以关闭码 **4401** 断开连接：客户端收到后先刷新 token，再**立即**重连，不走退避（9.2）。前端本来就在 token 剩余不足 60 秒时先刷新再连，所以正常情况下 4401 后的重连在 3 秒内完成，不会出现“正在重连”提示。② 升级请求可能返回 HTTP 429 `RATE_LIMITED`（按 `Retry-After` 等待后重连）或 503 `NOT_READY`（服务重启中，按 `server.restart` 的随机等待处理）（9.2）。③ `room.sub` 每连接每 10 秒最多 10 次，超出会收到 `error{RATE_LIMITED}`；缺口触发的重新订阅要合并，同一房间 1 秒内不重复订阅（第 7 章 reducer 规则 2、5）。

---

## V1.4 变更说明

对齐 PRD v1.6 与后端 TRD v1.4（B4 WebSocket 协议定稿，详见后端仓库 `docs/superpowers/specs/2026-11-17-b4-realtime-design.md`）。① **reducer 以订阅快照为准**（4.5③、第 7 章）：每次 `room.sub` 服务端都下发完整 `room.snapshot`，客户端用它整体替换房间状态，并把 `last_seq` **设为**快照的 seq（不取较大值，Redis 重启后 seq 会从头开始）；之后丢弃 seq ≤ `last_seq` 的事件，不带 seq 的事件直接应用，成员事件按 `user_id` 幂等；发现缺口或收到 `resync` 时对该房间重新发 `room.sub`，不再拉 `GET /rooms/{id}`（后端 MVP 不实现该接口）（9.2）。② **presence 只有 online / offline**：离线成员的 `PetView` 显示为睡觉（`mood=3`），收到 `presence.update` 立即切换，用户回到 App 时同屋的人立刻看到他的宠物醒来（10.1）；`member.joined` 自带新成员的 presence。③ `room.kicked` 新增 `reason=left`（自己在另一台设备上退出），处理与被移除相同但不提示；新增 `error` 帧与 `room.unsub`（第 7 章）。④ `WS_URL` 改为 `ws://10.0.2.2:8090/api/v1/ws`，与 REST 同一基础路径（19.4）。⑤ 订阅范围写明：连接后订阅自己所有在席房间（自己的 + 已加入的）（6.1）。

---

## V1.3 变更说明

对齐 PRD v1.5 与后端 TRD v1.3，前端 F0（登录与 onboarding）设计定稿，详见 `docs/superpowers/specs/2026-11-16-f0-login-onboarding-design.md`。① **契约生成改用 `swagger_parser`**（纯 Dart，无需 Java），替代 `openapi-generator` dart-dio（第 3 章、8.2）。② **环境先只建 dev**：暂不建 staging / prod flavor 与多入口，只用一个 `main.dart` + `--dart-define-from-file`；新增 `GOOGLE_SERVER_CLIENT_ID`、`APPLE_LOGIN_ENABLED` 两个键；本地后端端口改为 **8090**（与后端 `.env` 一致）（19.4、19.5）。③ **feature 内按需建层**：本地模型先放在用到它的 `application/`，出现跨 feature 共用时再建 `shared/models/`（第 5 章）。④ **首页底部导航改为四个 Tab：小屋 / 聊天 / 背包 / 我的**，场景与聊天分开，与常见社交 App 一致（11.0 线框、6.2 路由、11.4）。⑤ Onboarding 写入 4 道测试题、每个维度可手动翻转确认、“未满 13 岁”独立说明页（11.1、6.2）；会话状态在小屋阶段之前先用 `unknown / unauthenticated / needsOnboarding / ready` 四态（6.1）。⑥ **Apple 登录延后**：目前没有 Mac 与 Apple 开发者账号，F0 只做按钮与接口层（`APPLE_LOGIN_ENABLED=false`），上架 iOS 前必须补齐（第 20 章、21.1）。⑦ Android `applicationId` 定为 `io.github.jinheng0301.petbridge`，`minSdk 26`；Google 登录用 `google_sign_in` v7，`serverClientId` 为 Web 客户端 ID（第 3 章、15 章前）。⑧ 联调与测试去掉 docker compose，改为本机原生 PostgreSQL + Memurai 与 go-task；worker 尚未实现（19.2、19.5、21.2）。⑨ 背包状态“已满员作废”改为“已作废”（满员与解散都会作废）；错误处理补 `ROOM_NOT_FOUND`、`ONBOARDING_REQUIRED`、`ALREADY_MEMBER` 直接进房（11.3、第 18 章）。⑩ 宠物资源与 `PetView` 改按 `pet_type`（如 `happy_shiba`）命名，不再按 MBTI：后端成员信息只下发 `pet_type`（4.6、第 5 章、10.1、10.2、21.1）。其余章节（WebSocket 客户端、小屋渲染、本地存储、性能与安全）不变。

---

## （2026-11-14 结构调整，无功能变更）

第 4 章“总体架构”扩写为 4.1～4.6：新增 mermaid 总览图、分层职责与依赖规则、MVVM 对应、三条关键链路时序图（启动与会话判定 / 发送消息 / WS 事件入站）、子系统解耦说明；第 5 章“项目目录结构”改为 feature-first 且 feature 内按 `data / application / presentation / models` 分层，新增 `config/`、`shared/`（通用组件与共用模型）、`app/router`、`app/event_reducer`，并给出与常见前端分层的对照表；新增 11.0“界面总览与线框大纲”。`core/config/env.dart` 调整为 `config/env.dart`（19.4 同步）。

---

## V1.2 变更说明

对齐 PRD v1.4 与后端 TRD v1.2。① **修复会话状态机**（6.1、第 7 章）：V1.1 中只有"自己加入他人房间"才会从 `solo` 进入 `inRoom`，且 `solo` 状态不连接 WebSocket——朋友加入了你的小屋，你却收不到 `member.joined`、看不到小屋，最关键的邀请链路会直接坏掉。现改为 `solo` / `inRoom` 由房间数据派生（任一在席房间的成员数 > 1 即为 `inRoom`，全部回到 1 人时退回 `solo`，双向可切换），WebSocket 在完成 onboarding 后即连接并订阅自己的小屋，回到前台时再调用一次 `GET /rooms/mine` 校正。② **新增房主管理界面**（新增 11.6 节、6.2 新增 `/room/:id/manage` 路由）：移除成员、解散、自助补码，房主在自己的小屋里不显示"退出小屋"；被移除或被解散的一方收到 `room.kicked` 后退回首页、清除该房间的本地消息缓存与 `last_seq`，只提示"你已离开该小屋"，不展示原因与操作者（第 7 章 reducer 新增规则 5，第 18 章补充降级体验）。③ 极简测试确定为 4 题（每维度 1 题），PRD 已同步，11.1、21.1 去掉"待确认"。④ 错误码展示新增 `ROOM_LIMIT`、`NOT_ROOM_OWNER`、`OWNER_CANNOT_LEAVE`、`CODE_ISSUE_LIMIT`（后者按 `details.reason` 区分四种文案）。⑤ Widget 刷新对齐后端新增的 `widget.refresh` data-only 推送，并通过 `PUT /devices/current` 上报 `widget_installed`（14.2）；iOS 对静默推送有系统节流，不保证送达，Widget 上继续标注更新时间。⑥ 联调清单（19.5）补充房主移除成员、解散与补码、别人加入我的小屋三个场景。其余章节（网络层、WebSocket 客户端、小屋渲染、本地存储、i18n、性能与安全）不变。

---

## V1.1 变更说明

暂不首发中国大陆；新增 MVVM 架构说明；强制更新接口已与后端对齐。
