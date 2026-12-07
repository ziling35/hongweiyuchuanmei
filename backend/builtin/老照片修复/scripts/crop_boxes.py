"""按给定像素框从整页图裁出每张照片（没有截图模板时用本脚本）。

用法：
    python crop_boxes.py work/page.png -o crops/ --box 120,340,900,1200 --box 950,340,1700,1250
    python crop_boxes.py work/page.png -o crops/ --json my_boxes.json

--box 的格式是 x0,y0,x1,y1（整页图上的绝对像素坐标，左上/右下）。
--json 的格式同 extract_crops.py 产出的 boxes.json：
    { "photo_01": { "box": [x0, y0, x1, y1] }, ... }
"""
from __future__ import annotations

import argparse
import json
from pathlib import Path

import cv2
import numpy as np


def imread_any(path: Path) -> np.ndarray:
    buf = np.fromfile(str(path), dtype=np.uint8)
    img = cv2.imdecode(buf, cv2.IMREAD_COLOR)
    if img is None:
        raise ValueError(f"读不出图片: {path}")
    return img


def imwrite_any(path: Path, img: np.ndarray) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    ok, buf = cv2.imencode(path.suffix or ".png", img)
    if not ok:
        raise ValueError(f"写不出图片: {path}")
    buf.tofile(str(path))


def parse_box(text: str) -> list[int]:
    parts = [p.strip() for p in text.replace(";", ",").split(",") if p.strip()]
    if len(parts) != 4:
        raise SystemExit(f"--box 需要 x0,y0,x1,y1 四个整数，收到: {text!r}")
    return [int(round(float(v))) for v in parts]


def main() -> None:
    ap = argparse.ArgumentParser(description="按像素框裁图")
    ap.add_argument("page")
    ap.add_argument("-o", "--out", default="crops")
    ap.add_argument("--box", action="append", default=[], help="x0,y0,x1,y1，可重复")
    ap.add_argument("--json", default=None, help="boxes.json 路径")
    args = ap.parse_args()

    page = imread_any(Path(args.page))
    out = Path(args.out)
    items: list[tuple[str, list[int]]] = []

    if args.json:
        raw = json.loads(Path(args.json).read_text(encoding="utf-8"))
        for name, val in raw.items():
            box = val["box"] if isinstance(val, dict) else val
            items.append((Path(name).stem, [int(v) for v in box]))
    for i, b in enumerate(args.box, 1):
        items.append((f"photo_{i:02d}", parse_box(b)))

    if not items:
        raise SystemExit("没有可裁的框：用 --box 或 --json 指定")

    boxes = {}
    for name, box in items:
        x0, y0, x1, y1 = box
        x0, y0 = max(0, x0), max(0, y0)
        x1, y1 = min(page.shape[1], x1), min(page.shape[0], y1)
        if x1 - x0 < 16 or y1 - y0 < 16:
            print(f"[skip] {name} 框太小或越界: {[x0, y0, x1, y1]}")
            continue
        imwrite_any(out / f"{name}.png", page[y0:y1, x0:x1])
        boxes[f"{name}.png"] = {"box": [x0, y0, x1, y1]}
        print(f"{name}.png  {x1 - x0}x{y1 - y0}")

    out.mkdir(parents=True, exist_ok=True)
    (out / "boxes.json").write_text(json.dumps(boxes, ensure_ascii=False, indent=1), encoding="utf-8")


if __name__ == "__main__":
    main()
