# Base64 ↔ PDF Offline Desktop App

A **100% offline, zero-install desktop application** built with **Electron (Chromium + JavaScript)** for **macOS** (Intel & Apple Silicon) and **Windows** (Intel / x64).

Convert **Base64 → PDF** (with live built-in PDF preview) and **PDF → Base64** in a native desktop window—with **no local HTTP server**, **no internet connection**, and **no runtime installation** required on the user's machine.

---

## ✨ Key Features

- **Completely Offline & Private:** Everything runs locally inside an isolated Chromium window. Zero network calls, zero telemetry, and a strict Content Security Policy (`default-src 'self'`).
- **No Local Server:** Uses Electron's native `ipcMain` / `contextBridge` IPC and OS file dialogs instead of spinning up a local web server.
- **Zero Installation:** Packaged with the full Chromium + Node runtime bundled inside—just download, extract, and double-click.
- **Bidirectional Conversion:**
  - **Base64 → PDF:** Paste a Base64 string, click to browse, or drag-and-drop a `.txt` / `.b64` / `.base64` file. Automatically strips `data:application/pdf;base64,` prefixes, whitespace/newlines, and normalizes URL-safe Base64. Previews the PDF directly in the app before saving.
  - **PDF → Base64:** Click to browse or drag-and-drop a `.pdf` file. Toggle the `data:application/pdf;base64,` Data URI prefix on/off, copy to clipboard in one click, or save as a `.txt` file.
- **OS File Open Support:** Open a `.pdf` or `.txt` file directly with the app (via Finder / Explorer "Open With" or command-line argument) to load it into the matching tab automatically.

---

## 📦 Download & Run (End Users)

Grab the pre-built package for your platform from the **[GitHub Releases](https://github.com/kiaksar/base64pdf/releases)** page (or from the local `dist/` folder if you built from source):

| Platform | Package | How to Run |
| :--- | :--- | :--- |
| **Windows (Intel / x64)** | `Base64PDF-win32-x64.zip` | Unzip and double-click **`Base64PDF.exe`** |
| **macOS (Intel / x64)** | `Base64PDF-darwin-x64.zip` | Unzip and double-click **`Base64PDF.app`** |
| **macOS (Apple Silicon / M1–M4)** | `Base64PDF-darwin-arm64.zip` | Unzip and double-click **`Base64PDF.app`** |

### First-Time Launch Notes
Because these standalone builds are not code-signed with a paid Apple/Microsoft certificate:
- **macOS:** If Gatekeeper says the app is from an unidentified developer, **Right-Click (or Control-Click) `Base64PDF.app` → Open → Open** (only needed once).
- **Windows:** If SmartScreen appears, click **More info → Run anyway**.

---

## 🖥️ How to Use

### Base64 → PDF
1. Open the **Base64 → PDF** tab.
2. Either **click the dropzone** to select a `.txt` / `.b64` file, **drag & drop** a file onto it, or **paste** your Base64 string into the text box.
3. *(Optional)* Customize the output filename (defaults to `converted.pdf` or the source filename).
4. Click **Convert & Preview PDF** to validate the `%PDF-` header and render a live preview inside the window.
5. Click **Save PDF...** to choose where to save the `.pdf` file on your computer.

### PDF → Base64
1. Switch to the **PDF → Base64** tab.
2. **Click the dropzone** to select a `.pdf` file, or **drag & drop** a `.pdf` onto it.
3. *(Optional)* Check **Include `data:application/pdf;base64,` prefix** if you need a Data URI for HTML/CSS/API embedding.
4. Click **Copy Base64** to copy to your clipboard, or **Save .txt...** to export it as a text file.

---

## 🏗️ Project Structure

```text
base64pdf/
├── main.js                # Electron main process, native dialogs & IPC handlers
├── preload.js             # Secure contextBridge preload (contextIsolation + sandbox)
├── lib/
│   └── converter.js       # Pure Base64 <-> PDF validation & conversion logic
├── renderer/
│   └── index.html         # Self-contained offline UI (HTML/CSS/JS + CSP)
├── scripts/
│   └── build.js           # Cross-platform packager (@electron/packager)
├── tests/
│   └── converter.test.js  # Unit tests using Node's built-in test runner
└── package.json
```

---

## 🛠️ Development & Building from Source

### Prerequisites
- **Node.js** 20+ (tested on Node v22.16.0 / npm 10.9.2)

### Commands
```bash
# Install dependencies (Electron & @electron/packager)
npm install

# Run unit tests
npm test

# Launch the app in development mode
npm start

# Package standalone apps for macOS (x64 & arm64) and Windows (x64) into dist/
npm run build
```

---

## 🔒 Security Architecture
- `contextIsolation: true`, `nodeIntegration: false`, and `sandbox: true` are enabled on the `BrowserWindow`.
- No Node.js APIs are exposed to the renderer; only minimal, explicit IPC methods are exposed via `window.electronAPI` in `preload.js`.
- Strict `<meta http-equiv="Content-Security-Policy">` blocks all remote scripts, stylesheets, and network connections.

---

## 📄 License
MIT
