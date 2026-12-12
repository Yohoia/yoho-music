<p align="center">
  <img src="./assets/readme/hero-v2.svg" width="100%" alt="Yoho Music — 使用 Go 1.27 与 MyGo 打造的原生桌面音乐播放器，无 WebView，开箱支持本地音频，支持免构建 JS/TS 插件。">
</p>

<p align="center">
  <a href="./README.md">English</a> · <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://music.yohoia.cn/">官网与交互演示</a> ·
  <a href="https://music.yohoia.cn/#download-section">下载客户端</a> ·
  <a href="#发现页与交互舞台">发现与舞台</a> ·
  <a href="#无限画布与极光悬浮播放条">无限画布与播放条</a> ·
  <a href="#歌词舞台与复古播放器">正在播放</a> ·
  <a href="#核心特性">核心特性</a> ·
  <a href="#插件生态">插件生态</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#架构与开发">架构与开发</a>
</p>

**Yoho Music** 是一款使用 **Go 1.27** 与 **[MyGo](https://github.com/egoist/mygo)**（`v1.0.0-beta.4`）打造的原生桌面音乐播放器 —— **无 WebView、无 Electron**。围绕无侧边栏悬浮外壳、Kubai Line 原生弹簧动效、沉浸式交互封面舞台与自动隐藏的极光液态悬浮播放条构建；开箱即播本地无损音频与 `.lrc` 歌词，静止零空转帧消耗，并可通过免构建的 JavaScript / TypeScript 插件自由扩展任意音乐来源。

---

<a id="发现页与交互舞台"></a>
## 发现页与交互封面舞台

摒弃传统侧边栏，采用浅色纸感与深色哑光双主题外壳，将视觉留给专辑封面与音乐本身。顶部磨砂导航栏集成音源切换、**Spotlight 搜索**（`⌘K`）、**Peek 预览抽屉** 与 **Kubai Line** 原生弹簧图标动效：

- **首页发现舞台：** 首屏为 **私人漫游** 滑动卡组（背景色随当前封面自然融合），下方为合并式 **我的音乐 · 为你推荐** 展开卡片组，以及悬停时从竖长条丝滑展开为 1:1 方形封面的 **推荐歌单** 画廊。
- **歌单 3D 透视轮播：** 无顶栏沉浸式舞台，顶部居中悬浮 `我的` / `收藏` 胶囊切换栏，支持拖拽、滚轮与键盘惯性翻页。

<p align="center">
  <img src="./assets/readme/plate-discovery.png" width="100%" alt="Yoho Music 发现页与交互舞台：无侧边栏悬浮顶栏、私人漫游滑动卡组、展开卡片与底部极光唤醒；竖条展开歌单；深色模式 3D 透视歌单轮播。">
</p>

---

<a id="无限画布与极光悬浮播放条"></a>
## 无限封面画布与极光液态悬浮播放条

- **我喜欢的音乐 · 无限画布：** 默认直达 2D 无限循环封面画布，支持惯性拖拽与滚轮漫游、顶部与底部渐进式毛玻璃模糊、点击封面即刻预览，并配有固定位置 **转一转（Spin Wall）** 浮岛，随时甩动画布随机落点选歌。
- **自动隐藏极光液态播放条：** 启动默认隐藏，暂停闲置 30 秒后自动收回（待机 0 渲染帧）。鼠标移至底部中央区域时，浮现 **72pt 柔和多彩极光迷雾** 与无边框层叠向上双箭头（`︽`）；点击或开始播放时，如水滴般带表面张力平滑展开为深色磨砂波形播放条，支持悬停预览时间戳及收起为 328pt 紧凑律动胶囊。

<p align="center">
  <img src="./assets/readme/plate-canvas-playbar.png" width="100%" alt="Yoho Music 我喜欢的音乐无限画布与 Spin Wall 浮岛，以及自动隐藏悬浮播放条四态演进：底部极光唤醒、液态水滴展开、磨砂波形进度条与紧凑胶囊态。">
</p>

---

<a id="歌词舞台与复古播放器"></a>
## 正在播放 · 逐字歌词舞台与复古播放器

支持逐字同步 **歌词舞台**（封面自动取色动态背景）、全屏封面墙，以及极具质感的 **复古黑胶唱盘** 与 **复古磁带卡座** 播放风格，实时响应播放/暂停机械动画与播放队列。

<p align="center">
  <img src="./assets/readme/plate-players.png" width="100%" alt="Yoho Music 逐字歌词舞台与封面取色动态背景、复古黑胶唱盘播放器与复古磁带卡座播放器。">
</p>

---

<a id="核心特性"></a>
## 核心特性一览

| 模块 | 功能亮点 |
| --- | --- |
| **悬浮原生外壳** | 无侧边栏浅色 / 深色 / 跟随系统主题，顶部磨砂导航栏、**Kubai Line** 图标与原生弹簧动效、**Spotlight 搜索**（`⌘K`）、**Peek 预览抽屉**、音源切换与统一关闭交互。 |
| **发现与封面舞台** | 首页 **私人漫游** 滑动卡组、可展开 **Bento 卡片组**、竖条展方 **推荐歌单**、**3D 透视歌单轮播**（`我的` / `收藏`），以及支持 **转一转** 的 **无限画布** 喜欢列表。 |
| **极光液态播放条** | 启动隐藏 + 暂停 30 秒自动隐藏；底部悬停浮现 72pt 极光迷雾与层叠双箭头，点击后以液态水滴动效展开为磨砂波形播放条与 328pt 紧凑胶囊。 |
| **正在播放与复古样式** | 逐字同步歌词舞台与动态封面背景、封面墙、**黑胶唱盘**与**磁带卡座**风格、队列、随机与循环控制。 |
| **本地曲库与音频引擎** | 原生解码 **MP3**、**FLAC**、**Ogg Vorbis**、**WAV** 及 `.m4a`/`.aac` 中的 **ALAC / FLAC / AAC**，支持内嵌标签/封面与同目录 `.lrc` 歌词；内置流媒体磁盘缓存、暂停/拖拽淡入淡出与响度均衡。 |
| **桌面深度集成** | **macOS 刘海迷你播放器**（悬停展开）、系统托盘控制、媒体快捷键、独立无彩色 **设置窗口**，重启自动恢复完整播放会话。 |
| **离线播客实时字幕** | 基于 [`sherpa-onnx`](https://github.com/k2-fsa/sherpa-onnx) 与 **Qwen3-ASR** 的纯本地实时语音转写，音频数据绝不离开本机。 |
| **多语言支持** | 内置 **简体中文** 与 **English** 界面，并为插件提供原生国际化方案。 |

---

<a id="插件生态"></a>
## 免构建可扩展插件系统

插件只需是 Yoho Music 插件目录（**插件 > + 安装 > 打开插件目录**）中的一个文件夹，包含 `plugin.json` 清单与单个 JS/TS 入口文件。**无需编译构建**，通过内置 MoeJS 运行时跨 macOS / Windows / Linux 通用，且所有网络域名和外部程序权限均须显式声明并经用户授权。

- **社区插件市场与 GitHub 安装：** 在双列 **插件市场** 中直接浏览官方插件注册表与带有 `yoho-music-plugin` 主题的 GitHub 社区插件，在详情弹窗内查看能力清单、权限与更新状态；支持输入 `owner/repo` / 链接安装，或通过 `yoho-music://install-plugin?repo=owner/repo`（开发模式为 `yoho-music-dev://`）一键唤起安装。
- **完整参考模板：** 直接复制 [`examples/demo-plugin`](examples/demo-plugin)，已包含全部插件能力与本地示例数据。

<p align="center">
  <img src="./assets/readme/plate-plugins.png" width="100%" alt="Yoho Music 双列社区插件市场（浅色）与毛玻璃插件详情及权限守卫弹窗（深色）。">
</p>

### 最小插件示例

**`plugin.json`**

```json
{
  "id": "example",
  "name": "Example",
  "version": "1.0.0",
  "minAppVersion": "0.1.8",
  "main": "index.js",
  "icon": "icon.png",
  "playback": "stream",
  "permissions": { "network": ["api.example.com"] },
  "settings": [
    { "key": "apiKey", "label": "API Key", "help": "在你的账号页面获取", "link": "https://example.com/keys" }
  ],
  "navigation": [
    { "builtin": "home" },
    { "title": "排行榜", "page": "charts", "icon": "chart" },
    { "title": "电台", "builtin": "stations" }
  ]
}
```

**`index.js`**

```js
export async function search({ query, kind, offset }) {
  const res = await fetch(
    `https://api.example.com/search?q=${encodeURIComponent(query)}&type=${kind}&offset=${offset}`,
    { headers: { authorization: `Bearer ${host.setting("apiKey")}` } },
  );
  return { tracks: (await res.json()).items.map(toTrack), more: false };
}

