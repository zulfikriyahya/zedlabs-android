# Pasang ZEDLABS Android

ADB dan scrcpy sudah disertakan. Aplikasi terbuka di jendela desktop dan membawa ikon grafis sendiri.

## Debian 13 amd64

Ikuti [cara pemasangan ZEDLABS Android](https://repos.zedlabs.id/zedlabs-android/) untuk memasang lewat repositori APT atau mengunduh paket .deb.

## Distribusi berbasis RPM x86-64

Unduh paket RPM dari [halaman aplikasi](https://repos.zedlabs.id/zedlabs-android/) dan pasang dengan `sudo dnf install ./zedlabs-android-0.5.6-1.x86_64.rpm`. Paket memerlukan glibc 2.35 atau lebih baru.

## Linux x86-64 dari arsip

Ekstrak paket dan jalankan `./pasang.sh` sebagai pengguna biasa dari sesi desktop dengan systemd pengguna. Jika ditawari pemasangan aturan USB Android, setujui bila laptop belum memberi akses ADB. Tahap tersebut dapat meminta kata sandi administrator. Buka **ZEDLABS Android** dari menu aplikasi.

## Windows x86, x64, dan ARM64

Pilih installer sesuai jenis sistem Windows, lalu jalankan berkas .exe. Buka **ZEDLABS Android** dari menu Mulai. Pemantau berjalan saat masuk ke akun Windows. Jika ADB tidak mendeteksi ponsel, pasang pengandar USB dari produsen perangkat. Pengandar perangkat dikelola Windows secara terpisah dari aplikasi.

## Penggunaan

Hubungkan perangkat Android lewat kabel yang mendukung transfer data. Buka kunci ponsel dan setujui permintaan izin debugging USB di ponsel. Aplikasi mendeteksi satu perangkat USB secara otomatis. Tetapkan variabel lingkungan `ZEDLABS_ANDROID_SERI` jika perlu memilih perangkat tertentu.

Cadangan dibuat di `Cadangan Android` dalam folder pengguna. Jalur di bawah subfolder `berkas` mengikuti penyimpanan bersama Android, termasuk nama tersembunyi yang dapat dibaca. Berkas dengan isi dan jalur yang sama dilewati. Transfer manual melaporkan konflik isi tanpa menimpa. Dalam mode pindahkan, periksa daftar berkas sebelum menyetujui penghapusan sumber. Android dapat membatasi akses ke sebagian lokasi aplikasi.

Tombol **Tampilkan layar ponsel** memadamkan layar fisik. **Buka layar virtual** membuka aplikasi Android pada layar terpisah. Sebagian aplikasi Android membatasi layar virtual.
