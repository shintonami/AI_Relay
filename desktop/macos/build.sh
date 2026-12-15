#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."
app="${1:-build/AI Relay.app}"
bin="$app/Contents/MacOS"
resources="$app/Contents/Resources"
mkdir -p "$bin" "$resources"
install -m 644 desktop/macos/ai-relay.icns "$resources/ai-relay.icns"
go build -trimpath -o "$bin/relay" ./cmd/relay
clang -fobjc-arc -O2 -framework AppKit -framework WebKit -framework ServiceManagement desktop/macos/main.m -o "$bin/AI Relay"
cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>AI Relay</string>
  <key>CFBundleExecutable</key><string>AI Relay</string>
  <key>CFBundleIdentifier</key><string>dev.ai-relay.desktop</string>
  <key>CFBundleIconFile</key><string>ai-relay.icns</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>1.0.3</string>
  <key>CFBundleVersion</key><string>103</string>
  <key>NSAppTransportSecurity</key><dict>
    <key>NSAllowsLocalNetworking</key><true/>
  </dict>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$bin/relay"
codesign --force --sign - "$app"
printf 'Built %s\n' "$app"
