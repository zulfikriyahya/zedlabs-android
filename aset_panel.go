package main

import (
	"embed"
	"fmt"
	"image/png"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

//go:embed font/lexend_*.ttf ikon/*.png
var asetPanel embed.FS

func temaPanel() (*material.Theme, error) {
	var koleksi []font.FontFace
	for _, bobot := range []string{"regular", "semibold", "bold"} {
		data, err := asetPanel.ReadFile("font/lexend_" + bobot + ".ttf")
		if err != nil {
			return nil, err
		}
		fonts, err := opentype.ParseCollection(data)
		if err != nil {
			return nil, fmt.Errorf("baca Lexend %s: %w", bobot, err)
		}
		koleksi = append(koleksi, fonts...)
	}
	tema := material.NewTheme()
	tema.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(koleksi))
	tema.Face = "Lexend"
	tema.Palette = material.Palette{Bg: latar, Fg: teksUtama, ContrastBg: aksen, ContrastFg: teksUtama}
	return tema, nil
}

func ikonPanel(nama string) widget.Image {
	berkas, err := asetPanel.Open("ikon/" + nama + ".png")
	if err != nil {
		panic(err)
	}
	defer berkas.Close()
	gambar, err := png.Decode(berkas)
	if err != nil {
		panic(err)
	}
	return widget.Image{Src: paint.NewImageOp(gambar), Fit: widget.Contain}
}
