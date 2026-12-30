# 版本改造对照（按版本查改了什么、从哪版起生效）

一表看清：**哪个版本改了哪块、改动落在哪个文件、从哪一版起对外生效**。
改了新东西就往表里加一行；查「这版为什么这样」也从这里进。

相关文档：[CHANGELOG.md](../CHANGELOG.md)（源码视角的完整记录）· [TECHNICAL.md](../TECHNICAL.md)（注入原理）· [RELEASE.md](RELEASE.md)（发版流程）

---

## 一、版本基线（标签 → 提交 → 基于的 Typora 版本）

> 这里有两个版本号，别混：
> - **发行版本（v1.0.x）** = 本工具（补丁 + 打包）的版本号
> - **Typora 原生版本（1.14.x）** = 被改造的软件版本；绿色包内置的那一版，脚本版不绑定

| 版本 | 标签指向 | 日期 | 主题 | 基于 Typora |
|---|---|---|---|---|
| v1.0.0 | `9341a8c` | 2026-07-20 | 首个可用版本（脚本版） | 用户自装，未绑定 |
| v1.0.1 | `fd0433b` | 2026-07-26 | SLicense 定时恢复，堵 2nd 二次验证清空 | 用户自装，未绑定 |
| v1.0.2 | `487f378` | 2026-08-24 | 静默化试用弹窗（提前 + 高频恢复） | 用户自装，未绑定 |
| v1.0.3 | `c5612da` | 2026-09-10 | 屏蔽 2nd 定时器，根治运行中「试用 0 天」 | 用户自装；包内附 1.13.7 / 1.14.6 安装包 |
| v1.0.4 | `d14f7d9` | 2026-10-23 | 拦截自动更新，根治次日授权失效 | 实测于 1.14.10 |
| v1.0.5 | `3f02157` | 2026-10-23 | 新增免安装绿色版（指纹运行时匹配） | 绿色版内置 **1.14.10** |
| v1.0.6 | `c9bf639` | 2026-10-24 | 修绿色版换机未激活；启动器改编译版 exe | 绿色版内置 **1.14.10** |
| v1.0.7 | 以 `git rev-parse v1.0.7` 为准 | 2026-12-16 | 修 Go 工具注册表缺键与提权用户配置 | 绿色版内置 **1.14.17** |
| v1.0.8 | 以 `git rev-parse v1.0.8` 为准 | 2026-12-30 | 绿色版内置 Typora 升级到 1.14.18（修复 Mermaid 渲染） | 绿色版内置 **1.14.18** |

> v1.0.5 及更早的标签按当时规则打在「代码提交」上；自 v1.0.6 起统一打在**本版最后一次提交**上。

---

## 二、改造总表（每行一项能力）

