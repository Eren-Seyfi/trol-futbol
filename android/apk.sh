#!/usr/bin/env bash
# Oyun kütüphanesinden (.aar) imzalı APK üretir. Gradle gerekmez, yalnızca
# Android SDK'nın komut satırı araçları ve Java kullanılır.
#
#   android/apk.sh oyun.aar cikti.apk uygulama.kimligi surum-adi surum-kodu
#
# Ara dosyalar çıktının yanındaki ara/ klasöründe kalır.
set -euo pipefail

aar=$(realpath "$1") out=$(realpath -m "$2") id=$3 name=$4 code=$5
here=$(cd "$(dirname "$0")" && pwd)
: "${ANDROID_HOME:?ANDROID_HOME Android SDK klasörünü göstermeli}"

tools=$(printf '%s\n' "$ANDROID_HOME"/build-tools/* | sort -V | tail -n 1)
platform=$ANDROID_HOME/platforms/android-$TARGET_SDK/android.jar
[ -x "$tools/aapt2" ] || { echo "SDK build-tools kurulu değil" >&2; exit 1; }
[ -f "$platform" ] || { echo "SDK platform android-$TARGET_SDK kurulu değil" >&2; exit 1; }

work=$(dirname "$out")/ara
mkdir -p "$work/aar" "$work/classes" "$work/apk/lib"
unzip -qo "$aar" -d "$work/aar"

# Kaynaklar ve manifest
"$tools/aapt2" compile --dir "$here/res" -o "$work/res.zip"
"$tools/aapt2" link -I "$platform" --manifest "$here/AndroidManifest.xml" \
    --rename-manifest-package "$id" --version-name "$name" --version-code "$code" \
    --min-sdk-version "$MIN_SDK" --target-sdk-version "$TARGET_SDK" \
    -o "$work/app.apk" "$work/res.zip"

# Java kodu
javac -nowarn -Xlint:-options -Xlint:-deprecation --release 11 -encoding UTF-8 \
    -classpath "$platform:$work/aar/classes.jar" -d "$work/classes" "$here/MainActivity.java"
find "$work/classes" -name '*.class' -print0 | xargs -0 "$tools/d8" --release \
    --min-api "$MIN_SDK" --lib "$platform" --output "$work/apk" "$work/aar/classes.jar"

# Go kütüphaneleri
cp -r "$work/aar/jni/." "$work/apk/lib/"
(cd "$work/apk" && zip -qr "$work/app.apk" classes.dex lib)

# Hizala ve imzala. Anahtar verilmezse Android'in deneme anahtarı kullanılır.
if [ -z "${KEYSTORE:-}" ]; then
    KEYSTORE=$HOME/.android/debug.keystore KEYSTORE_PASS=android
    if [ ! -f "$KEYSTORE" ]; then
        mkdir -p "$(dirname "$KEYSTORE")"
        keytool -genkeypair -keystore "$KEYSTORE" -storepass android -keypass android \
            -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 \
            -dname "CN=Android Debug,O=Android,C=US"
    fi
fi
export KEYSTORE_PASS=${KEYSTORE_PASS:?KEYSTORE için KEYSTORE_PASS da gerekli}
"$tools/zipalign" -f 4 "$work/app.apk" "$out"
"$tools/apksigner" sign --v4-signing-enabled false \
    --ks "$KEYSTORE" --ks-pass env:KEYSTORE_PASS "$out"
ls -lh "$out"
