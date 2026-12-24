<div align="center">

# ✈️ CineGram

### Official Telegram Media Collector & Bot Search Plugin for [CineVec](https://github.com/Chillwinner/Cinevec)

**Browse Telegram chats, stream thumbnails, download with 8–16 parallel Go threads, and search your library in 3D Cinema — with zero extra web servers or ports.**

🌐 **English** · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineGram?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineGram/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineGram/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineGram/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineGram?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineGram/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Single%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/Platforms-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineGram/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 One-Click Install](#-installation--quick-start) • [✨ Features](#-key-features) • [🖼️ Gallery](#️-visual-showcase) • [🤖 Bot Search](#-optional-telegram-bot-search) • [⚙️ Configuration](#️-configuration-reference) • [🧱 Architecture](#-architecture)

<br />

<img src="docs/assets/demo.gif" alt="CineGram Marketplace Install, QR Sign-In, Concurrent 8-Thread Download & 3D Search Demo" width="100%" />

<sub><i>Recorded with synthetic demo channels &amp; copyright-free sports media: One-click Marketplace install → QR sign-in → progressive thumbnail streaming &amp; multi-select → 8-thread download while browsing another channel → instant 3D Cinema search in CineVec.</i></sub>

</div>

---

## ✨ Key Features

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🧩 Zero Extra Ports · Native CineVec Integration</h3>
      <p>No separate frontend, no extra Docker container, and no exposed ports. Installing <b>CineGram</b> from CineVec's Plugin Marketplace dynamically mounts a native <code>CineGram</code> tab in the top navigation bar — disable or uninstall and it disappears cleanly.</p>
    </td>
    <td width="50%" valign="top">
      <h3>⚡ Built-in 8–16 Thread Go MTProto Downloader</h3>
      <p>Compiled into a single zero-dependency Go binary powered by <code>gotd/td</code>. Videos automatically use <b>8–16 parallel chunk threads</b> while small photos use fast single-thread pulls — no external downloader setup required.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>🔀 Multiplexed Hub · Browse While Downloading</h3>
      <p><b>Scan QR once</b> and reuse one persistent MTProto connection via an auto-managed loopback Hub. Stream thumbnails 1-by-1 and switch between channels <b>mid-download</b> without blocking or dropping your Telegram session.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🪶 Zero-Retention Link Mode or Full Archive</h3>
      <p>Defaults to <b>Zero-Retention mode</b>: imports covers, keyframe embeddings, and original <code>t.me</code> references without filling your hard drive. Need full offline copies? Flip one switch in Advanced Settings to archive originals into CineVec storage.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>📦 Direct Links &amp; Telegram Desktop Export Import</h3>
      <p>Paste one or more <code>t.me/...</code> message links for instant grabbing, sync the last 7/30/90 days or full history, or import an offline <b>Telegram Desktop export folder</b> (<code>result.json</code>) with automatic deduplication.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🤖 Optional ~15 MB Telegram Bot Search</h3>
      <p>Add a Bot Token from <code>@BotFather</code> and click <b>Start Bot Search</b> to query your CineVec library right from your phone via <code>/s</code> (semantic), <code>/f</code> (person), and <code>/m</code> (hybrid). Idle RAM sits at ~15 MB; collector runs use 0 MB when idle.</p>
    </td>
  </tr>
</table>

---

## 🖼️ Visual Showcase

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/marketplace-install.png" alt="One-Click Marketplace Install in CineVec" />
      <br />
      <sub><b>One-Click Marketplace Install</b> — Add <code>registry.json</code> once; CineGram mounts live into the top bar</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/workspace-browse-import.png" alt="CineGram Workspace, Multi-Select & 8-Thread Download" />
      <br />
      <sub><b>Streaming Preview &amp; 8-Thread Import</b> — Always-visible checkboxes, duration badges &amp; concurrent browsing</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/export-link-import.png" alt="Telegram Desktop Export Importer" />
      <br />
      <sub><b>Offline Export &amp; Direct Link Grabber</b> — Import <code>result.json</code> archives or paste <code>t.me/...</code> links</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/settings-bot-drawer.png" alt="CineGram Advanced Settings & Bot Configuration" />
      <br />
      <sub><b>Advanced Settings Drawer</b> — Proxy, download concurrency, zero-retention toggle &amp; Bot search</sub>
    </td>
  </tr>
</table>

---

## 🚀 Installation & Quick Start

> **Prerequisite**: A running [CineVec](https://github.com/Chillwinner/Cinevec) instance (`v1.0+`, Docker or local install on Windows, macOS, or Linux).

### ⚡ Option A: One-Click Marketplace Install (Recommended)

Works automatically on **Windows (`amd64`)**, **Linux / Docker (`amd64` & `arm64`)**, and **macOS (`arm64` & `amd64`)**.

1. Open CineVec → go to **Settings → Plugin Center & Marketplace**.
2. Paste this registry URL into **Add plugin registry URL** and click **Add Source**:
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineGram/main/registry.json
   ```
3. Click **Install** on the **CineGram** card.
4. Click the newly mounted **CineGram** tab in the top bar → click **Generate Login QR Code** → scan once in Telegram (*Settings → Devices → Link Desktop Device*).

Done! Select any joined chat, click **Browse & Pick**, select media, and hit **Import Selected**.

### 📦 Option B: Offline / Manual `.zip` Upload

1. Download either `cinegram-universal.zip` (all 5 platforms) or your platform-specific `.zip` (e.g. `cinegram-windows-amd64.zip`, `cinegram-linux-amd64.zip`) from [**GitHub Releases**](https://github.com/Chillwinner/CineGram/releases/latest).
2. Open CineVec → **Settings → Plugin Center** → click **Install Local `.zip`** and select the file.

### 🛠️ Option C: Build from Source (Go 1.27+)

```bash
git clone https://github.com/Chillwinner/CineGram.git
cd CineGram
mkdir -p bin

# Build for current OS (example: Linux amd64)
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinegram-core-linux-amd64 ./cmd/cinegram-core
zip -r cinegram-local.zip manifest.json bin/
```

For Windows (`PowerShell`):
```powershell
New-Item -ItemType Directory -Force bin | Out-Null
go build -ldflags="-s -w" -o bin\cinegram-core.exe .\cmd\cinegram-core
Compress-Archive -Path manifest.json, bin -DestinationPath cinegram-windows-amd64.zip -Force
```

---

## 🤖 Optional Telegram Bot Search

Search your self-hosted CineVec media library directly from Telegram on mobile or desktop:

1. Create a private bot via `@BotFather` and copy the Bot Token.
2. In CineVec → **CineGram → Advanced**, paste the token into **Telegram Bot Token** and click **Save Settings**.
3. Click **Start Bot Search** in the top toolbar.
4. Send `/start` to your bot — by default, CineGram automatically binds to the first user who sends `/start` so nobody else can query your library.

| Command | Description | Example |
| :--- | :--- | :--- |
| `/s <query>` | Semantic visual search across photos & videos | `/s sunset surfing wave` |
| `/f <name>` | Search by clustered person name | `/f Alex` |
| `/m <name> \| <query>` | Hybrid person + scene search | `/m Alex \| basketball dunk` |

---

## ⚙️ Configuration Reference

All everyday actions work out of the box with zero configuration. Power options live under **CineGram → Advanced**:

| Setting | Default | Description |
| :--- | :--- | :--- |
| **Network Proxy** | *(empty)* | Optional `socks5://127.0.0.1:7890` or `http://...` proxy (also auto-detects Windows system proxy). |
| **Download Concurrency** | `8` | Parallel MTProto chunk threads for videos (recommended `4–12`; photos/small files automatically use `1` thread). |
| **Store Original Files** | `Off` | Off = Zero-Retention link mode (saves disk space). On = stores full downloaded originals inside CineVec storage. |
| **Protected Space** | `Off` | Automatically marks imported media as protected (visible only when CineVec Protected Space is unlocked). |
| **Minimum Image Size (KB)** | `10` | Filters out stickers and tiny icons during bulk sync (explicitly selected items are never skipped). |
| **Default Tags** | *(empty)* | Comma-separated tags automatically attached to every imported item. |
| **Telegram Bot Token** | *(empty)* | Enables the optional lightweight Bot search daemon. |
| **Custom TG API ID / Hash** | *(built-in)* | Optional. Uses standard built-in desktop client credentials when blank; supply your own from [my.telegram.org](https://my.telegram.org) if preferred. |

---

## 🧱 Architecture

```mermaid
flowchart LR
    UI["CineVec Web UI\n(Mounted CineGram Tab)"] -->|REST / Polling| Host["CineVec Backend\n(Plugin Host Service)"]
    Host -->|"NDJSON stdin/stdout\n(Scoped API Token)"| Core["cinegram-core\n(Single Go Binary)"]
    Core -->|"Loopback IPC\n(15m Idle Auto-Stop)"| Hub["Multiplexed MTProto Hub\n(gotd/td · Single Session)"]
    Hub <-->|"Concurrent Browse\n+ 8-16 Thread Chunks"| TG["Telegram DC"]
    Core -->|"Streaming Multipart\n/api/v1/imports"| Host
    Bot["Optional Bot Daemon\n(~15 MB RAM)"] -.->|"/s · /f · /m"| Host
```

- **Zero extra ports**: Communicates with CineVec strictly via `stdin`/`stdout` NDJSON and an auto-issued scoped Bearer token.
- **Process isolation & crash resilience**: The background MTProto Hub shares one Telegram session safely across concurrent `list_media` previews and `download_import` streams, and automatically shuts down after 15 minutes of inactivity to free memory.

---

## 🛡️ Privacy & Compliance

- **100% Local-First**: Your Telegram session file and caches stay exclusively inside CineVec's isolated plugin data directory (`backend/data/plugins/_data/cinegram/`). Zero telemetry, zero third-party relays.
- **Zero Persistent Preview Clutter**: Thumbnail previews live strictly in browser memory and disappear when you refresh the page.
- **Compliance**: CineGram is a neutral personal media archival utility. Users are solely responsible for respecting copyright laws, privacy, and the [Telegram Terms of Service](https://telegram.org/tos).

---

## 📝 Changelog

### 2026/12/24 (`v1.2`)
- **Live 4-Stage Import Pipeline Telemetry**: `download_import` and `download_links` now emit structured `pipeline` NDJSON events (`Scan Queue → Fetch Media → Import Core → Indexed`) so CineVec displays per-file download threads/size, upload progress, and inline failure details in real time.

### 2026/12/22 (`v1.1`)
- **Clean Plot/Synopsis Extraction**: Automatically strips extracted `#hashtags` from message captions and stores the remaining prose cleanly into CineVec's `description` field for semantic plot search.
- **Album & Preceding Text Inheritance**: When importing selected videos or direct `t.me/...` links, automatically fetches neighbor messages so videos without captions inherit their album caption or immediately preceding plain-text intro post (within 120s).

---

## 🤝 Community & Acknowledgments

[![LINUX DO](https://img.shields.io/badge/Community-LINUX_DO-111827?style=flat-square)](https://linux.do/)

This project endorses and supports the open-source sharing spirit of the [**LINUX DO**](https://linux.do/) community.

---

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · Supported by [**LINUX DO**](https://linux.do/) · Released under the [MIT License](LICENSE)

</div>
