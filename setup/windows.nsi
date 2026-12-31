Unicode true
Target amd64-unicode
!include "nsDialogs.nsh"
!include "LogicLib.nsh"
!include "WinMessages.nsh"
!ifndef OUTDIR
!define OUTDIR "../../dist"
!endif
!ifndef BINDIR
!define BINDIR "../../work"
!endif
Name "Musor Browser"
Caption "Musor Browser  /  Setup"
OutFile "${OUTDIR}/Musor-1.4-Windows-x64-Setup.exe"
Icon "../icons/Musor.ico"
UninstallIcon "../icons/Musor.ico"
RequestExecutionLevel user
ManifestDPIAware true
SetCompressor zlib
InstallDir "$LOCALAPPDATA\Programs\MusorBrowser"
InstallColors F3E4FF 170C24
ShowInstDetails show
ShowUninstDetails show
BrandingText "MUSOR   /   Browser  1.4"
VIProductVersion 1.4.0.0
VIAddVersionKey ProductName "Musor Browser"
VIAddVersionKey FileDescription "Musor Browser Setup"
VIAddVersionKey FileVersion "1.4"
VIAddVersionKey ProductVersion "1.4"
VIAddVersionKey LegalCopyright "Musor contributors"
Var ImageHandle
Var Success
Var George
Var Tux
Var Weston
Var Captain
Page custom welcome leaveWelcome
Page instfiles
Page custom ready leaveReady
UninstPage uninstConfirm
UninstPage instfiles
!define AppKey "Software\Clients\StartMenuInternet\MusorBrowser"
!define UnKey "Software\Microsoft\Windows\CurrentVersion\Uninstall\MusorBrowser"
Function welcome
  InitPluginsDir
  SetOutPath "$PLUGINSDIR"
  File "welcome.bmp"
  nsDialogs::Create 1018
  Pop $0
  ${If} $0 == error
    Abort
  ${EndIf}
  SetCtlColors $0 F8EBFF 170C24
  ${NSD_CreateBitmap} 11% 0 78% 65% ""
  Pop $1
  ${NSD_SetStretchedBitmap} $1 "$PLUGINSDIR\welcome.bmp" $ImageHandle
  ${NSD_CreateLabel} 5% 67% 92% 9% "THE REBELLIOUS GANG   /   Pick your ringleader"
  Pop $2
  SetCtlColors $2 D8ABFF 170C24
  ${NSD_CreateRadioButton} 5% 76% 34% 11% "George Russell"
  Pop $George
  ${NSD_CreateRadioButton} 40% 76% 19% 11% "Tux"
  Pop $Tux
  ${NSD_CreateRadioButton} 59% 76% 40% 11% "Weston McKennie"
  Pop $Weston
  SetCtlColors $George F1E5FE 170C24
  SetCtlColors $Tux F1E5FE 170C24
  SetCtlColors $Weston F1E5FE 170C24
  ${NSD_Check} $Tux
  ${NSD_CreateLabel} 5% 89% 94% 10% "Downloads ~100 MB. Choose what to import on first launch."
  Pop $2
  SetCtlColors $2 E8DAFF 170C24
  GetDlgItem $3 $HWNDPARENT 1
  SendMessage $3 ${WM_SETTEXT} 0 "STR:Install Musor"
  nsDialogs::Show
  ${NSD_FreeBitmap} $ImageHandle
FunctionEnd
Function leaveWelcome
  StrCpy $Captain "1"
  ${NSD_GetState} $George $6
  ${If} $6 == 1
    StrCpy $Captain "0"
  ${EndIf}
  ${NSD_GetState} $Weston $6
  ${If} $6 == 1
    StrCpy $Captain "2"
  ${EndIf}
FunctionEnd
Function ready
  ${If} $Success != 1
    Abort
  ${EndIf}
  nsDialogs::Create 1018
  Pop $0
  SetCtlColors $0 F8EBFF 170C24
  ${NSD_CreateBitmap} 0 0 100% 84% ""
  Pop $1
  ${NSD_SetStretchedBitmap} $1 "$PLUGINSDIR\welcome.bmp" $ImageHandle
  ${NSD_CreateCheckbox} 5% 86% 91% 13% "Launch Musor. Join The Rebellious Gang."
  Pop $4
  SetCtlColors $4 E8DAFF 170C24
  ${NSD_Check} $4
  GetDlgItem $3 $HWNDPARENT 1
  SendMessage $3 ${WM_SETTEXT} 0 "STR:Finish"
  nsDialogs::Show
  ${NSD_FreeBitmap} $ImageHandle
FunctionEnd
Function .onInstSuccess
  IfSilent finished
  ${If} $Success == 1
    ${If} $5 == 1
      Exec '"$INSTDIR\Musor.exe"'
    ${EndIf}
  ${EndIf}
  finished:
FunctionEnd
Function leaveReady
  ${NSD_GetState} $4 $5
