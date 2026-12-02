# Pasang ZEDLABS Android

ADB dan scrcpy sudah disertakan. Aplikasi terbuka di jendela desktop dan membawa ikon grafis sendiri.

## Linux x86-64

Ekstrak paket dan jalankan `./pasang.sh` sebagai pengguna biasa dari sesi desktop dengan systemd pengguna. Jika ditawari pemasangan aturan USB Samsung, setujui bila laptop belum memberi akses ADB. Tahap tersebut dapat meminta kata sandi administrator. Buka **ZEDLABS Android** dari menu aplikasi.

## Windows x86-64

Jalankan installer .exe. Buka **ZEDLABS Android** dari menu Mulai. Pemantau berjalan saat masuk ke akun Windows. Jika ADB tidak mendeteksi ponsel, pasang pengandar USB resmi Samsung. Pengandar perangkat dikelola Windows secara terpisah dari aplikasi.

## Penggunaan

Hubungkan Samsung lewat kabel yang mendukung transfer data. Buka kunci ponsel dan setujui permintaan izin debugging USB di ponsel. Aplikasi mendeteksi satu perangkat USB secara otomatis. Tetapkan variabel lingkungan `ZEDLABS_ANDROID_SERI` jika perlu memilih perangkat tertentu.

Cadangan dibuat di `Cadangan Android` dalam folder pengguna. Jalur di bawah subfolder `berkas` mengikuti penyimpanan bersama Android, termasuk nama tersembunyi yang dapat dibaca. Berkas dengan isi dan jalur yang sama dilewati. Transfer manual melaporkan konflik isi tanpa menimpa. Dalam mode pindahkan, periksa daftar berkas sebelum menyetujui penghapusan sumber. Android dapat membatasi akses ke sebagian lokasi aplikasi.

Tombol **Tampilkan layar ponsel** memadamkan layar fisik. **Buka layar virtual** membuka aplikasi Android pada layar terpisah. Sebagian aplikasi Android membatasi layar virtual.
