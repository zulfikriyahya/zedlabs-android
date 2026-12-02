# Keamanan

Aplikasi memerlukan otorisasi ADB pada layar perangkat dan memeriksa nomor seri serta transport USB. Cadangan disimpan lokal dengan izin akses pengguna. Panel desktop berkomunikasi dengan proses aplikasi secara lokal melalui pipa proses.

Tombol Hapus kandidat langsung menghapus berkas reguler di cache aplikasi, folder thumbnail, dan folder sampah pada penyimpanan bersama. Pemindahan berkas tetap menggunakan verifikasi SHA-256 dan persetujuan. Pemulihan memerlukan persetujuan dan memverifikasi isi sebelum mengganti berkas tujuan. Pemeriksaan jalur lokal menggunakan `os.Root`.

ADB memberikan akses pengembangan yang luas kepada komputer yang dipercaya. Cabut otorisasi USB di Opsi pengembang Android jika komputer berhenti digunakan untuk tugas ini.