export function stream({ id, quality }) {
  return { url: `https://api.example.com/audio/${id}.mp3`, type: "mp3" };
}
```

只需导出音源支持的方法，未导出的能力会在界面中自动隐藏。完整的导出接口、设置控件、国际化与 `host.*` 权限文档请参阅英文版 [README.md · Plugin API Reference](./README.md#plugins)。

---

<a id="快速开始"></a>
## 快速开始

从[官网下载区](https://music.yohoia.cn/#download-section)获取 **macOS 13+** 通用 DMG、**Windows** x64 或 ARM64 便携 ZIP，以及 **Linux** x64 或 ARM64 压缩包。macOS 安装包为尚未取得 Apple 公证的预览构建。下载区提供 SHA-256 校验值。

从源码构建需要 **Go 1.27+** 与 **[Bun](https://bun.sh)**（`mygo` 用于解析 [`mygo.config.ts`](mygo.config.ts)）。

```bash
# 开发模式运行（自动注册 yoho-music-dev:// URL Scheme）
go tool mygo dev

# 打包原生桌面应用到 build/
go tool mygo build

# 静态检查与单元 / UI 测试
go tool mygo vet .
go vet ./...
go test ./internal/...
```

> [!NOTE]
> macOS 签名证书与更新私钥归属应用维护者，详见 [`mygo.config.ts`](mygo.config.ts) 与 [`RELEASING.md`](RELEASING.md)。Bundle ID（`dev.yoho.music`）、URL Schemes（`yoho-music://`、`yoho-music-dev://`）及数据缓存目录均独立隔离于 Yoho Music。

