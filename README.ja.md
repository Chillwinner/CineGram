<div align="center">

# ✈️ CineGram

### [CineVec](https://github.com/Chillwinner/Cinevec) 公式 Telegram メディア収集 & Bot 検索プラグイン

**追加ポート不要・Go 製 8〜16 スレッド並列 MTProto ダウンローダー内蔵。1 回の QR スキャンでチャット閲覧・並列ダウンロード・3D シネマ検索までシームレスに完結します。**

🌐 [English](README.md) · [简体中文](README.zh-CN.md) · **日本語** · [한국어](README.ko.md) · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineGram?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineGram/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineGram/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineGram/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineGram?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineGram/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Single%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/Platforms-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineGram/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 ワンクリック導入](#-インストールとクイックスタート) • [✨ 主な機能](#-主な機能) • [🖼️ ギャラリー](#️-スクリーンショット) • [🤖 Bot 検索](#-オプションtelegram-bot-検索) • [⚙️ 設定一覧](#️-設定リファレンス) • [🧱 アーキテクチャ](#-アーキテクチャ)

<br />

<img src="docs/assets/demo.gif" alt="CineGram デモ動画 GIF" width="100%" />

<sub><i>著作権フリーのデモ素材と仮想チャンネルで収録：プラグインマーケットからワンクリック導入 → QR ログイン → サムネイル逐次ストリーミング＆複数選択 → 8 スレッド並列ダウンロード中に別チャット閲覧 → CineVec 3D シネマ検索。</i></sub>

</div>

---

## ✨ 主な機能

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🧩 追加ポート不要・CineVec にネイティブ統合</h3>
      <p>独立した Web サーバーや追加コンテナは不要です。CineVec のプラグインマーケットから導入するだけで上部ナビに <code>CineGram</code> タブが即座に追加され、アンインストールすると綺麗に消去されます。</p>
    </td>
    <td width="50%" valign="top">
      <h3>⚡ Go 製 8〜16 スレッド並列 MTProto ダウンローダー</h3>
      <p><code>gotd/td</code> ベースの単一 Go バイナリ。動画は自動的に <b>8〜16 並列チャンク</b>で高速ダウンロードし、画像や軽量ファイルは単一スレッドで即座に取得します。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>🔀 マルチプレックス Hub・ダウンロード中も閲覧可能</h3>
      <p><b>1 回の QR スキャン</b>で単一の MTProto セッションを永続共有。動画を高速ダウンロードしながら別チャンネルのサムネイルを並行プレビューしても、ブロックやログアウトは発生しません。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🪶 ゼロリテンション参照モード / 完全アーカイブ</h3>
      <p>デフォルトはディスク容量を節約する<b>ゼロリテンションモード</b>（カバー・キーフレーム埋め込み・元メッセージリンクのみ保存）。必要に応じて元ファイルの完全保存もワンクリックで切替可能です。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>📦 リンク直接取得 &amp; Telegram Desktop エクスポート対応</h3>
      <p><code>t.me/...</code> リンクの直接貼り付け取得、直近 7/30/90 日または全履歴の同期、さらに <b>Telegram Desktop エクスポートフォルダ</b>（<code>result.json</code>）からの重複排除付きオフライン取込に対応しています。</p>
    </td>
    <td width="50%" valign="top">
      <h3>🤖 軽量 Telegram Bot 検索（約 15 MB RAM）</h3>
      <p><code>@BotFather</code> のトークンを設定すれば、スマホの Telegram から <code>/s</code>（セマンティック検索）、<code>/f</code>（人物検索）、<code>/m</code>（ハイブリッド検索）で自宅の CineVec ライブラリを即座に検索できます。</p>
    </td>
  </tr>
</table>

---

## 🖼️ スクリーンショット

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/marketplace-install.png" alt="プラグインマーケットからのワンクリック導入" />
      <br />
      <sub><b>ワンクリック導入</b> — <code>registry.json</code> を登録するだけで即座にタブが追加</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/workspace-browse-import.png" alt="サムネイル閲覧と 8 スレッド並列インポート" />
      <br />
      <sub><b>逐次プレビュー &amp; 8 スレッド並列取込</b> — 常時表示チェックボックス・再生時間表示・リアルタイムログ</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/export-link-import.png" alt="Telegram Desktop エクスポート取込" />
      <br />
      <sub><b>エクスポート &amp; リンク直接取得</b> — <code>result.json</code> フォルダや <code>t.me/...</code> リンクに対応</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/settings-bot-drawer.png" alt="詳細設定ドロワー" />
      <br />
      <sub><b>詳細設定パネル</b> — プロキシ・並列スレッド数・ゼロリテンション・Bot 検索を一元管理</sub>
    </td>
  </tr>
</table>

---

## 🚀 インストールとクイックスタート

> **前提条件**: [CineVec](https://github.com/Chillwinner/Cinevec)（`v2.0+`、Windows / macOS / Linux Docker）が稼働していること。

### ⚡ 方法 A：マーケットプレイスからワンクリック導入（推奨）

**Windows (`amd64`)**、**Linux / Docker (`amd64` / `arm64`)**、**macOS (`arm64` / `amd64`)** すべて自動対応します。

1. CineVec を開き、**Settings → Plugin Center & Marketplace** へ移動します。
2. 次のレジストリ URL を貼り付けて **Add Source** をクリックします：
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineGram/main/registry.json
   ```
3. **CineGram** カードの **Install** をクリックします。
4. 上部ナビに現れた **CineGram** タブを開き、**Generate Login QR Code** を押して Telegram アプリで 1 回スキャンすれば完了です。

### 📦 方法 B：オフライン `.zip` アップロード

[**GitHub Releases**](https://github.com/Chillwinner/CineGram/releases/latest) から `cinegram-universal.zip` または各 OS 向け `.zip` をダウンロードし、**Install Local `.zip`** からアップロードします。

### 🛠️ 方法 C：ソースからビルド（Go 1.27+）

```bash
git clone https://github.com/Chillwinner/CineGram.git
cd CineGram
mkdir -p bin
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinegram-core-linux-amd64 ./cmd/cinegram-core
zip -r cinegram-local.zip manifest.json bin/
```

---

## 🤖 オプション：Telegram Bot 検索

1. `@BotFather` で専用 Bot を作成しトークンを取得します。
2. **CineGram → Advanced** にトークンを貼り付けて保存し、**Start Bot Search** をクリックします。
3. 最初に `/start` を送ったアカウントへ自動バインドされます。

| コマンド | 内容 | 例 |
| :--- | :--- | :--- |
| `/s <クエリ>` | 写真・動画のセマンティック検索 | `/s sunset surfing` |
| `/f <人物名>` | 顔クラスタリング済みの人物検索 | `/f Alex` |
| `/m <人物> \| <シーン>` | 人物＋シーンの複合検索 | `/m Alex \| basketball` |

---

## ⚙️ 設定リファレンス

| 設定項目 | デフォルト | 説明 |
| :--- | :--- | :--- |
| **Network Proxy** | *(空)* | 任意の `socks5://` / `http://` プロキシ（Windows ではシステムプロキシを自動検出）。 |
| **Download Concurrency** | `8` | 動画の並列チャンク数（推奨 `4–12`、画像や軽量ファイルは自動で 1 スレッド）。 |
| **Store Original Files** | `Off` | Off＝ゼロリテンション参照モード、On＝元ファイルを CineVec ストレージへ保存。 |
| **Protected Space** | `Off` | Protected Space 解放時のみ表示。取込メディアを自動で保護対象にします。 |
| **Minimum Image Size (KB)** | `10` | 一括同期時にスタンプや極小アイコンを除外（手動選択した項目は常に取込）。 |
| **Custom TG API ID / Hash** | *(内蔵既定)* | 任意。空欄時は標準のデスクトップ向け資格情報を使用。[my.telegram.org](https://my.telegram.org) で独自取得も可能です。 |

---

## 🧱 アーキテクチャ

```mermaid
flowchart LR
    UI["CineVec Web UI\n(CineGram タブ)"] -->|REST / Polling| Host["CineVec Backend\n(Plugin Host)"]
    Host -->|"NDJSON stdin/stdout"| Core["cinegram-core\n(単一 Go バイナリ)"]
    Core -->|"Loopback IPC\n(15分アイドル自動停止)"| Hub["Multiplexed MTProto Hub\n(gotd/td)"]
    Hub <-->|"並行プレビュー\n+ 8-16 スレッド取得"| TG["Telegram DC"]
    Core -->|"/api/v1/imports"| Host
    Bot["Bot デーモン\n(~15 MB RAM)"] -.->|"/s · /f · /m"| Host
```

---

## 🛡️ プライバシーとコンプライアンス

- **完全ローカル動作**：Telegram セッションは CineVec 内の隔離ディレクトリにのみ保存され、外部サーバーへの送信やテレメトリは一切ありません。
- **プレビューの自動消去**：サムネイルはブラウザメモリ上にのみ保持され、リロード時に自動で破棄されます。
- 著作権法および [Telegram 利用規約](https://telegram.org/tos) を遵守してご利用ください。

---

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · [MIT License](LICENSE)

</div>
