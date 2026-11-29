#!/usr/bin/env python3
import pathlib, re, sys
ROOT = pathlib.Path(__file__).resolve().parents[1]
LINK_RE = re.compile(r"\[[^\]]+\]\(([^)#]+)(?:#[^)]*)?\)")

def validate(root: pathlib.Path = ROOT) -> list[str]:
    errors = []
    spec = root / "specs" / "roaming-consent-spec.md"
    rc_ids = set(re.findall(r"\bRC-[A-Z]+-\d{3}\b", spec.read_text())) if spec.is_file() else set()
    if len(rc_ids) < 31:
        errors.append(f"expected >=31 RC-* IDs, found {len(rc_ids)}")
    for md in root.rglob("*.md"):
        if ".git" in md.parts:
            continue
        for m in LINK_RE.finditer(md.read_text(encoding="utf-8")):
            t = m.group(1).strip()
            if not t.startswith(("http://", "https://", "mailto:")) and not (md.parent / t).resolve().exists():
                errors.append(f"{md.relative_to(root)}: broken link -> {t}")
    return errors

if __name__ == "__main__":
    e = validate()
    if e:
        print("\n".join(e), file=sys.stderr)
        sys.exit(1)
    print("OK: consent docs & 31 RC-* requirements verified.")
