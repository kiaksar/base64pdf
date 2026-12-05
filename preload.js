'use strict';

const { contextBridge, ipcRenderer, webUtils } = require('electron');

contextBridge.exposeInMainWorld('electronAPI', {
  openPdfDialog: () => ipcRenderer.invoke('dialog:openPdf'),
  openBase64Dialog: () => ipcRenderer.invoke('dialog:openBase64'),
  encodePdfPath: (filePath) => ipcRenderer.invoke('convert:encodePath', filePath),
  encodePdfBytes: (bytes) => ipcRenderer.invoke('convert:encodeBytes', bytes),
  decodeBase64: (rawBase64) => ipcRenderer.invoke('convert:decodeText', rawBase64),
  savePdfDialog: (rawBase64, defaultName) =>
    ipcRenderer.invoke('dialog:savePdf', { rawBase64, defaultName }),
  saveTextDialog: (text, defaultName) =>
    ipcRenderer.invoke('dialog:saveText', { text, defaultName }),
  getPathForFile: (file) => webUtils.getPathForFile(file),
  onOpenedFile: (callback) => {
    const listener = (_event, payload) => callback(payload);
    ipcRenderer.on('app:opened-file', listener);
    return () => ipcRenderer.removeListener('app:opened-file', listener);
  },
});
