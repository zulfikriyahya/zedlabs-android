#!/bin/sh
set -eu
versi=${1:?Masukkan versi aplikasi}
asal=${2:?Masukkan paket Debian yang menjadi dasar}
tahap=$(mktemp -d)
mkdir -p "dist/$versi"
dpkg-deb --raw-extract "$asal" "$tahap/paket"
test "$(dpkg-deb -f "$asal" Package)" = zedlabs-android
test "$(dpkg-deb -f "$asal" Architecture)" = amd64
sed -i "s/^Version: .*/Version: $versi/" "$tahap/paket/DEBIAN/control"
dpkg-deb --root-owner-group --build "$tahap/paket" "dist/$versi/zedlabs-android-amd64-$versi.deb"
"${RPMBUILD:-rpmbuild}" -bb --define "_topdir $tahap/rpm" --define "_tmppath $tahap" --define "_dbpath $tahap/rpmdb" \
    --define "versi_aplikasi $versi" --define "direktori_paket $tahap/paket" \
    rilis/zedlabs-android.spec
install -m644 "$tahap/rpm/RPMS/x86_64/zedlabs-android-$versi-1.x86_64.rpm" "dist/$versi/"
