# Diag 业务规格与 SDK 调用核查

本项目是 DesignSoft SDK 的下游应用。原平台 `H:\code\Diag` 的设计和实现用于提取业务约束，保留的对象是可观察行为。新宿主没有原 FastAPI、数据库服务、Vue Flow、旧调度器或原 Python SDK 的构建依赖。原服务关闭时也能从空白流程开始建模和诊断。旧目录下的 Python 样例只在可选的兼容测试中充当外部业务模块。

## 1 需求依据

| 原项目中核对的材料 | 提取的业务要求 |
|---|---|
| `docs/spec.md` 第 1、4、5、6、7、8 章 | 流程库、草稿与发布分离、诊断任务、人工作业留痕、历史、导入导出 |
| `backend/app/services/rules.py`、`compiler.py`、`src/domain/kinds.ts` | 九类节点、允许后继、端口、必填说明、重复连接、分类选项、可达性及可退出回路 |
| `backend/app/services/slots.py`、`worker/slot_runtime.py` | 构造对象、拉取缓存、处理、展示、判定、节点内传值、参数来源及对象快照 |
| `backend/app/services/domain_runner.py`、`backend/app/api/instances.py` | 手动与自动差异、分类穿透、切换、待办、分支、回退与终止 |
| `backend/app/services/flow_format.py`、`packages.py`、`api/flows.py` | 交换格式、附件摘要、发布裁剪、不可变版本、检出 |
| `examples/category-showcase`、`examples/slot-showcase` | 原样使用公开流程与普通业务工程，验证新宿主是否得到预期行为 |

## 2 SDK 直接承担的能力

| 使用入口 | 实际调用 | Diag 提供的内容 |
|---|---|---|
| `web/src/Design.vue`、`domain.ts` | `createStudioStore`、`createCoreContribution` 的 flow 编辑器、`WorkbenchShell` | 从宿主取得 `StudioDefinition`、端口、字段与 Policy。前端无第二份后继矩阵 |
| 同一编辑器 | SDK 画布端口检查、`mutateProcess` 的策略判定、原生 `diagnostics`、`StudioFieldControl`、`undo/redo`、`snapshotDraft/save` | 配置字段、类别、可多后继的语义、槽位、顺序与切换类型。仅排除与业务多后继相冲突的通用重复出口提示，相同分支连到同一目标仍阻断 |
| `blueprint.go` | `studiobridge.Decode`、`PolicyIssues`、`model.Revision.Validate`、`SemanticDigest` | 声明 9 类节点、81 个前后继配对和 7 条组合约束。按类型重建可信元数据，复验必填、分类数量、入口、可达终点、顺序和是非出口。草稿可保存未完成项 |
| `bindings.go` | `catalog.DiscoverPython`、`target.Pin/Install/RunPython`、`codegen.Result` | 业务工程授权清单、函数签名和实参、冻结源码、对应节点位置。`bridge.py` 只适配可信的外部 Python 模块 |
| `journey.go` | `runstate.New/Claim/Commit/Checkpoint/Save/Reopen/Restore/Shared` | 把当前就绪到访交给 SDK 领票和提交。按人工选择、诊断结果动态计算下一批动作，保存分支对象、匹配有效待办并维护到访代次 |
| `web/src/Instance.vue` | `FlowCanvas` 只读图、选中节点、`edgeTrace` | 访问历史、依据、处置、重选路径与现场数据展示。运行记录和对象不进入 StudioDraft |

`TestNativeProjectionBoundary` 直接调用 SDK 的 `studiobridge.Project`，当前返回 `unsupported_operation`，涉及分类、排查、结论、处置、解决和上升。故采用 SDK 的 Action 与 Succession 表达模型，复用 SDK 规则、修订、运行票据和 Python 目标接口。动态分类展开、人工判断和四槽协议由 Diag 实现。此处没有把诊断图当作 SDK 已支持的普通公式图编译。SDK 增加相应能力时须复查适配边界。

## 3 本机已复核的行为

| 业务路径 | 结果与验收依据 |
|---|---|
| 从空白开始 | Chrome 下通过 SDK 图元面板创建排查与上升，保存重开，实拖三个端口，填写四项说明，发布，答复并上升。见 `web/check.mjs` |
| 规则防绕过 | 独立解析旧连接表得到 27 允许、54 禁止，同新目录 81 对一致。前端实拖开始到解决被拦，开始到排查可连且可撤销。伪造 operation 在服务端被拒 |
| 版本、文件 | 过期保存拒绝、顺序进入语义摘要、类型切换保留待裁剪字段、发布裁剪、ZIP 交换、附件内容篡改拒绝。发布后新实例使用固定版本，首次自动执行冻结授权业务源 |
| 手动 | 移除业务解释器及授权模块后，已有版本仍可选分类、判断、处置和回退。重启后恢复至指定到访，旧答复无效。切自动前初始化失败保留原待办，自动切手动被拒 |
| 自动 | 串行穿透分类，82 ℃ 超过 75 ℃，复核后可结束或继续同级。并行上限 2，人工等待占名额。异常留待人工处理。相同节点两次到访命中拉取缓存。终止后清理活动票据和对象 |
| 原公开样例 | 分类流程得到振动峰值 8.01、阈值 5，进入更换轴承待办。四槽流程将阈值设为 20，逐步得到表格、曲线、图片、指标和文字。漏填现场参数可用同一待办修正 |
| 交付 | 工作流包与源码包分开。未授权的源码导出拒绝。停止隔离宿主并移除其工作目录后，解压授权包，以 `python flow.py --mode serial` 运行，修订、调用、结果和出口相同 |
| 运行隔离 | 业务记录按 bbolt 事务提交，附件按 SHA-256 寻址。修订戳、会话持有锁和待办身份分别校验。Windows 并发轮询与提交有专项测试。现场调用中断时禁止启动即重放，保留待核对原因 |

## 4 仍需区分的兼容边界

- 当前交付是新的本地工作台。旧 SQLite 库、在途实例、历史生成执行器与全部旧 REST 路由没有迁移。不得把原数据库当作本地数据目录。既有流程以文件交换方式接入。
- D2 已接入 SDK 的工程探测、封装验真与发布流程，支持独立解释器、目录树、锁、管理接管和 SSE。D3 在设计端使用图形化参数与槽位、目录树和工作副本协作。执行回放继续用既有轮询，SSE 前端接入留待 D4。
- 在线运行使用可序列化对象快照，工程间仅传 JSON 数据。已验同名模块隔离。常驻进程、硬件句柄和现场私有依赖仍需实地验证。
- 独立包使用纯 Python 调度与同源槽位执行器。SDK packaging 的成品白名单不接受 Python 源文件，因此按签名清单与私有产品源码两层交付。未更改 SDK。
- 本机已复验五个公开流程。早期组合交换仅迁移可保真的无资源单调用投影。旧平台数据库、全部 REST 路由及生产数据切换不在本批验收范围。

接口约定、复验命令与实测证据见 [Batch D2 验收索引](Batch-D2-验收索引.md)。

设计期工作台的凭据、锁、只读目录与实测证据见 [Batch D3 验收索引](Batch-D3-验收索引.md)。
