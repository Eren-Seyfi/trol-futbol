#!/usr/bin/env bash
# Futbol.xcframework'ten iPhone simülatörü uygulaması üretir. Xcode projesi
# gerekmez. Gerçek telefon için imza gerekir: README'deki iOS bölümüne bak.
#
#   ios/app.sh Futbol.xcframework Futbol.app uygulama.kimligi surum-adi surum-kodu
set -euo pipefail

framework=$1 app=$2 id=$3 name=$4 code=$5
here=$(cd "$(dirname "$0")" && pwd)

slice=
for dir in "$framework"/ios-*-simulator; do
    [ -d "$dir" ] && slice=$dir
done
[ -n "$slice" ] || { echo "$framework içinde simülatör sürümü yok" >&2; exit 1; }

mkdir -p "$app"
cp "$here/Info.plist" "$app/Info.plist"
plutil -replace CFBundleIdentifier -string "$id" "$app/Info.plist"
plutil -replace CFBundleShortVersionString -string "$name" "$app/Info.plist"
plutil -replace CFBundleVersion -string "$code" "$app/Info.plist"

links=()
for f in Futbol UIKit Foundation CoreGraphics QuartzCore GLKit OpenGLES Metal MetalKit \
    AVFoundation AudioToolbox GameController CoreHaptics CoreFoundation Security; do
    links+=(-framework "$f")
done
xcrun --sdk iphonesimulator clang -arch "$(uname -m)" -mios-simulator-version-min=13.0 \
    -fobjc-arc -F "$slice" "$here/main.m" "${links[@]}" -lresolv -o "$app/Futbol"
codesign --force --sign - "$app"
echo "$app"
