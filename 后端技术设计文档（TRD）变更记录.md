# 后端技术设计文档（TRD）变更记录：PetBridge

> 本文收录《后端技术设计文档（TRD）：PetBridge》每个版本的变更说明，新版本写在最上面。正文只描述当前设计；正文中的“（v1.x 新增）”等标记指向这里对应版本的说明。

---

## V1.17 变更说明

B6c（稳定性与安全加固）落地，对齐 PRD v1.13 与前端 TRD v1.15；设计见 `docs/superpowers/specs/2026-11-25-b6c-hardening-design.md`，计划见 `docs/superpowers/plans/2026-11-25-b6c-hardening.md`。无迁移、无新错误码、前端不改代码。**用户的决定**：① B7 之前先加固；② 采用应用内加固，登录放宽到每 IP 每分钟 30 次，验证码每 IP 每小时 30 次只算输错。

**本次的设计内容**（以下都是实现者的决定）：③ **可信代理**（15.4）：`TRUSTED_PROXIES`，非 local 必填。④ **过载保护**（12.1）：全局 200、单 IP 50、入房 8、WS 10000，超出 503；先读完请求体再占名额，写时限 15 秒。单 IP 超限用 503 而不是 429，因为前端把发消息的 429 显示为“发得太快了”。⑤ **时限**（12.2）：请求 8 秒、语句 5 秒、锁 3 秒，超时为 503。⑥ **Redis 熔断**（12.2）：只用于 api。⑦ **限流**（7.2、11、12.1）：每用户每分钟 10 次堵住并发绕过冷却；IPv6 按 /64；进程内计数有上限；刷新、登出、拉消息新增限流。⑧ **日志与指标**（13、14）：IP、哈希后的用户 id、`modctl whois`、单独的指标端口。⑨ **加密连接**（13、15.4）。⑩ **CI** 加 `govulncheck`。

**实现时定下的细节**：⑪ 写时限放在最外层、对所有路由生效：它会留在 keep-alive 连接上，只给部分路由设会让后来的请求写失败。⑫ WS 请求超时回 `RATE_LIMITED`：前端只在收到它时自动重订，其他错误码会让小屋一直没有快照。⑬ 熔断放行 go-redis 建连接时的内部命令，否则半开试探会被自己的握手拦住。⑭ 消息 30 天清理列入 B7；B8 写明是公开上线的硬门槛。⑮ 独立审查后补：消息落库后的推送与入队、事务提交都不再受请求时限影响（重试不会补发事件）；审核记录写入限 3 秒；Google 取密钥时等待者可按自己的时限放弃，失败后 5 秒内不重复下载；登录同时处理最多 40 个；单个 IP 连同上传中的请求最多 200 个；代理网段、数据库 DSN 与 Redis `skip_verify` 的检查收紧；`.env.example` 里空值后的注释会被当成值，改为单独成行。⑯ **Go 升到 1.26.11**（用户同意）：`govulncheck` 在 1.26.2 上发现 27 个会被调用到的标准库漏洞（含能让 HTTP 服务崩溃的），升级后为 0。

---

## V1.16 变更说明

为前端 F3 聊天补三项小改动，对齐 PRD v1.12 与前端 TRD v1.14；设计见 `docs/superpowers/specs/2026-11-25-f3-chat-design.md`，计划见 `docs/superpowers/plans/2026-11-25-f3-chat.md`（都在前端仓库）。**用户的决定**：① **私聊按成员分会话，全屋消息放小屋通知**：`scope=room` 的产品含义改为小屋通知（7.4、7.9 的“群聊”相应改称），真正的群聊列入第二版（18.3）。② **会话历史由消息接口按会话筛选**：不建 conversations 表，也不让客户端下载全部消息自己分组。

**本次的设计内容**（以下都是实现者的决定）：③ **按会话筛选**（7.4、第 8 章）：`GET /rooms/{id}/messages` 新增可选的 `scope=room` 与 `peer_id`，可与游标组合；两者同给或取值不合法返回 400 `VALIDATION_FAILED`；可见性规则不变，不加索引。④ **小屋通知上限**（7.4、第 8 章、12.1）：每人每间小屋每天 10 条【假设】，文本与短语都算，按发送者时区，从 `messages` 计数；检查放在查重放之后、前置审核之前；超出 429 `RATE_LIMITED`，`details.reason = "notice_daily"`，`Retry-After` 为到下一个零点的秒数；没有新错误码。⑤ **可空对象的契约写法**（第 8 章）：`MessageView.delivery` 仍在 `required` 里，写成 `oneOf: [{$ref: DeliveryView}, {enum: [null]}]`，生成的字段为 `@JsonKey(required: true) DeliveryView? delivery`（原计划的“移出 `required`”与升级 swagger_parser 都试过，没有用；swagger_parser 保持 2.2.0）；服务端输出不变。前端随包的 `assets/phrases/phrases.json` 是 `phrases.go`（version 2）的手工拷贝，要保持同步（7.9 短语一段）。⑥ 断线恢复（7.4）的“用本地最新消息 id 补齐”有漏洞，改为指向前端 TRD 第 7 章规则 11 的起点。⑦ 4.5 的链路②、第 13 章未成年人、第 16 章测试、第 17 章排期、18.1 假设同步更新；无迁移，`openapi.yaml` 版本 0.7.0。

