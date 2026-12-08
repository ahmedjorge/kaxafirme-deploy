// KaxaFirme Desk (Electron).
//   --splash   janela de progresso do arranque (controlada pelo launcher)
//   (normal)   janela principal: assistente de setup inicial (se necessário) → aplicação
const { app, BrowserWindow, ipcMain } = require('electron');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { execFile, spawn } = require('child_process');
const setup = require('./setup');

const isWin = process.platform === 'win32';
const URL = process.env.KAXAFIRME_URL || 'http://localhost:3190';
const isSplash = process.argv.includes('--splash');

function defaultState() {
  if (process.env.KAXAFIRME_STATE) return process.env.KAXAFIRME_STATE;
  if (isWin) return path.join(process.env.ProgramData || app.getPath('userData'), 'KaxaFirme');
  return path.join(process.env.XDG_DATA_HOME || path.join(os.homedir(), '.local', 'share'), 'kaxafirme-desk');
}
const STATE = defaultState();
const LAUNCHER = process.env.KAXAFIRME_LAUNCHER
  || (process.env.KAXAFIRME_ROOT ? path.join(process.env.KAXAFIRME_ROOT, isWin ? 'main.exe' : 'kaxafirme-desk') : '');

const touch = (f) => { if (f) try { fs.writeFileSync(f, ''); } catch { /* best effort */ } };
const webPrefs = (extra = {}) => ({ contextIsolation: true, sandbox: true, nodeIntegration: false, ...extra });

// Docker é opcional: só sugere ativar a monitorização se o comando existir.
function detectDocker() {
  return new Promise((resolve) => {
    execFile('docker', ['version', '--format', '{{.Server.Version}}'], { windowsHide: true, timeout: 4000 }, (err) => resolve(!err));
  });
}

// ---------- splash ----------
function openSplash() {
  const statusFile = process.env.KAXAFIRME_SPLASH_STATUS_FILE;
  const win = new BrowserWindow({
    width: 460, height: 300, frame: false, resizable: false, show: false, alwaysOnTop: true, center: true,
    backgroundColor: '#0f172a', webPreferences: webPrefs(),
  });
  win.loadFile(path.join(__dirname, 'splash.html'));
  win.once('ready-to-show', () => { win.show(); touch(process.env.KAXAFIRME_SPLASH_READY_FILE); });
  let last = '';
  const tick = () => {
    if (win.isDestroyed()) return;
    let msg = '';
    try { msg = fs.readFileSync(statusFile, 'utf8').trim(); } catch { /* ainda não existe */ }
    const failed = !!statusFile && fs.existsSync(statusFile + '.failed');
    const key = msg + failed;
    if (key !== last && !win.webContents.isLoading()) {
      last = key;
      win.webContents.executeJavaScript(`window.render(${JSON.stringify(msg)}, ${failed})`).catch(() => {});
    }
  };
  setInterval(tick, 300);
  win.webContents.on('did-finish-load', tick);
}

// ---------- janela principal ----------
function restartServices() {
  return new Promise((resolve, reject) => {
    if (!LAUNCHER) return reject(new Error('launcher não localizado (KAXAFIRME_LAUNCHER).'));
    execFile(LAUNCHER, ['--restart'], { windowsHide: true, timeout: 300000 }, (err, _o, stderr) =>
      err ? reject(new Error((stderr || err.message).trim())) : resolve());
  });
}

function openMain() {
  const win = new BrowserWindow({
    width: 1366, height: 860, show: false, autoHideMenuBar: true,
    webPreferences: webPrefs({ preload: path.join(__dirname, 'preload.js') }),
  });
  const showApp = () => { win.loadURL(URL); };
  win.once('ready-to-show', () => { win.show(); touch(process.env.KAXAFIRME_DESKTOP_READY_FILE); });
  // Reintenta se o gateway ainda não responde; só para a aplicação (não para o assistente).
  win.webContents.on('did-fail-load', (_e, code, _d, url, isMain) => {
    if (isMain && url.startsWith(URL) && code !== -3) setTimeout(showApp, 3000);
  });

  if (setup.isConfigured(STATE)) return showApp();
  win.loadFile(path.join(__dirname, 'setup.html'));

  const guard = (e) => e.sender === win.webContents;
  ipcMain.handle('setup:init', async () => {
    const docker = await detectDocker();
    return { steps: setup.STEPS, values: { ...setup.defaults({ DOCKER_ENABLED: String(docker) }), ...setup.load(STATE) } };
  });
  ipcMain.handle('setup:validate', (e, values) => (guard(e) ? setup.validate({ ...setup.defaults(), ...values }) : {}));
  ipcMain.handle('setup:save', async (e, values) => {
    if (!guard(e)) return { ok: false, error: 'origem inválida' };
    try { setup.save(STATE, values); } catch (err) { return { ok: false, errors: err.errors, error: err.message }; }
    restrictFile(setup.envFile(STATE));
    win.webContents.send('setup:progress', 'A aplicar a configuração e a reiniciar os serviços…');
    try { await restartServices(); } catch (err) { return { ok: false, error: `Configuração gravada, mas o reinício dos serviços falhou: ${err.message}` }; }
    setTimeout(showApp, 300);
    return { ok: true };
  });
}

// setup.env pode conter palavras-passe (SMTP): em Windows limita o acesso a SYSTEM, administradores e ao utilizador atual.
function restrictFile(file) {
  if (!isWin) return;
  const user = process.env.USERNAME;
  execFile('icacls', [file, '/inheritance:r', '/grant:r', '*S-1-5-18:F', '*S-1-5-32-544:F', ...(user ? [`${user}:F`] : [])], { windowsHide: true }, () => {});
}

// O splash e a janela principal correm em simultâneo: o splash usa um perfil próprio (senão o Chromium
// encaminha o segundo processo para o primeiro e a janela principal nunca abre) e não participa no bloqueio de instância única.
if (isSplash) {
  app.setPath('userData', path.join(os.tmpdir(), `kaxafirme-splash-${process.getuid ? process.getuid() : 'u'}`));
} else if (!app.requestSingleInstanceLock()) {
  app.quit();
}
app.whenReady().then(() => (isSplash ? openSplash() : openMain()));
app.on('window-all-closed', () => app.quit());
// Fechar a janela principal encerra também todos os serviços do desk (supervisor, PostgreSQL, Redis, MinIO, backend).
// O `--stop` corre desacoplado para sobreviver a este processo; o splash não participa.
if (!isSplash && LAUNCHER) {
  app.on('will-quit', () => {
    try { spawn(LAUNCHER, ['--stop'], { detached: true, stdio: 'ignore', windowsHide: true }).unref(); }
    catch (err) { console.error('Não foi possível parar os serviços ao sair:', err); }
  });
}
