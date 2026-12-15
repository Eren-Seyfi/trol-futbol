# Derleme, çalıştırma ve test komutları. Bütün çıktılar dist/ klasörüne gider.
# <ad>, go.mod'daki modül adıdır.
#
#   make build|run|test [platform...]
#
# Platformlar: windows linux android ios web sunucu. Birden fazla yazılabilir,
# araya virgül de konabilir. Platform yazılmazsa bu bilgisayar anlaşılır.
#
#   make build windows linux      ikisini de derle
#   make build android, ios, web  böyle de olur
#   make run android              derle, bağlı telefona ya da emülatöre kur, aç
#   make run web                  derle, sunucuyu başlat, tarayıcıda aç
#   make run sunucu               çevrim içi oyun sunucusunu başlat
#   make test windows             o platform için denetle ve test et
#
# Çıktılar:
#   bu bilgisayar  dist/<ad>         android  dist/android/<ad>.apk
#   windows  dist/windows/<ad>.exe   ios      dist/ios/ (macOS gerekir)
#   linux    dist/linux/<ad>         web      dist/web/
#   sunucu   dist/sunucu/
#
# Diğerleri:
#   make            make build ile aynı
#   make windows    make build windows ile aynı (öbür platformlar da)
#   make paket      Windows ve Linux'u derleyip paketle  -> dist/*.zip, dist/*.tar.gz
#   make ekran      bütün ekranların görüntüsü -> dist/ekran/bilgisayar/*.png, dist/ekran/telefon/*.png
#   make clean      dist/ klasörünü sil
#
# Ebitengine v2.10 masaüstünde saf Go: CGO_ENABLED=0 ile C derleyicisi
# gerekmez ve Linux programı glibc sürümüne bağlı kalmaz. GitHub Actions
# (.github/workflows/build.yml) da aynı ayarlarla derler.

# Program adı go.mod'daki modül adının son parçasıdır (github.com/ben/oyun -> oyun).
APP     := $(notdir $(shell awk '$$1 == "module" {print $$2; exit}' go.mod))
DIST    := dist
LDFLAGS := -s -w
GOBUILD := CGO_ENABLED=0 go build -trimpath

# Mobil ayarlar. APP_ID uygulamanın mağazadaki kimliğidir; yayınladıktan sonra
# değiştirilemez. Her yeni sürümde VERSION_CODE bir artmalıdır. Mağaza için
# kendi anahtarınla imzala: make android KEYSTORE=... KEYSTORE_PASS=...
APP_ID       := com.$(APP).oyun
VERSION      := 1.0
VERSION_CODE := 1
MIN_SDK      := 24
TARGET_SDK   := 36
ANDROID_HOME ?= $(HOME)/Android/Sdk
export ANDROID_HOME MIN_SDK TARGET_SDK KEYSTORE KEYSTORE_PASS ANDROID_SERIAL

# ebitenmobile, go.mod'daki Ebitengine ile aynı sürümde çalışır.
EBITEN       := github.com/hajimehoshi/ebiten/v2
EBITENMOBILE  = go run $(EBITEN)/cmd/ebitenmobile@$(shell go list -m -f '{{.Version}}' $(EBITEN)) bind -trimpath -ldflags "$(LDFLAGS)"

# Ekran açmadan her platformda denenebilen paketler.
CORE := ./sim ./team ./sound ./online

OS := $(shell uname -s)
# Adresi tarayıcıda açan komut; açılmasın istersen: make run web OPEN=echo
OPEN ?= $(if $(filter Darwin,$(OS)),open,xdg-open)
# Linux ve macOS'ta .exe dosyaları wine ile çalışır.
WINE ?= $(if $(filter Linux Darwin,$(OS)),wine,)

# "make build windows, linux": make her kelimeyi ayrı hedef sanar. build, run
# ya da test yazıldıysa platform adları onlara bağlanır, kendileri iş yapmaz.
PLATFORMS := windows linux android ios web sunucu
VERBS     := build run test
OTHERS    := paket ekran clean
comma     := ,
WORDS     := $(subst $(comma), ,$(MAKECMDGOALS))
ASKED     := $(filter $(PLATFORMS),$(WORDS))

.DEFAULT_GOAL := build
.NOTPARALLEL:
.PHONY: $(VERBS) $(PLATFORMS) $(OTHERS) denetle \
	$(foreach v,$(VERBS),$(addprefix $(v)-,yerel $(PLATFORMS)))

ifneq ($(filter $(VERBS),$(WORDS)),)
UNKNOWN := $(filter-out $(PLATFORMS) $(VERBS) $(OTHERS),$(WORDS))
ifneq ($(UNKNOWN),)
$(error Bilinmeyen platform: $(UNKNOWN). Olanlar: $(PLATFORMS))
endif
$(foreach v,$(VERBS),$(eval $(v): $(addprefix $(v)-,$(or $(ASKED),yerel))))
NAMES := $(filter-out $(VERBS) $(OTHERS),$(MAKECMDGOALS))
ifneq ($(NAMES),)
.PHONY: $(NAMES)
$(NAMES):
	@:
endif
else
build: build-yerel
$(foreach p,$(PLATFORMS),$(eval $(p): build-$(p)))
endif

## Derleme

build-yerel:
	$(GOBUILD) -ldflags "$(LDFLAGS)" -o $(DIST)/$(APP) .