---

## V1.15 变更说明

B6b（打卡与装扮）落地，对齐 PRD v1.11 与前端 TRD v1.13；设计见 `docs/superpowers/specs/2026-11-25-b6b-checkin-decor-design.md`，计划见 `docs/superpowers/plans/2026-11-25-b6b-checkin-decor.md`。**用户的决定**：① **打卡要有合作感**：同屋能看到今天谁打过卡，全员打卡有额外能量。② **全员奖励按 24 小时窗口**：每人按自己的日期打卡，不要求大家的“今天”是同一天。③ 用户确认的复述：打卡按小屋算；装扮自动摆在固定位置；单人小屋能打卡但没有全员奖励；退出、移除、解散都不清能量和装扮；打卡提醒推送留到 B7。

**本次的设计内容**（用户把“怎么做”交给实现者，以下都是实现者的决定）：④ **实现方式**（7.5）：锁房间行、一个事务内累计（不选“只存流水现算”，因为改阈值会让已解锁的装扮消失；不选 Redis 计数，因为 Redis 可选、可能丢）。⑤ **数值**：打卡 +10，全员奖励固定 +20，与人数无关；12 件装扮，第一次打卡解锁第一件，集齐 2 人约 34 天、5 人约 20 天；写在代码常量，不放 `app_config`。⑥ **奖励用掉打卡**：只看 24 小时窗口的话一早一晚可以一天领两次，所以每次奖励用掉每人最早的一条（`bonus_at`）。⑦ **“全员”只算在席且 active 的成员**：被封账号席位不动（B6a），算进去奖励永远发不出来；长期不来的成员不豁免；只在打卡时判断。⑧ **数据**（6.1，迁移 0007）：`checkins`、`room_progress`、`room_decor`；去掉没有用处的 `level`；`checkins` 不清理。⑨ **接口**（第 8 章）：重复打卡幂等返回 200、`already: true`；打卡每用户每分钟 10 次；没有新错误码。⑩ **快照与事件**（第 9 章）：新字段只进快照，`GET /rooms/mine` 与 `member.joined` 不变（打完卡退出、当天又回来的人，别人在下次快照前看不到他的勾）；两个事件用 `KindTransient`、不带 seq，前端现有 reducer 遇到不认识的带 seq 事件不推进 `last_seq`，带 seq 会让它反复重新订阅。⑪ **解散**（7.8）：能量、装扮、打卡记录保留，是“与初始状态一致”的例外。

**实现时定下的细节**：⑫ **`LocalDayBounds` 修正**：有的时区春季夏令时会跳过零点（如 America/Havana），`time.Date` 可能落到前一天 23:00，那一整天会被算成前一天、打不了卡；改为取当天的第一个时刻。润色配额与补码的“当天”用同一个函数，一起修正。⑬ 打卡时刻在拿到房间锁之后取，同一间小屋的打卡时间单调。⑭ 装扮的 `unlocked_at` 一律返回 UTC。⑮ 第 5 章目录、12.1 限流、第 16 章测试、第 17 章排期、18.1 假设同步更新；`openapi.yaml` 版本 0.6.0。

---

## V1.14 变更说明

B6a（内容审核、举报与屏蔽）落地，对齐 PRD v1.10 与前端 TRD v1.12；设计见 `docs/superpowers/specs/2026-11-23-b6a-moderation-safety-design.md`，计划见 `docs/superpowers/plans/2026-11-23-b6a-moderation-safety.md`。**用户在设计阶段的决定**：① **先面向熟人内测**，不是应用商店送审，审核做到“挡住明显的坏内容、留下可查的记录”即可。② **B6 拆成两段**（第 17 章）：B6a 合规（审核、举报、屏蔽、昵称过滤），B6b 养成（打卡与装扮，另写设计）；未成年人规则已在 B3 / B5 完成。③ **审核选方案 A**：本地五语种词库 + 模型返回的 `risk`，不接外部审核 API（只靠模型保不住同步段 100ms；外部 API 熟人内测用不上，以后作为新的 `Moderator` 实现接入）。④ **屏蔽选方案 2**：双向不投递、双向不能私聊、对方无感知、不影响同屋；**译文高危按来源区分**：只有词库命中译文时只隐藏这一语言组（可能只是翻译用词碰巧命中），模型判 `risk = block` 时整条消息对所有接收者撤回（说明原文有问题）。

