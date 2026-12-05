#!/bin/sh
# Runs inside Debian Installer, not inside the generated user session.
set -eu
fail() {
  ret=$?
  logger -t confu-installer "Personalizzazione Confu non riuscita (codice $ret); vedere il log."
}
trap fail EXIT
log=/target/var/log/confu-install.log
mkdir -p /target/var/log /target/var/tmp /target/etc/xdg/autostart
exec >>"$log" 2>&1
(
 cd /confu
 sha256sum -c SHA256SUMS
)
cp /confu/confu-os.deb /target/var/tmp/confu-os.deb
in-target env DEBIAN_FRONTEND=noninteractive apt-get -y install /var/tmp/confu-os.deb
in-target dpkg-query -W confu-os task-xfce-desktop xfce4-panel-profiles unattended-upgrades
test -x /target/usr/bin/confu
test -x /target/usr/bin/confu-start
cp /target/usr/share/confu/desktop/confu-first-session.desktop /target/etc/xdg/autostart/confu-first-session.desktop
mkdir -p /target/etc/apt/apt.conf.d
cat > /target/etc/apt/apt.conf.d/20confu-security-updates <<'APTOPTS'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APTOPTS
rm /target/var/tmp/confu-os.deb
echo "CONFU INSTALL COMPLETE"
trap - EXIT
