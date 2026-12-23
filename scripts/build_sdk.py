"""Build against the local SDK checkout. Never download or edit it."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SDK_REFERENCE_REV = "a4f175e067b1b11b3ee8515b5de9d8b02dd1dcce"


def find_sdk_root() -> Path:
    configured = os.environ.get("OLIVE_SDK_ROOT", "").strip()
    candidates = ([Path(configured).expanduser()] if configured else
                  [ROOT.parent / "SDK", ROOT.parent / "designsoft"])
    for directory in candidates:
        if (directory / ".git").exists() and (directory / "go" / "go.mod").is_file():
            return directory.resolve()
    searched = "、".join(str(path.resolve()) for path in candidates)
    raise SystemExit(f"未找到包含 go/go.mod 的 SDK Git 仓库，已检查 {searched}。"
                     "如使用其他目录，请将 OLIVE_SDK_ROOT 指向仓库根目录。")


def build():
    sdk = find_sdk_root()
    actual = subprocess.check_output(["git", "-C", sdk, "rev-parse", "HEAD"], text=True).strip()
    dirty = subprocess.check_output(["git", "-C", sdk, "status", "--porcelain", "--", "go"])
    if actual != SDK_REFERENCE_REV:
        print(f"警告：{sdk} 当前提交 {actual} 与参考提交 {SDK_REFERENCE_REV} 不同，"
              "将继续使用当前版本构建。", file=sys.stderr)
    if dirty:
        print(f"警告：{sdk / 'go'} 有未提交的改动，将使用本地源码继续构建。", file=sys.stderr)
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
