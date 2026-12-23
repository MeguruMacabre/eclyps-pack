Unicode true
!include "MUI2.nsh"
!include "nsDialogs.nsh"
!include "LogicLib.nsh"
!include "x64.nsh"
Name "${PRODUCT}"
OutFile "${OUTPUT}"
InstallDir "$PROGRAMFILES64\ECLYPS\${PRODUCT}"
InstallDirRegKey HKLM "Software\ECLYPS\${APPID}" "InstallDir"
RequestExecutionLevel admin
ManifestDPIAware true
SetCompressor /SOLID lzma
Icon "${ICON}"
UninstallIcon "${ICON}"
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "${PRODUCT}"
VIAddVersionKey "CompanyName" "ECLYPS"
VIAddVersionKey "LegalCopyright" "ECLYPS"
VIAddVersionKey "FileDescription" "${PRODUCT} Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
!define MUI_ABORTWARNING
!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_BITMAP "${HEADER}"
!define MUI_BGCOLOR "232431"
!define MUI_TEXTCOLOR "F6F2F6"
!define MUI_FINISHPAGE_TITLE "${PRODUCT}"
!define MUI_FINISHPAGE_TEXT "Installation complete. Your packs and settings are stored separately and will be preserved."
!define MUI_WELCOMEFINISHPAGE_BITMAP "${SIDEBAR}"
Var Dialog
Var PathField
Var BrowseButton
Page custom DirectoryPage DirectoryLeave
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
Function .onInit
 SetRegView 64
 SetShellVarContext all
FunctionEnd
Function DirectoryPage
 !insertmacro MUI_HEADER_TEXT "${PRODUCT}" "Choose where to install the application"
 nsDialogs::Create 1018
 Pop $Dialog
 ${If} $Dialog == error
  Abort
 ${EndIf}
 SetCtlColors $Dialog F6F2F6 232431
 ${NSD_CreateLabel} 0 0 100% 24u "ECLYPS"
 Pop $0
 CreateFont $1 "Segoe UI" 19 700
 SendMessage $0 ${WM_SETFONT} $1 1
 SetCtlColors $0 E3A8CA 232431
 ${NSD_CreateLabel} 0 31u 100% 26u "Install or update ${PRODUCT}. Existing player data and packs stay unchanged."
 Pop $0
 SetCtlColors $0 F6F2F6 232431
 ${NSD_CreateLabel} 0 65u 100% 12u "Installation directory"
 Pop $0
 SetCtlColors $0 F6F2F6 232431
 ${NSD_CreateDirRequest} 0 83u 76% 18u "$INSTDIR"
 Pop $PathField
 SetCtlColors $PathField F6F2F6 353645
 ${NSD_CreateBrowseButton} 78% 83u 22% 18u "Browse..."
 Pop $BrowseButton
 ${NSD_OnClick} $BrowseButton Browse
 ${NSD_CreateLabel} 0 116u 100% 34u "WebView2 is required (included with Windows 11). Setup installs it if missing."
 Pop $0
 SetCtlColors $0 B7B7C7 232431
 nsDialogs::Show
FunctionEnd
Function Browse
 ${NSD_GetText} $PathField $0
 nsDialogs::SelectFolderDialog "Installation directory" "$0"
 Pop $0
 ${If} $0 != error
  ${NSD_SetText} $PathField "$0"
 ${EndIf}
FunctionEnd
Function DirectoryLeave
 ${NSD_GetText} $PathField $INSTDIR
 ${If} $INSTDIR == ""
  MessageBox MB_ICONEXCLAMATION "Select an installation directory."
  Abort
 ${EndIf}
 ; Never write an elevated executable into an arbitrary existing user-writable directory.
 ; Default Program Files is recommended; the user explicitly chooses custom directories.
FunctionEnd
Section "Application"
 SetShellVarContext all
 SetRegView 64
 ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
 ReadRegStr $2 HKCU "SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
 ${If} $0 == ""
 ${AndIf} $2 == ""
  InitPluginsDir
  File /oname=$PLUGINSDIR\WebView2Setup.exe "${WEBVIEW}"
  ExecWait '"$PLUGINSDIR\WebView2Setup.exe" /silent /install' $1
  ${If} $1 != 0
   MessageBox MB_ICONSTOP "WebView2 installation failed. Install the Microsoft WebView2 Runtime and retry."
   SetErrorLevel 1
   Abort
  ${EndIf}
 ${EndIf}
 SetOutPath "$INSTDIR"
 ClearErrors
 File /oname=${APPID}.exe "${BINARY}"
 IfErrors 0 +4
 SetErrorLevel 1
 MessageBox MB_ICONSTOP "Close ${PRODUCT} before installing the update and try again." /SD IDOK
 Abort
 File /oname=THIRD-PARTY-LICENSE.txt "${LICENSE}"
 ClearErrors
 File /oname=uninstall.exe "${UNINSTALLER}"
 IfErrors 0 +3
 SetErrorLevel 1
 Abort
 WriteUninstaller "$INSTDIR\uninstall-core.exe"
 IfErrors 0 +3
 SetErrorLevel 1
 Abort
 WriteRegStr HKLM "Software\ECLYPS\${APPID}" "InstallDir" "$INSTDIR"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "DisplayName" "${PRODUCT}"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "DisplayVersion" "${VERSION}"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "Publisher" "ECLYPS"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "InstallLocation" "$INSTDIR"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "DisplayIcon" "$INSTDIR\${APPID}.exe"
 WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "UninstallString" '"$INSTDIR\uninstall.exe"'
 WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "NoModify" 1
 WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}" "NoRepair" 1
 CreateDirectory "$SMPROGRAMS\ECLYPS"
 CreateShortcut "$SMPROGRAMS\ECLYPS\${PRODUCT}.lnk" "$INSTDIR\${APPID}.exe"
 CreateShortcut "$DESKTOP\${PRODUCT}.lnk" "$INSTDIR\${APPID}.exe"
SectionEnd
Section "Uninstall"
 SetShellVarContext all
 SetRegView 64
 ClearErrors
 Delete "$INSTDIR\${APPID}.exe"
 IfErrors 0 +3
 SetErrorLevel 1
 Abort
 ClearErrors
 Delete "$INSTDIR\THIRD-PARTY-LICENSE.txt"
 Delete "$INSTDIR\uninstall.exe"
 Delete "$INSTDIR\uninstall-core.exe"
 IfErrors 0 +3
 SetErrorLevel 1
 Abort
 RMDir "$INSTDIR"
 Delete "$SMPROGRAMS\ECLYPS\${PRODUCT}.lnk"
 Delete "$DESKTOP\${PRODUCT}.lnk"
 RMDir "$SMPROGRAMS\ECLYPS"
 DeleteRegKey HKLM "Software\ECLYPS\${APPID}"
 DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APPID}"
SectionEnd
