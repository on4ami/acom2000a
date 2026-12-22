; Installeert per gebruiker, zonder beheerdersrechten.
[Setup]
AppId={{6E0B2B5C-3C0D-4E53-9B7A-2000A0ACD012}
AppName=Acom 2000A Control
AppVersion={#Version}
AppPublisher=on4ami
AppPublisherURL=https://github.com/on4ami/acom2000a
DefaultDirName={localappdata}\Programs\Acom2000AControl
DisableProgramGroupPage=yes
DisableDirPage=auto
PrivilegesRequired=lowest
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
OutputDir=dist
OutputBaseFilename=Acom2000AControl-Setup
UninstallDisplayIcon={app}\Acom2000AControl.exe
Compression=lzma2
WizardStyle=modern
AppMutex=Acom2000AControl

[Languages]
Name: "nl"; MessagesFile: "compiler:Languages\Dutch.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; Flags: unchecked

[Files]
Source: "dist\Acom2000AControl.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "dist\THIRD_PARTY_LICENSES.txt"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Acom 2000A Control"; Filename: "{app}\Acom2000AControl.exe"
Name: "{autodesktop}\Acom 2000A Control"; Filename: "{app}\Acom2000AControl.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\Acom2000AControl.exe"; Description: "{cm:LaunchProgram,Acom 2000A Control}"; Flags: nowait postinstall skipifsilent
