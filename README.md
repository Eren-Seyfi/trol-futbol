# Futbol

Go ve [Ebitengine](https://ebitengine.org) ile yazılmış, bilgisayara karşı, aynı klavyede iki kişi ya da ağ üzerinden oynanan kuş bakışı 2D futbol oyunu.
Windows, Linux, Android, iOS ve tarayıcıda çalışır.

    make run          # oyna
    make test         # bütün testler

Telefon, tarayıcı ve öbür platformlar için: [Derleme, çalıştırma, test](#derleme-çalıştırma-test).

| Tuş | Top sendeyken | Top rakipteyken |
|---|---|---|
| WASD / Oklar | Hareket | Hareket |
| Space | Şut (basılı tut: daha sert) | Top kap |
| E | Pas | Oyuncu değiştir |
| Shift | Depar | Depar |
| Q (yalnızca trol modunda) | Çalım | Tekme |
| R ya da kulübeye basmak | - | Yedek sok |

Menüde "İki Kişilik" seçilince:

| | 1. oyuncu (kırmızı) | 2. oyuncu (mavi) |
|---|---|---|
| Hareket | WASD | Oklar |
| Şut / Top kap | Space | Enter |
| Pas / Oyuncu değiştir | E | Backspace |
| Depar | Sol Shift | Sağ Shift |
| Çalım / Tekme (trol modu) | Q | Sağ Ctrl veya Delete |
| Yedek sok | R | End veya Insert |

Oyun kolu (takınca kendiliğinden çalışır, klavyeyle birlikte kullanılabilir):

| Kol (Xbox / PlayStation) | İşlev |
|---|---|
| Sol çubuk veya yön tuşları | Hareket |
| B veya X / Daire veya Kare | Şut, top kap |
| A / Çarpı | Pas, oyuncu değiştir |
| RT veya RB / R2 veya R1 | Depar |
| Y / Üçgen (trol modunda) | Çalım, tekme |
| LB / L1 | Yedek sok |
| Start | Duraklat |

İki kişilik maçta tek kol varsa 2. oyuncunundur; iki kol varsa sırayla dağıtılır.

## Maç ayarları

"Maç Yap" ya da "İki Kişilik" seçilince, online'da da "Oda kur" deyince maç ayarları açılır:

| Ayar | Seçenekler |
|---|---|
| Rakip | rastgele ya da listeden bir takım (online'da yoktur, rakip odaya girendir) |
| Zorluk | Kolay, Orta, Zor (yalnızca bilgisayara karşı) |
| Oyuncu sayısı | 2'ye 2'den 7'ye 7'ye (kaleci dahil) |
| Devre sayısı | 1-5 |
| Devre süresi | 30 sn, 1, 1,5, 2, 3, 5, 10 dk |
| Gol sınırı | yok ya da 1, 2, 3, 5, 7, 10 gol: ilk ulaşan kazanır |
| Olay arası | 1-60 sn (yalnızca trol modunda): sahadaki eşya ya da misafir gidince yenisine kadar bekleme |

"Varsayılan" 5'e 5, 2 x 1,5 dakikadır. "Bu ayarı kaydet" ile altı ayar saklanır; sonra
soldaki listeden seçilir. Son kullanılan ayar hatırlanır, bu yüzden Enter'a iki kez basmak aynı
maçı yeniden başlatır; seçilen rakip ve zorluk da hatırlanır. Online maçta odayı kuranın ayarları geçerlidir ve oda listesinde görünür.

Maç başlarken hakem ve takımlar tribünün ortasındaki tünelden çıkıp yerlerine geçer. Şut ya da pasa
basınca atlanır; iki kişilik ve online maçta iki oyuncunun da basması gerekir.

Altı ve yedi kişilik maçta kadronda olmayan en iyi oyuncuların da oynar; yetmezse altyapıdan
oyuncu gelir. Kazanılan para oynanan süreye göre değişir.

## Rakipler

Maç ayarlarındaki "Rakip" satırı takım listesini açar. Bir takıma basınca seçilir ve kadrosu
görünür, bir daha basınca maç ayarlarına dönülür. "Rastgele" her maçta formanla karışmayan başka bir takım getirir.

- **Kulüpler (12):** Galatasaray, Fenerbahçe, Beşiktaş, Trabzonspor, Real Madrid, Barcelona,
  Man. City, Liverpool, Arsenal, Bayern Münih, Paris SG, Inter (Eylül 2026 kadroları)
- **Milli takımlar (12):** Türkiye, Arjantin, Brezilya, Fransa, İspanya, İngiltere, Portekiz,
  Almanya, Hollanda, Fas, Japonya, Senegal (2026 Dünya Kupası kadroları)
- **Kurmaca (8):** uydurma takımlar; güçlerini yalnızca zorluk belirler

Her gerçek takımda ilk beş ve iki yedek vardır; yedekler altı ve yedi kişilik maçta oynar. Topu
alanın ve golü atanın adı ekranda yazar. Güç puanları ve oyuncuların görünüşü tahminidir.
Maçın zorluğunu önce seviye, sonra rakibin gücü belirler. Rakip seninle aynı renkteyse yedek
formasını giyer. İki kişilik maçta seçilen takım 2. oyuncunundur ama güçler eşittir.

Kadrolar `team/rivals.go` dosyasındaki tablodadır; transfer olunca oradan değiştirilir. Gerçek
armalar kullanılmaz, amblemler takım renklerinden çizilir. Oyunu yayınlayacak ya da satacaksan
gerçek takım ve oyuncu adları için izin gerekebilir.

## Lig

Menüdeki "Lig" ekranında takımın 12 gerçek kulüp ve bir kurmaca takımla aynı ligde oynar. Sezon
13 haftadır, herkes birbiriyle bir kez karşılaşır. Ekranda üç sekme vardır:

- **Puan Tablosu:** galibiyet 3, beraberlik 1 puan; eşitlikte averaja, sonra atılan gole bakılır. Son beş maç renkli noktalarla görünür (yeşil galibiyet, gri beraberlik, kırmızı yenilgi).
- **Skorlar:** her haftanın sonuçları, golcüler ve dakikaları; oynanmamış haftalarda fikstür.
- **Gol Krallığı:** en çok gol atan 14 oyuncu.

"Maça çık" o haftanın rakibiyle maç ayarlarını açar. Maçın bitince haftanın öteki maçları
takımların gücüne göre oynatılır. Duraklatıp maçtan çıkarsan 3-0 hükmen yenilirsin: hafta
kapanır, maç para getirmez, taraftar kaybedersin. Bilgisayarda maç sürerken pencereyi kapatmak da yenilgidir
(oyun önce sorar; lig dışı maçlarda da sorar ama cezası yoktur).
Telefonda oyun, tarayıcıda sekme kapanırsa maç sayılmaz, hafta seni bekler. Sezon sonunda
sıralamana göre 1000, 600, 400, 250 ya da 100 para gelir ve yeni sezona geçilir. Lig takımınla
birlikte kaydedilir; test modunun ligi ayrıdır.

Her maçın sonunda, lig dışında da, golcüler ve dakikaları skorun iki yanında yazar. Dakikalar maçın
uzunluğu ne olursa olsun 90 üzerindendir.

## Yedekler

Her takımın kulübesinde üç yedek vardır; sahanın altında görünürler. R'ye ya da kulübene basınca
önce sakat oyuncun, sakat yoksa yönettiğin oyuncu çıkar ve sıradaki yedek dinç girer. Top ayağındayken
değişiklik olmaz, çıkan oyuncu geri dönemez. Kadronda yeterince oyuncu yoksa kulübe altyapıdan dolar.

## Trol modu

Maç ayarlarının sağ üstündeki "Trol modu" düğmesiyle açılır; kurallarla birlikte kaydedilir ve
online odalarda da çalışır. Yalnızca eğlence içindir.

- **Taraftarlar:** Takımlarının durumuna göre sevinir ya da sinirlenir, bunu emojilerle gösterir.
- **Atılan eşyalar:** Domatesten örse 40 çeşit. Düşeceği yerde bir halka belirir; çekilmeyen oyuncu
  yere serilir. Her eşyanın etkisi farklıdır: terlik ve tava uzun bayıltır, kaktüs ve bovling topu
  sakatlar, su balonu ile kokmuş çorap geniş alanı etkiler; muz, sabun, tereyağı, kaykay ve misket
  yerde kalır, üstüne basan kayar.
- **Neler olsun:** Mod açıkken yanında çıkan "Neler olsun" düğmesi 44 seçeneği açar: köpek, dalan
  taraftarlar, tekme ve çalım, kedi ve 40 eşya. Maçta yalnızca açık bıraktıkların olur. Bir seçeneğin
  üstünde durunca (telefonda basılı tutunca) açılan pencere onu küçük bir sahnede oynatır ve anlatır.
  "Hepsi", "Hiçbiri" ve "Rastgele 10 eşya" kısayolları vardır. Seçim hatırlanır, kaydedilen maç
  ayarında saklanır ve online odada kuranın seçimi geçerlidir.
- **Sakatlık:** Yere düşen oyuncu bazen sakatlanır ve 14 saniye yavaş koşar; başında artı işareti olur.
- **Sıra:** Sahada aynı anda yalnızca bir eşya ya da bir davetsiz misafir (köpek, kedi, taraftar)
  olur. O gidince maç ayarlarındaki "Olay arası" kadar beklenir (varsayılan 4 sn), sonra yenisi gelir.
- **Kimin misafiri:** Köpek, kedi ve taraftar iki tribünden de eşit sayıda çıkar ve kendi takımına
  yardım eder. Altındaki halka ve etiket takımının rengini ve adını gösterir, girişi de yazıyla duyurulur.
- **Dalan taraftar:** Topu rakip kaleye vurur, çarptığı rakibi devirir; görevli kovalayıp çıkarır.
- **Hileler:** Top sendeyken çalım atarsın ama bazen kendin takılıp düşersin. Top sende değilken
  yakındaki rakibe tekme atarsın. Bilgisayar da aynısını yapar.
- **Hakem:** Gördüğü alan sahada açık renkle çizilir; oyuncun içindeyken alan sarıya döner ve hakemin
  üstünde göz belirir. O sırada yapılan çalım ya da tutan tekme sarı karttır, rakibi sakatlayan tekme
  doğrudan kırmızıdır; top rakibe geçer. Hakem arada telefonuna dalar, kafasına eşya gelirse bayılır:
  o zaman hiçbir şey görmez.
- **Kartlar:** İkinci sarı kırmızıdır. Atılan oyuncunun yerine birkaç saniye sonra yedek girer; yedek
  kalmadıysa takım eksik oynar.
- **Köpek:** Topu kapar, rakip kaleye götürüp kendi takımına gol atar; gol sayılır. Önüne kayarak dalıp topu kurtarabilirsin.
- **Kedi:** Yanından geçen rakip durup onu sever, topu kaybeder. Boştaki topa da pati atar.

## Online

Menüdeki "Online" ekranında iki seçenek vardır:

- **Yerel ağ:** Biri "Oda kur" der, aynı Wi-Fi'daki herkes odayı listede görür ve "Katıl" ile girer.
  Sunucu gerekmez, odayı kuranın cihazı maçı oynatır. Oda listede çıkmazsa "Adresle bağlan"
  ile odayı kuranın ekranında yazan adresi gir.
- **Sunucu:** Farklı yerlerdeki oyuncular aynı sunucuya bağlanıp oda kurar. "Sunucu adresi" ile
  adres yazılır, örneğin `192.168.1.5` ya da `oyun.ornek.com`.

İkiniz de "Hazırım" deyince maç başlar. Takımların adı, forması, logosu ve taraftarı
görünür ama güçleri eşittir. Online maç duraklatılamaz; sonunda rövanş oynanabilir.

Kendi sunucunu açmak için:

    make run sunucu                        # yalnızca odalar
    make run web                           # odalar ve oyunun tarayıcı sürümü
    make run sunucu ARGS="-port 9000"      # başka kapı

Sunucu çalışırken yazdığı adresler oyundaki "Sunucu adresi"ne girilir. `make run web` ile
açılan sayfaya aynı ağdaki telefonlar da tarayıcıdan girip kurulumsuz oynayabilir.

- **Güvenlik duvarı:** oda kuran ya da sunucu açan bilgisayarda TCP 7777 ve UDP 7778-7780
  açık olmalıdır. 7777 doluysa oda boş bir kapıda açılır ve ekranda o yazar.
- **Tarayıcı sürümü** yerel ağda oda arayamaz ya da kuramaz, hep "Sunucu" üzerinden oynar.
- **https sayfasından** yalnızca https sunucuya bağlanılır (adresi `https://...` diye yaz).
  İnternete açarken sunucunun önüne Caddy ya da nginx gibi https veren bir vekil koy.
- **Misafir ağları** cihazların birbirini görmesini çoğunlukla engeller; o zaman "Sunucu" kullan.

## Takımım

Menüdeki "Takımım" ekranında kendi takımını kurarsın:

- **Logo, bayrak, forma:** kare kare çizilir (kalem, silgi, doldur, ayna, geri al, hazır çizimler). Çizmek için fare ya da parmak gerekir.
- **Transfer:** 39 uydurma futbolcu. Her kartta hız, şut, pas, defans, dayanıklılık, kalecilik ve çoğunda özel bir yetenek vardır; hepsi maçı etkiler.
- **Kadro:** üç ayrı kadro ve dört diziliş. Seçili kadro maça çıkar. Mevkisi dışında oynayan güç kaybeder.
- **Taraftarlar:** atkı, bayrak, şapka, düdük, davul, yüz boyası, peruk, megafon, trampet. Tezahüratı gerçek insan sesi söyler; davulcular, trampetçiler ve düdük ona katılır. Tribünde kadın, erkek ve çocuk, farklı ten ve saçlarda otuz ayrı taraftar vardır. Her taraftar kendi zamanında hareket eder; rakip tribün de tezahürat yapar.

Bilgisayara karşı biten her maç para ve taraftar getirir (yenilgi taraftar götürür).
İki kişilik maçta takımının adı ve renkleri görünür ama oyuncu özellikleri eşittir.
Takım, ayarların yanındaki `takim.json` dosyasına kaydedilir.

## Test modu

Her şeyi denemek için: Ayarlar > Test > "Test modu: Açık" (telefonda ve tarayıcıda da) ya da

    make run ARGS=-test

Para ve enerji bitmez, bütün oyuncular ve tribün eşyaları açıktır, tribün doludur.
Test modunun kendi takımı vardır (`takim-test.json`); gerçek takımın, paran ve kadroların
değişmez, modu kapatınca bıraktığın gibi geri gelir. Mod, ayarlardan kapatılana dek açık
kalır. Online maçta takımlar yine eşittir.

Maç sırasında alttaki düğmelerle ya da rakam tuşlarıyla kullanılan araçlar (online maçta yoktur):

| Tuş | Araç | Ne yapar |
|---|---|---|
| 1 | Gol at | topu rakip kaleye gönderir |
| 2 | Gol ye | topu kendi kalene gönderir |
| 3 | Topu al | topu yönettiğin oyuncunun ayağına getirir |
| 4 | Rakip dur | rakip takımı dondurur, tekrar basınca bırakır |
| 5 | Saat dur | maç saatini durdurur, tekrar basınca sürdürür |
| 6 | Devre bitir | devreyi, son devredeyse maçı bitirir |

## Ekranlar

Menüdeki "Ses Testi" ekranında bütün sesler tek tek ya da sırayla dinlenebilir.

"Ayarlar" ekranında ses düzeyleri (ana, tribün, efektler), oynanış
(oyun hızı, oyuncu değişimi), dokunmatik (boyut, belirginlik, çubuğun tarafı) ve menü
(düğme boyutu, %60-130) ayarlanır. Dokunmatik ekranda menü düğmeleri kendiliğinden büyük çıkar. "Düğmeleri yerleştir" ile çubuk ve düğmeler sürüklenerek taşınır.
Ayarlar duraklatma ekranından da açılır. Seçimler kaydedilir: Linux'ta `~/.config/futbol/ayarlar.json`.

Menüdeki, duraklatma ve maç sonu ekranlarındaki düğmeler fareyle de tıklanabilir.

Esc duraklatır, F11 tam ekran yapar, N sesi açıp kapatır.

## Klasörler

- `sim/`: kurallar, fizik, yapay zekâ (Ebitengine'den bağımsız)
- `team/`: oyuncu kartları, rakip takımlar, kadro, lig, para, çizim ve tribün eşyaları (Ebitengine'den bağımsız)
- `online/`: sunucu, istemci ve yerel ağda oda arama (Ebitengine'den bağımsız)
- `sound/`: sesler: tribün ve tezahürat gerçek kayıt ([kaynaklar](sound/assets/KAYNAK.md)), golün altındaki hafif "GOOOL!" ve diğerleri kodla üretilir
- `game/`: girdi, oyun kolu, fare, ekranlar, çizim, ses çalma
- ikonlar [Lucide](https://lucide.dev) setindendir ([lisans](game/LISANS-lucide.txt)); `game/svg.go` dosyaları ekranın piksel boyutunda çizer
- `main.go`: masaüstü ve tarayıcı girişi; `cmd/sunucu`: ekransız sunucu
- `mobile/`, `android/`, `ios/`: telefon girişi; `web/`: tarayıcı sayfası

## Derleme, çalıştırma, test

    make build|run|test [platform...]

Platformlar `windows`, `linux`, `android`, `ios`, `web` ve `sunucu`. Birden fazlası
yazılabilir, araya virgül de konabilir. Hiçbiri yazılmazsa bu bilgisayar anlaşılır.

    make build                                    # bu bilgisayar için derle
    make build windows, linux, android, ios, web  # hepsini derle
    make run android                              # telefona kur ve aç
    make test windows web                         # iki platformu test et

Çıktılar `dist/` klasörüne gider. Program adı `go.mod`'daki modül adından gelir.

| Platform | `make build` çıktısı | `make run` | `make test` |
|---|---|---|---|
| `windows` | `dist/windows/futbol.exe` | açar (Linux'ta wine ile) | denetim, wine'da testler |
| `linux` | `dist/linux/futbol` | açar | denetim, bütün testler |
| `android` | `dist/android/futbol.apk` | cihaza kurar, açar | testler cihazda, açılış denemesi |
| `ios` | `dist/ios/Futbol.xcframework`, `Futbol.app` | simülatörde açar | denetim, simülatörde açılış |
| `web` | `dist/web/` | sunucuyu başlatır, tarayıcıda açar | denetim, Node.js'te testler |
| `sunucu` | `dist/sunucu/sunucu` | başlatır | ağ testleri |

| Platform | Gereken |
|---|---|
| hepsi | Go ve make |
| `windows` | Windows dışında çalıştırmak ve test etmek için wine |
| `android` | Java, Android SDK ve NDK; çalıştırmak için USB hata ayıklaması açık telefon ya da açık emülatör |
| `ios` | macOS ve Xcode. Başka sistemde tek başına hata verir, öbür platformlarla birlikte istenirse atlanır |
| `web` | test için Node.js |

**Android.** Birden fazla cihaz bağlıysa `make run android ANDROID_SERIAL=emulator-5554`.
APK deneme anahtarıyla imzalanır. Yayınlamadan önce Makefile'daki `APP_ID`'yi seç ve kendi
anahtarını ver: `make build android KEYSTORE=... KEYSTORE_PASS=...`

**iOS.** `Futbol.app` simülatör içindir. Gerçek telefonda Apple imzası gerekir: Xcode'da boş bir
iOS projesi aç, `Futbol.xcframework`'ü ve `ios/main.m`'yi ekle, `ios/Info.plist`'teki yerel ağ
iznini kopyala ([Ebitengine belgesi](https://ebitengine.org/en/documents/mobile.html)).

**Web.** `dist/web/` herhangi bir dosya sunucusuna konabilir (itch.io gibi). Dosya olarak çift
tıklayınca açılmaz, bir sunucudan gelmesi gerekir; `make run web` bunu yapar.

Öbür komutlar: `make ekran` bütün ekranların bilgisayar ve telefon görüntüsünü
`dist/ekran/` klasörüne yazar (kayıtlı takımına dokunmaz), `make paket` Windows ve Linux sürümlerini paketler, `make clean` `dist/` klasörünü siler.

## Dokunmatik

Telefonda solda parmağını sürüklemek oyuncuyu koşturur, sağdaki düğmeler şut, pas
ve depar içindir. Geri hareketi maçı duraklatır. İki kişilik maçta dokunmatik
1. oyuncunundur, 2. oyuncuya oyun kolu gerekir. Oyun kolu kullanılınca ekrandaki
düğmeler gizlenir, ekrana dokununca geri gelir.
