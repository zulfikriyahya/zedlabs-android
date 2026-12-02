#!/bin/sh
set -eu

if [ "$(uname -s)" != Linux ] || [ "$(uname -m)" != x86_64 ]; then
    printf '%s\n' 'Paket ini memerlukan Linux x86-64.' >&2
    exit 1
fi
if [ "$(id -u)" -eq 0 ]; then
    printf '%s\n' 'Jalankan installer sebagai pengguna desktop biasa.' >&2
    exit 1
fi

for program in systemctl install; do
    if ! command -v "$program" >/dev/null 2>&1; then
        printf 'Dependensi diperlukan: %s. Pasang melalui pengelola paket distribusi Linux.\n' "$program" >&2
        exit 1
    fi
done
if ! systemctl --user show-environment >/dev/null 2>&1; then
    printf '%s\n' 'Layanan systemd pengguna tidak tersedia. Jalankan dari sesi desktop Linux yang aktif.' >&2
    exit 1
fi

cd -- "$(dirname -- "$0")"
if command -v ldd >/dev/null 2>&1 && ldd ./zedlabs-android | grep -q 'not found'; then
    printf '%s\n' 'Beberapa pustaka grafis Linux belum tersedia.'
    ldd ./zedlabs-android | grep 'not found'
    if ! command -v apt-get >/dev/null 2>&1 || ! command -v sudo >/dev/null 2>&1; then
        printf '%s\n' 'Pasang pustaka yang tercantum melalui pengelola paket distribusi Anda, lalu jalankan installer lagi.' >&2
        exit 1
    fi
    printf '%s' 'Pasang pustaka grafis melalui sudo? [y/T] '
    read -r jawaban || jawaban=
    case "$jawaban" in
        y|Y) sudo apt-get install libwayland-client0 libwayland-cursor0 libwayland-egl1 libx11-6 libx11-xcb1 libxkbcommon0 libxkbcommon-x11-0 libxcursor1 libxfixes3 libegl1 ;;
        *) exit 1 ;;
    esac
fi
tujuan="$HOME/.local/opt/zedlabs-android/scrcpy"
install -Dm755 scrcpy/scrcpy "$tujuan/scrcpy"
install -Dm755 scrcpy/adb "$tujuan/adb"
install -Dm644 scrcpy/scrcpy-server "$tujuan/scrcpy-server"
install -Dm644 scrcpy/disconnected.png "$tujuan/disconnected.png"
install -Dm644 scrcpy/scrcpy.png "$tujuan/scrcpy.png"
install -Dm644 scrcpy/LICENSE "$tujuan/LICENSE"
install -Dm755 zedlabs-android "$HOME/.local/bin/zedlabs-android"
data_dir="${XDG_DATA_HOME:-$HOME/.local/share}"
ikon="$data_dir/icons/hicolor/256x256/apps/zedlabs-android.png"
install -Dm644 ikon/zedlabs-android.png "$ikon"
install -d -m755 "$data_dir/applications"
peluncur="$data_dir/applications/id.zedlabs.Android.desktop"
aplikasi="$HOME/.local/bin/zedlabs-android"
awk -v ikon="$ikon" -v aplikasi="$aplikasi" '
    /^Icon=/ { print "Icon=" ikon; next }
    /^Exec=/ { print "Exec=\"" aplikasi "\" panel"; next }
    { print }
' zedlabs-android.desktop > "$peluncur"
lama="$data_dir/applications/zedlabs-android.desktop"
if [ -f "$lama" ] && grep -q '^Name=ZEDLABS Android$' "$lama"; then
    mv --backup=numbered -- "$lama" "$lama.cadangan"
fi
install -Dm644 OFL-Lexend.txt "${XDG_DATA_HOME:-$HOME/.local/share}/zedlabs-android/OFL-Lexend.txt"
systemd_dir="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
install -Dm644 zedlabs-android.service "$systemd_dir/zedlabs-android.service"
systemctl --user daemon-reload
systemctl --user enable --now zedlabs-android.service
systemctl --user try-restart zedlabs-android.service
if [ ! -r /usr/lib/udev/rules.d/51-android.rules ] && [ ! -r /etc/udev/rules.d/51-android.rules ] && [ ! -r /etc/udev/rules.d/70-zedlabs-android.rules ]; then
    printf '%s' 'Pasang aturan izin USB Android melalui sudo? [y/T] '
    read -r jawaban || jawaban=
    case "$jawaban" in
        y|Y) sudo install -m644 70-zedlabs-android.rules /etc/udev/rules.d/70-zedlabs-android.rules
             sudo udevadm control --reload-rules
             printf '%s\n' 'Cabut lalu sambungkan ulang kabel USB.' ;;
    esac
fi
printf '%s\n' 'Pemasangan selesai. Buka ZEDLABS Android dari menu aplikasi.'
