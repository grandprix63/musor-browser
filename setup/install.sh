#!/bin/bash
set -euo pipefail
umask 077
base="${XDG_DATA_HOME:-$HOME/.local/share}"
installDir="$base/MusorBrowser"
if [[ "$installDir" =~ [\$\`\%\\\"] || "$installDir" == *$'\n'* ]]; then
  echo "Unsupported characters in the application path." >&2
  exit 1
fi
printf '\n  MUSOR BROWSER    /    x86-64 Linux\n\n'
printf '  Tux read the cookies policy. No actual cookies. Devastated.\n'
printf '  Installing into %s\n  This downloads the latest stable Mozilla engine.\n\n' "$installDir"
captain="${1:-keep}"
if [[ $# == 0 && -t 0 ]]; then
  printf '  THE REBELLIOUS GANG   /   Pick your ringleader\n'
  printf '  [1] George Russell   [2] Tux   [3] Weston McKennie\n'
  printf '  Pick 1, 2 or 3, or press Enter to choose on first launch > '
  read -r answer || answer=
  case "$answer" in 1) captain=0;; 2) captain=1;; 3) captain=2;; esac
fi
./musor --install "$installDir" "$captain"
install -m 755 musor "$installDir/musor.new"
mv -f "$installDir/musor.new" "$installDir/musor"
install -m 755 uninstall.sh "$installDir/uninstall.sh"
mkdir -p "$base/applications"
cat > "$base/applications/musor-browser.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Musor Browser
Comment=Browse with The Rebellious Gang
Exec="$installDir/musor" %u
Icon=$installDir/Musor.png
Categories=Network;WebBrowser;
MimeType=x-scheme-handler/http;x-scheme-handler/https;
Terminal=false
StartupWMClass=MusorBrowser
Actions=Private;

[Desktop Action Private]
Name=New Private Window
Exec="$installDir/musor" --private
DESKTOP
if command -v update-desktop-database >/dev/null; then update-desktop-database "$base/applications" >/dev/null 2>&1 || true; fi
printf '\n  Open Musor Browser from your application menu, or run\n  "%s/musor"\n' "$installDir"
