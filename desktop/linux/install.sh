#!/bin/sh
set -eu

cd "$(dirname "$0")"
if [ "$(id -u)" = "0" ]; then
    echo "Run the installer as your desktop user, without sudo." >&2
    exit 1
fi
if ! /usr/bin/python3 -c 'import gi; gi.require_version("Gtk", "4.0"); gi.require_version("WebKit", "6.0"); from gi.repository import Gtk, WebKit' 2>/dev/null; then
    if command -v dnf >/dev/null 2>&1; then
        echo "Fedora: sudo dnf install gtk4 webkitgtk6.0 python3-gobject gobject-introspection"
    elif command -v apt-get >/dev/null 2>&1; then
        echo "Ubuntu / Debian: sudo apt install python3-gi gir1.2-gtk-4.0 gir1.2-webkit-6.0"
    elif command -v pacman >/dev/null 2>&1; then
        echo "Arch: sudo pacman -Syu --needed gtk4 webkitgtk-6.0 python-gobject"
    else
        echo "Install GTK 4, WebKitGTK 6.0 and PyGObject for system Python."
    fi >&2
    exit 1
fi

if ! ./relay --version; then
    echo "This Relay binary cannot run on this system. Check the archive architecture." >&2
    exit 1
fi

if ! systemctl --user show-environment >/dev/null 2>&1; then
    echo "Open a terminal in your desktop session with a running systemd user service." >&2
    exit 1
fi

app="$HOME/.local/lib/ai-relay"
data_dir="${XDG_DATA_HOME:-$HOME/.local/share}"
entries="$data_dir/applications"
icons="$data_dir/icons/hicolor/scalable/apps"
units="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
install -d "$app" "$entries" "$icons" "$units"
# Replace the executable atomically, including while its previous copy is running.
temporary=$(mktemp "$app/.relay.XXXXXX")
trap 'rm -f "$temporary"' EXIT
install -m 755 relay "$temporary"
mv -f "$temporary" "$app/relay"
install -m 755 desktop.py start-relay "$app"
install -m 644 relay_update.py "$app"
install -m 644 ai-relay.service "$units/ai-relay.service"
install -m 644 ai-relay.desktop "$entries/dev.ai_relay.desktop"
install -m 644 dev.ai_relay.desktop.svg "$icons/dev.ai_relay.desktop.svg"
systemctl --user daemon-reload
if [ -t 0 ]; then
    printf 'Start AI Relay when you sign in? [y/n/Enter to keep current setting] '
    if IFS= read -r choice; then
        case "$choice" in
            y|Y) systemctl --user enable ai-relay.service ;;
            n|N) systemctl --user disable ai-relay.service ;;
        esac
    fi
fi
if systemctl --user is-active --quiet ai-relay.service; then
    systemctl --user restart ai-relay.service
fi
printf 'Installed. Open AI Relay from the applications menu.\n'
