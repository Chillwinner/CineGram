<div align="center">

# ✈️ CineGram

### [CineVec](https://github.com/Chillwinner/Cinevec) 官方 Telegram 媒体采集与 Bot 搜库插件

**零独立端口、内置 Go 8–16 线程 MTProto 下载器、一次扫码全链路复用——直接在 CineVec 内流式预览群聊媒体、边下边看、秒级入库并开启 3D 影院语义搜索。**

🌐 [English](README.md) · **简体中文** · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineGram?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineGram/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineGram/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineGram/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineGram?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineGram/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20单二进制-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/全平台-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineGram/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 一键安装](#-安装与快速上手) • [✨ 核心亮点](#-核心亮点) • [🖼️ 界面预览](#️-界面预览) • [🤖 Bot 搜库](#-可选telegram-bot-手机端搜库) • [⚙️ 配置说明](#️-配置项速查) • [🧱 架构设计](#-架构原理)

<br />

<img src="docs/assets/demo.gif" alt="CineGram 插件市场一键安装、扫码登录、并发多线程导入与 3D 搜索演示" width="100%" />

<sub><i>演示录制全程使用无版权运动素材与虚拟频道：插件市场一键安装并挂载顶栏 → 一次扫码登录 → 缩略图逐条流式加载与多选 → 8 线程高速导入同时切换频道边下边看 → CineVec 3D 影院即时语义检索。</i></sub>

</div>

---

## ✨ 核心亮点

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🧩 零独立网页 · 深度融入 CineVec 本体</h3>
      <p>无需单独部署前端，无需多开容器或暴露额外端口。在 CineVec 插件中心一键安装后，顶栏自动动态挂载 <code>CineGram</code> 工作台页面；停用或卸载即刻消失，干净无残留。</p>
    </td>
    <td width="50%" valign="top">
      <h3>⚡ 内置 Go 8–16 线程 MTProto 下载器</h3>
      <p>采用单一零依赖 Go 二进制构建（基于 <code>gotd/td</code>），视频自动启用 <b>8–16 线程并发分片下载</b>，图片与小文件自动切换单线程秒下——用户无需再额外安装任何第三方下载器。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>🔀 单连接复用 Hub · 边下边看永不顶号</h3>
      <p><b>一次扫码，全链路共享同一份 MTProto 连接</b>。内置按需拉起的本地 Hub，缩略图好一张显示一张；高速下载大视频的同时依然可以流畅切换其他群组预览，绝不阻塞、绝不掉登录。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🪶 零留存外链模式 / 完整本地归档自由切换</h3>
      <p>默认开启<b>零留存模式</b>：仅向 CineVec 写入封面、关键帧向量与原消息链接，不占本地大硬盘；如需彻底离线保存原片，在高级设置中勾选保存原文件即可。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>📦 链接直抓 &amp; Telegram Desktop 离线导出导入</h3>
      <p>支持直接粘贴多条 <code>t.me/...</code> 消息链接高速抓取、按最近 7/30/90 天或全部历史批量同步，并支持直接导入 <b>Telegram Desktop 导出的本地目录</b>（<code>result.json</code>），自动去重。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🤖 可选超轻量 TG Bot 搜库（约 15 MB 内存）</h3>
      <p>填入 <code>@BotFather</code> Token 并点击顶部「开启 Bot 搜库」，即可在手机 Telegram 中直接用 <code>/s</code>（画面搜索）、<code>/f</code>（按人搜索）、<code>/m</code>（人+画面组合）秒查 CineVec 资料库；日常抓片闲时 0 MB 占用。</p>
    </td>
  </tr>
</table>

---

## 🖼️ 界面预览

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/marketplace-install.png" alt="CineVec 插件中心一键安装 CineGram" />
      <br />
      <sub><b>插件市场一键安装</b> — 粘贴 <code>registry.json</code> 即装即用，顶栏自动出现 CineGram</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/workspace-browse-import.png" alt="CineGram 流式缩略图预览与 8 线程并发下载" />
      <br />
      <sub><b>流式预览与 8 线程高速导入</b> — 常显多选框、视频时长角标、实时速率日志与边下边看</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/export-link-import.png" alt="手动导入 Telegram Desktop 离线导出记录" />
      <br />
      <sub><b>离线导出包与链接直抓</b> — 一键导入 <code>result.json</code> 导出目录或直抓 <code>t.me/...</code> 链接</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/settings-bot-drawer.png" alt="CineGram 高级设置与 Bot 搜库配置" />
      <br />
      <sub><b>高级设置面板</b> — 代理、并发线程数、零留存模式、自定义 API 与 Bot Token 一目了然</sub>
    </td>
  </tr>
</table>

---

## 🚀 安装与快速上手

> **前置要求**：已运行 [CineVec](https://github.com/Chillwinner/Cinevec)（`v1.0+`，支持 Windows、macOS 与 Linux Docker）。

### ⚡ 方式 A：通过 CineVec 插件市场一键安装（推荐）

单一通用包自动适配 **Windows (`amd64`)**、**Linux / Docker (`amd64` / `arm64`)** 与 **macOS (`arm64` / `amd64`)**。

1. 打开 CineVec → 进入 **设置（Settings）→ 插件中心（Plugin Center）**。
2. 在仓库源输入框粘贴下方地址并点击 **添加仓库源（Add Source）**：
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineGram/main/registry.json
   ```
3. 在下方「仓库可安装插件」列表中点击 **CineGram** 的 **一键安装（Install）**。
4. 点击顶栏自动出现的 **CineGram** 标签 → 点击 **生成登录二维码** → 用手机 Telegram 扫码（*设置 → 设备 → 关联桌面设备*）。

完成后即可点击任意群组 → **浏览缩略图勾选** → 选中想要的图/视频 → **高速导入所选**，几秒后就能在 CineVec 3D 影院里用自然语言搜到！

### 📦 方式 B：离线手动上传 `.zip` 安装

1. 前往 [**GitHub Releases**](https://github.com/Chillwinner/CineGram/releases/latest) 下载 `cinegram-universal.zip`（全平台通用包）或对应单平台精简包（如 `cinegram-windows-amd64.zip`、`cinegram-linux-amd64.zip`）。
2. 在 CineVec **设置 → 插件中心** 点击 **导入本地 `.zip` 插件** 上传即可生效。

### 🛠️ 方式 C：从源码编译（Go 1.27+）

```bash
git clone https://github.com/Chillwinner/CineGram.git
cd CineGram
mkdir -p bin

# 以 Linux amd64 为例
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinegram-core-linux-amd64 ./cmd/cinegram-core
zip -r cinegram-local.zip manifest.json bin/
```

Windows PowerShell：
```powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -ldflags="-s -w" -o bin\cinegram-core.exe .\cmd\cinegram-core
Compress-Archive -Path manifest.json, bin -DestinationPath cinegram-windows-amd64.zip -Force
```

---

## 🤖 可选：Telegram Bot 手机端搜库

1. 在 Telegram 中找 `@BotFather` 创建一个私密 Bot 并复制 Token。
2. 进入 CineVec → **CineGram → 高级设置**，填入 **Telegram Bot Token** 并保存。
3. 点击顶部工具栏的 **开启 Bot 搜库**。
4. 给你的 Bot 发送 `/start`（若未手填允许的用户 ID，首次 `/start` 会自动锁定为你本人，防止他人调用）。

| 指令 | 说明 | 示例 |
| :--- | :--- | :--- |
| `/s <画面描述>` | 语义搜索全库图片与视频帧 | `/s 海边日落冲浪` |
| `/f <人物名称>` | 按人脸聚类名称查找 | `/f Alex` |
| `/m <人物> \| <画面>` | 指定人物 + 动作/场景组合搜索 | `/m Alex \| 扣篮` |

---

## ⚙️ 配置项速查

日常使用**零必填参数**，进阶参数均收纳在 **CineGram → 高级设置** 中：

| 配置项 | 默认值 | 说明 |
| :--- | :--- | :--- |
| **网络代理** | *(空)* | 可选 `socks5://127.0.0.1:7890` 或 `http://...`（Windows 下留空也会自动读取系统代理）。 |
| **多线程下载并发数** | `8` | 视频分片下载并发线程数（推荐 `4–12`；图片与 `<2 MB` 小文件自动使用单线程防卡死）。 |
| **保存原文件到 CineVec 存储** | `关闭` | 关闭 = 零留存外链模式（极省硬盘）；开启 = 将完整原文件存入 CineVec 存储桶。 |
| **默认归入受保护空间** | `关闭` | 仅在解锁受保护空间后显示；勾选后导入的媒体自动标记为受保护。 |
| **最小图片体积过滤 (KB)** | `10` | 批量同步时自动跳过表情包与小图标（用户手动勾选的项目绝不会被过滤）。 |
| **默认附加标签** | *(空)* | 逗号分隔，导入时自动附带这些标签。 |
| **TG Bot Token** | *(空)* | 填入后可一键启停轻量 Bot 搜库常驻服务。 |
| **自定义 TG API ID / Hash** | *(内置默认)* | 可选。留空使用内置公开桌面客户端凭据；也可在 [my.telegram.org](https://my.telegram.org) 申请专属凭据填入。 |

---

## 🧱 架构原理

```mermaid
flowchart LR
    UI["CineVec 网页端\n(顶栏动态挂载 CineGram)"] -->|REST / 轮询| Host["CineVec 后端\n(Plugin Host 宿主)"]
    Host -->|"NDJSON stdin/stdout\n(自动签发隔离 Token)"| Core["cinegram-core\n(单一 Go 二进制)"]
    Core -->|"本地回环 IPC\n(闲置 15 分钟自动释放)"| Hub["单连接复用 MTProto Hub\n(gotd/td)"]
    Hub <-->|"并发浏览缩略图\n+ 8-16 线程分片下载"| TG["Telegram 服务器"]
    Core -->|"流式 Multipart\n/api/v1/imports"| Host
    Bot["可选 Bot 常驻服务\n(约 15 MB 内存)"] -.->|"/s · /f · /m"| Host
```

---

## 🛡️ 隐私与合规说明

- **100% 本地私密运行**：Telegram Session 仅保存在 CineVec 隔离的插件数据目录（`backend/data/plugins/_data/cinegram/`）中，无任何遥测或第三方中转服务器。
- **预览图零垃圾留存**：浏览群组时加载的缩略图仅驻留浏览器内存，刷新页面即自动释放，绝不偷偷占硬盘。
- **合规声明**：本插件为中立的个人媒体归档工具，请遵守当地法律法规、版权规定与 [Telegram 服务条款](https://telegram.org/tos)。

---

## 📝 更新日志

### 2026/12/24（`v1.2`）
- **4 阶段实时导入流水线遥测**：`download_import` 与 `download_links` 新增结构化 `pipeline` NDJSON 事件推送（扫描队列 → 拉取媒体 → 导入本体 → 入库完成），CineVec 前端可实时展示单文件下载线程/体积、上传入库状态与失败详情。

### 2026/12/22（`v1.1`）
- **标签与正文自动分离入库**：消息中的 `#标签` 自动存入 `tags`，剥离标签后剩下的纯净正文自动存入 CineVec 的「剧情/描述」字段并触发剧情语义向量化。
- **支持相册与前置介绍文本自动继承**：勾选导入或 `t.me/...` 链接直抓时自动拉取相邻消息，无配文视频会自动继承同相册配文或紧邻前一条（120 秒内）纯文本介绍消息。

---

## 🤝 社区与致谢

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

本项目认可并支持 [**LINUX DO**](https://linux.do/) 社区的开源分享精神，感谢 [LINUX DO 社区](https://linux.do/) 为开发者提供优质的技术交流与开源分享平台。

---

<div align="center">

专为 [**CineVec**](https://github.com/Chillwinner/Cinevec) 打造 · 认可并支持 [**LINUX DO**](https://linux.do/) · 基于 [MIT License](LICENSE) 开源

</div>
