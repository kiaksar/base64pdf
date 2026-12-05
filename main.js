'use strict';

const { app, BrowserWindow, ipcMain, dialog, Menu } = require('electron');
const fs = require('fs');
const path = require('path');
const {
  encodePDFBuffer,
  decodeBase64ToPDFBuffer,
} = require('./lib/converter');

let mainWindow = null;
let pendingOpenFilePath = extractFileArg(process.argv);

function extractFileArg(argv) {
  if (!Array.isArray(argv)) return null;
  for (const arg of argv.slice(1)) {
    if (!arg || arg.startsWith('-')) continue;
    if (arg === '.' || arg.endsWith('main.js')) continue;
    if (fs.existsSync(arg) && fs.statSync(arg).isFile()) {
      return arg;
    }
  }
  return null;
}

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 980,
    height: 760,
    minWidth: 720,
    minHeight: 580,
    title: 'Base64 <-> PDF Offline Converter',
    icon: path.join(__dirname, 'assets', 'icon.png'),
    backgroundColor: '#0f172a',
    webPreferences: {
      preload: path.join(__dirname, 'preload.js'),
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
    },
  });

  mainWindow.loadFile(path.join(__dirname, 'renderer', 'index.html'));

  mainWindow.webContents.on('did-finish-load', () => {
    if (pendingOpenFilePath) {
      sendFileToRenderer(pendingOpenFilePath);
      pendingOpenFilePath = null;
    }
  });

  mainWindow.on('closed', () => {
    mainWindow = null;
  });
}

function sendFileToRenderer(filePath) {
  if (!mainWindow || mainWindow.isDestroyed()) return;
  try {
    const ext = path.extname(filePath).toLowerCase();
    const fileName = path.basename(filePath);
    if (ext === '.pdf') {
      const buf = fs.readFileSync(filePath);
      const base64 = encodePDFBuffer(buf, false);
      mainWindow.webContents.send('app:opened-file', {
        kind: 'pdf',
        fileName,
        pdfBytes: buf.length,
        base64,
      });
    } else {
      const text = fs.readFileSync(filePath, 'utf8');
      mainWindow.webContents.send('app:opened-file', {
        kind: 'base64',
        fileName,
        size: Buffer.byteLength(text, 'utf8'),
        text,
      });
    }
  } catch (err) {
    mainWindow.webContents.send('app:opened-file', {
      kind: 'error',
      error: err.message || 'Failed to open file.',
    });
  }
}

// macOS: handle opening a file via Finder / drag onto dock icon
app.on('open-file', (event, filePath) => {
  event.preventDefault();
  if (mainWindow && !mainWindow.webContents.isLoading()) {
    sendFileToRenderer(filePath);
  } else {
    pendingOpenFilePath = filePath;
  }
});

app.whenReady().then(() => {
  // Minimal native menu without external links
  if (process.platform !== 'darwin') {
    Menu.setApplicationMenu(null);
  } else if (app.dock) {
    app.dock.setIcon(path.join(__dirname, 'assets', 'icon.png'));
  }

  createWindow();

  app.on('activate', () => {
    if (BrowserWindow.getAllWindows().length === 0) {
      createWindow();
    }
  });
});

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

// --- IPC Handlers (100% local, zero HTTP server) ---

ipcMain.handle('dialog:openPdf', async () => {
  const result = await dialog.showOpenDialog(mainWindow, {
    title: 'Select a PDF file',
    properties: ['openFile'],
    filters: [{ name: 'PDF Documents', extensions: ['pdf'] }],
  });
  if (result.canceled || result.filePaths.length === 0) {
    return null;
  }
  const filePath = result.filePaths[0];
  const buf = fs.readFileSync(filePath);
  const base64 = encodePDFBuffer(buf, false);
  return {
    fileName: path.basename(filePath),
    pdfBytes: buf.length,
    base64,
  };
});

ipcMain.handle('dialog:openBase64', async () => {
  const result = await dialog.showOpenDialog(mainWindow, {
    title: 'Select a Base64 text file',
    properties: ['openFile'],
    filters: [
      { name: 'Base64 / Text Files', extensions: ['txt', 'b64', 'base64'] },
      { name: 'All Files', extensions: ['*'] },
    ],
  });
  if (result.canceled || result.filePaths.length === 0) {
    return null;
  }
  const filePath = result.filePaths[0];
  const text = fs.readFileSync(filePath, 'utf8');
  return {
    fileName: path.basename(filePath),
    size: Buffer.byteLength(text, 'utf8'),
    text,
  };
});

ipcMain.handle('convert:encodePath', async (_event, filePath) => {
  if (!filePath || typeof filePath !== 'string') {
    throw new Error('Invalid file path.');
  }
  const buf = fs.readFileSync(filePath);
  const base64 = encodePDFBuffer(buf, false);
  return {
    fileName: path.basename(filePath),
    pdfBytes: buf.length,
    base64,
  };
});

ipcMain.handle('convert:encodeBytes', async (_event, bytes) => {
  const buf = Buffer.from(bytes);
  const base64 = encodePDFBuffer(buf, false);
  return {
    pdfBytes: buf.length,
    base64,
  };
});

ipcMain.handle('convert:decodeText', async (_event, rawBase64) => {
  const pdfBuf = decodeBase64ToPDFBuffer(rawBase64);
  return new Uint8Array(pdfBuf);
});

ipcMain.handle('dialog:savePdf', async (_event, { rawBase64, defaultName }) => {
  const pdfBuf = decodeBase64ToPDFBuffer(rawBase64);
  let suggested = (defaultName || 'converted.pdf').trim();
  if (!suggested.toLowerCase().endsWith('.pdf')) {
    suggested += '.pdf';
  }
  const result = await dialog.showSaveDialog(mainWindow, {
    title: 'Save PDF file',
    defaultPath: suggested,
    filters: [{ name: 'PDF Documents', extensions: ['pdf'] }],
  });
  if (result.canceled || !result.filePath) {
    return null;
  }
  fs.writeFileSync(result.filePath, pdfBuf);
  return { filePath: result.filePath, bytes: pdfBuf.length };
});

ipcMain.handle('dialog:saveText', async (_event, { text, defaultName }) => {
  const result = await dialog.showSaveDialog(mainWindow, {
    title: 'Save Base64 text file',
    defaultPath: defaultName || 'output.base64.txt',
    filters: [{ name: 'Text Files', extensions: ['txt'] }],
  });
  if (result.canceled || !result.filePath) {
    return null;
  }
  fs.writeFileSync(result.filePath, text, 'utf8');
  return { filePath: result.filePath, chars: text.length };
});
