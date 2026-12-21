"""Optional black-box cross-check. Read the historical rule literal without importing the project."""
import argparse
import ast
import json
import pathlib
import urllib.request


def get(port, name):
    with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/{name}", timeout=5) as response:
        return json.load(response)


def check(port, path):
    source = ast.parse(path.read_text(encoding="utf-8-sig"))
    matrix = next(ast.literal_eval(n.value) for n in source.body
                  if isinstance(n, ast.AnnAssign) and getattr(n.target, "id", None) == "CONNECTION_RULES")
    profile = get(port, "catalog")["profile"]
    kinds = {entry["key"] for entry in profile["types"]}
    assert set(matrix) == kinds
    rules = profile["policy"]["rules"]
    pairs = {(r["from"], r["to"]): r["state"] for r in rules if r["to"] in kinds}
    expected = {(src, dst): "allow" if dst in targets else "deny"
                for src, targets in matrix.items() for dst in kinds}
    assert pairs == expected
    return {"types": len(kinds), "pairs": len(expected), "allowed": list(pairs.values()).count("allow"),
            "mismatches": [], "otherRules": len(rules) - len(expected)}


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("rules", type=pathlib.Path)
    parser.add_argument("--port", type=int, default=9317)
    args = parser.parse_args()
    print(json.dumps(check(args.port, args.rules), indent=2))