**本次的设计内容**：⑤ **词库与匹配**（7.9）：`pkg/wordfilter`，所有语种合成一个 Aho-Corasick 自动机（不看声明的语言，混用语言也能命中），词库 `go:embed` 随代码发版、不做热更新，繁简各一份；归一化为 NFKC + 小写、片假名转平假名、去零宽字符；英文词条整词匹配，其余子串匹配并忽略空白与分隔符。⑥ **各环节**（7.1、7.4、7.9）：发送前高危返回 422 `CONTENT_BLOCKED`（不入库、不扣配额，短语不审核，重放查找在审核之前）；疑似照常发、`messages.mod_status = review`；译文过词库并与 `risk` 取更严；润色高危回退 `fallback`、疑似照常存；onboarding 昵称在事务外检查，被拦返回 422 并带 `details.fields = ["nickname"]`。被隐藏的 delivery 拉取不返回、不推送，润色按钮在扣配额前返回 `DELIVERY_NOT_FOUND`；整条撤回时发送者照常看到消息，不暴露审核结论。翻译失败与同语言的接收者不做译后审核。⑦ **数据**（6.1，迁移 0006）：`deliveries.mod_status`、`messages.mod_status` 取值约束，新表 `mod_flags`（人工复核队列，只在内容没有别处可查时存正文，保留 30 天、随 B7 的消息清理一起做）、`blocks`、`reports`。⑧ **屏蔽与举报接口**（第 8 章、7.9）：`POST /blocks`、`DELETE /blocks/{user_id}`、`GET /blocks`，每人最多 500 人（409 `BLOCK_LIMIT`）；`POST /reports` 校验双方曾在该房间有席位、消息归属与可见性，同一目标同一消息已有 open 举报时返回原来那条，每人每个 UTC 日 20 次（429 `RATE_LIMITED`，`Retry-After` 到下一个 UTC 零点）。⑨ **WS**（第 9 章）：新事件 `message.removed{room_id, message_id}`，只发给仍在席、与发送者没有屏蔽关系的接收者；新关闭码 4403。⑩ **缓存**（10.2、第 11 章）：`tr:*`、`po:*` 的值改为 JSON `{"t", "r"}`，命中时 `risk` 不再一律为 none；旧的纯文本值当未命中，键前缀不变；`risk = block` 不写缓存。⑪ **运营 CLI `modctl`**（7.9）：查看审核记录与举报、处理举报、封禁 / 解封，这就是 MVP 的人工复核队列。⑫ 第 13 章内容安全、日志脱敏、输入校验三行，12.1 限流、第 16 章测试、18.1 假设、第 19 章对应关系同步更新；第 5 章目录按实际文件名更新（`block_*`、`report_*`、`mod_flag_repo`、`modctl`）；第 8 章顺带把误放进错误码表的“安全 / 设备 / Widget”三行挪回接口表。

**计划里自己拍板的决定**：⑬ `ModResult` 增加 `Model` 字段（模型自己的判断），整条撤回看它而不是 `Source`，“词库 block + 模型 review”只隐藏一组。⑭ 整条撤回时这条消息所有 delivery 的 `translation_status` 一律置 `done`、`base_text` 不动，补偿扫描自然不再捡起，不用改扫描的 SQL。⑮ 举报去重用部分唯一索引 `(reporter_id, target_id, coalesce(message_id, 全零 uuid)) where status = 'open'`，并发重复举报也只有一条。⑯ 昵称检查前先读一次是否已 onboarding：已完成的直接走原来的幂等路径，不检查新昵称。⑰ 新 WS 关闭码 4403：账号被封或删除，前端不重连、回到登录页。⑱ `WordlistModerator` 在 `cmd/api` 和 `cmd/worker` 启动时加载词库，加载失败拒绝启动。

**实现时定下的细节**：⑲ **英文多词短语整词匹配**：只由 ASCII 字母、数字和单个空格组成的词条（含多词短语）都走整词匹配，文本里的连续空白先合成一个空格，避免短语误伤只含其中一个词的正常句子；代价是短语中间夹标点（如 `add me, on line`）时不命中，可以接受。⑳ **润色入队移到一轮翻译的最后**（7.4 第 12 步）：原来每个语言组写完就入队，后面的语言组触发整条撤回时，前面已入队、已扣配额的润色还会跑；现在整轮结束再统一入队。㉑ **被封账号**（7.3、7.9）：接收者只取 `status = active` 的在席成员，被封者不再生成 delivery、不再花翻译费用；已建立的 WS 在 ping 循环（每 25 秒）里查账号状态，不是 active 就以 4403 关闭，最迟约 25 秒生效，不做跨进程通知；席位与自己的小屋不动。㉒ `/blocks` 与 `/reports` 不另设每分钟的限流，举报只有数据库里每日 20 次的上限，屏蔽只有 500 人的总上限。

