#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
dest="${1:-dist}"
arch="${2:-$(dpkg --print-architecture)}"
case "$arch" in amd64|arm64) ;; *) echo 'architetture: amd64, arm64' >&2; exit 2 ;; esac
version=0.3.0~rc4
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
pkg="$stage/confu-os"
install -d "$pkg/DEBIAN" "$pkg/usr/bin" "$pkg/usr/lib/systemd/user" "$pkg/usr/libexec/confu" "$pkg/usr/share/applications" "$pkg/usr/share/doc/confu-os" "$pkg/usr/share/icons/hicolor/scalable/apps" "$pkg/usr/share/confu/skills/confu-operator" "$dest"
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -buildvcs=false -trimpath -ldflags '-s -w' -o "$pkg/usr/bin/confu" .
install -m 0644 packaging/systemd/*.service "$pkg/usr/lib/systemd/user/"
install -Dm0755 packaging/desktop/confu-home "$pkg/usr/libexec/confu/confu-home"
ln -s ../libexec/confu/confu-home "$pkg/usr/bin/confu-home"
install -Dm0755 packaging/desktop/confu-start "$pkg/usr/libexec/confu/confu-start"
ln -s ../libexec/confu/confu-start "$pkg/usr/bin/confu-start"
install -Dm0644 packaging/desktop/start.css "$pkg/usr/libexec/confu/start.css"
install -Dm0755 packaging/desktop/confu-apply-layout "$pkg/usr/bin/confu-apply-layout"
install -d "$pkg/usr/share/confu/desktop"
python3 packaging/panel/build-profile.py "$pkg/usr/share/confu/desktop/Confu-Desktop.tar.bz2"
install -Dm0644 packaging/confu-live-start.desktop "$pkg/usr/share/confu/desktop/confu-first-session.desktop"
install -Dm0755 packaging/desktop/confu-apply-theme "$pkg/usr/bin/confu-apply-theme"
install -Dm0755 packaging/desktop/confu-first-session "$pkg/usr/bin/confu-first-session"
install -Dm0644 packaging/desktop/home.css "$pkg/usr/libexec/confu/home.css"
install -Dm0644 packaging/desktop/confu-wallpaper.svg "$pkg/usr/share/backgrounds/confu-wallpaper.svg"
install -Dm0644 packaging/desktop/Confu-Light/index.theme "$pkg/usr/share/themes/Confu-Light/index.theme"
install -Dm0644 packaging/desktop/Confu-Light/gtk-3.0/gtk.css "$pkg/usr/share/themes/Confu-Light/gtk-3.0/gtk.css"
install -m 0644 packaging/desktop/*.desktop "$pkg/usr/share/applications/"
install -m 0755 packaging/desktop/console "$pkg/usr/libexec/confu/"
install -m 0644 web/icon.svg "$pkg/usr/share/icons/hicolor/scalable/apps/confu-os.svg"
install -m 0644 README.md LICENSE "$pkg/usr/share/doc/confu-os/"
install -m 0644 skill/confu-operator/SKILL.md "$pkg/usr/share/confu/skills/confu-operator/"
cat > "$pkg/DEBIAN/control" <<CONTROL
Package: confu-os
Version: $version
Section: utils
Priority: optional
Architecture: $arch
Recommends: python3-gi, gir1.2-gtk-3.0, xdg-utils
Suggests: xfce4-panel-profiles
Maintainer: Confu OS contributors <maintainer@example.invalid>
Description: Confu OS hub, phone companion and operator CLI
 Wake a paired PC, queue operator-reviewed jobs, and inspect Linux locally.
CONTROL
dpkg-deb --root-owner-group --build "$pkg" "$dest/confu-os_${version}_${arch}.deb"
