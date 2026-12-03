; 1.0.3 Inno migration candidate. Build only after review of the quarantined build.
; Requires Inno Setup 6.7+ (stable). stage.py prepares the exact file list.
[Setup]
AppId=OfflineRPVPlayer-Inno-1.0.3
AppName=Offline RPV Player
AppVersion=1.0.3
AppPublisher=Offline RPV Player
DefaultDirName={localappdata}\Offline RPV Player\1.0.3
DefaultGroupName=Offline RPV Player
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
WizardStyle=modern
DisableStartupPrompt=yes
DisableWelcomePage=yes
DisableDirPage=no
DisableProgramGroupPage=yes
DisableReadyPage=no
UsePreviousAppDir=no
UsePreviousTasks=no
AppendDefaultDirName=yes
AlwaysShowDirOnReadyPage=yes
AppMutex=Local\OfflineRPVPlayer-1.0.3-active
SetupMutex=Local\OfflineRPVPlayer-1.0.3-setup
UninstallDisplayIcon={app}\Offline_RPV_Player.exe
SetupLogging=yes
Compression=lzma2
SolidCompression=yes
OutputDir=output
OutputBaseFilename=Offline_RPV_Player_Setup_1.0.3_TEST

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"
Name: "startmenuicon"; Description: "Create a Start menu shortcut"

[Files]
Source: "stage\RPVPreflight.exe"; Flags: dontcopy
#include "staged-files.iss"

[Registry]
; Private ownership anchor, separate from Inno's own Installed Apps entry.
Root: HKCU; Subkey: "Software\OfflineRPVPlayer\Inno-1.0.3"; ValueType: string; ValueName: "InstallLocation"; ValueData: "{app}"; Flags: uninsdeletevalue uninsdeletekeyifempty

[Icons]
Name: "{userdesktop}\Offline RPV Player (1.0.3)"; Filename: "{app}\Offline_RPV_Player.exe"; WorkingDir: "{app}"; Tasks: desktopicon
Name: "{userprograms}\Offline RPV Player (1.0.3)"; Filename: "{app}\Offline_RPV_Player.exe"; WorkingDir: "{app}"; Tasks: startmenuicon

[Run]
Filename: "{app}\Offline_RPV_Player.exe"; WorkingDir: "{app}"; Description: "Launch Offline RPV Player"; Flags: nowait postinstall skipifsilent; Check: DependenciesReady

[Code]
var
  ModePage: TInputOptionWizardPage;
  RuntimePage: TOutputMarqueeProgressWizardPage;
  RuntimeOK: Boolean;
  RuntimeAttempted: Boolean;
  RuntimeFailure: String;

function DependenciesReady: Boolean;
begin
  Result := RuntimeOK;
end;

procedure InitializeWizard;
begin
  ModePage := CreateInputOptionPage(wpWelcome,
    'Welcome to Offline RPV Player', 'Choose your installation type',
    'Play and export historical Ultima Online Razor recordings offline. Original game assets are required and are not included. Setup automatically prepares missing Python, .NET and other required components; internet access may be needed. No developer tools are required.',
    True, False);
  ModePage.Add('Standard installation (recommended)');
  ModePage.Add('Advanced installation - choose folder and shortcuts');
  ModePage.SelectedValueIndex := 0;
  RuntimePage := CreateOutputMarqueeProgressPage('Preparing required components',
    'Setup is checking and installing application dependencies.');
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (ModePage.SelectedValueIndex = 0) and
    ((PageID = wpSelectDir) or (PageID = wpSelectTasks));
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  Result := True;
  if (not WizardSilent) and (CurPageID = ModePage.ID) and (ModePage.SelectedValueIndex = 0) then
  begin
    WizardForm.DirEdit.Text := ExpandConstant('{localappdata}\Offline RPV Player\1.0.3');
    WizardSelectTasks('desktopicon,startmenuicon');
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  ExitCode: Integer;
  Output: TExecOutput;