---

<a id="架构与开发"></a>
## 架构与开发

<p align="center">
  <img src="./assets/readme/architecture-v2.svg" width="100%" alt="Yoho Music 三层系统架构图：音源层（internal/local、internal/plugin）驱动核心引擎层（internal/music、internal/player、internal/lyrics、internal/speech），最终呈现于原生 MyGo 桌面外壳（internal/app）。">
</p>

### 目录结构

```text
yoho-music/
├── main.go                    # 应用入口
├── mygo.config.ts             # 应用元信息、URL Scheme、更新密钥与平台打包配置
├── internal/
│   ├── app/                   # 原生 MyGo UI（悬浮外壳、封面舞台、悬浮播放条、歌词舞台、复古样式、刘海、托盘）
│   ├── local/                 # 本地曲库扫描、音频标签/封面解析与格式识别
│   ├── music/                 # 领域模型与通用图片/音频网络工具
│   ├── player/                # 解码器（MP3/FLAC/Ogg/WAV/M4A/AAC）、磁盘缓存、淡入淡出与远程播放控制
│   ├── plugin/                # MoeJS JS/TS 插件宿主、权限守卫、官方市场与 GitHub 安装器
│   ├── lyrics/                # LRC 与逐字时间戳歌词解析器
│   ├── speech/                # 离线播客转写（sherpa-onnx、Qwen3-ASR、Silero VAD）
│   └── i18n/                  # 英文与简体中文文案表
├── examples/demo-plugin/      # 包含示例音频与多语言配置的完整参考插件
├── icon/                      # macOS 分层 AppIcon (.icon) 与托盘图标生成工具
├── resources/                 # 打包用应用图标（icon.png、icon-dev.png）
├── scripts/sherpa/            # sherpa-onnx 原生库打包与签名脚本
├── website/                   # 官网、交互演示与客户端下载入口
└── assets/readme/             # README 视觉展示板与矢量图资源
```

### 离线播客实时字幕（`sherpa-onnx`）

播客收听期间使用 [`sherpa-onnx`](https://github.com/k2-fsa/sherpa-onnx)（`2.0.1`）、**Silero VAD** 与 **Qwen3-ASR** 在本机实时转写字幕。原生动态库按需从本仓库 `sherpa-onnx-<version>` 预发布版本下载（`internal/speech/natives.go`），并通过 SHA-256 校验完整性。

### 版本发布

由 [`.github/workflows/release.yml`](.github/workflows/release.yml) 自动化管理，详见 [`RELEASING.md`](RELEASING.md)。

官网的本地开发、静态部署和下载包维护见[官网维护指南](website/README.md)。

---

## 致谢

- **[MyGo](https://github.com/egoist/mygo)** — 原生 Go UI 与跨平台桌面应用框架
- **[folia-major](https://github.com/chthollyphile/folia-major)** — 歌词舞台动效灵感

## 开源协议

基于 **AGPL-3.0** 协议开源，完整条款见 [LICENSE](LICENSE)。
