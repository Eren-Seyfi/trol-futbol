# Online, platform komutları, menü boyutu, doğal tribün

## Kararlar

- Maçı sunucu oynatır (`online.Server`, saniyede 60 adım). Oyuncular yalnızca tuşlarını
  yollar, her adımda maçın tam durumunu alır. Odayı kuran da kendi sunucusuna istemci olarak bağlanır,
  böylece yerel ağ ve uzak sunucu aynı koddur.
- Taşıma WebSocket'tir (`github.com/coder/websocket`): tarayıcıda da çalışan tek yol.
- Yerel ağda odalar UDP ile aranır: yayın ve ağdaki her adrese tek tek soru. Yalnızca yerel adreslere cevap verilir.
  Sunucu birkaç adresten cevap verirse ilk görülen adres, cevap verdiği sürece korunur.
- Online maçta takımların görünüşü paylaşılır, özellikleri eşittir. Duraklatma yoktur.
- Android 11'den beri Go ağ adreslerini okuyamaz; Java tarafı okuyup `mobile.SetAddrs` ile verir.
- `make build|run|test` platform adlarını argüman gibi alır (Makefile'da `WORDS`, `ASKED`).
- Web sürümü gzip'li indirilir, sayfa kendisi açar; her dosya sunucusunda çalışır.
- Daire, çizgi ve halkalar hazır resimlerden çizilir (`game/canvas.go`), saha ve basamaklar
  `layer` içinde saklanır. Her karede `vector` kullanmak tarayıcıda 40, Android emülatöründe 14 kareye düşürüyordu.

## İlerleme

- [x] 1. sim: durumun paketlenmesi; online paketi + test
- [x] 2. Online, adres ve oda ekranları
- [x] 3. Menü düğme boyutu ayarı, dokunmatikte iki sütun
- [x] 4. Tribün: kişiye özel hareket, davul ve trampet, rakip tezahüratı
- [x] 5. `cmd/sunucu`, web sayfası, Android izinleri, Makefile, README
- [x] 6. İki tarayıcı, emülatör ile tarayıcı arasında maç
- [ ] 7. iOS derlemesi macOS'ta denenmedi; gerçek iki telefonla denenmedi
