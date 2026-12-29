Unicode True
RequestExecutionLevel user
!include "MUI2.nsh"
!include "x64.nsh"
!define MUI_ICON "AgentYear.ico"
!define MUI_UNICON "AgentYear.ico"
!define UninstallKey "Software\Microsoft\Windows\CurrentVersion\Uninstall\AgentYear"
Name "AgentYear ${VERSION}"
OutFile "..\..\release\AgentYear-${VERSION}-windows-x64-setup.exe"
InstallDir "$LOCALAPPDATA\Programs\AgentYear"
SetCompressor /SOLID lzma
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "AgentYear"
VIAddVersionKey "FileDescription" "AgentYear Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "AgentYear contributors"
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\AgentYear.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "请使用 64 位 Windows。"
    Abort
  ${EndIf}
FunctionEnd
Section "AgentYear"
  SetOutPath "$INSTDIR"
  File /oname=AgentYear.exe "..\..\release\AgentYear-${VERSION}-windows-x64.exe"
  File "..\..\build\ui\LICENSES.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortCut "$SMPROGRAMS\AgentYear.lnk" "$INSTDIR\AgentYear.exe"
  WriteRegStr HKCU "${UninstallKey}" "DisplayName" "AgentYear"
  WriteRegStr HKCU "${UninstallKey}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UninstallKey}" "DisplayIcon" "$INSTDIR\AgentYear.exe"
  WriteRegStr HKCU "${UninstallKey}" "UninstallString" '$\"$INSTDIR\Uninstall.exe$\"'
  WriteRegDWORD HKCU "${UninstallKey}" "NoModify" 1
  WriteRegDWORD HKCU "${UninstallKey}" "NoRepair" 1
SectionEnd
Section "Uninstall"
  Delete "$SMPROGRAMS\AgentYear.lnk"
  Delete "$INSTDIR\AgentYear.exe"
  Delete "$INSTDIR\LICENSES.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UninstallKey}"
SectionEnd
