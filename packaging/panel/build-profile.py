#!/usr/bin/env python3
"""Convert the shared Xfce panel definition to xfce4-panel-profiles format."""
import io
from pathlib import Path
import sys
import tarfile
import xml.etree.ElementTree as ET

base = Path(__file__).resolve().parent
def variant(kind, value):
    if kind == "string":
        return "'" + value.replace("\\", "\\\\").replace("'", "\\'") + "'"
    if kind == "uint":
        return "uint32 " + value
    if kind == "int" or kind == "bool":
        return value
    raise ValueError(kind)

configs = []
def visit(node, path):
    key = path + "/" + node.attrib["name"]
    kind = node.attrib["type"]
    if kind == "array":
        data = ", ".join("<" + variant(n.attrib["type"], n.attrib["value"]) + ">" for n in node.findall("value"))
        configs.append(key + " [" + data + "]")
    elif kind != "empty":
        configs.append(key + " " + variant(kind, node.attrib["value"]))
    for child in node.findall("property"):
        visit(child, key)

for prop in ET.parse(base / "default.xml").getroot().findall("property"):
    visit(prop, "")

def make_shortcut(name, command, icon):
    return f"[Desktop Entry]\nType=Application\nName={name}\nExec={command}\nIcon={icon}\nTerminal=false\n"
desktops = {
    "launcher-1/confu-start.desktop": (base.parent / "desktop/confu-start.desktop").read_text(),
    "launcher-2/xfce4-file-manager.desktop": make_shortcut("File", "exo-open --launch FileManager", "system-file-manager"),
    "launcher-3/xfce4-web-browser.desktop": make_shortcut("Browser", "exo-open --launch WebBrowser", "web-browser"),
    "launcher-4/xfce4-terminal-emulator.desktop": make_shortcut("Terminale", "exo-open --launch TerminalEmulator", "utilities-terminal"),
    "launcher-5/confu-home.desktop": (base.parent / "desktop/confu-home.desktop").read_text(),
}
with tarfile.open(sys.argv[1], "w:bz2") as out:
    for name, value in {"config.txt": "\n".join(configs) + "\n", **desktops}.items():
        data = value.encode("utf-8")
        info = tarfile.TarInfo(name)
        info.size = len(data)
        info.mode = 0o644
        out.addfile(info, io.BytesIO(data))
