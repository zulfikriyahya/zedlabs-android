from pathlib import Path

from PIL import Image, ImageDraw

folder = Path(__file__).parent
tinta = "#191a20"
putih = "#fffdf5"
ungu = "#d1c2ff"
kuning = "#ffd759"
hijau = "#a9edcd"

# Monitor dan ponsel bertumpuk dengan jejak bayangan persegi.
kanvas = Image.new("RGBA", (1024, 1024))
gambar = ImageDraw.Draw(kanvas)

def blok(batas, warna):
    gambar.rectangle(tuple(4 * sisi for sisi in batas), fill=warna)

blok((27, 29, 248, 250), tinta)
blok((9, 8, 233, 232), tinta)
blok((19, 18, 223, 222), kuning)
blok((38, 54, 173, 148), tinta)
blok((48, 64, 163, 138), ungu)
blok((93, 149, 120, 178), tinta)
blok((70, 172, 145, 184), tinta)
blok((145, 103, 206, 205), tinta)
blok((154, 112, 197, 196), hijau)
blok((168, 184, 183, 190), tinta)
gambar.polygon([(4*x, 4*y) for x, y in [(72, 79), (109, 79), (109, 89), (90, 115),
                                        (113, 115), (113, 125), (71, 125), (71, 116),
                                        (91, 89), (72, 89)]], fill=tinta)
ikon = kanvas.resize((256, 256), Image.Resampling.LANCZOS)
ikon.save(folder / "zedlabs-android.png")
ikon.save(folder / "zedlabs-android.ico", sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])

# Kisi 24 satuan menghasilkan ketebalan yang sama untuk semua ikon tindakan.
garis = {
    "status": [[(8,14),(8,20),(16,20),(16,14)], [(6,8),(6,14),(18,14),(18,8),(6,8)], [(9,8),(9,4)], [(15,8),(15,4)]],
    "cadangkan": [[(4,14),(4,20),(20,20),(20,14)], [(12,4),(12,15)], [(8,11),(12,15),(16,11)]],
    "rapikan": [[(3,19),(3,5),(10,5),(13,8),(21,8),(21,19),(3,19)], [(7,14),(17,14)]],
    "salin": [[(9,8),(20,8),(20,20),(9,20),(9,8)], [(5,16),(5,4),(16,4)]],
    "pindahkan": [[(3,8),(20,8)], [(16,4),(20,8),(16,12)], [(20,16),(3,16)], [(7,12),(3,16),(7,20)]],
    "kirim": [[(4,15),(4,20),(20,20),(20,15)], [(12,16),(12,4)], [(8,8),(12,4),(16,8)]],
    "kandidat": [[(4,5),(16,5)], [(4,10),(13,10)], [(4,15),(10,15)], [(14,16),(17,19),(22,13)]],
    "bersihkan": [[(4,7),(20,7)], [(9,7),(9,4),(15,4),(15,7)], [(6,7),(7,21),(17,21),(18,7)], [(10,11),(10,17)], [(14,11),(14,17)]],
    "layar": [[(3,4),(21,4),(21,16),(3,16),(3,4)], [(12,16),(12,21)], [(8,21),(16,21)]],
    "layar-virtual": [[(9,4),(21,4),(21,15),(17,15)], [(3,9),(16,9),(16,21),(3,21),(3,9)], [(7,15),(12,15)], [(9.5,12.5),(9.5,17.5)]],
}
for nama, jalur in garis.items():
    simbol = Image.new("RGBA", (96, 96))
    sketsa = ImageDraw.Draw(simbol)
    for lintasan in jalur:
        sketsa.line([(int(4*x), int(4*y)) for x, y in lintasan], fill=tinta, width=8, joint="curve")
    simbol.resize((72, 72), Image.Resampling.LANCZOS).save(folder / f"aksi-{nama}.png")
