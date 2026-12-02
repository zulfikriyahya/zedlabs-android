# ZEDLABS Android

Aplikasi desktop Go untuk mencadangkan, memindahkan, dan memulihkan berkas Android melalui USB di Linux dan Windows. Aplikasi menggunakan ADB untuk transfer dan scrcpy untuk mirroring serta layar virtual.

Cadangan menyimpan struktur direktori Android dan memeriksa isi dengan SHA-256. Panel menampilkan kemajuan transfer, kandidat pembersihan, dan status pencadangan otomatis.

## Pengembangan

Gunakan Go 1.24 atau lebih baru. Untuk build Linux, pasang pustaka pengembangan X11, X11-XCB, XKB, Wayland, EGL, dan Xcursor yang diperlukan Gio. Jalankan `make cek uji build`. Pembuatan installer memerlukan NSIS dan arsip scrcpy resmi versi yang dicantumkan di `kemas.sh`.

Lihat [panduan pemasangan](PASANG.md), [riwayat perubahan](CHANGELOG.md), dan [batas keamanan](SECURITY.md).
