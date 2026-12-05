#!/bin/sh
# Install Confu components on an ALREADY installed Debian 13 Xfce amd64.
# No disk partitioning, network access, user changes or forced reboot.
set -eu
[ "$#" -eq 1 ] || { echo "Uso: $0 DIRECTORY_PACCHETTI_OFFLINE"; exit 2; }
[ "$(id -u)" -eq 0 ] || { echo 'Esegui questo comando con sudo.'; exit 2; }
. /etc/os-release
[ "$ID" = debian ] && [ "$VERSION_ID" = 13 ] && [ "$(dpkg --print-architecture)" = amd64 ] ||
  { echo 'Occorre Debian 13 amd64.'; exit 2; }
command -v xfce4-panel >/dev/null || { echo 'Occorre il desktop Xfce.'; exit 2; }
dir=$(realpath -e -- "$1")
cd "$dir"
sha256sum --strict -c SHA256SUMS
set -- ./*.deb
[ -f "$1" ] && [ "$#" -ge 2 ]
for f do
  grep -Fq "  ${f#./}" SHA256SUMS || { echo "Pacchetto non previsto: $f" >&2; exit 2; }
done
empty=$(mktemp -d)
trap 'rm -rf -- "$empty"' EXIT
# APT still has to read local .deb files. Disable every remote source rather
# than using --no-download, which also breaks local acquisition.
apt-get -o Dir::Etc::sourcelist=/dev/null -o "Dir::Etc::sourceparts=$empty" \
  -o "Dir::State::lists=$empty" --no-remove install "$@"
dpkg-query -W confu-os xfce4-panel-profiles unattended-upgrades
printf '%s\n' 'Fatto. Nella sessione Xfce, senza sudo, esegui confu-apply-theme e confu-apply-layout.'
