"""Collect licenses from the actual Go build graph for both release targets."""
import os
import subprocess
from pathlib import Path

def go(*args, **env):
    return subprocess.check_output(["go", *args], env={**os.environ, **env}, text=True).strip()

modules = {}
for target in ("windows", "linux"):
    listing = go("list", "-deps", "-tags=load_wgnt_from_rsrc", "-f",
                 "{{if .Module}}{{.Module.Path}} {{.Module.Version}}|{{.Module.Dir}}{{end}}",
                 "./cmd/wgshift", GOOS=target, GOARCH="amd64", CGO_ENABLED="0")
    for line in listing.splitlines():
        if "|" in line and not line.startswith("wgshift "):
            name, path = line.split("|", 1)
            modules[name] = Path(path)
modules["Go"] = Path(go("env","GOROOT"))
modules["wgshift"] = Path(".")
Path("dist").mkdir(exist_ok=True)
with Path("dist/THIRD-PARTY.txt").open("w", encoding="utf8", newline="\n") as out:
    for name, root in sorted(modules.items()):
        # Go modules may use lowercase names even on case-sensitive filesystems.
        files = {p.name.casefold(): p for p in sorted(root.iterdir()) if p.is_file()}
        license_file = next((files[f] for f in ("license", "license.txt", "license.md", "copying")
                             if f in files), None)
        if not license_file:
            raise SystemExit(f"No license found for {name}")
        print(name, "=" * len(name), license_file.read_text(encoding="utf8"), "", sep="\n", file=out)
