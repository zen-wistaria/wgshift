#ifndef AppVersion
  #define AppVersion "1.2.0-dev"
#endif

[Setup]
AppId=wgshift
AppName=wgshift
AppVersion={#AppVersion}
AppPublisher=zen-wistaria
DefaultDirName={autopf}\wgshift
DisableDirPage=yes
UsePreviousAppDir=no
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
MinVersion=10.0.19045
UninstallDisplayIcon={app}\wgshift.exe
ChangesEnvironment=yes
OutputDir=..\..\dist
OutputBaseFilename=wgshift-setup-windows-amd64
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
CloseApplications=no

[Files]
Source: "..\..\dist\wgshift-windows-amd64.exe"; DestDir: "{app}"; DestName: "wgshift.exe"; Flags: ignoreversion
Source: "..\..\dist\WireGuardNT-LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\THIRD-PARTY.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\README.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{commonprograms}\wgshift Tray"; Filename: "{app}\wgshift.exe"; Parameters: "tray"; WorkingDir: "{app}"
Name: "{commonprograms}\wgshift"; Filename: "{app}\wgshift.exe"; WorkingDir: "{app}"

[Code]
const
  EnvKey = 'SYSTEM\CurrentControlSet\Control\Session Manager\Environment';
  OwnerKey = 'Software\wgshift\Installer';

function StopSessions(Mode: String): Boolean;
var
  Exe: String;
  Code: Integer;
begin
  Exe := ExpandConstant('{app}\wgshift.exe');
  Result := True;
  if FileExists(Exe) then begin
    Result := Exec(Exe, Mode, '', SW_HIDE, ewWaitUntilTerminated, Code);
    if Result then Result := Code = 0;
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  if not StopSessions('--wgshift-maintenance') then
    Result := 'Unable to stop wgshift sessions. Run wgshift stop and retry.';
end;

function InitializeUninstall(): Boolean;
begin
  Result := StopSessions('--wgshift-uninstall');
  if not Result then
    SuppressibleMsgBox('Unable to stop wgshift. Stop active sessions and retry.', mbError, MB_OK, IDOK);
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Dir, Path: String;
begin
  if CurStep = ssPostInstall then begin
    Dir := ExpandConstant('{app}');
    if not RegQueryStringValue(HKLM, EnvKey, 'Path', Path) then
      RaiseException('Cannot read the system PATH.');
    if Pos(';' + Uppercase(Dir) + ';', ';' + Uppercase(Path) + ';') = 0 then begin
      if (Path <> '') and (Copy(Path, Length(Path), 1) <> ';') then Path := Path + ';';
      if not RegWriteExpandStringValue(HKLM, EnvKey, 'Path', Path + Dir) then
        RaiseException('Cannot update the system PATH.');
      RegWriteStringValue(HKLM, OwnerKey, 'PathEntry', Dir);
    end;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Dir, Path: String;
  Index: Integer;
begin
  if CurUninstallStep = usPostUninstall then begin
    if RegQueryStringValue(HKLM, OwnerKey, 'PathEntry', Dir) and
       (Dir = ExpandConstant('{app}')) and RegQueryStringValue(HKLM, EnvKey, 'Path', Path) then begin
      Path := ';' + Path + ';';
      Index := Pos(';' + Uppercase(Dir) + ';', Uppercase(Path));
      if Index > 0 then begin
        Delete(Path, Index, Length(Dir) + 1);
        RegWriteExpandStringValue(HKLM, EnvKey, 'Path', Copy(Path, 2, Length(Path) - 2));
      end;
      RegDeleteValue(HKLM, OwnerKey, 'PathEntry');
      RegDeleteKeyIfEmpty(HKLM, OwnerKey);
    end;
    if not UninstallSilent and DirExists(ExpandConstant('{commonappdata}\wgshift')) then
      if MsgBox('Permanently delete all wgshift profiles, private keys, state and logs in ProgramData\wgshift?', mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
        if not DelTree(ExpandConstant('{commonappdata}\wgshift'), True, True, True) then
          MsgBox('Some profile files could not be removed.', mbError, MB_OK);
  end;
end;
