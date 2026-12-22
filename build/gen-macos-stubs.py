#!/usr/bin/env python3
"""Regenerate build/macos-stubs from the Go toolchain.

The macOS release is cross-built with zig (build/zcc). With cgo, Go links against the
CoreFoundation and Security frameworks and libresolv, and the linker needs a text stub (.tbd) of
each one. These stubs list only the symbols the Go standard library imports, so the build needs
no Apple SDK. Run this script again after a Go update that changes the list.
"""
import glob, os, re, subprocess, sys

root = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip() + "/src"
out = os.path.join(os.path.dirname(os.path.abspath(__file__)), "macos-stubs")
libs = {
    "CoreFoundation": "System/Library/Frameworks/CoreFoundation.framework/CoreFoundation.tbd",
    "Security": "System/Library/Frameworks/Security.framework/Security.tbd",
    "resolv": "usr/lib/libresolv.tbd",
}
syms = {}
for f in glob.glob(root + "/**/*.go", recursive=True):
    if not os.path.isfile(f) or "testdata" in f:
        continue
    for m in re.finditer(r'cgo_import_dynamic\s+\S+\s+(\S+)\s+"([^"]+)"', open(f, errors="ignore").read()):
        name, lib = m.groups()
        for key in libs:
            if key in lib:
                syms.setdefault((key, lib), set()).add(name if name.startswith("_") else "_" + name)
if len(syms) != len(libs):
    sys.exit("expected the imports of %s, found %s" % (sorted(libs), sorted(k for k, _ in syms)))
for (key, install), names in syms.items():
    path = os.path.join(out, libs[key])
    os.makedirs(os.path.dirname(path), exist_ok=True)
    t = "[ arm64-macos ]"
    with open(path, "w") as w:
        w.write("--- !tapi-tbd\ntbd-version: 4\ntargets: %s\ninstall-name: '%s'\ncurrent-version: 1\nexports:\n  - targets: %s\n    symbols: [ %s ]\n...\n" % (t, install, t, ", ".join(sorted(names))))
