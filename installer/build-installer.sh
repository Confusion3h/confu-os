#!/bin/sh
# Rootless: remasters only the verified Debian amd64 mini.iso specified.
set -eu
if [ "$#" -ne 3 ]; then
 printf '%s\n' "Usage: $0 DEBIAN_AMD64_MINI_ISO CONFU_DEB NEW_OUTPUT_ISO" >&2
 exit 2
fi
root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
base=$(realpath -e -- "$1")
package=$(realpath -e -- "$2")
output=$(realpath -m -- "$3")
[ ! -e "$output" ] || { echo "Output already exists" >&2; exit 2; }
[ "$(dpkg-deb -f "$package" Package)" = confu-os ]
[ "$(dpkg-deb -f "$package" Architecture)" = amd64 ]
expected=$(cat "$root/debian-mini.expected-sha256")
actual=$(sha256sum "$base" | cut -d ' ' -f1)
[ "$expected" = "$actual" ] || {
 echo 'SHA-256 of Debian mini.iso differs from the pinned upstream input. Review the upstream update before rebuilding.' >&2
 exit 1
}
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
xorriso -abort_on FAILURE -osirrox on -indev "$base" -extract /initrd.gz "$tmp/original.gz"
python3 "$root/extra-initrd.py" "$package" "$tmp/extra.gz"
cat "$tmp/original.gz" "$tmp/extra.gz" > "$tmp/initrd.gz"
# Replay the boot setup, including the hybrid system area and EFI boot image.
xorriso -abort_on FAILURE -indev "$base" -outdev "$tmp/out.iso" \
 -boot_image any replay -volid CONFU_OS_AMD64 \
 -map "$tmp/initrd.gz" /initrd.gz \
 -map "$root/boot/isolinux.cfg" /isolinux.cfg \
 -map "$root/boot/grub.cfg" /boot/grub/grub.cfg
# Read back the exact changed file. A mismatch fails the release.
xorriso -abort_on FAILURE -osirrox on -indev "$tmp/out.iso" -extract /initrd.gz "$tmp/extracted.gz"
cmp "$tmp/initrd.gz" "$tmp/extracted.gz"
mv -- "$tmp/out.iso" "$output"
sha256sum "$output"