---

## V1.13 变更说明

配合前端 F2（实时小屋、宠物绘制与房主管理）设计定稿，对齐 PRD v1.9 与前端 TRD v1.11。**后端接口、事件、错误码与数据模型都不变**，F2 只用 B4 已有的 WebSocket 协议与 B3 的房主管理接口。唯一改动是演进路线（18.3）新增一句：第二版加入宠物养成（吃 / 洗 / 睡累积 level，level 决定亲密度并解锁玩法），现在不预留字段，到第二版再单独设计。文首“对应 PRD”与“配套文档”的版本号同步更新。

---

## V1.12 变更说明

B5b（润色与成本）实现时定下的细节，PRD 与前端 TRD 不变（客户端看到的字段、事件、错误码与 v1.9 一致）。计划见 `docs/superpowers/plans/2026-11-22-b5b-polish-cost.md`。① **重放在扣配额之前判定**（7.4 第 4 步）：B5a 的重放是在事务里插入冲突时才发现的，B5b 的发送方开关要在事务之前扣配额，弱网重试会被重复扣。现在先按 `(sender_id, client_msg_id)` 查一次，已有就直接返回原消息。同一 id 的两次请求**并发**到达时，两次都可能扣配额（最多多扣 1 次），不退还：这种情况很少见，而退还需要额外记账。② **接收方按钮先认领再扣配额**（7.4）：把 delivery 从 `none` 改为 `pending` 与扣配额放在同一个事务里，扣配额被拒就整体回滚。并发的另一次点击被行锁挡住，等前一次结束后再判断，所以连点、并发点击只扣 1 次；也不会出现另一次点击先拿到 `pending`、该行随后又退回 `none`，导致卡片一直显示“润色中”（客户端的状态只前进不后退）。已退出房间的接收者也返回 `DELIVERY_NOT_FOUND`。润色入队失败（Redis 不可用）时不在 api 进程内润色，留在 `pending`，按钮仍返回 202，由补偿扫描在 2 分钟后捡起。③ **极短文本的发送方开关**（7.4 第 4、5 步）：不扣配额，`polish_requested=true`；发送时已确定基础译文（同语言、只有符号）的那一行直接 `done`、润色文本等于基础译文，其余行由润色任务按基础译文再判一次。极短判断改为：有汉字、假名或韩文就按字数，否则按词数（10.3.1）。④ **缓存先于预算检查**（10.1）：翻译和润色都先查缓存，命中不花钱，超过预算也照样返回；未命中再查预算（翻译 2 倍、润色 1 倍）。B5a 时翻译是先查硬上限，这次一并改了。润色回了结果但没通过校验时，照样计入成本，不写缓存，也不换下一家供应商。⑤ **10.3.7 校验细则**：长度另设 4 个字符的下限（允许相差 max(30% × 字数, 4)），否则短句加一个语气词就回退；中日文数字只有紧跟单位字时才换算比较，单独一个“一”不算数字，“十分”（非常 / 足够）也不算，除非是“三点十分”“十分钟”这样的时间写法；@ 提及紧贴中日文时只取账号本身（拉丁字母）或名字的前两个字；MBTI 类型名只拦截基础译文里没有的。长度下限是否保留，等 `polisheval` 的真实评测结果出来再定。⑥ **`ai_usage_daily`**（10.2）：`day` 用 UTC 日期，与 `ai:cost` 一致；翻译记在发送者名下，润色记在 `polish_by` 名下，缓存命中不写；`user_id` 不加外键（统计表，账号删除时另行处理）。⑦ **配置**（15.4）：新增 `GEMINI_MODEL_POLISH`（配了 Gemini key 时必填）、`CLAUDE_MODEL_POLISH`（production 时必须在价目表里）、`AI_POLISH_ENABLED`；`AI_POLISH_DAILY_QUOTA` 限 0–10000；两个 `GEMINI_PRICE_*` 在任何环境都必须成对配置（原来只配一个时，非 production 下会被悄悄忽略）。⑧ **假供应商的润色结果**（15.5）改为“基础译文 ~”，原写法必然触发 MBTI 类型名校验。⑨ **评测工具**（10.3.9）：`cmd/tools/polisheval` 与评测集（五种语言各 41 句，9 类），`task polisheval` 运行，输出各语言的校验通过率与费用估算，导出 UTF-8 带 BOM 的打分表。达到 10.3.9 门槛仍是有真实用户之前的上线条件。⑩ worker 的 asynq 服务端改为用 go-redis 解析好的连接参数（与 api 一致），`GET /rooms/{id}/messages` 的 `limit=0` 改为 400（与 openapi 的 `minimum: 1` 一致）。

