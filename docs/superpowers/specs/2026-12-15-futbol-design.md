# 2D Futbol: Tasarım

**Amaç:** Go + Ebitengine ile, bilgisayara karşı oynanan kuş bakışı bir 2D futbol oyunu.

## Yaklaşımlar
- **Kuş bakışı (seçildi):** pas, şut, takım oyunu. Futbola daha yakın; yapay zekâ gerektirir.
- **Yandan görünüm:** 1'e 1, zıplama ve kafa vuruşu. Daha basit, ama pas ve taktik yok.

## Oyun
- 5'e 5 (kaleciler dahil), insan bilgisayara karşı; 2 devre x 90 saniye.
- Topa en yakın oyuncu yönetilir ve işaretlenir.
- WASD/oklar hareket; Shift depar (enerji harcar).
- Top bizdeyken: Space basılı tutulup bırakılınca şut, E pas.
- Top rakipteyken: Space top kapma, E oyuncu değiştirme.
- Top ayağa yapışmaz, önde sürülür; sürtünmeyle yavaşlar, duvar ve direkten seker. Taç/korner yok.
- Yapay zekâ: bir oyuncu basar, diğerleri yerini korur; kaleci açıyı kapatır; topu taşıyan şut/pas/sürme arasında seçer.
- Ekranlar: menü (kolay/orta/zor), maç (skor, süre), gol kutlaması, devre arası, duraklatma, maç sonu.
- Tüm görseller kodla çizilir; dış dosya yok.

## Kapsam dışı (ilk sürüm)
Ofsayt, faul, online.

## İki kişilik mod (sonradan eklendi)
Aynı klavyede karşılıklı: 1. oyuncu kırmızı (WASD, Space, E, Sol Shift), 2. oyuncu mavi (Oklar, Enter, Backspace, Sağ Shift). İki takım eşit beceridedir; kaleciler ve takım arkadaşları bilgisayardadır.

## Ses (sonradan eklendi)
Vuruş, düdük ve menü sesleri kodla üretilir. Tribün sesleri (gol, yenen gol, uğultu) programa gömülü, kamu malı gerçek kayıtlardır (sound/assets/KAYNAK.md); gol kaydının altına kodla üretilen bir "GOOOL!" hafifçe karıştırılır (`gooolLevel`). `sim` yalnızca olay bildirir (vuruş, direk, gol, düdük...), `audio.go` çalar. Tribün uğultusu top kaleye yaklaştıkça artar. N tuşu sesi kapatır.

## Yapı kararları
- Oyun kuralları Ebitengine'e bağımlı olmayan ayrı bir pakette; pencere açmadan test edilir.
- Yapay zekânın şut/pas/sürme kararı, kullanıcının yazabileceği 5-10 satırlık tek bir fonksiyonda durur.

## Oyun kolu (sonradan eklendi)
Standart düzenli kollar klavyeyle birlikte çalışır. İki kişilik maçta tek kol 2. oyuncuya, iki kol sırayla verilir. Maçta kol koparsa oyun duraklar; geri takılınca aynı oyuncuya döner.
