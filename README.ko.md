<div align="center">

# ✈️ CineGram

### [CineVec](https://github.com/Chillwinner/Cinevec) 공식 Telegram 미디어 수집 & Bot 검색 플러그인

**추가 포트 없이 Go 단일 바이너리(8–16 스레드 MTProto 다운로더 내장)로 실행됩니다. QR 코드 1회 스캔으로 채팅 미리보기, 고속 병렬 다운로드, 3D 시네마 시맨틱 검색까지 한 번에 연결하세요.**

🌐 [English](README.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · **한국어** · [Español](README.es.md)

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineGram?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineGram/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineGram/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineGram/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineGram?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineGram/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Single%20Binary-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/Platforms-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineGram/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 원클릭 설치](#-설치-및-빠른-시작) • [✨ 주요 기능](#-주요-기능) • [🖼️ 스크린샷](#️-화면-미리보기) • [🤖 Bot 검색](#-선택-사항-telegram-bot-검색) • [⚙️ 설정 안내](#️-설정-참조) • [🧱 아키텍처](#-아키텍처)

<br />

<img src="docs/assets/demo.gif" alt="CineGram 데모 GIF" width="100%" />

<sub><i>저작권 무료 스포츠 샘플과 가상 데모 채널로 녹화: 마켓플레이스 원클릭 설치 → QR 로그인 → 썸네일 스트리밍 및 다중 선택 → 8스레드 다운로드 중 다른 채널 동시 탐색 → CineVec 3D 시네마 즉시 검색.</i></sub>

</div>

---

## ✨ 주요 기능

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🧩 추가 포트 제로 · CineVec 네이티브 통합</h3>
      <p>별도 웹 프론트엔드나 추가 컨테이너가 필요 없습니다. CineVec 플러그인 마켓에서 설치하면 상단 바에 <code>CineGram</code> 탭이 즉시 마운트되며, 제거 시 깔끔하게 사라집니다.</p>
    </td>
    <td width="50%" valign="top">
      <h3>⚡ 내장 Go 8–16 스레드 MTProto 다운로더</h3>
      <p><code>gotd/td</code> 기반 단일 Go 바이너리로 빌드되었습니다. 동영상은 <b>8–16 병렬 스레드</b>로 고속 다운로드하며, 이미지와 소형 파일은 단일 스레드로 빠르게 가져옵니다.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>🔀 멀티플렉싱 Hub · 다운로드 중 자유로운 탐색</h3>
      <p><b>QR 1회 스캔</b>으로 단일 MTProto 세션을 지속 공유합니다. 대용량 동영상을 다운로드하는 동안 다른 채널로 전환해 썸네일을 미리 봐도 세션이 끊기거나 막히지 않습니다.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🪶 제로 리텐션 링크 모드 / 원본 아카이브</h3>
      <p>기본값은 디스크를 아끼는 <b>제로 리텐션 모드</b>(커버·키프레임 벡터·원본 링크만 저장)이며, 고급 설정에서 원클릭으로 원본 전체 저장 모드로 전환할 수 있습니다.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>📦 링크 직접 수집 &amp; Telegram Desktop 내보내기 지원</h3>
      <p><code>t.me/...</code> 링크 직접 붙여넣기 수집, 최근 7/30/90일 또는 전체 기록 동기화, 그리고 <b>Telegram Desktop 내보내기 폴더</b>(<code>result.json</code>) 중복 제거 가져오기를 지원합니다.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🤖 선택형 초경량 Telegram Bot 검색 (~15 MB RAM)</h3>
      <p><code>@BotFather</code> 토큰을 입력하고 Bot 검색을 켜면 모바일 Telegram에서 <code>/s</code>(시맨틱), <code>/f</code>(인물), <code>/m</code>(복합) 명령으로 CineVec 라이브러리를 바로 검색할 수 있습니다.</p>
    </td>
  </tr>
</table>

---

## 🖼️ 화면 미리보기

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/marketplace-install.png" alt="CineVec 마켓플레이스 원클릭 설치" />
      <br />
      <sub><b>원클릭 마켓플레이스 설치</b> — <code>registry.json</code> 추가 후 즉시 상단 탭 마운트</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/workspace-browse-import.png" alt="스트리밍 미리보기 및 8스레드 다운로드" />
      <br />
      <sub><b>스트리밍 미리보기 &amp; 8스레드 병렬 가져오기</b> — 상시 체크박스·재생 시간 배지·동시 탐색</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/export-link-import.png" alt="Telegram Desktop 내보내기 가져오기" />
      <br />
      <sub><b>오프라인 내보내기 &amp; 링크 직수집</b> — <code>result.json</code> 폴더 및 <code>t.me/...</code> 링크 지원</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/settings-bot-drawer.png" alt="고급 설정 패널" />
      <br />
      <sub><b>고급 설정 패널</b> — 프록시, 스레드 수, 제로 리텐션, Bot 토큰을 한곳에서 관리</sub>
    </td>
  </tr>
</table>

---

## 🚀 설치 및 빠른 시작

> **필수 조건**: [CineVec](https://github.com/Chillwinner/Cinevec) (`v1.0+`, Windows / macOS / Linux Docker)가 실행 중이어야 합니다.

### ⚡ 방법 A: 마켓플레이스 원클릭 설치 (권장)

**Windows (`amd64`)**, **Linux / Docker (`amd64` / `arm64`)**, **macOS (`arm64` / `amd64`)** 전 플랫폼을 자동 지원합니다.

1. CineVec → **Settings → Plugin Center & Marketplace**로 이동합니다.
2. 아래 레지스트리 주소를 붙여넣고 **Add Source**를 클릭합니다:
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineGram/main/registry.json
   ```
3. **CineGram** 카드에서 **Install**을 클릭합니다.
4. 상단에 새로 생긴 **CineGram** 탭을 열고 **Generate Login QR Code**를 눌러 Telegram 앱으로 한 번만 스캔하면 끝납니다.

### 📦 방법 B: 오프라인 `.zip` 수동 업로드

[**GitHub Releases**](https://github.com/Chillwinner/CineGram/releases/latest)에서 `cinegram-universal.zip` 또는 OS별 `.zip`을 내려받아 **Install Local `.zip`**으로 업로드하세요.

### 🛠️ 방법 C: 소스 빌드 (Go 1.27+)

```bash
git clone https://github.com/Chillwinner/CineGram.git
cd CineGram
mkdir -p bin
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinegram-core-linux-amd64 ./cmd/cinegram-core
zip -r cinegram-local.zip manifest.json bin/
```

---

## 🤖 선택 사항: Telegram Bot 검색

1. `@BotFather`에서 Bot을 생성하고 토큰을 복사합니다.
2. **CineGram → Advanced**에 토큰을 저장한 뒤 **Start Bot Search**를 클릭합니다.
3. 첫 `/start`를 보낸 사용자에게 자동 잠금 바인딩됩니다.

| 명령어 | 설명 | 예시 |
| :--- | :--- | :--- |
| `/s <검색어>` | 사진/영상 시맨틱 검색 | `/s sunset surfing` |
| `/f <이름>` | 얼굴 클러스터링 인물 검색 | `/f Alex` |
| `/m <이름> \| <장면>` | 인물 + 장면 복합 검색 | `/m Alex \| basketball` |

---

## ⚙️ 설정 참조

| 항목 | 기본값 | 설명 |
| :--- | :--- | :--- |
| **Network Proxy** | *(비움)* | 선택형 `socks5://` / `http://` 프록시 (Windows 시스템 프록시 자동 감지). |
| **Download Concurrency** | `8` | 동영상 병렬 청크 스레드 수 (권장 `4–12`, 이미지는 자동 1스레드). |
| **Store Original Files** | `Off` | Off = 제로 리텐션 링크 모드, On = 원본 파일을 CineVec 스토리지에 저장. |
| **Protected Space** | `Off` | Protected Space 잠금 해제 시에만 표시되며, 가져온 미디어를 자동 보호 처리. |
| **Minimum Image Size (KB)** | `10` | 대량 동기화 시 스티커·소형 아이콘 제외 (수동 선택 항목은 제외되지 않음). |
| **Custom TG API ID / Hash** | *(내장 기본값)* | 선택 사항. 비워두면 내장 데스크톱 자격 증명을 사용하며 [my.telegram.org](https://my.telegram.org)에서 직접 발급해 입력할 수도 있습니다. |

---

## 🧱 아키텍처

```mermaid
flowchart LR
    UI["CineVec Web UI\n(CineGram 탭)"] -->|REST / Polling| Host["CineVec Backend\n(Plugin Host)"]
    Host -->|"NDJSON stdin/stdout"| Core["cinegram-core\n(단일 Go 바이너리)"]
    Core -->|"Loopback IPC\n(15분 유휴 시 자동 종료)"| Hub["Multiplexed MTProto Hub\n(gotd/td)"]
    Hub <-->|"동시 탐색\n+ 8-16 스레드 다운로드"| TG["Telegram DC"]
    Core -->|"/api/v1/imports"| Host
    Bot["Bot 데몬\n(~15 MB RAM)"] -.->|"/s · /f · /m"| Host
```

---

## 🛡️ 개인정보 보호 및 규정 준수

- **100% 로컬 우선**: Telegram 세션은 CineVec 격리 플러그인 데이터 폴더에만 저장되며 외부 전송이나 텔레메트리가 전혀 없습니다.
- **미리보기 무흔적**: 썸네일은 브라우저 메모리에만 유지되며 새로고침 시 즉시 해제됩니다.
- 저작권법과 [Telegram 서비스 약관](https://telegram.org/tos)을 준수해 사용해 주세요.

---

<div align="center">

Built for [**CineVec**](https://github.com/Chillwinner/Cinevec) · [MIT License](LICENSE)

</div>
