package main

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>
#include <X11/Xatom.h>
#include <unistd.h>
#include <string.h>
#include <stdlib.h>

static void pasang_ikon(Display *d, Window w, unsigned long *piksel, int jumlah) {
	Atom properti = XInternAtom(d, "_NET_WM_ICON", False);
	XChangeProperty(d, w, properti, XA_CARDINAL, 32, PropModeReplace,
		(const unsigned char *)piksel, jumlah);
	const char identitas[] = "id.zedlabs.Android";
	Atom utf8 = XInternAtom(d, "UTF8_STRING", False);
	Atom gtk_id = XInternAtom(d, "_GTK_APPLICATION_ID", False);
	XChangeProperty(d, w, gtk_id, utf8, 8, PropModeReplace,
		(const unsigned char *)identitas, sizeof(identitas) - 1);
	unsigned long pid = getpid();
	Atom wm_pid = XInternAtom(d, "_NET_WM_PID", False);
	XChangeProperty(d, w, wm_pid, XA_CARDINAL, 32, PropModeReplace,
		(const unsigned char *)&pid, 1);
	const char *startup = getenv("DESKTOP_STARTUP_ID");
	if (startup && startup[0]) {
		Atom startup_id = XInternAtom(d, "_NET_STARTUP_ID", False);
		XChangeProperty(d, w, startup_id, utf8, 8, PropModeReplace,
			(const unsigned char *)startup, strlen(startup));
	}
	XFlush(d);
}
*/
import "C"

import (
	"image"
	"image/png"

	"gioui.org/app"
	"golang.org/x/image/draw"
)

func aturIkonJendela(peristiwa app.ViewEvent) {
	x11, benar := peristiwa.(app.X11ViewEvent)
	if !benar || !x11.Valid() {
		return
	}
	berkas, err := asetPanel.Open("ikon/zedlabs-android.png")
	if err != nil {
		return
	}
	defer berkas.Close()
	gambar, err := png.Decode(berkas)
	if err != nil {
		return
	}
	var data []C.ulong
	for _, ukuran := range []int{64, 128} {
		batas := image.Rect(0, 0, ukuran, ukuran)
		ikon := image.NewNRGBA(batas)
		draw.CatmullRom.Scale(ikon, batas, gambar, gambar.Bounds(), draw.Src, nil)
		data = append(data, C.ulong(ukuran), C.ulong(ukuran))
		for i := 0; i < len(ikon.Pix); i += 4 {
			p := ikon.Pix[i : i+4]
			data = append(data, C.ulong(uint32(p[3])<<24|uint32(p[0])<<16|uint32(p[1])<<8|uint32(p[2])))
		}
	}
	C.pasang_ikon((*C.Display)(x11.Display), C.Window(x11.Window), &data[0], C.int(len(data)))
}
