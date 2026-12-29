; Inno Setup: empacota dist\win32 (incl. installer\) num único KaxaFirmeDesk-Setup-<versão>.exe
; iscc /DVersion=<versão> installer\kaxafirme-desk.iss     (compilar no Windows)
#ifndef Version
  #define Version "0.0.0.0"
#endif
; Os artefactos ficam fora do projeto, na pasta de releases do kaxf.
#define Dist GetEnv("KXF_DIST")
#if Dist == ""
  #define Dist GetEnv("USERPROFILE") + "\kaxf-apps\releases\kaxafirme"
#endif
[Setup]
AppName=KaxaFirme Desk
AppVersion={#Version}
AppPublisher=Manoxum
DefaultDirName={commonpf}\KaxaFirme Desk
PrivilegesRequired=admin
OutputBaseFilename=KaxaFirmeDesk-Setup-{#Version}
OutputDir={#Dist}\desk\release
[Files]
Source: "{#Dist}\desk\win32\*"; DestDir: "{app}"; Flags: recursesubdirs
Source: "install.ps1"; DestDir: "{app}\installer"
Source: "deps.json"; DestDir: "{app}\installer"
[Icons]
Name: "{autoprograms}\KaxaFirme Desk"; Filename: "{app}\main.exe"; WorkingDir: "{app}"
Name: "{autodesktop}\KaxaFirme Desk"; Filename: "{app}\main.exe"; WorkingDir: "{app}"
[Run]
Filename: "powershell.exe"; Parameters: "-ExecutionPolicy Bypass -File ""{app}\installer\install.ps1"" -Root ""{app}"" -Payload ""{app}"""; Flags: runhidden waituntilterminated
Filename: "{app}\main.exe"; Description: "Abrir o KaxaFirme Desk"; Flags: nowait postinstall skipifsilent
[UninstallRun]
Filename: "schtasks.exe"; Parameters: "/End /TN KaxaFirme"; Flags: runhidden
Filename: "schtasks.exe"; Parameters: "/Delete /TN KaxaFirme /F"; Flags: runhidden
