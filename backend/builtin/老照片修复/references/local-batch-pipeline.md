# 一批扫描件：本地脚本流程

画布内不能执行脚本，本技能包里的文件只读。用户手里是一整张 A4 扫描 PDF（里面有多张纸质老照片）或者几十张翻拍件时，画布逐张上传修图既慢又容易前后不一致，建议把 `scripts/` 里的脚本下载到本地跑，再把成品导回影策。

脚本来源：`old-photo-restoration-notes`（MIT），与 PI-Desktop 版「老照片修复」技能包同一份实现。下载方式：技能详情里逐个打开 `scripts/` 下的文件另存，或在技能来源目录整体取包。

## 需要什么

- Python 3.10+
- `python -m pip install -r scripts/requirements.txt`（numpy、opencv-python、Pillow、requests、pypdfium2）
- 火山方舟 API Key，放环境变量 `ARK_API_KEY`（PowerShell：`$env:ARK_API_KEY="..."`）
- 先跑 `python scripts/doctor.py` 自检：依赖、Key、脚本目录一次看清

## 五步流水线

```bash
# 1) PDF → 300dpi 页面图（每个页一次，--page N）
python scripts/render_pdf.py scan.pdf -o work/page.png --dpi 300

# 2) 定位并裁出每张照片
#    有每张照片的截图模板时：
python scripts/extract_crops.py work/page.png --screens screens/ -o work/crops/
#    没有模板时：先用 --box 试裁一张，看图确认坐标准确再批量
python scripts/crop_boxes.py work/page.png -o work/crops/ --box 120,340,900,1200 --box 950,340,1700,1250

# 3) 放大（必须，铁律 1：放大后再送模型）
python scripts/upscale.py work/crops/ -o work/up/ --scale 2.5

# 4) 清污：先跑 1 张给用户确认
python scripts/seedream.py restore work/up/ -o work/restored/ --model pro --limit 1
#    --dry-run 只打印请求内容不花钱；确认后去掉 --limit 批量

# 5) 后处理：柔化 + 颗粒，并拼一张前后对比
python scripts/finish.py soften work/restored/ -o work/final_bw/
python scripts/finish.py sheet work/up/ work/restored/ work/final_bw/ -o work/compare.png --labels 原图,修复,成品

# 可选：上色（第二道生成），然后降饱和混回黑白
python scripts/seedream.py color work/restored/ -o work/colored/
python scripts/finish.py mute work/colored/ work/final_bw/ -o work/final_color/
```

`seedream.py` 是幂等的：输出文件已存在就跳过，中断后重跑不会重复计费。默认 2K、串行提交，避免被限流。

## 参数与成本

| 项 | 值 |
| --- | --- |
| 放大 | Lanczos ×2.5 + 轻微锐化（`addWeighted(1.2, blur σ=1.5, -0.2)`） |
| 内嵌提示词 | 与 `references/restore-prompts.md` 的主力模板一致，脚本已写死 |
| 后处理默认 | blur 1.1／contrast 0.03／grain 2.2／lift 1；远景合影用 blur 1.4／contrast 0.06 |
| 单张耗时 | 15~40 秒（Seedream pro） |
| 单张费用 | 约 0.25 元 |
| 11 张全流程 | 约 20 分钟、5~10 元 |

## 跑完之后

- 成品是黑白 PNG，宽 1400~2000px，打 6 寸足够；要更大就提高 `--scale` 并确认输出档位。
- 把成品和 `compare.png` 一起导回影策，作为画布节点交付；不要在画布上再修一遍（铁律 2）。
- 家庭照片不要推到公开仓库；脚本目录已在 .gitignore 排除图片。

## 什么时候仍应该留在画布

只有一两张、而且是翻拍件时，画布更快：参考图直送图生图模型，配 `references/restore-prompts.md` 的模板即可，不需要拆图与降级后的后处理。
