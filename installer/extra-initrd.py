#!/usr/bin/env python3
"""Build a second gzip-compressed Linux initramfs member, using newc."""
import gzip
import hashlib
from pathlib import Path
import stat
import sys

def padded(data):
    return data + b"\x00" * ((-len(data)) & 3)

def make_archive(entries):
    archive = []
    for inode, (name, mode, body) in enumerate(entries + [("TRAILER!!!", 0, b"")], start=1):
        field_name = name.encode("ascii") + b"\x00"
        fields = (inode, mode, 0, 0, 2 if stat.S_ISDIR(mode) else 1, 0, len(body),
                  0, 0, 0, 0, len(field_name), 0)
        header = b"070701" + b"".join(f"{f:08x}".encode("ascii") for f in fields)
        archive.extend((padded(header + field_name), padded(body)))
    return b"".join(archive)

def main():
    source = Path(__file__).resolve().parent
    package = Path(sys.argv[1]).read_bytes()
    checksums = (hashlib.sha256(package).hexdigest() + "  confu-os.deb\n").encode()
    file_mode = stat.S_IFREG | 0o644
    entries = [
        ("preseed.cfg", file_mode, (source / "preseed.cfg").read_bytes()),
        ("confu", stat.S_IFDIR | 0o755, b""),
        ("confu/confu-os.deb", file_mode, package),
        ("confu/SHA256SUMS", file_mode, checksums),
        ("confu/postinstall.sh", stat.S_IFREG | 0o755, (source / "postinstall.sh").read_bytes()),
    ]
    Path(sys.argv[2]).write_bytes(gzip.compress(make_archive(entries), compresslevel=9, mtime=0))

if __name__ == "__main__":
    main()