---

## V1.11 变更说明

B5a 实现后的全分支总审阅发现的问题，PRD 与前端 TRD 不变。① **付费 Gemini 计入成本**（10.2、15.4）：Gemini 的模型名来自配置，代码内置价目表里没有它的价格，付费 Gemini 的调用一直记为 0 元，每日预算与 2 倍翻译硬上限都看不到这部分花费。新增 `GEMINI_PRICE_IN_USD_PER_M`、`GEMINI_PRICE_OUT_USD_PER_M`（每百万 token 的美元价格）；`APP_ENV=production` 时，链上每家付费供应商都必须查得到价格（付费 Gemini 配齐这两个变量，Claude 的 `CLAUDE_MODEL_TRANSLATE` 必须在内置价目表里），否则拒绝启动；非 production 查不到价格仍记 0 并打一次警告。② **Redis 卡住时发消息不再等几秒**（7.4、第 11 章）：asynq 原先自己建一个 Redis 客户端（5 秒连接超时、会重试），入队也没有超时，Redis 无响应时发消息要等 5～20 秒才改走进程内翻译。现在 api 的 asynq 客户端共用应用已有的 Redis 连接（2 秒超时、不重试），入队最多等 1 秒，超时即走进程内翻译。③ `AI_DAILY_BUDGET_USD` 与两个 `FAKE_AI_*_FAIL_RATE` 拒绝 `NaN` 与无穷大（15.4）。

---

## V1.10 变更说明

配合前端 F1（前端 TRD v1.10），PRD 不变。PRD F2.9 要求背包显示房主今日剩余补码次数，但补码接口只在用完时返回 `CODE_ISSUE_LIMIT`（`daily_limit`），客户端拿不到这个数字。现在 `GET /rooms/mine` 中自己的小屋增加 `regen_remaining_today`，取值为 `OWNER_REGEN_DAILY_LIMIT` 减去房主时区今天已补码的次数（不小于 0），与补码校验第 4 步共用计数；他人小屋为 `null`，`room.snapshot` 不带这个字段（7.8、第 8 章、第 9 章）。它只反映每日次数，其他拒绝原因仍以补码接口为准。

---

## V1.9 变更说明

B5（消息收发与 AI 网关）设计定稿，对齐 PRD v1.8 与前端 TRD v1.9，详细设计见 `docs/superpowers/specs/2026-11-21-b5-messaging-ai-gateway-design.md`。① **落库即推原文卡片**（4.5②、7.4、第 9 章）：原写法是翻译完成才发 `message.new`，AI 一慢接收者就什么都看不到，与 12.2“先发原文卡片”和前端的“翻译中”骨架屏矛盾。现在消息落库后立即给每个接收者和发送者本人发 `message.new`，翻译结束发新事件 `message.translated`，润色结束发 `message.polished`。三者共用 `MessageView` 结构、都不带 seq、只投给订阅了该房间的连接，客户端按消息 id 插入或更新，delivery 状态只前进不后退。② **断线后从数据库补消息**（7.3、7.4、第 11 章）：`GET /rooms/{id}/messages` 支持 `before` / `after` 双向游标，重新订阅后用 `after` 补齐；删除 B4 留待评估的 Redis Stream `room:{rid}:events`。③ **供应商定为 Gemini 主力 + Claude 备用**（第 3 章、10.1、10.2、15.4）：都用官方 Go SDK，主备顺序由 `AI_PRIMARY` 决定，模型名都在环境变量里；Claude 默认用 `claude-haiku-5-5`。Gemini 免费层的数据会被 Google 用于改进产品，只能用于开发，production 下 `GEMINI_FREE_TIER` 必须为 false。**不接机器翻译兜底**，删除 `pkg/mt` 与 `MT_FALLBACK_API_KEY`、`LLM_PRIMARY_*`、`LLM_SECONDARY_*`。④ **翻译失败自动重试**（7.4、12.2）：都失败时 `translation_status = failed`，卡片显示原文 + “暂无法翻译”，不提供手动重试；asynq 重试 3 次后，由 worker 的补偿扫描每 10 分钟再试，24 小时后放弃。补偿扫描同时捡起停住的 `pending` 翻译与润色。⑤ **Redis 不可用时消息照常翻译**（4.1、7.4、12.2）：无法入队时 api 在本进程内有上限地翻译，结果经 B4 的本机兜底推送。⑥ **预算与配额**（10.2、第 11 章）：翻译与润色的估算成本都累加进 `ai:cost:{yyyymmdd}`；超过日预算关闭润色，超过 2 倍连翻译也停止；发送方润色开关每条消息扣 1 次，失败不退；润色总开关先用 `AI_POLISH_ENABLED`（B5 不建 `app_config`）。⑦ **接口与错误码**（第 8 章）：新增 `DELIVERY_NOT_FOUND`（404）、`POLISH_NOT_READY`（409）、`QUOTA_EXCEEDED` 的 `details.reason`、`CONTENT_BLOCKED` 定为 422；短语接口版本相同返回 304；已读接口移到 B7。⑧ **表结构**（6.1）：`deliveries` 增加 `translation_status`、`translate_attempts`、`polish_by`、`created_at`、`updated_at`，`messages` 增加 `phrase_id`、`polish_requested`；迁移 0004（B5a）、0005（B5b，`ai_usage_daily`）。⑨ 源语言取发送者母语，不做语言识别；纯 emoji 或标点的文本不翻译（7.4）。⑩ 第 17 章 B5 拆为 B5a（消息与翻译）、B5b（润色与成本）；15.5 本地运行加 `task worker`、冒烟步骤更新；16、18 章补充测试、假设与风险。

