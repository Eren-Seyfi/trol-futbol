# Takım özelliği

Oyuncu kendi takımını kurar: adını yazar, logosunu, bayrağını ve formasını çizer,
oyuncu alıp satar, üç kadro hazırlar, tribünü süsler. Bilgisayara karşı maçlar
bu takımla oynanır ve para kazandırır.

## Kararlar

- `sim/ratings.go`: oyuncu özellikleri 0-99, 75 nötrdür (eski oyun dengesi). Her
  kartta bir de özel yetenek (`Trait`) vardır. Dizilişler `sim/shape.go`.
- `team/`: Ebitengine'den bağımsız takım verisi: kart havuzu, kadro, para, çizim, tribün eşyası.
  Oyuncuların hepsi uydurmadır.
- Kayıt: `takim.json`, ayar dosyasının yanında.
- Takım yalnızca tek kişilik maçta özellikleriyle oynar. İki kişilik maçta adı ve
  renkleri görünür ama özellikler eşittir.
- Rakip, renkleri seninkine en uzak uydurma takımlardan seçilir; gücü zorluktan gelir.
- Para: galibiyet 120, beraberlik 60, yenilgi 30; zorluk, gol ve maç süresi etkiler.
- Saha %88 küçültülür, çevresine tribün çizilir. Taraftarlar önceden çizilmiş resimlerdir.
- Tezahürat: alkış, davul ve düdük kodla üretilir; söz tribünde yazı olarak çıkar.
- Yeni ekranların hepsi fare, dokunmatik, klavye ve kolla gezilir; çizmek için fare ya da parmak gerekir.

## İlerleme

- [x] 1. İkonlar projeye kopyalandı, küçük SVG çizici (`game/svg.go`)
- [x] 2. sim: özellikler, yetenekler, dizilişler + test
- [x] 3. team paketi + test
- [x] 4. Takımım ekranı, isim klavyesi, kayıt
- [x] 5. Çizim ekranı (logo, bayrak, forma)
- [x] 6. Kadro ve transfer ekranları
- [x] 7. Maçta takım renkleri, adı, logosu, kart görünümleri, para
- [x] 8. Tribün, taraftar eşyaları, tezahürat sesleri
- [x] 9. Masaüstü ekran görüntüleri, Android denemesi, README
