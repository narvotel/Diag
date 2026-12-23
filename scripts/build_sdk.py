"""Build against the reviewed local SDK checkout. Never download or edit it."""
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SDK_REV = "a4f175e067b1b11b3ee8515b5de9d8b02dd1dcce"


def build():
    sdk = Path(os.environ.get("OLIVE_SDK_ROOT", ROOT.parent / "designsoft")).resolve()
    actual = subprocess.check_output(["git", "-C", sdk, "rev-parse", "HEAD"], text=True).strip()
    dirty = subprocess.check_output(["git", "-C", sdk, "status", "--porcelain", "--", "go"])
    if actual != SDK_REV or dirty:
        raise SystemExit(f"需要干净的 SDK {SDK_REV}，请检查 OLIVE_SDK_ROOT")
    source = ROOT / "sdkbridge"
    output = ROOT / "backend/app/bin" / ("engineering.exe" if os.name == "nt" else "engineering")
    output.parent.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory() as directory:
        mod = Path(directory) / "bridge.mod"
        mod.write_text((source / "go.mod").read_text() +
                       "\nreplace designsoft.dev/sdk => " + json.dumps((sdk / "go").as_posix(), ensure_ascii=False) + "\n",
                       encoding="utf-8")
        subprocess.run([os.environ.get("GO", "go"), "build", "-trimpath", "-mod=mod",
                        f"-modfile={mod}", "-o", output, "."], cwd=source, check=True,
                       env={**os.environ, "GOWORK": "off", "GOPROXY": "off", "GOTOOLCHAIN": "local"})


if __name__ == "__main__":
    build()