begin
  Result := '';
  try
    if not FileExists(ExpandConstant('{tmp}\RPVPreflight.exe')) then
      ExtractTemporaryFile('RPVPreflight.exe');
    if not ExecAndCaptureOutput(ExpandConstant('{tmp}\RPVPreflight.exe'),
      'preflight ' + AddQuotes(ExpandConstant('{app}')), ExpandConstant('{tmp}'),
      SW_SHOWNORMAL, ewWaitUntilTerminated, ExitCode, Output) then
      Result := 'Setup could not start the installation path check.'
    else if ExitCode <> 0 then
    begin
      Result := 'Installation path check failed. Choose a new local folder or uninstall the existing candidate first.';
      if GetArrayLength(Output.StdErr) > 0 then Result := Output.StdErr[0];
    end;
  except
    Log(GetExceptionMessage);
    Result := 'Setup could not complete the installation path check. See the setup log.';
  end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  ExitCode: Integer;
  Output: TExecOutput;
begin
  if CurStep = ssPostInstall then
  begin
    RuntimeAttempted := True;
    RuntimePage.SetText('Preparing Python, .NET and required libraries...', 'This can take several minutes.');
    RuntimePage.Show;
    try
      RuntimePage.Animate;
      RuntimeOK := False;
      RuntimeFailure := 'Required components could not be prepared.';
      try
        if ExecAndCaptureOutput(ExpandConstant('{app}\RPVRuntime.exe'),
          'prepare ' + AddQuotes(ExpandConstant('{app}')), ExpandConstant('{app}'),
          SW_SHOWNORMAL, ewWaitUntilTerminated, ExitCode, Output) then
        begin
          RuntimeOK := ExitCode = 0;
          if not RuntimeOK then
          begin
            Log('Runtime helper exit code: ' + IntToStr(ExitCode));
            if GetArrayLength(Output.StdErr) > 0 then Log(Output.StdErr[0]);
          end;
        end
        else
          RuntimeFailure := 'Setup could not start the dependency preparation process.';
      except
        Log(GetExceptionMessage);
        RuntimeFailure := 'Setup could not complete dependency preparation.';
      end;
      if not RuntimeOK then Log(RuntimeFailure + ' Setup will not launch the player.');
    finally
      RuntimePage.Hide;
    end;
  end;
end;

procedure CurPageChanged(CurPageID: Integer);
begin
  if (CurPageID = wpFinished) and RuntimeAttempted and not RuntimeOK then
  begin
    WizardForm.FinishedHeadingLabel.Caption := 'Installation incomplete';
    WizardForm.FinishedLabel.Caption := RuntimeFailure + ' The player will not launch. Review the setup log and, if created, setup-runtime.log in the 1.0.3 application data folder. Use Windows Installed Apps to remove this incomplete installation before retrying.';
  end;
end;

function GetCustomSetupExitCode: Integer;
begin
  Result := 0;
  if not RuntimeOK then Result := 20;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Mode: String;
  ExitCode: Integer;
  Output: TExecOutput;
begin
  if CurUninstallStep = usUninstall then
  begin
    Mode := 'cleanup';
    if not UninstallSilent then
      if MsgBox('Also remove saved Offline RPV Player settings and layouts? Original recordings, exported videos and game assets will be kept.', mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
        Mode := 'cleanup-all';
    try
      if not ExecAndCaptureOutput(ExpandConstant('{app}\RPVRuntime.exe'),
        Mode + ' ' + AddQuotes(ExpandConstant('{app}')), ExpandConstant('{app}'),
        SW_SHOWNORMAL, ewWaitUntilTerminated, ExitCode, Output) then ExitCode := -1;
    except
      Log(GetExceptionMessage);
      ExitCode := -1;
    end;
    if ExitCode <> 0 then
    begin
      Log('Runtime cleanup failed; aborting before Inno removes the helper.');
      if GetArrayLength(Output.StdErr) > 0 then Log(Output.StdErr[0]);
      SuppressibleMsgBox('Runtime cleanup did not complete. Close the player and retry uninstall. See the uninstall log for details.', mbError, MB_OK, IDOK);
      Abort;
    end;
    if GetArrayLength(Output.StdOut) > 0 then Log('Runtime cleanup output: ' + StringJoin(#13#10, Output.StdOut));
    Log('Runtime cleanup complete; unknown or modified data may have been retained.');
  end;
end;
