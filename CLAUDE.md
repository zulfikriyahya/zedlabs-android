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
