"""环境自检：Python 依赖 + ARK_API_KEY + 脚本目录。

用法：python doctor.py
退出码 0 表示可以开工；1 表示缺硬依赖（cv2 / numpy / PIL / requests）。
"""
from __future__ import annotations

import importlib
import os
import sys
from pathlib import Path

HARD = ["cv2", "numpy", "PIL", "requests"]
SOFT = ["pypdfium2"]

LABELS = {
    "cv2": "opencv-python",
    "numpy": "numpy",
    "PIL": "Pillow",
    "requests": "requests",
    "pypdfium2": "pypdfium2",
}


def check(mod: str) -> str | None:
    try:
        m = importlib.import_module(mod)
    except Exception as exc:  # noqa: BLE001
        return f"缺失 ({exc.__class__.__name__})"
    return getattr(m, "__version__", "ok")


def main() -> int:
    here = Path(__file__).resolve().parent
    print(f"python      : {sys.version.split()[0]}  ({sys.executable})")
    print(f"scripts dir : {here}")

    missing = []
    for mod in HARD + SOFT:
        state = check(mod)
        tag = "OK " if state else "缺 "
        print(f"{tag}{mod:<11}: {state or '未安装 -> pip install ' + LABELS[mod]}")
        if state is None and mod in HARD:
            missing.append(LABELS[mod])
        elif state is None:
            print("     注意：只在处理 PDF 输入时需要 pypdfium2；直接给图片可忽略")

    key = os.environ.get("ARK_API_KEY")
    if key:
        print(f"ARK_API_KEY : 已设置 (长度 {len(key)})")
    else:
        print("ARK_API_KEY : 未设置 -> Seedream 清污走不了；可改用内置图像模型或先让用户提供 key")

    print("ARK_ENDPOINT: " + os.environ.get("ARK_ENDPOINT", "https://ark.cn-beijing.volces.com/api/v3/images/generations"))

    if missing:
        print("\n缺硬依赖，先装：")
        print("  python -m pip install " + " ".join(missing))
        return 1
    print("\n依赖齐了。下一步：python render_pdf.py / crop_boxes.py -> upscale.py -> seedream.py -> finish.py")
    return 0


if __name__ == "__main__":
    sys.exit(main())
