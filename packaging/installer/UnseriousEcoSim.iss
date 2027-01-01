; Установщик Unserious EcoSim (Inno Setup 7)
; Сборка: ISCC.exe packaging\installer\UnseriousEcoSim.iss
; Результат: dist\Unserious EcoSim Setup 0.39.0.exe.

#define MyAppName "Unserious EcoSim"
#define MyAppVersion "0.39.0"
#define MyAppPublisher "Unserious EcoSim"
#define MyAppExeName "Unserious EcoSim.exe"
#define MyAppComment "Серьёзная экономика · несерьёзные гуси"

[Setup]
AppId={{8E2F3C4A-1B7D-4A6E-9C2B-5F1D7A9E3B60}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppComments={#MyAppComment}
VersionInfoVersion=0.39.0.0
VersionInfoProductName={#MyAppName}
VersionInfoProductVersion=0.39.0
VersionInfoDescription={#MyAppName} {#MyAppVersion} — установщик
VersionInfoCompany={#MyAppPublisher}
DefaultDirName={autopf}\{#MyAppName}
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.17763
OutputDir=..\..\dist
OutputBaseFilename=Unserious EcoSim Setup {#MyAppVersion}
SetupIconFile=..\..\assets\app-icon.ico
UninstallDisplayIcon={app}\{#MyAppExeName}
UninstallDisplayName={#MyAppName} {#MyAppVersion}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes
RestartApplications=no
AllowNoIcons=yes

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Создать ярлык на рабочем столе"; GroupDescription: "Ярлыки:"; Flags: checkedonce
Name: "quicklaunchicon"; Description: "Создать ярлык в меню «Пуск»"; GroupDescription: "Ярлыки:"; Flags: checkedonce

[Files]
Source: "..\..\dist\Unserious EcoSim.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\assets\app-icon.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "README.txt"; DestDir: "{app}"; Flags: ignoreversion isreadme

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\{#MyAppExeName}"; Comment: "{#MyAppComment}"; Tasks: quicklaunchicon
Name: "{autoprograms}\Удалить {#MyAppName}"; Filename: "{uninstallexe}"; Tasks: quicklaunchicon
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\{#MyAppExeName}"; Comment: "{#MyAppComment}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "Запустить {#MyAppName}"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
Type: filesandordirs; Name: "{app}\saves"