build-windows:
	GOOS=windows GOARCH=amd64 $(GOBUILD) -ldflags "$(LDFLAGS) -H=windowsgui" -o $(DIST)/windows/$(APP).exe .

build-linux:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "$(LDFLAGS)" -o $(DIST)/linux/$(APP) .

build-android:
	@mkdir -p $(DIST)/android
	$(EBITENMOBILE) -target android/arm64,android/arm,android/amd64 -androidapi $(MIN_SDK) -javapkg oyun -o $(DIST)/android/$(APP).aar ./mobile
	android/apk.sh $(DIST)/android/$(APP).aar $(DIST)/android/$(APP).apk $(APP_ID) $(VERSION) $(VERSION_CODE)

# Başka platformlarla birlikte istendiğinde iOS atlanır, tek başına istendiğinde
# hata verir: "make build windows linux ios web" Linux'ta da sonuna kadar gitsin.
NO_MAC = echo "iOS $(1): macOS ve Xcode gerekir."; $(if $(filter-out ios,$(ASKED)),echo "atlandı",exit 1)

build-ios:
ifeq ($(OS),Darwin)
	@mkdir -p $(DIST)/ios
	$(EBITENMOBILE) -target ios -iosversion 13.0 -o $(DIST)/ios/Futbol.xcframework ./mobile
	ios/app.sh $(DIST)/ios/Futbol.xcframework $(DIST)/ios/Futbol.app $(APP_ID) $(VERSION) $(VERSION_CODE)
else
	@$(call NO_MAC,derlemesi)
endif

build-web:
	@mkdir -p $(DIST)/web
	GOOS=js GOARCH=wasm go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/web/oyun.wasm .
	gzip -9f $(DIST)/web/oyun.wasm # 30 MB yerine 8 MB; sayfa kendisi açar
	cp web/index.html "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(DIST)/web/

# Kiralık bir Linux makinesi için başka bilgisayarda derlerken başına GOOS=linux yaz.
build-sunucu:
	$(GOBUILD) -ldflags "$(LDFLAGS)" -o $(DIST)/sunucu/ ./cmd/sunucu

## Çalıştırma (programa seçenek vermek için: make run ARGS=-sessiz, test modu: ARGS=-test)

run-yerel: build-yerel
	./$(DIST)/$(APP) $(ARGS)

run-windows: build-windows
	$(WINE) ./$(DIST)/windows/$(APP).exe $(ARGS)

run-linux: build-linux
	@test "$(OS)" = Linux || { echo "Linux programı yalnızca Linux'ta çalışır."; exit 1; }
	./$(DIST)/linux/$(APP) $(ARGS)

run-android: build-android
	android/cihaz.sh calistir $(DIST)/android/$(APP).apk $(APP_ID)

run-ios: build-ios
ifeq ($(OS),Darwin)
	ios/simulator.sh $(DIST)/ios/Futbol.app $(APP_ID)
endif

run-web: build-web build-sunucu
	@(sleep 1; $(OPEN) http://localhost:7777 >/dev/null 2>&1) &
	./$(DIST)/sunucu/sunucu -web $(DIST)/web $(ARGS)

run-sunucu: build-sunucu
	./$(DIST)/sunucu/sunucu $(ARGS)

## Test

denetle:
	@test -z "$$(gofmt -l .)" || { echo "gofmt uygulanmamış dosyalar:"; gofmt -l .; exit 1; }

test-yerel: denetle
	go vet ./...
	go test ./...

test-linux: denetle
	GOOS=linux go vet ./...
	@test "$(OS)" = Linux || { echo "Kod denetlendi ama testler yalnızca Linux'ta çalışır."; exit 1; }
	go test ./...

test-windows: denetle
	GOOS=windows go vet ./...
	@test -z "$(WINE)" || command -v $(WINE) >/dev/null || { echo "Kod denetlendi ama testler için wine gerekir."; exit 1; }
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test $(if $(WINE),-exec $(WINE)) $(CORE)

test-android: denetle build-android
	android/cihaz.sh test $(CORE)
	android/cihaz.sh dene $(DIST)/android/$(APP).apk $(APP_ID)

# Apple kütüphaneleri yalnızca macOS'ta var; başka yerde ekran kodu denetlenemez.
test-ios: denetle
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go vet -tags ios ./sim ./team ./online
ifeq ($(OS),Darwin)
	$(MAKE) run ios
else
	@$(call NO_MAC,uygulamasının denenmesi)
endif

test-web: denetle
	GOOS=js GOARCH=wasm go vet ./...
	@command -v node >/dev/null || { echo "Kod denetlendi ama testler için Node.js gerekir."; exit 1; }
	GOOS=js GOARCH=wasm go test -exec "$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./sim ./team ./sound

test-sunucu: denetle
	go vet ./cmd/sunucu ./online
	go test -race ./online

## Diğerleri

paket: build-windows build-linux
	rm -f $(DIST)/$(APP)-windows-amd64.zip
	cd $(DIST)/windows && zip -q ../$(APP)-windows-amd64.zip $(APP).exe
	tar -C $(DIST)/linux -czf $(DIST)/$(APP)-linux-amd64.tar.gz $(APP)
	@ls -lh $(DIST)/*.zip $(DIST)/*.tar.gz

ekran: build-yerel
	rm -rf $(DIST)/ekran
	./$(DIST)/$(APP) -screenshot $(DIST)/ekran

clean:
	rm -rf $(DIST)
