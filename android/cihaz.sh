#!/usr/bin/env bash
# Bağlı telefonda ya da açık emülatörde çalışır. Birden fazla cihaz varsa
# hangisi olduğunu ANDROID_SERIAL söyler.
#
#   android/cihaz.sh calistir oyun.apk uygulama.kimligi   kur ve başlat
#   android/cihaz.sh dene oyun.apk uygulama.kimligi       kur, başlat, açık kalıyor mu bak
#   android/cihaz.sh test ./sim ./team ...                Go testlerini cihazda çalıştır
set -euo pipefail

: "${ANDROID_HOME:?ANDROID_HOME Android SDK klasörünü göstermeli}"
adb=$ANDROID_HOME/platform-tools/adb
[ -x "$adb" ] || { echo "adb yok: SDK platform-tools kurulu değil" >&2; exit 1; }

if [ -z "${ANDROID_SERIAL:-}" ]; then
    mapfile -t found < <("$adb" devices | awk '$2 == "device" {print $1}')
    case ${#found[@]} in
    1) export ANDROID_SERIAL=${found[0]} ;;
    0)
        echo "Android cihazı yok. Telefonu USB ile bağla (USB hata ayıklama açık olsun)" >&2
        echo "ya da bir emülatör aç:" >&2
        for avd in "$HOME"/.android/avd/*.ini; do
            [ -f "$avd" ] && echo "  $ANDROID_HOME/emulator/emulator -avd $(basename "$avd" .ini)" >&2
        done
        exit 1 ;;
    *)
        echo "Birden fazla cihaz var, birini seç: make ... ANDROID_SERIAL=${found[0]}" >&2
        printf '  %s\n' "${found[@]}" >&2
        exit 1 ;;
    esac
fi

launch() {
    "$adb" install -r "$1"
    "$adb" shell am force-stop "$2"
    "$adb" shell am start -W -n "$2/oyun.MainActivity"
}

todo=$1
shift
case $todo in
calistir) launch "$@" ;;
dene)
    launch "$@"
    sleep 6
    if ! "$adb" shell pidof "$2"; then
        echo "uygulama açıldıktan sonra kapandı:" >&2
        "$adb" logcat -d -t 60 AndroidRuntime:E GoLog:E Futbol:E '*:S' >&2
        exit 1
    fi
    echo "uygulama açıldı ve çalışıyor" ;;
test)
    case $("$adb" shell getprop ro.product.cpu.abi | tr -d '\r') in
    arm64-v8a) arch=arm64 clang=aarch64-linux-android ;;
    x86_64) arch=amd64 clang=x86_64-linux-android ;;
    *) echo "bu cihazın işlemcisi desteklenmiyor (64 bit gerekir)" >&2; exit 1 ;;
    esac
    ndk=$(printf '%s\n' "$ANDROID_HOME"/ndk/* | sort -V | tail -n 1)
    cc=$(printf '%s\n' "$ndk"/toolchains/llvm/prebuilt/*/bin/"$clang$MIN_SDK"-clang | head -n 1)
    [ -x "$cc" ] || { echo "Android NDK kurulu değil" >&2; exit 1; }
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    failed=0
    for pkg in "$@"; do
        name=futbol-$(basename "$pkg").test
        CC=$cc CXX=$cc++ CGO_ENABLED=1 GOOS=android GOARCH=$arch go test -c -o "$work/$name" "$pkg"
        "$adb" push "$work/$name" "/data/local/tmp/$name" >/dev/null
        echo "== $pkg"
        "$adb" shell "cd /data/local/tmp && TMPDIR=/data/local/tmp ./$name; code=\$?; rm ./$name; exit \$code" || failed=1
    done
    exit $failed ;;
*) echo "bilinmeyen iş: $todo" >&2; exit 2 ;;
esac