| 改造 | 首次生效版本 | 落在哪 | 解决的问题 |
|---|---|---|---|
| 注入 Hook（fs 重定向 + `crypto.publicDecrypt` + `protocol.handle`） | v1.0.0 | `typora_crack.js` 注入模板 | 伪造授权实体、让 app 读 `app.bak\` |
| SLicense 定时恢复 | v1.0.1 | `restoreSLicense()` | 二次验证把注册表 license 清空 |
| 试用弹窗静默化（提前 + 高频） | v1.0.2 | `restoreSLicense()` + 窗口 dom-ready | 启动空窗期弹「试用 X 天」 |
| 2nd 定时器屏蔽 | v1.0.3 | `__hookSetTimeout` | 运行约 8 分 50 秒概率性无条件吊销 |
| IDate 兜底刷新 | v1.0.3 | `refreshIDate()` | 漏网吊销后显示「试用 0 天」 |
| `electron.net.request` 拦截 | v1.0.3 | 注入模板 | electron-fetch 走的是 net.request 而非 net.fetch |
| 自动更新拦截（4 个网络出口） | v1.0.4 | `isUpdateUrl()` | 静默更新覆盖补丁 → 次日失效 |
| 绿色版（整目录可分发） | v1.0.5 | 打包流程 + `DOC/BUILD-GREEN.md` | 免安装、免 Node.js |
| 指纹运行时匹配（`__getRealFp`） | v1.0.5 | 注入模板 | 换机器后实体指纹与打包机不符 |
| **指纹预热 + 注册表缓存（`__warmRealFp` / `MFp`）** | **v1.0.6** | 注入模板 | **v1.0.5 的竞态：异步取指纹赶不上同步校验** |
| **绿色版启动器改编译版 exe** | **v1.0.6** | `scripts/launcher/Program.cs` | **内联 PowerShell 不稳、失败静默** |
| **快捷方式三态标记 + 自检自愈** | **v1.0.6** | 同上 + `SETUP.bat` | **图标被删/文件夹挪位置后不恢复** |
| **脚本版包不附带 Typora 历史安装包** | **v1.0.5 起，v1.0.6 写入 SOP** | `DOC/BUILD-SCRIPT.md`、`.workbuddy/RELEASE.md` | **包体 260MB → 70MB；不重复分发官方版权物** |
| **开发者文档 `DOC/`** | **v1.0.6** | `DOC/` | **别人能自己构建与排错** |
| **Go 工具自动创建 Typora 注册表键** | **v1.0.7** | `typoraGO/src/system/registry.go` | `HKCU\Software\Typora` 不存在时激活报错误码 2 |
| **UAC 提权保留原登录用户 HKCU** | **v1.0.7** | `typoraGO/src/system/elevate.go`、`registry.go`、`main.go` | 内置 Administrator 确认提权后授权写到错误用户 |
| **绿色版内置 Typora 升级到 1.14.18** | **v1.0.8** | `tmp\green-local\app\`（随 `Typora.Green.7z` 发行） | 1.14.17 Mermaid 渲染异常；官方 1.14.18 更新说明：Fix mermaid rendering |

---

## 三、逐版改造明细

### v1.0.8（2026-12-30）

| # | 改造 | 文件 | 为什么必须改 |
|---|---|---|---|
| 1 | 绿色版内置 Typora 由 1.14.17 升级到 1.14.18 | `tmp\green-local\app\` → `dist\1.0.8\Typora.Green.7z`（构建产物，不进 git） | 1.14.17 的 Mermaid 渲染异常（issue #6）；官方 1.14.18 更新说明只写了一条：Fix mermaid rendering. |
| 2 | 包内说明与仓库版本标注同步为 v1.0.8 / 1.14.18 | `green-test\README-先看我.txt`、`green-test\使用说明.md`、`README.md`、`AGENT.md`、`DOC\COMPATIBILITY.md` | 避免包内还标 1.14.17、实际已是 1.14.18 |

**验证方式**：官网 1.14.18 安装包 Authenticode 有效（SHA256 `459E34A1240010FB54D05CDC830778CC118C9A685132A13F3369C191BBECDF1E`）；隔离目录打补丁后启动日志 `[L] pass` 且 `typora version: 1.14.18`；1.14.18 实测 Mermaid 流程图/时序图渲染正常；新包 `7z t` 通过。

**未改的东西**：注入模板、启动器源码、Go 工具源码均未改；`typoratool-v1.0.8.exe` 为打 tag 后重编的同源码二进制，仅嵌入的 VCS 元数据随 tag 变化。

### v1.0.7（2026-12-16）

| # | 改造 | 文件 | 为什么必须改 |
|---|---|---|---|
| 1 | `RegWriteString` 缺键时自动创建 | `typoraGO/src/system/registry.go` | 新装/清理过注册表的机器没有 `HKCU\Software\Typora`，原实现只打开不创建，直接报错误码 2 |
| 2 | 提权前保存用户 SID/配置目录，提权后重定向 HKCU | `typoraGO/src/system/elevate.go`、`registry.go`、`typoraGO/src/main.go` | UAC 用内置 Administrator 确认时，`HKCU` 指向 Administrator，授权值不会写回实际运行 Typora 的用户 |
| 3 | 缺键写入回归测试 | `typoraGO/src/system/registry_test.go`（本地，被 `.gitignore` 忽略） | 防止再次引入「只打开不创建」的回归；按项目约定不作为 Release 资产 |

**验证方式**：`go build ./src`、`go test ./src/...` 通过；实机删除 `HKCU\Software\Typora` 后全新激活，注册表键自动创建，`SLicense` / `IDate` 写入成功，`--status` 显示已打补丁。

### v1.0.6（2026-10-24）

| # | 改造 | 文件 | 为什么必须改 |
|---|---|---|---|
| 1 | `__warmRealFp()` 预热轮询 + `HKCU\Software\Typora\MFp` 缓存 | `typora_crack.js` | Typora 取机器码是**异步**的（handler 返回 Promise，实测 2ms 后才 resolve），而首次许可校验是**同步**取 fingerprint。只在 Hook 里临时取一次必然慢半拍，实体只能用打包机指纹 → 换任何机器都 `no info` → 回 15 天试用。改为在 jsc 加载前就轮询（实测 70–80ms 就位 vs 校验 250–310ms），并把结果落注册表供后续启动同步命中 |
| 2 | 启动器 `START-Typora.exe`（C#，6.5–7KB） | `scripts/launcher/Program.cs`、`scripts/build-launcher.sh` | 原 `.bat` 里塞内联 PowerShell：引号、`%` 展开、`&|()` 转义、编码四件事一起踩，且失败静默（「桌面没图标」就是这么来的）。改用 `WScript.Shell` COM 建 `.lnk`，不受执行策略/MOTW 影响，出错弹 MessageBox |
| 3 | 首次运行标记三态（无 / `done` / `removed`）+ 每次启动自检 | 同上 + `SETUP.bat` | 原来用「包内 `.lnk` 是否存在」判断首次运行，而那个文件会随包发行 → 用户机永不建快捷方式。改包外标记 `%LOCALAPPDATA%\TyporaGreen.setup-done`；`done` 状态下快捷方式被删或 target 不是当前包就重建；`SETUP.bat` 选 3 写 `removed`，之后不再自动建回 |
| 4 | 脚本版发行包去掉 `typora-his\` | 打包规范（`DOC/BUILD-SCRIPT.md`、SOP） | 包根固定 5 项、约 70MB。带 Typora 安装包会到 260MB+，且是官方版权物的重复分发 |
| 5 | 开发者文档 `DOC/`（6 篇） | `DOC/` | 让别人能自己构建绿色版/脚本版包、改启动器、发版、排错 |

**验证方式**（详见 CHANGELOG 1.0.6 的逐项记录）：烘焙指纹与 deviceId 全改成假值 + 全新 profile + 无缓存 → 仍 `[L] pass`；启动器 8 项矩阵（首次/自愈/改名/removed/中文路径/缺 exe/点图标启动）全过；真实包跑一遍 `[L] pass`。

### v1.0.5（2026-10-23）

| 改造 | 说明 |
|---|---|
| 绿色版 | 完整 Typora 预先打好补丁后整目录分发，解压即用 |
| `__getRealFp()` | 运行时取本机 `{v,i,l}`，5 处伪实体覆盖 fingerprint |
| ⚠️ 遗留缺陷 | 该函数在 Hook 内被临时调用，取不到值就回退烘焙值 → **只有打包机能用**（v1.0.6 修复） |

### v1.0.4 / v1.0.3 / v1.0.2 / v1.0.1（简表）

| 版本 | 改造 | 关键函数 |
|---|---|---|
| v1.0.4 | 自动更新拦截（更新检查 + 安装包下载，4 个出口） | `isUpdateUrl()` |
| v1.0.3 | 2nd 定时器屏蔽、IDate 兜底、`net.request` 拦截 | `__hookSetTimeout`、`refreshIDate()` |
| v1.0.2 | 试用弹窗静默化 | `restoreSLicense()` |
| v1.0.1 | SLicense 定时恢复 | `restoreSLicense()` |

---

## 四、怎么用这张表

- **想知道某功能哪版加的** → 查第二节「首次生效版本」
- **想改某块逻辑** → 查「落在哪」，再去对应文件；改注入模板务必读 [TROUBLESHOOTING.md](TROUBLESHOOTING.md) 的判据表
- **发新版** → 按 [RELEASE.md](RELEASE.md) 走，并在本表第二节、第三节各加一行
- **回退到某版行为** → 以第一节的标签为基线（`git checkout v1.0.x`），注意 v1.0.5 的已知缺陷
