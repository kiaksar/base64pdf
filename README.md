# Base64 ↔ PDF Offline Converter

A zero-dependency, 100% offline tool for **macOS** (Intel & Apple Silicon) and **Windows** (Intel / x86_64). No Python, Node, or external installation required.

## Ready-to-Run Binaries (`dist/`)

Give the `dist/` folder (or just the single file for their OS) to the user:

- **Windows (Intel / 64-bit):** `dist/base64pdf-windows-intel.exe`
- **macOS (Intel & Apple Silicon Universal):** `dist/base64pdf-mac`

### How to Use (GUI Mode)
1. **Double-click** `base64pdf-windows-intel.exe` (Windows) or `base64pdf-mac` (macOS).
   - *First-time macOS note:* If downloaded from the internet, right-click `base64pdf-mac` → **Open** to bypass Gatekeeper.
   - *First-time Windows note:* If SmartScreen appears, click **More info** → **Run anyway**.
2. Your default web browser opens automatically to a local offline page (`http://127.0.0.1:<port>`).
3. Use **Base64 → PDF** to paste Base64 (or drop a `.txt` file), preview the PDF, and download it.
4. Use **PDF → Base64** to drop a `.pdf` file and copy or download the Base64 output.
5. Click **Stop Server** in the top-right corner (or press `Ctrl+C` in the terminal) when finished.

### Optional CLI Mode
You can also run either binary from Terminal / PowerShell:

```bash
# PDF -> Base64
./base64pdf-mac encode document.pdf -o document.base64.txt
./base64pdf-mac encode document.pdf --data-uri -o document.txt

# Base64 -> PDF
./base64pdf-mac decode document.base64.txt -o restored.pdf
```

## Rebuild From Source
Requires Go 1.22+ (macOS `lipo` used to combine Intel + Apple Silicon into one universal binary):

```bash
chmod +x build.sh
./build.sh
```
