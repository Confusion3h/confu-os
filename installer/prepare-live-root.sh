#!/bin/sh
# Run as root inside a dedicated Debian Live builder VM, never on a host root.
# LOWER: mounted official read-only live squashfs; OUTPUT: VM work filesystem.
set -eu
[ "$#" -eq 3 ] || { echo "Usage: $0 LOWER OUTPUT PAYLOAD"; exit 2; }
lower=$(realpath -e "$1")
out=$(realpath -e "$2")
payload=$(realpath -e "$3")
[ "$lower" != / ] && [ "$out" != / ] && [ "$payload" != / ]
[ "$(findmnt -no FSTYPE --target "$lower")" = squashfs ]
[ -f "$lower/etc/debian_version" ]
scratch=$(mktemp -d "$out/confu-root.XXXXXX")
mkdir "$scratch/upper" "$scratch/work" "$scratch/root"
root="$scratch/root"
cleanup() {
  umount "$root" 2>/dev/null || :
}
trap cleanup EXIT
mount -t overlay overlay -o "lowerdir=$lower,upperdir=$scratch/upper,workdir=$scratch/work" "$root"
pkgdir=$(mktemp -d "$root/var/tmp/confu-input.XXXXXX")
pkgpath=${pkgdir#"$root"}
cp -- "$payload/"*.deb "$pkgdir/"
# Refuse to run if a policy file is already managed by the upstream image.
[ ! -e "$root/usr/sbin/policy-rc.d" ]
printf '#!/bin/sh\nexit 101\n' > "$root/usr/sbin/policy-rc.d"
chmod 0755 "$root/usr/sbin/policy-rc.d"
# dpkg has no network operations. Abort on any broken package relation.
chroot "$root" env DEBIAN_FRONTEND=noninteractive sh -c 'dpkg -i "$1"/*.deb' sh "$pkgpath"
rm -r -- "$pkgdir"
rm -- "$root/usr/sbin/policy-rc.d"
test -z "$(chroot "$root" dpkg --audit)"
chroot "$root" dpkg-query -W confu-os xfce4-panel-profiles unattended-upgrades ethtool util-linux-extra
install -Dm0644 "$root/usr/share/confu/desktop/confu-first-session.desktop" "$root/etc/xdg/autostart/confu-first-session.desktop"
cat > "$root/etc/apt/apt.conf.d/20confu-security-updates" <<'APT'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT
# Keep upstream apt repositories, installer, firmware and bootloader intact.
chroot "$root" dpkg-query -W > "$out/filesystem.packages"
mksquashfs "$root" "$out/filesystem.squashfs.part" -noappend -comp zstd -Xcompression-level 3 -b 1M -processors 5 -no-progress
mv "$out/filesystem.squashfs.part" "$out/filesystem.squashfs"
sync
echo 'CONFU_LIVE_ROOT_READY'
