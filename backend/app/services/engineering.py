"""Local SDK boundary. Requests never contain caller-supplied grants."""
import json
import os
import subprocess
from pathlib import Path


class SDKError(ValueError):
    pass


def invoke(op, **payload):
    binary = Path(__file__).resolve().parents[1] / "bin" / (
        "engineering.exe" if os.name == "nt" else "engineering"
    )
    try:
        result = subprocess.run(
            [str(binary)], input=json.dumps({"op": op, **payload}, ensure_ascii=False).encode(),
            capture_output=True, timeout=75, check=True,
            creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
        )
        response = json.loads(result.stdout)
    except FileNotFoundError as exc:
        raise SDKError("缺少工程适配程序，请运行 python scripts/build_sdk.py") from exc
    except (OSError, ValueError, subprocess.SubprocessError) as exc:
        raise SDKError(f"SDK {op} 调用失败：{exc}") from exc
    if response.get("error"):
        raise SDKError(response["error"][:1500])
    return response["data"]
