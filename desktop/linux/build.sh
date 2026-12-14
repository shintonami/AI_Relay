#!/bin/sh
set -eu

cd "$(dirname "$0")/../.."
arch="${1:-amd64}"
case "$arch" in
    amd64|arm64) ;;
    *) echo "Usage: $0 [amd64|arm64] [output-directory]" >&2; exit 1 ;;
esac
out="${2:-build/releases}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
package="$work/ai-relay-linux-${arch}"
mkdir -p "$package" "$out"
version=$(sed -n 's/^const version = "\([^"]*\)"/\1/p' cmd/relay/main.go)
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$package/relay" ./cmd/relay
install -m 755 desktop/linux/install.sh desktop/linux/start-relay desktop/linux/desktop.py desktop/linux/diagnose-power.sh "$package"
install -m 644 desktop/linux/relay_update.py "$package"
install -m 644 desktop/linux/ai-relay.service desktop/linux/ai-relay.desktop "$package"
install -m 644 docs/assets/ai-relay-icon.svg "$package/dev.ai_relay.desktop.svg"
archive="$out/ai-relay-linux-${arch}-v${version}.tar.gz"
COPYFILE_DISABLE=1 tar --format ustar -czf "$archive" -C "$work" "$(basename "$package")"
printf '%s\n' "$archive"
