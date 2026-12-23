<div align="center">

# ✈️ CineGram

### Plugin Oficial de Recolección de Medios y Búsqueda por Bot en Telegram para [CineVec](https://github.com/Chillwinner/Cinevec)

**Sin puertos adicionales, compilado en un único binario Go con descargador MTProto de 8–16 hilos. Escanea el código QR una sola vez para explorar chats, descargar a máxima velocidad y buscar en Cine 3D al instante.**

🌐 [English](README.md) · [简体中文](README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · **Español**

[![GitHub Stars](https://img.shields.io/github/stars/Chillwinner/CineGram?style=for-the-badge&logo=github&color=D4A853)](https://github.com/Chillwinner/CineGram/stargazers)
[![Release Build](https://img.shields.io/github/actions/workflow/status/Chillwinner/CineGram/release.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=Release%20Build)](https://github.com/Chillwinner/CineGram/actions)
[![Latest Release](https://img.shields.io/github/v/release/Chillwinner/CineGram?style=for-the-badge&color=D4A853)](https://github.com/Chillwinner/CineGram/releases/latest)
[![Go 1.27](https://img.shields.io/badge/Go-1.27%20Binario%20%C3%9Anico-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Platforms](https://img.shields.io/badge/Plataformas-Win%20%7C%20Linux%20%7C%20macOS-111111?style=for-the-badge)](https://github.com/Chillwinner/CineGram/releases/latest)
[![License](https://img.shields.io/badge/License-MIT-2ea44f?style=for-the-badge)](LICENSE)

[🚀 Instalación en 1 Clic](#-instalación-y-inicio-rápido) • [✨ Funciones](#-características-clave) • [🖼️ Galería](#️-galería-visual) • [🤖 Bot de Búsqueda](#-opcional-búsqueda-por-bot-de-telegram) • [⚙️ Configuración](#️-referencia-de-configuración) • [🧱 Arquitectura](#-arquitectura)

<br />

<img src="docs/assets/demo.gif" alt="Demo de CineGram" width="100%" />

<sub><i>Grabado con canales de demostración sintéticos y clips deportivos libres de derechos: instalación desde el Marketplace → inicio de sesión QR → vista previa en streaming y selección múltiple → descarga en 8 hilos mientras exploras otro canal → búsqueda 3D en CineVec.</i></sub>

</div>

---

## ✨ Características Clave

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🧩 Cero Puertos Extra · Integración Nativa</h3>
      <p>Sin frontend independiente ni contenedores extra. Al instalar <b>CineGram</b> desde el Plugin Marketplace de CineVec, aparece automáticamente una pestaña nativa <code>CineGram</code> en la barra superior y desaparece al desinstalarlo.</p>
    </td>
    <td width="50%" valign="top">
      <h3>⚡ Descargador MTProto en Go de 8–16 Hilos</h3>
      <p>Binario único sin dependencias impulsado por <code>gotd/td</code>. Los vídeos descargan con <b>8–16 hilos paralelos</b> mientras las fotos usan descargas rápidas de un solo hilo sin herramientas externas.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>🔀 Hub Multiplexado · Explora Mientras Descargas</h3>
      <p><b>Escanea el QR una sola vez</b> y comparte una única sesión persistente de MTProto. Las miniaturas se muestran progresivamente y puedes cambiar de canal en plena descarga sin bloqueos ni desconexiones.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🪶 Modo Enlace Cero Retención o Archivo Completo</h3>
      <p>Por defecto usa <b>modo cero retención</b> (guarda solo portadas, embeddings de fotogramas y enlaces originales de Telegram). Activa una casilla si prefieres conservar archivos originales completos.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>📦 Enlaces Directos e Importación Offline de Telegram Desktop</h3>
      <p>Pega enlaces <code>t.me/...</code> para descarga directa, sincroniza los últimos 7/30/90 días o todo el historial, o importa carpetas exportadas de <b>Telegram Desktop</b> (<code>result.json</code>) con deduplicación automática.</p>
    </td>
    <td width="50%" valign="top">
      <h3>🤖 Bot Opcional de Búsqueda (~15 MB RAM)</h3>
      <p>Añade tu token de <code>@BotFather</code> y activa el Bot para consultar tu biblioteca de CineVec desde el móvil con <code>/s</code> (semántica), <code>/f</code> (persona) y <code>/m</code> (híbrida).</p>
    </td>
  </tr>
</table>

---

## 🖼️ Galería Visual

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/marketplace-install.png" alt="Instalación en un clic desde Marketplace" />
      <br />
      <sub><b>Instalación en 1 Clic</b> — Añade <code>registry.json</code> y CineGram se integra en la barra superior</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/workspace-browse-import.png" alt="Espacio de trabajo y descarga en 8 hilos" />
      <br />
      <sub><b>Vista Previa en Streaming y Descarga Paralela</b> — Casillas siempre visibles, duración y logs en vivo</sub>
    </td>
  </tr>
  <tr>
    <td width="50%" align="center">
      <img src="docs/images/export-link-import.png" alt="Importador de exportación Telegram Desktop" />
      <br />
      <sub><b>Exportación Offline y Enlaces Directos</b> — Importa carpetas <code>result.json</code> o enlaces <code>t.me/...</code></sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/images/settings-bot-drawer.png" alt="Panel de configuración avanzada" />
      <br />
      <sub><b>Configuración Avanzada</b> — Proxy, concurrencia de hilos, modo cero retención y Bot</sub>
    </td>
  </tr>
</table>

---

## 🚀 Instalación y Inicio Rápido

> **Requisito**: Una instancia activa de [CineVec](https://github.com/Chillwinner/Cinevec) (`v1.0+` en Windows, macOS o Linux Docker).

### ⚡ Opción A: Instalación en 1 Clic desde Marketplace (Recomendada)

Compatible automáticamente con **Windows (`amd64`)**, **Linux / Docker (`amd64` y `arm64`)** y **macOS (`arm64` y `amd64`)**.

1. Abre CineVec → ve a **Settings → Plugin Center & Marketplace**.
2. Pega esta URL de registro y pulsa **Add Source**:
   ```text
   https://raw.githubusercontent.com/Chillwinner/CineGram/main/registry.json
   ```
3. Pulsa **Install** en la tarjeta de **CineGram**.
4. Abre la nueva pestaña **CineGram** en la barra superior → pulsa **Generate Login QR Code** → escanea una vez desde Telegram.

### 📦 Opción B: Carga Manual de `.zip` Offline

Descarga `cinegram-universal.zip` o el paquete de tu plataforma desde [**GitHub Releases**](https://github.com/Chillwinner/CineGram/releases/latest) y súbelo con **Install Local `.zip`**.

### 🛠️ Opción C: Compilar desde el Código Fuente (Go 1.27+)

```bash
git clone https://github.com/Chillwinner/CineGram.git
cd CineGram
mkdir -p bin
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/cinegram-core-linux-amd64 ./cmd/cinegram-core
zip -r cinegram-local.zip manifest.json bin/
```

---

## 🤖 Opcional: Búsqueda por Bot de Telegram

1. Crea un bot privado con `@BotFather` y copia el token.
2. En **CineGram → Advanced**, guarda el token y pulsa **Start Bot Search**.
3. Envía `/start` a tu bot (se vincula automáticamente al primer usuario por seguridad).

| Comando | Descripción | Ejemplo |
| :--- | :--- | :--- |
| `/s <consulta>` | Búsqueda semántica en fotos y vídeos | `/s sunset surfing` |
| `/f <nombre>` | Búsqueda por persona agrupada | `/f Alex` |
| `/m <nombre> \| <escena>` | Búsqueda híbrida persona + escena | `/m Alex \| basketball` |

---

## ⚙️ Referencia de Configuración

| Opción | Predeterminado | Descripción |
| :--- | :--- | :--- |
| **Network Proxy** | *(vacío)* | Proxy opcional `socks5://` o `http://` (detecta proxy del sistema en Windows). |
| **Download Concurrency** | `8` | Hilos paralelos para vídeos (recomendado `4–12`; imágenes usan 1 hilo). |
| **Store Original Files** | `Off` | Off = modo enlace cero retención; On = archiva originales completos en CineVec. |
| **Protected Space** | `Off` | Visible al desbloquear Protected Space; marca medios importados como protegidos. |
| **Minimum Image Size (KB)** | `10` | Filtra stickers e iconos en sincronización masiva (nunca omite selecciones manuales). |
| **Custom TG API ID / Hash** | *(integrado)* | Opcional. Usa credenciales estándar integradas si se deja vacío, o tus propias claves de [my.telegram.org](https://my.telegram.org). |

---

## 🧱 Arquitectura

```mermaid
flowchart LR
    UI["CineVec Web UI\n(Pestaña CineGram)"] -->|REST / Polling| Host["CineVec Backend\n(Plugin Host)"]
    Host -->|"NDJSON stdin/stdout"| Core["cinegram-core\n(Binario Go)"]
    Core -->|"IPC Local\n(Auto-apagado 15m)"| Hub["Hub MTProto Multiplexado\n(gotd/td)"]
    Hub <-->|"Vista Previa\n+ 8-16 Hilos"| TG["Telegram DC"]
    Core -->|"/api/v1/imports"| Host
    Bot["Bot Opcional\n(~15 MB RAM)"] -.->|"/s · /f · /m"| Host
```

---

## 🛡️ Privacidad y Cumplimiento

- **100% Local**: Tu sesión de Telegram se guarda únicamente en el directorio aislado del plugin en CineVec. Cero telemetría.
- **Sin Basura en Disco**: Las miniaturas de vista previa viven solo en memoria del navegador y desaparecen al recargar la página.
- Respeta los derechos de autor y los [Términos de Servicio de Telegram](https://telegram.org/tos).

---

<div align="center">

Creado para [**CineVec**](https://github.com/Chillwinner/Cinevec) · Licencia [MIT](LICENSE)

</div>
