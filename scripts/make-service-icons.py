"""サービスのアイコンを、公式 Ente Auth のソースから app/backend/icons.zip にまとめる。

使い方: python scripts/make-service-icons.py <ente のソース>/mobile/apps/auth/assets
"""
import json
import sys
import zipfile
from pathlib import Path

CHARS = dict(zip("áàâäãéèêëíìîïóòôöúùûüçñřšż", "aaaaaeeeeiiiioooouuuucnrsz"))
CHARS |= {".": "dot", "&": "and", "+": "plus"} | dict.fromkeys("-:'/!_°", "")


def key(title: str) -> str:
    return title.replace(" ", "").lower()


def main(assets: Path) -> None:
    index: dict[str, dict[str, str]] = {}
    files: dict[str, Path] = {}
    missing: list[str] = []

    def add(name: str, folder: str, stem: str, color: str | None) -> None:
        path = assets / f"{folder}-icons" / "icons" / f"{stem}.svg"
        if not path.is_file():
            missing.append(path.name)
            return
        file = f"{folder}/{stem}.svg"
        files[file] = path
        index[name] = {"file": file, "color": (color or "").lower()}

    # 選び方は公式の icon_utils.dart と同じ。同じ名前なら custom を優先する
    for icon in json.loads((assets / "simple-icons/_data/simple-icons.json").read_text("utf-8")):
        name = key(icon["title"])
        add(name, "simple", icon.get("slug") or "".join(CHARS.get(c, c) for c in name), icon["hex"])
    for icon in json.loads((assets / "custom-icons/_data/custom-icons.json").read_text("utf-8"))["icons"]:
        name = key(icon["title"])
        for each in [name, *map(key, icon.get("altNames") or [])]:
            add(each, "custom", icon.get("slug") or name, icon.get("hex"))

    target = Path(__file__).parent.parent / "app/backend/icons.zip"
    with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as out:
        def put(name: str, data: bytes) -> None:
            info = zipfile.ZipInfo(name)  # 日時を固定し、同じ材料なら同じ zip にする
            info.compress_type = zipfile.ZIP_DEFLATED
            out.writestr(info, data)

        put("index.json", json.dumps(index, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())
        for name, path in sorted(files.items()):
            put(name, path.read_bytes())
    print(f"名前 {len(index)} / 絵 {len(files)} / {target.stat().st_size / 1e6:.1f} MB / 見つからない絵: {missing}")


main(Path(sys.argv[1]))
