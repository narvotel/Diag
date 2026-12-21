"""Run a frozen Diag instance without a server."""
from pathlib import Path
import hashlib
import json
import sys

ROOT = Path(__file__).resolve().parent


def verified_files():
    manifest = json.loads((ROOT / 'manifest.json').read_bytes())
    expected = {f['Path']: f['SHA256'] for f in manifest['Files']}
    if set(expected) != {'checksums.txt', 'README.txt'}:
        raise SystemExit('Invalid control manifest')
    for path, digest in expected.items():
        if hashlib.sha256((ROOT / path).read_bytes()).hexdigest() != digest:
            raise SystemExit('Integrity error: ' + path)
    files = json.loads((ROOT / 'checksums.txt').read_bytes())
    for path, digest in files.items():
        file = (ROOT / path).resolve()
        if ROOT not in file.parents or hashlib.sha256(file.read_bytes()).hexdigest() != digest:
            raise SystemExit('Integrity error: ' + path)
    return files


if __name__ == '__main__':
    files = verified_files()
    sys.dont_write_bytecode = True
    from runtime.session import main
    main(ROOT, files)