---

## V1.8 变更说明

前后端代码审查发现的问题，对齐前端 TRD v1.8，PRD 不变。① **refresh token 重试宽限**（7.1、第 13 章）：轮换后的旧 refresh token 在 **60 秒内**再次出现、且所在 token 族里仍有可用 token 时，视为客户端没收到或没存下上一次轮换的响应（超时、存储写一半时 App 被杀），返回一对新 token，并吊销该族其余所有可用 token，保证同一族始终只有一个可用 token；超过 60 秒、或该族已登出/已被判定盗用，仍按重放处理（吊销整族，`REFRESH_REUSED`）。并发用同一个旧 token 刷新时按行锁排队，每个请求都成功，最后一个留下。② **Google 公钥拉取失败返回 503 `NOT_READY`**（7.1、第 8 章）：此前 JWKS 下载失败和签名错误一样回 401，客户端会当成“登录被拒”；现在区分开，前端提示“服务暂时不可用，请稍后重试”。③ **`ROOM_CAPACITY` 生效**（7.1、15.4）：此前该变量只写在配置里，代码从未读取，房间容量始终是建表默认值 5。现在 onboarding 新建小屋时使用它，取值 2–5（`room_members.seat_no` 只有 1–5 号座位），超出范围启动即报错；只影响之后新建的小屋。分配座位时按房间自己的容量取座位号，不再写死 5。④ **注册邀请码的过期时间截到微秒**（7.1）：与奖励码、补码一致，首次 onboarding 的响应与之后幂等重放返回的 `expires_at` 完全相同。⑤ **进程崩溃后补发离线**（7.3、第 11 章）：v1.4 的已知局限是节点被强杀时不广播 `offline`。现在每个节点每 35 秒（presence TTL 的一半）扫描一次 `presence:u:*`，清掉已过期的连接；谁清掉了某用户最后一条连接，谁就向他的室友广播 `offline`（一次清理只有一个节点能删到，所以只广播一次）。为此 `presence:u:{uid}` 键本身的 TTL 改为 140 秒（成员仍是 70 秒），查询在线状态时不再顺手清理过期成员。Redis 不可用时不扫描。

---

## V1.7 变更说明

对齐 PRD v1.7 与前端 TRD v1.7，补上 AI 信使中最核心、此前只有原则没有规则的部分：MBTI 语气重构。① **新增 10.3 MBTI 语气重构逻辑**：MBTI 四个维度各对应一个语气旋钮（E/I 表达能量、S/N 具体度、T/F 情感温度、J/P 结构感），16 型是四个旋钮的组合，提示词由 8 个维度片段拼成，不为每一型单独写规则；写明能改与不能改的范围、两档润色强度、五种目标语言的礼貌规则（优先于旋钮）、示例、程序校验、提示词结构、评测门槛。② **润色只按接收方 MBTI 调整**【假设】：PRD v1.6 8.1 写的“发送方 MBTI + 关系语境”MVP 不使用，与 10.2 原有的“润色缓存只按接收者 MBTI 分 16 档”一致，PRD 8.1 同步修改。③ **MVP 只开放“轻”档**【假设】，“标准”档由 `app_config` 开关控制、默认关闭；润色缓存键加入档位（10.2）。④ **程序校验不通过即回退基础译文**（10.3.7）：数字、时间、链接等不一致、长度超限或新增 emoji 时丢弃润色结果，`deliveries.polish_status = fallback`，`message.polished` 带 `polish_status`，前端显示“未润色”（第 9 章、7.4）。⑤ 极短文本不调用模型（10.3.1）。⑥ 18.1、18.2 补充对应假设与风险。

