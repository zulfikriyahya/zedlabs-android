#!/usr/bin/env bash
set -euo pipefail

arsip=$(mktemp -d /tmp/publikasi-android.XXXXXX)
tar -xf - -C "$arsip"
paket=zedlabs-android-amd64-0.5.6.deb
# Periksa paket sebelum dikirim ke kontainer.
# checksum dibangun di mesin pengembangan.
(cd "$arsip" && sha256sum --check --strict SHA256SUMS-APT.txt)
pct config 211 | grep -qx 'hostname: repo-zedlabs'
tujuan=$(pct exec 211 -- mktemp -d /var/lib/repo-zedlabs/masuk/android.XXXXXX)
pct push 211 "$arsip/$paket" "$tujuan/$paket"
pct push 211 "$arsip/halaman-apt.tar.gz" "$tujuan/halaman.tar.gz"
pct exec 211 -- bash -s -- "$tujuan" "$paket" <<'CT'
set -euo pipefail
umask 022
exec 9>/var/lib/repo-zedlabs/publikasi.lock
flock 9
asal=$1
paket=$2
akar=/srv/repo-zedlabs
export GNUPGHOME=/var/lib/repo-zedlabs/kunci
reprepro --basedir /var/lib/repo-zedlabs --confdir /etc/repo-zedlabs --outdir "$akar" --keepunreferencedfiles includedeb stable "$asal/$paket"
berkas="$akar/pool/main/z/zedlabs-android/zedlabs-android_0.5.6_amd64.deb"
cmp "$asal/$paket" "$berkas"
gpg --batch --verify "$akar/dists/stable/InRelease"

rilis=$(mktemp -d "$akar/.halaman-android.XXXXXX")
chmod 755 "$rilis"
tar -xzf "$asal/halaman.tar.gz" -C "$rilis"
test -s "$rilis/index.html"
ln -s "$rilis" "$rilis.tautan"
mv -Tf "$rilis.tautan" "$akar/zedlabs-android"

konfigurasi=/etc/nginx/sites-available/default
cp -a "$konfigurasi" "$asal/nginx-sebelum"
cat >"$asal/zedlabs-android.conf" <<'NGINX'
location = /zedlabs-android { return 308 /zedlabs-android/; }
location = /zedlabs-android/ {
    add_header X-Content-Type-Options nosniff always;
    add_header Content-Security-Policy "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'" always;
    add_header Referrer-Policy strict-origin-when-cross-origin always;
    add_header Cache-Control "public, no-cache, no-transform" always;
    try_files /zedlabs-android/index.html =404;
}
location ~ ^/zedlabs-android/(gaya\.css|salin\.js|ikon\.png|lexend\.ttf|OFL-Lexend\.txt)$ {
    try_files $uri =404;
}
NGINX
if [ -e /etc/nginx/zedlabs-android.conf ]; then
  cp -a /etc/nginx/zedlabs-android.conf "$asal/include-sebelum"
fi
install -m644 "$asal/zedlabs-android.conf" /etc/nginx/zedlabs-android.conf
if ! grep -Fq 'include /etc/nginx/zedlabs-android.conf;' "$konfigurasi"; then
  sed -i '/root \/srv\/repo-zedlabs;/a\    include /etc/nginx/zedlabs-android.conf;' "$konfigurasi"
fi
sed -i -E 's/^[[:space:]]*server_name .*;$/    server_name repos.zedlabs.id;/' "$konfigurasi"
if ! nginx -t; then
  if [ -f "$asal/nginx-sebelum" ]; then cp -a "$asal/nginx-sebelum" "$konfigurasi"; fi
  if [ -f "$asal/include-sebelum" ]; then cp -a "$asal/include-sebelum" /etc/nginx/zedlabs-android.conf; fi
  exit 1
fi
systemctl reload nginx
CT
