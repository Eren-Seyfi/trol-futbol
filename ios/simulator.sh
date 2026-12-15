#!/usr/bin/env bash
# Uygulamayı açık iPhone simülatörüne kurup başlatır; açık olan yoksa ilkini açar.
#
#   ios/simulator.sh Futbol.app uygulama.kimligi
set -euo pipefail

app=$1 id=$2
if ! xcrun simctl list devices booted | grep -q Booted; then
    phone=$(xcrun simctl list devices available | grep -m1 iPhone | grep -oE '[0-9A-F-]{36}') ||
        { echo "simülatör yok: Xcode > Settings > Components" >&2; exit 1; }
    xcrun simctl boot "$phone"
    xcrun simctl bootstatus "$phone"
fi
open -a Simulator
xcrun simctl install booted "$app"
xcrun simctl launch booted "$id"
