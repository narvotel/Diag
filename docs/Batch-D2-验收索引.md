# Batch D2 后端与独立交付验收索引

本地环境为 Windows x64、Go 1.27.5、Python 3.11.9。仅执行 D2，未修改 SDK、外部项目或 Diag 前端交互。证据位于 [本地归档](../.local/d2/)，不进入源码分发。

## 门禁与证据

| 核对项 | 本机实测 | 文件 |
|---|---|---|
| Go | vet 通过。race 通过 19 个顶层测试和 5 个外部样例子测试，无跳过 | [环境](../.local/d2/env.log) · [vet](../.local/d2/vet.log) · [race](../.local/d2/race.log) · [构建](../.local/d2/build.log) |
| 工程与治理 | 同名 sensor.measure(2) 在系统解释器与独立 venv 分别返回 4、5。五类调用形态、空默认值、签名、构造器与实例方法、错误预期、越权审核、重启绑定与撤权均验证 | race.log 中 TestD2RegistryAndMetadata、TestD2Workflow |
| 存储与协作 | 同修订并发只成功一次。目录递归改名、同级冲突、环路、重启锁、管理代存与丢弃、SSE 终态关闭、多图和伪装扩展名均验证 | race.log 中 TestD2FoldersLocks、TestD2Events、TestD2InitialImportAndCAS、TestD2ImagesAndFailureClasses |
| 外部样例 | category-showcase、slot-showcase、composed-basic、desktop-mvc、code-export-standalone 全部读取真实 workflow.json 和普通业务模块。后面三项另跑独立包 | race.log 中 TestExternalContracts、TestD2MoreExternalContracts |
| 独立交付 | 关闭独立宿主，移除其可执行文件、数据目录及模块后分别解压。水温 82 ℃ 走 yes，压力 0.45 MPa 走 no。串行峰值 1，并行峰值 2。逐次比较调用、测量与出口，回退到第二次到访改选 no 后上升。配置篡改在执行前拒绝 | [离线包](../.local/d2/standalone.zip) · [独立验证](../.local/d2/offline.log) · 同目录 serial/parallel 的 online/offline JSON 与 rollback-offline.json |
| 前端兼容 | vue-tsc、Vite 构建、Playwright 通过。Vite 主块超过 500 kB 有提示。首次浏览器测试在分类任务切换前写入上一待办，测试改用判断依据占位符等待，未修改产品页面 | [构建](../.local/d2/web-build.log) · [浏览器](../.local/d2/playwright.log) |
| 范围 | 旧目录已从工作区移除。SDK 与原项目按 Git 可见文件比对 | [变更与摘要核对](../.local/d2/changes.log) |

## 接口约定

宿主仅监听本机。工作目录对应单个宿主进程，`diag.db` 保存事务记录，`files/` 保存按摘要寻址的附件。首次启动从本宿主既有 flows、runs、modules JSON 迁入，保留原件。迁移前暂存副本由管理员核对接管。`-sources` 仅初始化时读入，支持每工程 `python`，缺省取 `-python`。只登记可信代码，SDK 目标执行不提供操作系统安全沙箱。

- 启动前分别设置不同的 `DIAG_ADMIN_TOKEN`、`DIAG_REVIEW_TOKEN`。管理和审核请求以 `Authorization: Bearer <对应凭据>` 发送，未配置时禁用相应能力。JSON 请求使用 `application/json`。
- `/api/projects` 支持 GET、POST，`/api/projects/{id}` 支持 GET、PATCH、PUT、DELETE。字段为 `name/root/python/module/exports/include`，另可用 `modules` 申明其他模块及其导出列表。`GET /api/projects/{id}/probe?module=...` 返回调用形态、参数、默认值、必填、说明和指纹。空导出列表可先探测后授权。修改工程会使旧环境锁失效。
- `/api/projects/{id}/interfaces` 的 GET 返回公开契约，POST 保存草稿。正文含 `id/version/name/module/spec/sample/expected`，实例方法另传 `constructor` 构造实参。`spec` 使用 SDK InterfaceSpec，支持 source、literal、omit、公开默认值、objectOutput 和 objectBinding。高级代码映射不属于此独立包子集。`GET .../interfaces/drafts` 核对草稿。依次 POST `trial`、`review`、`publish` 子路径，每次传上次回执的 id、version、generation。复核使用独立审核凭据及 approve、reason。试跑验真后才可审发。完整请求样例见 [TestD2Workflow](../d2_test.go)。
- 槽位支持 `{"project":"工程名","managed":{"id":"read","version":"1.0.0"},"arguments":{}}` 或已授权的 module、interface 直连。工程间传递 JSON 兼容值，对象及拉取缓存留在各自的工程空间。
- `/api/folders` 支持 GET、POST，`/api/folders/{id}` 支持 GET、PATCH、DELETE，使用 name 和 parent。目录非空拒删。流程移动支持 folderId 或既有 folder 路径。
- `/api/flows/{id}/` 下 POST checkout、commit、discard、admin/commit、admin/discard，PUT working。携带最新 stamp，暂存传 draft。按 HttpOnly 会话或客户端保密的 X-Diag-Session 判定持有者，X-Diag-Editor 仅为显示名。校验不通过保留工作副本。早期动作式请求兼容。
- `GET /api/runs/{id}/events` 首帧及变更帧为 Trace，终态关闭，重新连接读最新状态。`route/no-successor` 仅收敛当前分支，`execution/exception` 挂起 failure 待办。`GET /api/files/{hash}?name=...` 对后缀与内容双检，SVG、HTML、XML 强制附件。无名称的旧图片链接只放行识别出的白名单栅格图。
- `GET /api/packages/code/{runId}` 仅导出 `-allow-source-export` 已放行的自动实例。SDK packaging.Package / Verify 负责包含 README 与全部载荷摘要表的签名控制包，Diag 将控制文件与源码合入最终 ZIP，再用 SDK ProductSource 私有通道登记、校验和取回。最终源码 ZIP 不适用 SDK 成品白名单。响应头提供 X-Diag-SHA256 与 X-Diag-Ed25519。收件方应通过可信渠道核对 ZIP 摘要。Python 入口检查清单和文件摘要，独立运行无需 SDK 或签名库。目标解释器须具备业务依赖，现场第三方库兼容性未在本批验证。

## 复验

在 Diag 根目录执行 `.\verify.ps1 -Examples H:\code\Diag\examples`。只复验已解压的离线包时，分别执行 `python flow.py --mode serial` 和 `python flow.py --mode parallel --max-parallel 2`，处置待办回车，串行出现成功后选择 `continue`。在处置待办输入 `back 2 no 复核` 可验证旧到访回退。

## 文件分组

- 工程、接口与运行改动涉及 `main.go`、`projects.go`、`managed.go`、`bindings.go`、`bridge.py`、`blueprint.go`、`journey.go`。
- 存储与协作涉及 `host.go`、`store.go`、`events.go`、`go.mod`、`go.sum`、`tools/go-env.ps1`。首次构建需有 bbolt 与 x/sys 模块缓存或可访问 Go 模块源，本批实测回归使用 GOPROXY=off。
- 交付涉及 `offline.go`、`exchange.go`、`portable/flow.py`、`portable/session.py`。
- 测试与说明涉及 `diagnosis_test.go`、`d2_test.go`、`tools/check_offline.py`、`web/check.mjs`、`AGENTS.md`、`README.md`、`docs/spec.md` 和本文。`web/src` 未变更。
