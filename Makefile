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
