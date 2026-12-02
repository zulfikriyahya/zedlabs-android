.PHONY: pasang dev cek build uji
pasang: build
	install -Dm755 bin/zedlabs-android "$(HOME)/.local/bin/zedlabs-android"
	install -Dm644 zedlabs-android.service "$(HOME)/.config/systemd/user/zedlabs-android.service"
	install -d -m755 "$(HOME)/.local/share/applications"
	sed 's|^Exec=.*|Exec="$(HOME)/.local/bin/zedlabs-android" panel|' zedlabs-android.desktop > "$(HOME)/.local/share/applications/id.zedlabs.Android.desktop"
	install -Dm644 ikon/zedlabs-android.png "$(HOME)/.local/share/icons/hicolor/256x256/apps/zedlabs-android.png"
	install -Dm644 font/OFL-Lexend.txt "$(HOME)/.local/share/zedlabs-android/OFL-Lexend.txt"
	systemctl --user daemon-reload
	systemctl --user enable --now zedlabs-android.service
dev: build
	./bin/zedlabs-android panel
cek:
	go vet -buildvcs=false -tags novulkan ./...
build:
	go build -buildvcs=false -tags novulkan -trimpath -ldflags="-X gioui.org/app.ID=id.zedlabs.Android" -o bin/zedlabs-android .
uji:
	go test -buildvcs=false -tags novulkan ./...

VERSI_RILIS := 0.5.6

.PHONY: halaman-apt publikasi-apt
halaman-apt:
	install -d dist/halaman-apt
	install -m644 publikasi/index.html publikasi/gaya.css publikasi/salin.js dist/halaman-apt/
	install -m644 ikon/zedlabs-android.png dist/halaman-apt/ikon.png
	install -m644 font/lexend_regular.ttf dist/halaman-apt/lexend.ttf
	install -m644 font/OFL-Lexend.txt dist/halaman-apt/
	tar -czf dist/halaman-apt.tar.gz -C dist/halaman-apt .

publikasi-apt: halaman-apt
	cd dist/$(VERSI_RILIS) && sha256sum zedlabs-android-amd64-$(VERSI_RILIS).deb >SHA256SUMS-APT.txt
	tar -cf - -C dist/$(VERSI_RILIS) zedlabs-android-amd64-$(VERSI_RILIS).deb SHA256SUMS-APT.txt -C .. halaman-apt.tar.gz | ssh -o BatchMode=yes server "$$(cat publikasi/deploy.sh)"
