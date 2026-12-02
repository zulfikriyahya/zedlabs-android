Name: zedlabs-android
Version: %{versi_aplikasi}
Release: 1
Summary: Cadangan dan pengelolaan Android melalui USB
License: LicenseRef-ZEDLABS AND Apache-2.0 AND OFL-1.1
URL: https://github.com/zulfikriyahya/zedlabs-android
BuildArch: x86_64

%description
Panel desktop untuk pencadangan, transfer berkas, dan mirroring Samsung.
Paket menyertakan ADB, scrcpy, dan unit systemd pengguna.

%install
mkdir -p "%{buildroot}"
cp -a "%{direktori_paket}/usr" "%{buildroot}/"

%files
/usr/bin/zedlabs-android
/usr/lib/zedlabs-android
/usr/lib/systemd/user/zedlabs-android.service
/usr/lib/udev/rules.d/70-zedlabs-android.rules
/usr/share/applications/id.zedlabs.Android.desktop
/usr/share/icons/hicolor/256x256/apps/zedlabs-android.png
%license /usr/share/doc/zedlabs-android/LICENSE-scrcpy
%license /usr/share/doc/zedlabs-android/OFL-Lexend.txt
