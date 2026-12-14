#!/bin/sh
# Read-only report for identifying existing sleep and display overrides.
set -u
export LC_ALL=C

printf '\nDesktop: %s\nSession: %s\n' "${XDG_CURRENT_DESKTOP:-unknown}" "${XDG_SESSION_TYPE:-unknown}"

printf '\nActive inhibitors\n'
systemd-inhibit --list --no-pager

printf '\nRecent system suspend events\n'
journalctl -b --no-pager -u systemd-suspend.service -u systemd-suspend-then-hibernate.service -n 12 2>/dev/null || :

printf '\nEnabled user units related to sleep\n'
systemctl --user list-unit-files --state=enabled --no-legend --no-pager 2>/dev/null |
    grep -Ei 'caffeine|awake|idle|blank|sleep|lock|power' || :

printf '\nSleep units\n'
systemctl show sleep.target suspend.target hibernate.target hybrid-sleep.target suspend-then-hibernate.target \
    -p Id -p LoadState -p UnitFileState -p FragmentPath -p DropInPaths

printf '\nCustom systemd power settings\n'
for config in systemd/logind.conf systemd/sleep.conf; do
    systemd-analyze cat-config "$config" 2>/dev/null |
        awk '/^# \/(etc|run|usr\/local)\// {file=substr($0,3); next}
             /^# \// {file=""; next}
             file && /^[[:space:]]*(IdleAction|IdleActionSec|HandleLidSwitch[A-Za-z]*|Allow[A-Za-z]*)[[:space:]]*=/ {print file ": " $0}'
done

if command -v gsettings >/dev/null 2>&1; then
    printf '\nGNOME power defaults and current values\n'
    while read -r schema key; do
        current=$(gsettings get "$schema" "$key" 2>/dev/null) || continue
        default=$(GSETTINGS_BACKEND=memory gsettings get "$schema" "$key" 2>/dev/null) || default=unknown
        printf '%s %s: %s (schema default %s)\n' "$schema" "$key" "$current" "$default"
    done <<'KEYS'
org.gnome.desktop.session idle-delay
org.gnome.desktop.screensaver lock-enabled
org.gnome.desktop.screensaver lock-delay
org.gnome.settings-daemon.plugins.power sleep-inactive-ac-type
org.gnome.settings-daemon.plugins.power sleep-inactive-ac-timeout
KEYS
    if command -v dconf >/dev/null 2>&1; then
        printf '\nExplicit dconf values for these settings\n'
        for key in /org/gnome/desktop/session/idle-delay \
                   /org/gnome/desktop/screensaver/lock-enabled \
                   /org/gnome/desktop/screensaver/lock-delay \
                   /org/gnome/settings-daemon/plugins/power/sleep-inactive-ac-type \
                   /org/gnome/settings-daemon/plugins/power/sleep-inactive-ac-timeout; do
            value=$(dconf read "$key" 2>/dev/null)
            if [ -n "$value" ]; then printf '%s: %s\n' "$key" "$value"; fi
        done
    fi
fi
if command -v gnome-extensions >/dev/null 2>&1; then
    printf '\nEnabled GNOME extensions related to sleep\n'
    gnome-extensions list --enabled 2>/dev/null | grep -Ei 'caffeine|awake|idle|blank|sleep|lock' || :
fi
if [ "${XDG_SESSION_TYPE:-}" = x11 ] && command -v xset >/dev/null 2>&1; then
    printf '\nX11 display power management\n'
    xset q | awk '/^Screen Saver:/,/^Colors:/; /^DPMS /,0' | head -20
fi

pattern='systemd-inhibit|caffeinate|sleep-inactive-(ac|battery)|xset[[:space:]].*(dpms|[+]s|[-]s)|idle-delay|lock-delay|caffeine|IdleAction=|AllowSuspend=|(^|[^[:alnum:]])(suspend|sleep|hibernate)\.target'
printf '\nFiles with possible overrides (paths only)\n'
for path in "$HOME/.config/systemd/user" "$HOME/.config/autostart" "$HOME/.local/bin" \
            "$HOME/.config/powerdevilrc" "$HOME/.config/kscreenlockerrc" \
            "$HOME/.bashrc" "$HOME/.profile" "$HOME/.zshrc" "$HOME/.xprofile" \
            /usr/local/bin /etc/systemd/system /etc/dconf/db /etc/xdg/autostart; do
    if [ -f "$path" ]; then
        grep -ilE "$pattern" "$path" 2>/dev/null || :
    elif [ -d "$path" ]; then
        grep -rilE "$pattern" "$path" 2>/dev/null || :
    fi
done | sort -u

printf '\nShell histories with matches (matched setting names only)\n'
for path in "$HOME/.bash_history" "$HOME/.zsh_history" "$HOME/.local/share/fish/fish_history"; do
    if [ -r "$path" ]; then
        grep -inoE "$pattern" "$path" 2>/dev/null | tail -25 | sed "s|^|$path:|" || :
    fi
done
