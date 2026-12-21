# Diag 诊断工作台

**Diag** 是基于 **DesignSoft SDK** 构建的工程故障诊断流程编排、受管接口接入与可离线交付工作台。它与同产品线的 MBSE 建模工具共享 DesignSoft SDK 的前后端公共底座与统一工程设计语言，同时完整承载诊断领域独有的 9 类诊断节点、槽位链执行、多模式调度、历史回退、已发布接口画布图元化与纯 Python 独立代码包导出能力。

---

## 核心特性

- **可视化诊断流程编排**
  - 内置 9 类诊断领域节点（开始、分类、排查、排查动作、结论、处置措施、跳转、问题解决、上升）与 81 对严格连接规则实时校验。
  - 支持节点类型无损转换（发布期自动裁剪无关字段）、多级目录树管理、协同编辑锁（首次修改自动检出 + 2 秒防抖暂存 + 管理员代存/丢弃）、版本冻结与流程包（ZIP + 内容寻址附件）导入导出。
- **外部 Python 工程接入与 6 步受管接口封装**
  - 在线登记/管理多个外部业务工程，支持为每个工程配置独立的 Python 解释器或虚拟环境（`venv`）。
  - 自动探测 5 类调用形态（构造器、实例方法、模块函数、类方法、静态方法）及完整形参签名。
  - 完整的 **授权工程 → 选择接口 → 端口映射 → 试跑验真 → 独立审核 → 发布版本** 受管治理闭环，管理员与审核员凭据分离。
- **已发布接口画布图元化**
  - 发布后的受管业务接口自动出现在设计页左侧「图元面板」的「已发布接口」分组中，支持「工程已发布」作用域筛选、关键词搜索与直接拖放到画布。
  - 拖放非构造器接口自动生成合规「排查」节点并预绑受管槽位与公开默认值；若为实例方法且同工程存在唯一匹配构造器，自动一步挂载至开始节点（支持 `Ctrl+Z` 整体撤销）。
  - 拖放构造器接口安全挂载至唯一开始节点，不重复创建开始节点，不覆盖已有同名对象配置。
- **多模式诊断执行与实时回放**
  - 支持 **自动串行**、**限额并行**、**纯手动诊断**（无需业务 Python）以及 **单向手动转自动**。
  - 分类节点在自动模式下自动穿透、手动模式下提供人工选路；支持基于历史到访的**代次回退**与上游结果/拉取缓存复用。
  - 执行页通过 **SSE 事件流**实时同步状态，清晰区分 **「排查失败（无匹配分支）」** 与 **「执行报错（接口异常挂起）」**，内置多图缩放查看器、带坐标轴与悬停读数的趋势曲线以及白名单附件安全预览。
- **纯 Python 独立可运行离线包**
  - 针对明确授权源码导出的工程，可将诊断实例导出为带 Ed25519 签名与 SHA-256 完整性清单的**纯 Python 工程包**（`flow.py` + `runtime/` + `configuration.json` + 冻结业务源码，零宿主二进制）。
  - 脱离服务端后可直接在目标环境通过 `python flow.py --mode serial|parallel` 独立运行，行为与在线完全一致。

---

## 双仓库架构（Diag 依赖独立 SDK 仓）

本仓库为 **Diag 产品独立仓**，将 **DesignSoft SDK** 作为独立 GitHub 仓库依赖（不拷贝 SDK 源码入本仓）。本地开发与构建时，请将两个仓库克隆到**同一父目录**下并保持目录名为 `SDK` 与 `Diag`：

```text
<workspace>/
├── SDK/                 # DesignSoft SDK 独立仓库（需先构建前端包 dist/）
│   ├── go/              # Diag go.mod 通过 replace => ../SDK/go 引用
│   └── vue/packages/    # Diag prepare.ps1 从此处同步 model-canvas 与 studio-vue 的 dist/
└── Diag/                # 本仓库
    ├── *.go             # Go 本地宿主服务（目录、流程、工程、受管接口、调度、SSE、存储、离线打包）
    ├── bridge.py        # 受管目标 Python 槽位执行桥
    ├── portable/        # 离线独立纯 Python 运行时（flow.py / session.py）
    ├── bench/           # 内置独立检修试验台示例模块与预置清单
    ├── web/             # Vue 3 + TypeScript 前端工程
    ├── docs/            # 规格文档、使用手册与批次验收索引
    ├── prepare.ps1      # 从同级 ../SDK 同步前端发行包到 .deps/
    ├── start.ps1        # 一键构建并启动脚本（Windows PowerShell）
    └── verify.ps1       # 全链路构建与自动化验收脚本
```

### SDK 复用关系一览

| 层级 | 来源 | 能力范围 |
|---|---|---|
| 后端 Go 底座 | `../SDK/go` | 外部工程路径校验与发现（`catalog`）、受管接口封装治理（`studiocatalog`）、图规范与策略校验（`studiobridge` / `model`）、防漂移隔离执行（`target`）、Ed25519 签名归档（`packaging`） |
| 前端组件底座 | `../SDK/vue/packages/*/dist` | 工作台外壳与图元面板（`@mbse/studio-vue`）、交互式/只读流程图画布（`@mbse/flow-canvas-vue`）、统一双主题与标准控件（`DsDialog` / `DsButton` / `DsInput` / `StudioFieldControl`） |
| Diag 领域扩展 | 本仓库 | 9 类诊断节点与 81 对规则、多级目录树与编辑锁、诊断多模式调度与回退引擎、图形化槽位与实参编排、受管接口画布图元化、纯 Python 独立离线运行时 |

