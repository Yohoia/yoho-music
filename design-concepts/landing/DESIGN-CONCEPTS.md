# Yoho Music 官网 Landing Page 三方向创意设计稿

严格按照 `oil-ui-pro (0.35.2)` 的方向探索、三方向差异检验、同屏对比页（`build_explorer.py`）与真实浏览器截图自检（`shoot.mjs`）流程完成。所有产物均位于 `design-concepts/landing/`，**未改动 `website/` 生产代码，未执行 `git push`，无任何上游 `mygo-music` 痕迹**。

---

## 一、三个创意方向的定位与核心亮点

### 方向 01 · 纸面唱片行（Liner Notes）
- **核心概念**：把 Yoho Music「无 WebView 原生安静、本地曲库原样保留」的产品气质，转化为一张可翻阅、可试听的精装实体黑胶唱片内页。
- **视觉体系**：暖纸米白画布 `#F7F3EC`（承接 Yoho 官标 Y 标底色 `#F5E8DC`）+ 浓墨黑 `#171614` + 唱片朱红 `#B2311E`；出版级宋体/衬线（`Songti SC` / `New York`）搭配 `PingFang SC` 正文与 `SF Mono` 目录编号。
- **首屏骨架与整页节奏**：通栏刊头上下堆叠 → 实体封套 4 视图原生舞台（内置灵动悬浮波形条）→ 零图标 `1px` 多格式高解析目录清单（点击联动本地文件夹解码视图）→ 3D 封面高光与 `Flow / Steps / Tilt` 互动舞台 + 黑胶/磁带双图错落 → 硬边深墨反色专章（可展开 macOS 刘海播放器 + `sherpa-onnx` / `Qwen3-ASR` 离线播客字幕）→ MoeJS 沙箱插件附册 → 唱片版权页式下载结尾。
- **适合场景**：强调东方克制品位、实体唱片器物感与「安静听歌」人文调性的品牌官网。

### 方向 02 · 声学暗房（Acoustic Chamber）
- **核心概念**：以深夜 Hi-Fi 声学暗房 × macOS 原生液态玻璃打造「画面即界面」首屏，让访客打开网页的第一秒就置身 Yoho Music 真实的深靛蓝沉浸听音空间。
- **视觉体系**：深靛声学黑 `#070B16`（取自真实 Now Playing 截图色场）+ 液态毛玻璃面块 + 冰钴蓝 `#78A6FF`；Apple 硬件级超轻字重 `SF Pro Display (300/500)` + `SF Mono` 声学刻度。
- **首屏骨架与整页节奏**：顶置真实可点击展开的 **macOS 刘海播放器** + 居中液态玻璃听音窗（指针驱动 3D 封面高光、实时 `Flow / Steps / Tilt` 歌词切换、底部悬浮波形条）→ 零 WebView 硬件静音标尺 + 浅色原生曲库实图对比 → 黑胶/磁带/歌词双机位画廊 + 满屏封面墙条带 → 离线声学隔离字幕舱（`0 Bytes Uploaded`）→ Hi-Fi 声源插槽式 MoeJS 插件权限切换器 → 柔光地平线下载舱。
- **适合场景**：主打 Apple 原生 AppKit 高级质感、暗房声学沉浸体验与 macOS 硬件特性（刘海 / 3D 高光 / 液态玻璃）的产品发布页。

### 方向 03 · 瑞士厂牌排印（Kinetic Grid）
- **核心概念**：跳出音乐软件官网常见的暗黑玻璃与复古套路，借瑞士国际主义平面排印与先锋唱片厂牌语言，用满版巨字、0px 建筑网格与动态示波波形直呈 Go 1.27 + MyGo 的工程精密感。
- **视觉体系**：冷建筑灰白 `#F3F4F2` + 纯白 `#FFFFFF` + 纯黑 `#0C0D0E` + 音频示波翠绿 `#00703A`；`DIN Condensed` 超窄高展示体 + `Helvetica Neue` / `PingFang SC` + `Menlo` 工程等宽。
- **首屏骨架与整页节奏**：0px 瑞士建筑顶栏 → 满版巨型中英排印（`NATIVE SOUND.`）+ 全宽动态示波波形交互台（切换「本地无损 / 网易云插件 / 播客离线转写」实时重塑波形、解码链路与原生预览图）→ 三段式 `INPUT → ENGINE → OUTPUT` 管线横格 → 2:3 不对称原生界面检视画廊（含 3D 封面高光与歌词律动标本盒）→ 纯黑高对比反白实验带（刘海原理图 + 离线 ASR 时间码矩阵）→ 零图标 `1px` MoeJS 权限白名单规格表 → 超大海报式 `GET YOHO MUSIC.` 结尾。
- **适合场景**：突出独立开源工程极客范、辨识度拉满且极具设计奖气质的先锋品牌官网。

---

## 二、离线预览与截图绝对路径

### 1. 三方向同屏对比页（推荐老板优先打开）
- 同屏交互对比页（单文件离线自包含，支持并排/单屏/实际尺寸切换）：
  `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/style-explorer.html`

### 2. 三套独立可交互设计稿 HTML
- 方向 01（纸面唱片行 · Liner Notes）：
  `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/01-liner-notes.html`
- 方向 02（声学暗房 · Acoustic Chamber）：
  `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/02-acoustic-chamber.html`
- 方向 03（瑞士厂牌排印 · Kinetic Grid）：
  `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/03-swiss-label.html`

### 3. 真实浏览器渲染截图（均已通过 `shoot.mjs` 0 报错 / 0 溢出 / 0 坏图 / 0 对比度告警校验）
- 三方向首屏并排总览图：
  `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/explore/sheet.png`
- 桌面端 (1440×900) + 移动端 (390×844) 六联总览图：
  `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/sheet.png`
- 各方向整页长截图（Desktop Full Page）：
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/full/01-liner-notes.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/full/02-acoustic-chamber.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/full/03-swiss-label.png`
- 各方向独立视口截图（Desktop & Mobile）：
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/01-liner-notes-1440x900.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/01-liner-notes-390x844.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/02-acoustic-chamber-1440x900.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/02-acoustic-chamber-390x844.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/03-swiss-label-1440x900.png`
  - `/Users/yohoia/orca/workspaces/yoho-music/landing-page-concepts/design-concepts/landing/shots/viewport/03-swiss-label-390x844.png`

---

## 三、验收说明
- 真实浏览器自动化检验（`oil-ui-pro/scripts/shoot.mjs`）：3 套设计稿在桌面端（1440×900）、移动端（390×844）与整页长图均实现 **0 控制台错误、0 横向溢出、0 破图、0 可读性对比度 lint 告警**。
- 评审方式说明：因本次为单 Worker 独立执行（未派发额外评审子 Agent），已完成真实截图人工逐屏自检与对比度/孤字精修（注：未执行独立子 Agent 盲审）。
