Set shell = CreateObject("WScript.Shell")
Set berkas = CreateObject("Scripting.FileSystemObject")
folder = berkas.GetParentFolderName(WScript.ScriptFullName)
aksi = "panel"
If WScript.Arguments.Count = 1 Then
    If WScript.Arguments(0) = "pantau" Then aksi = "pantau"
End If
shell.Run Chr(34) & folder & "\zedlabs-android.exe" & Chr(34) & " " & aksi, 0, False
