Unicode true
Name "ZEDLABS Android"
Icon "ikon/zedlabs-android.ico"
OutFile "${HASIL}"
InstallDir "$LOCALAPPDATA\ZEDLABS Android"
RequestExecutionLevel user
ShowInstDetails show
Page directory
Page instfiles

!ifndef BINER
!define BINER "bin/zedlabs-android.exe"
!endif

Section
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  File /oname=zedlabs-android.exe "${BINER}"
  File "buka.vbs"
  File "ikon/zedlabs-android.ico"
  File "PASANG.md"
  File "font/OFL-Lexend.txt"
  SetOutPath "$INSTDIR\scrcpy"
  File /r "${SCRCPY}\*"
  SetOutPath "$INSTDIR"
  CreateDirectory "$SMPROGRAMS\ZEDLABS Android"
  CreateShortcut "$SMPROGRAMS\ZEDLABS Android\ZEDLABS Android.lnk" "$SYSDIR\wscript.exe" '"$INSTDIR\buka.vbs"' "$INSTDIR\zedlabs-android.ico"
  CreateShortcut "$SMSTARTUP\ZEDLABS Android.lnk" "$SYSDIR\wscript.exe" '"$INSTDIR\buka.vbs" pantau'
  Exec '"$SYSDIR\wscript.exe" "$INSTDIR\buka.vbs" pantau'
  Exec '"$SYSDIR\wscript.exe" "$INSTDIR\buka.vbs"'
SectionEnd