---

## V1.6 变更说明

前端 F0 在模拟器上端到端联调时发现的问题，对齐前端 TRD v1.6，PRD 不变，接口行为不变。① **契约修正**（第 8 章）：`api/openapi.yaml` 是 OAS 3.0.3，`nullable: true` 的枚举字段必须把 `null` 写进 `enum` 列表；原先 Profile 的 `native_lang`、`age_band` 没写，未 onboarding 用户的 `GET /me` 返回 `null` 时，按契约生成的前端模型解析失败。现两个字段的枚举值都加上 `null`。② **本机集成测试串行运行**（15.5）：各包的集成测试共用同一个本机测试库，并行跑会互相清数据，`make test-int` 须用 `go test -p 1 ./...`（`Taskfile.yml` 的 `test-int` 已如此）。

---

## V1.5 变更说明

B4 实现后做了安全审查与代码审查，WebSocket 加固如下，对齐前端 TRD v1.5，PRD 不变。① **连接不再比 token 活得久**（7.3、第 9 章）：v1.4 只在升级时校验 token，被盗的 access token 连上后，即使用户登出也能一直收房间消息；现在服务端在该 access token 到期（默认 15 分钟）时以关闭码 **4401** 断开，客户端刷新 token 后立即重连。登出、封号对 WS 的影响因此与 REST 一样，最迟在 access token 到期时生效。② **限流**（7.3、12.1）：升级请求按 IP 每分钟 60 次、按用户每分钟 20 次，超出返回 HTTP 429 `RATE_LIMITED`；每条连接每 10 秒最多 10 次 `room.sub`，超出回 `error{RATE_LIMITED}`；`room_id` 不是 UUID 的直接回 `ROOM_NOT_FOUND`，不查库。③ **其余加固**（7.3）：服务重启开始后新的升级请求返回 HTTP 503 `NOT_READY`；`hello` 保证是第一帧；订阅等待快照期间暂存的事件超过 64 条即以 1008 断开；每个客户端请求背后的数据库与 Redis 操作 5 秒超时；连接的读写心跳协程与 Redis 订阅回调都有 panic 保护，不会拖垮整个进程。

---

## V1.4 变更说明

对齐 PRD v1.6 与前端 TRD v1.4，配合 B4（WebSocket Hub、presence、事件分发）设计定稿，详见 `docs/superpowers/specs/2026-11-17-b4-realtime-design.md`。① **断线恢复改为“每次订阅都下发快照”**（4.5③、7.3）：`room.sub` 一律返回从数据库生成的完整 `room.snapshot`，早于快照 seq 的事件客户端本来就会丢弃，补发没有收益，所以 B4 不写 Redis Stream `room:{rid}:events`，`last_seq` 字段保留但暂不使用，B5 有了 `message.new` 再评估是否需要重放；`resync` 改为“客户端重新发 `room.sub`”，`GET /rooms/{id}` MVP 不实现（第 8 章）。② **第 9 章协议重写**：WS 路径与其他接口一样在 `/api/v1` 下（`GET /api/v1/ws`）；新增 `room.unsub` 与 `error` 帧；只有发给全房在席成员的状态事件（`member.joined`、`member.left`）带 seq，个人事件与瞬时事件不带；`pet.tap` / `pet.action` 负载定稿，动作差异由前端宠物动画内部实现；`member.joined` 带新成员的 presence；`room.kicked` 新增 `reason=left`，`code.invalidated` 的 reason 补上 `dissolved`。③ **presence 只有 online / offline**（7.3、第 11 章）：离线时前端把宠物画成睡觉；`presence:u:{uid}` 改为 ZSET（成员为连接 id、分数为过期时间），最后一条连接关闭才判定离线，每次上下线都实时广播。④ **Redis 故障时本机兜底**（7.3、12.2）：写 Redis 失败的事件由本进程 Hub 直接推送（不带 seq），presence 退化为进程内计数；Redis 订阅重连后向本机所有连接发 `resync`。⑤ **补齐 B3 两处事件**（7.8）：解散时给房主发每个被移出成员的 `member.left{dissolved}`；主动退出时给退出者本人发 `room.kicked{left}`，让其其他设备同步离开。⑥ 新增环境变量 `MIN_APP_VERSION`（15.4），只用于 `hello`；WS 协议参数（心跳 25 秒、presence 70 秒、每用户 3 条连接等）为代码常量。⑦ 优雅重启改为发 `server.restart` 后立即断开（7.3）。

---

## V1.3 变更说明

