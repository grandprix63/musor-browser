#!/bin/bash
set -eu
umask 077
if [ "$(uname -m)" != x86_64 ] || [ "$(uname -s)" != Linux ]; then echo 'This Musor build requires x86-64 Linux.' >&2; exit 1; fi
if [ "$(id -u)" = 0 ]; then echo 'Run this installer from your own desktop account, without sudo.' >&2; exit 1; fi
base="${XDG_DATA_HOME:-$HOME/.local/share}"
case "$base" in /*) ;; *) echo 'Choose an absolute XDG_DATA_HOME.' >&2; exit 1;; esac
mkdir -p "$base"
work="$(mktemp -d "$base/.musor-install.XXXXXX")"
trap 'rm -rf -- "$work"' EXIT
line="$(awk '/^__MUSOR_PAYLOAD__$/{print NR+1;exit}' "$0")"
tail -n +"$line" "$0" | tar -xz -C "$work"
cd "$work"
if [ "${1:-}" != "--terminal" ] && [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ] && command -v python3 >/dev/null && python3 -c 'import tkinter as t; w=t.Tk(); w.destroy()' 2>/dev/null; then
  python3 gui.py
else
  bash install.sh
fi
exit 0
__MUSOR_PAYLOAD__
