"""Generate rsrc_windows_amd64.syso: icon, version details and app manifest.

Update VERSION for each release, then run: python3 tools/resources.py
"""
from pathlib import Path
import struct

VERSION = (1, 1, 0, 4)
VERSION_TEXT = "1.1.0-beta.4"
STRINGS = {
    "CompanyName": "Mabufu",
    "FileDescription": "Dialtone controller for MiraBox Stream Dock",
    "FileVersion": VERSION_TEXT,
    "InternalName": "Dialtone",
    "OriginalFilename": "Dialtone.exe",
    "ProductName": "Dialtone",
    "ProductVersion": VERSION_TEXT,
    "Comments": "https://github.com/Mabufu/Dialtone",
}
# Run as the normal user. The GUID declares Windows 10 and 11 support.
MANIFEST = b"""<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="Mabufu.Dialtone" version="%d.%d.%d.%d" processorArchitecture="amd64"/>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges>
    <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
  </requestedPrivileges></security></trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1"><application>
    <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
  </application></compatibility>
</assembly>
""" % VERSION
ENGLISH = 0x409


def pad(data):
    return data + bytes(-len(data) % 4)


def block(key, value=b"", children=(), text=False):
    """One node of a VERSIONINFO tree. Text lengths count UTF-16 units."""
    head = pad(bytes(6) + (key + "\0").encode("utf-16le")) + value
    for child in children:
        head = pad(head) + child
    length = len(value) // 2 if text else len(value)
    return struct.pack("<HHH", len(head), length, int(text)) + head[6:]


def version_info():
    high, low = VERSION[0] << 16 | VERSION[1], VERSION[2] << 16 | VERSION[3]
    # Prerelease flag, Windows NT, application.
    fixed = struct.pack("<13I", 0xFEEF04BD, 0x10000, high, low, high, low,
                        0x3F, 2 if "-" in VERSION_TEXT else 0, 0x40004, 1, 0, 0, 0)
    strings = [block(k, (v + "\0").encode("utf-16le"), text=True) for k, v in STRINGS.items()]
    return block("VS_VERSION_INFO", fixed, [
        block("StringFileInfo", children=[block("040904b0", children=strings, text=True)], text=True),
        block("VarFileInfo", children=[block("Translation", struct.pack("<HH", ENGLISH, 1200))], text=True),
    ])


def resources(ico):
    """Map (type, id) to data. The tray loads icon group 1."""
    result = {}
    count = struct.unpack_from("<H", ico, 4)[0]
    group = struct.pack("<HHH", 0, 1, count)
    for i in range(count):
        entry = ico[6 + 16 * i:22 + 16 * i]
        size, offset = struct.unpack_from("<II", entry, 8)
        result[3, i + 1] = ico[offset:offset + size]
        group += entry[:12] + struct.pack("<H", i + 1)
    result[14, 1] = group
    result[16, 1] = version_info()
    result[24, 1] = MANIFEST
    return result


def section(items):
    """Lay out the type, id and language directories, then the data."""
    kinds = sorted({kind for kind, _ in items})
    ids = {kind: sorted(i for k, i in items if k == kind) for kind in kinds}
    size = 16 + 8 * len(kinds) + sum(16 + 8 * len(ids[k]) for k in kinds) + 24 * len(items)
    entries, data = size, size + 16 * len(items)
    directory = lambda n: struct.pack("<IIHHHH", 0, 0, 0, 0, 0, n)
    root, second, third, leaves, body, fixups = directory(len(kinds)), b"", b"", b"", b"", []
    second_at = 16 + 8 * len(kinds)
    third_at = second_at + sum(16 + 8 * len(ids[k]) for k in kinds)
    for kind in kinds:
        root += struct.pack("<II", kind, 0x80000000 | second_at + len(second))
        second += directory(len(ids[kind]))
        for i in ids[kind]:
            second += struct.pack("<II", i, 0x80000000 | third_at + len(third))
            fixups.append(entries + len(leaves))
            third += directory(1) + struct.pack("<II", ENGLISH, fixups[-1])
            leaves += struct.pack("<IIII", data + len(body), len(items[kind, i]), 0, 0)
            body += items[kind, i] + bytes(-len(items[kind, i]) % 8)
    return root + second + third + leaves + body, fixups


def coff(raw, fixups):
    relocations = b"".join(struct.pack("<IIH", at, 0, 3) for at in fixups)  # ADDR32NB
    symbols = 60 + len(raw) + len(relocations)
    return (struct.pack("<HHIIIHH", 0x8664, 1, 0, symbols, 1, 0, 0)
            + struct.pack("<8sIIIIIIHHI", b".rsrc", 0, 0, len(raw), 60, 60 + len(raw), 0, len(fixups), 0, 0x40000040)
            + raw + relocations + struct.pack("<8sIhHBB", b".rsrc", 0, 1, 0, 3, 0) + struct.pack("<I", 4))


root = Path(__file__).resolve().parent.parent
output = coff(*section(resources((root / "dialtone.ico").read_bytes())))
(root / "rsrc_windows_amd64.syso").write_bytes(output)
print("Wrote version", VERSION_TEXT)
