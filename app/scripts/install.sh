#!/bin/sh
# Puts a built Gosmos.app in ~/Applications in place of the installed one and opens it. A
# Gosmos that is open is quit first, and waited for while it finishes its saves.
# Usage: app/scripts/install.sh <app path>   (make install runs it, after make app and make check)
set -eu

app=$1
dest="$HOME/Applications/Gosmos.app"

if [ ! -f "$app/Contents/Info.plist" ]; then
	echo "install.sh: $app is not an app; build it first (make app)" >&2
	exit 1
fi
id=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier' "$app/Contents/Info.plist")

running() { [ "$(osascript -e "application id \"$id\" is running" 2>/dev/null)" = true ]; }

if running; then
	echo "Quitting Gosmos"
	osascript -e "tell application id \"$id\" to quit" >/dev/null 2>&1 || true
	tries=0
	while running; do
		tries=$((tries + 1))
		if [ "$tries" -gt 150 ]; then
			echo "install.sh: Gosmos is still open after 30 s; quit it, then run make install again" >&2
			exit 1
		fi
		sleep 0.2
	done
fi

rm -rf "$dest"
mkdir -p "$(dirname "$dest")"
ditto "$app" "$dest"
echo "Installed $dest"
open "$dest"
