from pathlib import Path

roots = [
    Path("pkg/model"),
    Path("pkg/model_nocache"),
]

changed = 0
for root in roots:
    if not root.exists():
        continue
    for path in root.rglob("*.go"):
        text = path.read_text(encoding="utf-8")
        if "sql.Null" not in text or '"database/sql"' in text:
            continue
        if 'import (\n\t"context"' not in text:
            raise SystemExit(f"unexpected import layout: {path}")
        text = text.replace(
            'import (\n\t"context"',
            'import (\n\t"context"\n\t"database/sql"',
            1,
        )
        path.write_text(text, encoding="utf-8", newline="")
        changed += 1

print(f"fixed {changed} files")
