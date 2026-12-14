#ifndef AppVersion
  #define AppVersion "1.0.2"
#endif
[Setup]
AppId={{198D47AC-B407-4C8D-9631-9BFAE9173200}
AppName=AI Relay
AppVersion={#AppVersion}
AppPublisher=AI Relay
AppPublisherURL=https://github.com/shintonami/AI_Relay
DefaultDirName={localappdata}\Programs\AI Relay
DefaultGroupName=AI Relay
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.19045
OutputDir=..\..\build\releases
OutputBaseFilename=AI-Relay-Windows-amd64-v{#AppVersion}-Setup
SetupIconFile=ai-relay.ico
UninstallDisplayIcon={app}\AI-Relay.exe
Compression=lzma2
SolidCompression=yes
CloseApplications=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Tasks]
Name: "startup"; Description: "{cm:AutoStart}"; Flags: unchecked

[CustomMessages]
english.AutoStart=Start AI Relay when I sign in
russian.AutoStart=Запускать AI Relay при входе в систему

[Files]
Source: "..\..\build\windows\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{autoprograms}\AI Relay"; Filename: "{app}\AI-Relay.exe"
Name: "{userstartup}\AI Relay"; Filename: "{app}\AI-Relay.exe"; Tasks: startup

[Run]
Filename: "{app}\AI-Relay.exe"; Description: "{cm:LaunchProgram,AI Relay}"; Flags: nowait postinstall skipifsilent