对齐 PRD v1.5 与前端 TRD v1.3，配合前端 F0（登录与 onboarding）设计定稿，无接口变更。① **Google 登录接入真实校验**（7.1、第 5 章 `pkg/idtoken`）：`pkg/idtoken` 新增 Google 验证器——从 Google 的 JWKS（`https://www.googleapis.com/oauth2/v3/certs`，按 `Cache-Control` 缓存）取公钥，用 `golang-jwt` 校验 RS256 签名、`iss`（`accounts.google.com` 或 `https://accounts.google.com`）、`aud == GOOGLE_CLIENT_ID`、`exp`，返回 `sub`；`GOOGLE_CLIENT_ID` 为空时仍返回 501 `PROVIDER_NOT_CONFIGURED`。`GOOGLE_CLIENT_ID` 明确为 Google Cloud 中 **Web 应用类型** OAuth 客户端的 ID（前端 `google_sign_in` 的 `serverClientId` 用同一个值，Android 端另建 Android 客户端，不需要传给后端）。② **Apple 登录延后**：没有 Mac 与 Apple 开发者账号，Apple 继续使用占位验证器，上架 iOS 前补齐。③ 本地端口统一为 **8090**（与 `.env.example` 一致，15.4、15.5）。④ 4.4 公开路由组补上 `POST /auth/login/dev`（仅 local）。⑤ Go 版本按 `go.mod` 改为 1.26。⑥ 15.5 本地命令以 go-task（`task …`）为准，`make` 写法仅作对照；worker 尚未实现。

---

## （2026-11-14 结构调整，无接口变更）

第 4 章“总体架构”扩写为 4.1～4.6：新增 mermaid 架构总图、分层与依赖方向、路由分组与鉴权、三条关键链路时序图、子系统解耦说明；第 5 章“项目目录结构”改为 `handler / service / repository / model / middleware / task / platform / pkg` 的经典分层（api 与 worker 共用 service、repository、model，仅入口层不同）。原按业务域分包（`internal/auth`、`internal/invite` 等）的结构作废；已实现代码需按新结构迁移。

---

## V1.2 变更说明

对齐 PRD v1.4，并修正 V1.1 的几处设计缺陷。① **新增房主管理**（新增 7.8 节）：房主可移除成员、解散小屋、自助补码，房主不可退出自己的小屋；对应新增 `room_bans` 表、`room_members.left_reason`、`invite_codes.source=owner_regen`，第 8 章新增 3 个接口与 `ROOM_LIMIT`/`NOT_ROOM_OWNER`/`OWNER_CANNOT_LEAVE`/`CODE_ISSUE_LIMIT` 四个错误码，第 9 章新增 `room.kicked` 事件、`member.left` 增加 `reason` 字段。② **入房事务（7.2）补全**：V1.1 只写了规则、没落实到事务步骤——新增用户行锁（否则同一用户并发用两个码入房会突破"最多 2 间房"）、禁用自己的码、`room_bans` 黑名单校验、未成年人双向隔离（成年人也不能进含未成年成员的房间）；并定下全局统一加锁顺序 `users → invite_codes → rooms → room_members`，防止入房与解散并发时死锁。③ 奖励码数量改为 `min(配置值, 自己小屋空位数 − 现有未用有效码数)`，终身上限 20 的口径改为除种子码外所有来源累计，新增环境变量 `OWNER_REGEN_DAILY_LIMIT`。④ **`messages` MVP 不分区**：PostgreSQL 分区表的主键和唯一索引必须包含分区键 `created_at`，V1.1 的"按月分区"会让 `(sender_id, client_msg_id)` 无法全局唯一、重发幂等失效；单库 200 QPS 写入不分区足够，靠 30 天清理任务控制体积，第 1.2、3、6.1、18.3 节同步。⑤ 新增 Widget 刷新用的 data-only 推送 `widget.refresh`，`devices` 表新增 `widget_installed`（7.7）：V1.1 前端依赖静默推送刷新 Widget，后端却未定义。⑥ **纯本地运行说明**（15.1、15.5）：当前没有云端预算，仅本地开发与测试；补充依赖服务的两种运行方式（Docker Desktop / 原生安装）及 Windows 下用 go-task 替代 make。第 16 章测试与第 17 章排期同步。5.x 的整体架构、第 10 章 AI 网关、第 11~12 章 Redis 与稳定性设计不变。**（2026-11-14 补充，无接口变更）** 7.1 新增“账号状态与前后顺序”表：登录只建空 `users` 行，小屋与 signup 码只在 onboarding 事务里创建；并约定未完成 onboarding 的用户入房返回 `ONBOARDING_REQUIRED`（B3 实现，尚未列入第 8 章错误码清单）。

---

## V1.1 变更说明

暂不首发中国大陆；补充强制更新接口（`UPGRADE_REQUIRED`（HTTP 426）、WebSocket `hello.min_app_version`）。
