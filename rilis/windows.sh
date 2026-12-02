#!/bin/sh
set -eu
versi=${1:?Masukkan versi aplikasi}
direktori=${2:?Masukkan direktori arsip scrcpy}
tahap=$(mktemp -d)
mkdir -p "dist/$versi"
for arsitektur in 386 amd64 arm64; do
    case "$arsitektur" in
        386) nama=win32; sha=0cb65ebf1bce892fa4d1502d699af0c7a1a7f24d7febcb9ef72894e3f23fc2ad ;;
        amd64) nama=win64; sha=b12a2c4ee8be317422451fc7dcf8ee20a71b5ea7ef9ad73ddd825a25316227a5 ;;
        arm64) nama=winarm64; sha=16c3fc2068df64946f670e3504b4752073ebae47a416a45b46e79a5ab19c689b ;;
    esac
    arsip="$direktori/scrcpy-$nama-v5.0.1.zip"
    printf '%s  %s\n' "$sha" "$arsip" | sha256sum -c -
    unzip -q "$arsip" -d "$tahap"
    alat="$tahap/scrcpy-$nama-v5.0.1"
    install -m644 ikon/zedlabs-android.png "$alat/scrcpy.png"
    GOOS=windows GOARCH="$arsitektur" CGO_ENABLED=0 go build -buildvcs=false -trimpath \
        -ldflags="-X gioui.org/app.ID=id.zedlabs.Android" -o "$tahap/$arsitektur.exe" .
    file "$tahap/$arsitektur.exe" "$alat/adb.exe" "$alat/scrcpy.exe"
    makensis -V2 "-DBINER=$tahap/$arsitektur.exe" "-DSCRCPY=$alat" \
        "-DHASIL=dist/$versi/zedlabs-android-$versi-windows-$arsitektur.exe" windows.nsi
done