FunctionEnd
Section "Musor"
  SetShellVarContext current
  StrCpy $INSTDIR "$LOCALAPPDATA\Programs\MusorBrowser"
  InitPluginsDir
  SetOutPath "$PLUGINSDIR"
  File "${BINDIR}/Musor.exe"
  DetailPrint "Checking the grid. Setting up a separate browser and profile..."
  DetailPrint "The engine download and unpacking can take several minutes."
  nsExec::ExecToLog '"$PLUGINSDIR\Musor.exe" --install "$INSTDIR" "$Captain"'
  Pop $0
  ${If} $0 != 0
    DetailPrint "Installation stopped. Close Musor and check your connection and free space."
    SetErrorLevel 1
    Abort "Musor could not install the engine. See Details for the last step."
  ${EndIf}
  ClearErrors
  CopyFiles /SILENT "$PLUGINSDIR\Musor.exe" "$INSTDIR\Musor.exe"
  IfErrors copyfailed
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Musor Browser.lnk" "$INSTDIR\Musor.exe" "" "$INSTDIR\Musor.ico"
  CreateShortcut "$DESKTOP\Musor Browser.lnk" "$INSTDIR\Musor.exe" "" "$INSTDIR\Musor.ico"
  WriteRegStr HKCU "${UnKey}" "DisplayName" "Musor Browser"
  WriteRegStr HKCU "${UnKey}" "DisplayVersion" "1.4"
  WriteRegStr HKCU "${UnKey}" "DisplayIcon" "$INSTDIR\Musor.ico"
  WriteRegStr HKCU "${UnKey}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UnKey}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UnKey}" "NoModify" 1
  WriteRegDWORD HKCU "${UnKey}" "NoRepair" 1
  WriteRegStr HKCU "${AppKey}" "" "Musor Browser"
  WriteRegStr HKCU "${AppKey}\DefaultIcon" "" "$INSTDIR\Musor.ico,0"
  WriteRegStr HKCU "${AppKey}\shell\open\command" "" '"$INSTDIR\Musor.exe"'
  WriteRegStr HKCU "${AppKey}\Capabilities" "ApplicationName" "Musor Browser"
  WriteRegStr HKCU "${AppKey}\Capabilities" "ApplicationDescription" "Browse with The Rebellious Gang"
  WriteRegStr HKCU "${AppKey}\Capabilities" "ApplicationIcon" "$INSTDIR\Musor.ico,0"
  WriteRegStr HKCU "${AppKey}\Capabilities\URLAssociations" "http" "MusorBrowser.URL"
  WriteRegStr HKCU "${AppKey}\Capabilities\URLAssociations" "https" "MusorBrowser.URL"
  WriteRegStr HKCU "Software\RegisteredApplications" "Musor Browser" "${AppKey}\Capabilities"
  WriteRegStr HKCU "Software\Classes\MusorBrowser.URL" "" "Musor Browser link"
  WriteRegStr HKCU "Software\Classes\MusorBrowser.URL" "URL Protocol" ""
  WriteRegStr HKCU "Software\Classes\MusorBrowser.URL\DefaultIcon" "" "$INSTDIR\Musor.ico,0"
  WriteRegStr HKCU "Software\Classes\MusorBrowser.URL\shell\open\command" "" '"$INSTDIR\Musor.exe" "%1"'
  StrCpy $Success 1
  Goto done
  copyfailed:
  SetErrorLevel 1
  Abort "Could not copy the launcher. Close Musor and run setup again."
  done:
SectionEnd
Section "Uninstall"
  SetShellVarContext current
  StrCpy $INSTDIR "$LOCALAPPDATA\Programs\MusorBrowser"
  IfFileExists "$INSTDIR\.musor" +2
    Abort "The Musor installation could not be identified."
  ClearErrors
  Delete "$INSTDIR\Musor.exe"
  IfErrors 0 +2
    Abort "Close Musor Browser before uninstalling."
  Delete "$SMPROGRAMS\Musor Browser.lnk"
  Delete "$DESKTOP\Musor Browser.lnk"
  DeleteRegKey HKCU "${UnKey}"
  DeleteRegKey HKCU "${AppKey}"
  DeleteRegKey HKCU "Software\Classes\MusorBrowser.URL"
  DeleteRegValue HKCU "Software\RegisteredApplications" "Musor Browser"
  RMDir /r "$INSTDIR\engine"
  RMDir /r "$INSTDIR\previous"
  RMDir /r "$INSTDIR\pending"
  RMDir /r "$INSTDIR\notices"
  Delete "$INSTDIR\session.lock"
  Delete "$INSTDIR\update.log"
  Delete "$INSTDIR\checked"
  Delete "$INSTDIR\skin-version"
  Delete "$INSTDIR\Musor.png"
  Delete "$INSTDIR\Musor.ico"
  Delete "$INSTDIR\ublock.xpi"
  Delete "$INSTDIR\.musor"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DetailPrint "Your profile and bookmarks remain in your account."
SectionEnd
