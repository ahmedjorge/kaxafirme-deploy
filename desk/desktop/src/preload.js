const { contextBridge, ipcRenderer } = require('electron');
contextBridge.exposeInMainWorld('kaxafirmeSetup', {
  init: () => ipcRenderer.invoke('setup:init'),
  validate: (values) => ipcRenderer.invoke('setup:validate', values),
  save: (values) => ipcRenderer.invoke('setup:save', values),
  onProgress: (cb) => ipcRenderer.on('setup:progress', (_e, msg) => cb(msg)),
});
