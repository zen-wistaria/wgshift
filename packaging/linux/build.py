"""Build CGO-free Linux binaries and native packages from the repository root."""
import os
import re
import subprocess
import sys
import tempfile
from string import Template
from pathlib import Path

version = sys.argv[1] if len(sys.argv) > 1 else "1.2.0-dev"
author = os.environ.get("AUTHOR", "zen-wistaria")
if not re.fullmatch(r"\d+\.\d+\.\d+(?:[-+][a-zA-Z0-9.-]+)?", version) or "'" in author or not author.isprintable():
    raise SystemExit("Invalid build metadata")
subprocess.run([sys.executable, "packaging/notices.py"], check=True)
flags = f"-s -w -X 'wgshift/internal/cli.Version={version}' -X 'wgshift/internal/cli.Author={author}'"
for arch in ("amd64", "arm64"):
    env = {**os.environ, "CGO_ENABLED": "0", "GOOS": "linux", "GOARCH": arch,
           "ARCH": arch, "VERSION": version}
    binary = Path(f"dist/wgshift-linux-{arch}")
    subprocess.run(["go", "build", "-trimpath", "-ldflags", flags,
                    "-o", str(binary), "./cmd/wgshift"], env=env, check=True)
    with tempfile.TemporaryDirectory() as tmp:
        spec = Path(tmp, "nfpm.yaml")
        template = Template(Path("packaging/linux/nfpm.yaml").read_text())
        spec.write_text(template.substitute(ARCH=arch, VERSION=version))
        for fmt in ("deb", "rpm"):
            subprocess.run(["nfpm", "package", "--config", str(spec),
                            "--packager", fmt, "--target", f"dist/wgshift-{arch}.{fmt}"],
                           check=True)