---

## 环境要求

- **Go**：1.23 或更高版本（运行竞态检测 `go test -race` 需支持 cgo 的编译器）
- **Node.js & pnpm**：Node.js 20+、`npm`（构建 SDK 前端包）与 `pnpm`（安装和构建 Diag 前端）
- **Python**：3.10 或更高版本（用于运行内置示例或外部业务模块）
- **Chrome / Chromium**：仅运行 Playwright 端到端浏览器测试时需要

---

## 从 GitHub 克隆并快速启动

### 第 1 步：并列克隆 SDK 与 Diag 两个仓库

```powershell
mkdir DesignSoft
cd DesignSoft
git clone -b master https://github.com/sqlwmza/designsoft.git SDK
git clone -b master https://github.com/sqlwmza/Diag_SDK.git Diag
# （可选）切换到约定发布的 SDK 版本标签，例如：
# git -C SDK checkout v0.1.0-rc.5
```

### 第 2 步：构建 SDK 前端发行包（首次克隆必做）

由于 SDK 仓库不提交构建产物 `dist/`，首次克隆后须先构建两个前端包：

```powershell
npm --prefix SDK/vue/packages/model-canvas ci
npm --prefix SDK/vue/packages/model-canvas run build
npm --prefix SDK/vue/packages/studio-vue ci
npm --prefix SDK/vue/packages/studio-vue run build
```

### 第 3 步：一键构建并启动 Diag（内置示例）

```powershell
cd Diag
# （可选）配置管理与独立审核凭据，用于体验工程登记与 6 步受管接口封装治理
$env:DIAG_ADMIN_TOKEN  = "请替换为你的管理凭据"
$env:DIAG_REVIEW_TOKEN = "请替换为不同的审核凭据"

.\start.ps1 -Build -Example
```

启动完成后打开浏览器访问：`http://127.0.0.1:9317`

### 启动空白工作区与常用参数

```powershell
.\start.ps1 `
  -Data var/workspace-a `
  -Sources bench/allow.json `
  -Python python `
  -Port 9320 `
  -AllowSourceExport "检修试验台"
```

| 参数 / 环境变量 | 说明 | 默认值 |
|---|---|---|
| `-Port` | 本机监听端口（仅绑定 `127.0.0.1` 回环地址） | `9317` |
| `-Data` | 独立数据目录（存放事务库 `diag.db` 与内容寻址附件 `files/`） | `var/current` |
| `-Sources` | 仅在首次初始化空白数据目录时导入的外部工程 JSON 清单 | 空 |
| `-Python` | 宿主默认 Python 解释器路径（单个工程可单独覆盖） | `python` |
| `-AllowSourceExport` | 允许导出离线源码包的工程名（逗号分隔，默认禁止导出） | 空 |
| `-Example` | 在空白目录注入「冷却回路异常排查」示例流程及内置试验台 | 关闭 |
| `-Build` | 启动前同步 SDK 前端发行包并重新编译前后端 | 首次缺 `web/dist` 时自动构建 |
| `DIAG_ADMIN_TOKEN` | 工程管理、封装试跑、发布及管理员锁接管凭据（未设置则禁用管理写操作） | 未设置 |
| `DIAG_REVIEW_TOKEN` | 独立审核凭据，必须与 `DIAG_ADMIN_TOKEN` 不同（未设置则禁用审核操作） | 未设置 |

---

## 文档导航

- **完整操作使用手册**：[docs/USER_GUIDE.md](docs/USER_GUIDE.md)（按角色详解工程接入、接口封装、图元拖放、诊断执行与纯 Python 离线运行）
- **业务与技术规格**：[docs/spec.md](docs/spec.md)
- **架构对齐与迭代规格**：
  - [Diag × SDK 架构对齐与分阶段整改规格](docs/Diag-SDK架构对齐与分阶段整改规格-20261220.md)
  - [Batch D5 已发布接口画布图元化规格](docs/Batch-D5-已发布接口画布图元化规格-20261221.md)

---

## 开发与验证

```powershell
# 运行全链路验证（Go vet / race 单测 / 离线纯 Python 包独立执行 / vue-tsc / Vite 构建 / Playwright E2E）
.\verify.ps1

# 如有外部公开行为样例目录，可一并运行外部样例回归
.\verify.ps1 -Examples <path-to-examples>
```

---

## 安全与部署边界

1. 宿主服务默认仅监听本机回环地址（`127.0.0.1`），并校验 `Host` 与 `Origin`；每个数据目录仅允许运行一个宿主进程。
2. 外部业务 Python 代码以当前操作系统账号权限在隔离工作目录中执行，**本系统不提供容器级 OS 沙箱**，请仅登记受信任的内部业务工程。
3. 管理凭据与审核凭据仅存于浏览器当前标签页的 `sessionStorage`，关闭标签页即清除，不会写入流程草稿或持久库。
4. 离线源码导出默认关闭，必须通过 `-AllowSourceExport` 显式放行；离线运行前自动校验 Ed25519 签名清单与全部文件 SHA-256 摘要，篡改即阻断。
