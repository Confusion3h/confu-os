#!/bin/sh
# Run in a disposable Debian 13 builder VM. Writes only the chosen build tree.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
if [ "$#" -ne 2 ]; then echo "Uso: $0 DIRECTORY_NUOVA PACCHETTO_AMD64_DEB" >&2; exit 2; fi
if [ "$(id -u)" -ne 0 ]; then echo 'live-build richiede root. Usa una VM Debian 13 dedicata.' >&2; exit 2; fi
package=$(realpath -e -- "$2")
[ "$(dpkg-deb -f "$package" Architecture)" = amd64 ]
[ "$(dpkg-deb -f "$package" Package)" = confu-os ]
mkdir -- "$1"
cd -- "$1"
lb config --mode debian --distribution trixie --architectures amd64 --binary-images iso-hybrid --debian-installer none --archive-areas 'main non-free-firmware' --iso-application 'Confu OS Preview' --iso-volume 'CONFU_OS_PREVIEW'
mkdir -p config/package-lists config/packages.chroot
printf '%s\n' task-xfce-desktop xfce4-panel-profiles network-manager ethtool ca-certificates git > config/package-lists/confu.list.chroot
install -m 0644 "$package" config/packages.chroot/
mkdir -p config/includes.chroot/etc/xdg/autostart
install -m 0644 "$root/packaging/confu-live-start.desktop" config/includes.chroot/etc/xdg/autostart/
lb build
