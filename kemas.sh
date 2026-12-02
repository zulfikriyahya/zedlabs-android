#!/bin/sh
set -eu

linux_rilis=${1:?Masukkan arsip scrcpy Linux resmi}
windows_rilis=${2:?Masukkan arsip scrcpy Windows resmi}
printf '%s  %s\n' 9f969d30cc574816077edecda65719c1c70b0aee1df1ba5fa00779ac07b8fd6e "$linux_rilis" | sha256sum -c -
printf '%s  %s\n' b12a2c4ee8be317422451fc7dcf8ee20a71b5ea7ef9ad73ddd825a25316227a5 "$windows_rilis" | sha256sum -c -

make build
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-X gioui.org/app.ID=id.zedlabs.Android" -o bin/zedlabs-android.exe .
mkdir -p dist
tahap="$(mktemp -d)"
trap 'rm -r -- "$tahap"' EXIT
tar -xzf "$linux_rilis" -C "$tahap"
unzip -q "$windows_rilis" -d "$tahap"
nama=zedlabs-android-0.5.6-linux-x86_64
mkdir -p "$tahap/$nama/scrcpy" "$tahap/$nama/ikon"
install -m644 ikon/zedlabs-android.png "$tahap/$nama/ikon/"
install -m755 bin/zedlabs-android pasang.sh "$tahap/$nama/"
install -m644 PASANG.md zedlabs-android.desktop zedlabs-android.service 70-zedlabs-android.rules "$tahap/$nama/"
install -m644 font/OFL-Lexend.txt "$tahap/$nama/"
for berkas in adb scrcpy scrcpy-server disconnected.png scrcpy.png LICENSE; do
    cp -p "$tahap/scrcpy-linux-x86_64-v5.0.1/$berkas" "$tahap/$nama/scrcpy/"
done
install -m644 ikon/zedlabs-android.png "$tahap/$nama/scrcpy/scrcpy.png"
install -m644 ikon/zedlabs-android.png "$tahap/scrcpy-win64-v5.0.1/scrcpy.png"
tar -czf "dist/$nama.tar.gz" -C "$tahap" "$nama"
makensis -V2 "-DHASIL=dist/zedlabs-android-0.5.6-windows-x86_64.exe" "-DSCRCPY=$tahap/scrcpy-win64-v5.0.1" windows.nsi
gzip -t "dist/$nama.tar.gz"
file dist/zedlabs-android-0.5.6-windows-x86_64.exe
