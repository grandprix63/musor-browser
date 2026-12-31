#!/bin/bash
set -eu
root="$(cd -- "$(dirname "$0")" && pwd -P)"
if [ "$(basename "$root")" != MusorBrowser ] || [ "$(cat "$root/.musor")" != 'Musor Browser 1' ]; then
 echo 'Could not identify this installation.' >&2
 exit 1
fi
exec 9>"$root/session.lock"
if ! flock -n 9; then echo 'Close Musor Browser first.' >&2; exit 1; fi
data="$(dirname "$root")"
rm -rf -- "$root/engine" "$root/pending" "$root/previous" "$root/notices"
rm -f -- "$root"/{ublock.xpi,Musor.ico,Musor.png,session.lock,checked,skin-version,update.log,musor,uninstall.sh,.musor}
rm -f -- "$data/applications/musor-browser.desktop"
rmdir "$root" 2>/dev/null || true
if command -v update-desktop-database >/dev/null; then update-desktop-database "$data/applications" >/dev/null 2>&1 || true; fi
echo 'Musor removed. Your profile and bookmarks are still on this computer.'
