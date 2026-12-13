# 工具弹层卡片图片目录

卡片图片区使用 16:9 比例。建议图片处理为 512×288 像素，并保存为约 10 KB 的 WebP。图片铺满画布，避免额外边框和方图留白。

把图片放在路由对应的目录中，并使用与目录相同的文件名和 `.webp` 扩展名。弹层会按工具路由自动匹配图片，图片加入后不需要修改导航配置。

| 路由 | 图片路径 |
| --- | --- |
| `/tools` | `overview/overview.webp` |
| `/tools/schwalbe-tire-selector` | `schwalbe-tire-selector/schwalbe-tire-selector.webp` |
| `/tools/brand-wheelset-spoke-specs` | `brand-wheelset-spoke-specs/brand-wheelset-spoke-specs.webp` |
| `/tools/spoke-length-calculator` | `spoke-length-calculator/spoke-length-calculator.webp` |
| `/tools/spoke-lacing-topology-simulator` | `spoke-lacing-topology-simulator/spoke-lacing-topology-simulator.webp` |
| `/tools/dynamic-tire-pressure-calculator` | `dynamic-tire-pressure-calculator/dynamic-tire-pressure-calculator.webp` |
| `/tools/tire-rim-width-compatibility-engine` | `tire-rim-width-compatibility-engine/tire-rim-width-compatibility-engine.webp` |
| `/tools/tire-size-marking-converter` | `tire-size-marking-converter/tire-size-marking-converter.webp` |
| `/tools/freehub-cassette-fitment-engine` | `freehub-cassette-fitment-engine/freehub-cassette-fitment-engine.webp` |
| `/tools/valve-length-fitment-calculator` | `valve-length-fitment-calculator/valve-length-fitment-calculator.webp` |
| `/tools/spoke-stress-relief-mechanics` | `spoke-stress-relief-mechanics/spoke-stress-relief-mechanics.webp` |

例如，辐条长度计算器的图片路径为 `spoke-length-calculator/spoke-length-calculator.webp`，尺寸为 512×288 像素。卡片名称继续读取现有的 20 语种翻译。目录还没有图片时，会显示对应的工具图标。
