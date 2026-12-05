#!/bin/sh
# Assemble verified Debian Live boot media with the sealed Confu filesystem.
set -eu
[ "$#" -eq 3 ] || { echo "Usage: $0 DEBIAN_LIVE_XFCE_ISO PREPARED_LIVE_FILES OUTPUT_ISO"; exit 2; }
source_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
base=$(realpath -e -- "$1")
live=$(realpath -e -- "$2")
out=$(realpath -m -- "$3")
[ ! -e "$out" ]
grep -q '^confu-os[[:space:]]' "$live/filesystem.packages"
test -s "$live/filesystem.squashfs"
[ "$(sha512sum "$base" | cut -d ' ' -f1)" = "$(cat "$source_dir/debian-live-xfce.expected-sha512")" ] || {
 echo 'Il checksum della ISO Debian Live non corrisponde alla base verificata.' >&2
 exit 1
}
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
xorriso -abort_on FAILURE -osirrox on -indev "$base" \
 -extract /sha256sum.txt "$tmp/sha256.orig" -extract /md5sum.txt "$tmp/md5.orig"
python3 - "$live" "$tmp" <<'PY'
import hashlib, pathlib, sys
live, output = map(pathlib.Path, sys.argv[1:])
def update(algorithm):
    sums = {}
    for name in ("filesystem.packages", "filesystem.squashfs"):
        with (live / name).open("rb") as stream:
            sums[f"./live/{name}"] = hashlib.file_digest(stream, algorithm).hexdigest()
    lines = []
    for line in (output / (algorithm + ".orig")).read_text().splitlines():
        _, _, filename = line.partition("  ")
        lines.append(f"{sums.pop(filename)}  {filename}" if filename in sums else line)
    if sums:
        raise SystemExit("File Confu non trovati nella lista di integrità upstream")
    (output / (algorithm+"sum.txt")).write_text("\n".join(lines)+"\n")
update("sha256")
update("md5")
PY
partial="$out.partial"
[ ! -e "$partial" ]
xorriso -abort_on FAILURE -indev "$base" -outdev "$partial" -boot_image any replay \
 -map "$live/filesystem.squashfs" /live/filesystem.squashfs \
 -map "$live/filesystem.packages" /live/filesystem.packages \
 -map "$tmp/sha256sum.txt" /sha256sum.txt -map "$tmp/md5sum.txt" /md5sum.txt
xorriso -abort_on FAILURE -osirrox on -indev "$partial" -extract /live/filesystem.packages "$tmp/verified.packages"
cmp "$live/filesystem.packages" "$tmp/verified.packages"
mv -- "$partial" "$out"
sha256sum "$out"
