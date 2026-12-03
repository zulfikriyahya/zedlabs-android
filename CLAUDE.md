# ZEDLABS Android

Aplikasi lokal Linux berbasis Go untuk pencadangan satu arah dan pengelolaan Android melalui USB. Panel desktop Go menggunakan Gio pada Linux dan Windows. Mirroring dan kendali menggunakan scrcpy. Pemantau berjalan sebagai layanan systemd pengguna.
Tampilan memakai Lexend yang disematkan di biner. Ikon aplikasi dan tindakan dihasilkan dengan `python3 ikon/buat.py`.

Gunakan `make build`, `make cek`, `make uji`, dan `make pasang`. Berkas tersimpan di `~/Cadangan Android/<seri>/berkas`, dengan versi yang tergantikan di `versi`. Perintah `rapikan` mengelompokkan berdasarkan ekstensi dan bulan modifikasi.

Aplikasi memilih satu perangkat USB secara otomatis. Variabel `ZEDLABS_ANDROID_SERI` dapat memilih perangkat tertentu. Hanya penyimpanan bersama yang dapat dicadangkan. Setelah gangguan, berkas yang sedang ditransfer diulang dan berkas yang telah terverifikasi dilewati.

Halaman pemasangan berada di `publikasi/`. `make halaman-apt` menyiapkan aset
statis dan `make publikasi-apt` menerbitkan halaman serta paket Debian ke CT 211.
Skrip di `rilis/` menyiapkan installer Windows dari arsip scrcpy yang diperiksa
SHA-256 dan paket RPM dari berkas Debian dengan muatan aplikasi yang sama.
Paket Linux rilis 0.5.5 memakai muatan biner dari paket Debian 0.5.4 karena
perubahannya ada pada distribusi dan panduan pemasangan.

## Agent skills

Mengikuti konfigurasi induk ekosistem ZEDLABS di `/home/zulfikriyahya/Dev/APP/CLAUDE.md` (bagian Agent skills).

### Issue tracker

Kombinasi Markdown lokal (`.scratch/` repo ini untuk spesifikasi dan ringkasan tiket bertautan `#<nomor>`) dan GitHub Issues repo ini; pekerjaan lintas layanan dicatat di `.scratch/` induk dan dibuatkan GitHub Issue di tiap repo terdampak. Lihat `docs/agents/issue-tracker.md`.

### Triage labels

Lima label triage (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`) dan label penugasan agen (`agen:claude`, `agen:codex`, `agen:agy`, `agen:continue`) pada GitHub Issues, diselaraskan dengan baris `Status:` dan `Agen:` di `.scratch/`. Lihat `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` induk dan repo, `docs/adr/` repo, konsep dan keputusan inti. Lihat `docs/agents/domain.md`.
