#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
out="../dist/Musor-1.4-Linux-x86_64.run"
cat setup/linux-header.sh > "$out"
tar -czf - -C "$PWD/../work" musor -C "$PWD/setup" install.sh uninstall.sh gui.py welcome.png >> "$out"
chmod +x "$out"
