; Registers the Chromium native messaging host for the current user.
!include "StrFunc.nsh"
${Using:StrFunc} StrRep

!macro customInstall
  ${StrRep} $R0 "$INSTDIR\My Tools.exe" "\" "\\"
  CreateDirectory "$LOCALAPPDATA\My Tools\native-messaging"
  FileOpen $0 "$LOCALAPPDATA\My Tools\native-messaging\app.mytools.desktop.json" w
  FileWrite $0 '{$\r$\n'
  FileWrite $0 '  "name": "app.mytools.desktop",$\r$\n'
  FileWrite $0 '  "description": "My Tools",$\r$\n'
  FileWrite $0 '  "path": "$R0",$\r$\n'
  FileWrite $0 '  "type": "stdio",$\r$\n'
  FileWrite $0 '  "allowed_origins": [$\r$\n'
  FileWrite $0 '    "chrome-extension://headdgefhieejkbjanfhcplbbhjggjof/"$\r$\n'
  FileWrite $0 '  ]$\r$\n'
  FileWrite $0 '}$\r$\n'
  FileClose $0
  WriteRegStr HKCU "Software\Google\Chrome\NativeMessagingHosts\app.mytools.desktop" "" "$LOCALAPPDATA\My Tools\native-messaging\app.mytools.desktop.json"
  WriteRegStr HKCU "Software\Microsoft\Edge\NativeMessagingHosts\app.mytools.desktop" "" "$LOCALAPPDATA\My Tools\native-messaging\app.mytools.desktop.json"
  WriteRegStr HKCU "Software\Chromium\NativeMessagingHosts\app.mytools.desktop" "" "$LOCALAPPDATA\My Tools\native-messaging\app.mytools.desktop.json"
!macroend

!macro customUnInstall
  Delete "$LOCALAPPDATA\My Tools\native-messaging\app.mytools.desktop.json"
  RMDir "$LOCALAPPDATA\My Tools\native-messaging"
  DeleteRegKey HKCU "Software\Google\Chrome\NativeMessagingHosts\app.mytools.desktop"
  DeleteRegKey HKCU "Software\Microsoft\Edge\NativeMessagingHosts\app.mytools.desktop"
  DeleteRegKey HKCU "Software\Chromium\NativeMessagingHosts\app.mytools.desktop"
!macroend
