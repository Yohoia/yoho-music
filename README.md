<p align="center">
  <img src="./assets/readme/hero.svg" width="100%" alt="Yoho Music — a native desktop music player written in Go 1.27 and MyGo with no WebView. Local files out of the box, everything else from JS/TS plugins.">
</p>

<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="#features">Features</a> ·
  <a href="#plugins">Plugins</a> ·
  <a href="#podcast-captions">Podcast Captions</a> ·
  <a href="#architecture--development">Architecture</a> ·
  <a href="#license">License</a>
</p>

<p align="center">
  <img src="./assets/readme/showcase.png" width="100%" alt="Six real Yoho Music views rendered by the native MyGo engine: Home Discovery Stage with Radio deck and aurora reveal, Playlists 3D Coverflow, Liked Songs Infinite Canvas with floating frosted Playbar, Now Playing word-by-word lyric stage, Retro Vinyl turntable player, and Retro Cassette deck player.">
</p>

**Yoho Music** is a native desktop music player written in **Go 1.27** with **[MyGo](https://github.com/egoist/mygo)** (`v1.0.0-beta.4`) — **no WebView, no Electron**. Built around a sidebarless floating shell, native spring motion, interactive cover stages, and an auto-hiding frosted waveform Playbar, it plays your local audio library out of the box with embedded tags, artwork, and `.lrc` lyrics, stays completely idle when nothing moves, and extends to any music service through zero-build JavaScript or TypeScript plugins.

---

## Quick Start

Requires **Go 1.27+** and **[Bun](https://bun.sh)** (used by `mygo` to evaluate [`mygo.config.ts`](mygo.config.ts)). Target platforms: **macOS 13+**, **Windows**, and **Linux**.

```bash
# Run in development (registers the yoho-music-dev:// URL scheme)
go tool mygo dev

# Package a native application bundle into build/
go tool mygo build

# Static checks and unit / UI tests
go vet ./...
go test ./internal/...
```

> [!NOTE]
> The macOS signing identity and update signing key belong to the app owner — see [`mygo.config.ts`](mygo.config.ts) and [`RELEASING.md`](RELEASING.md). Bundle identifier (`dev.yoho.music`), URL schemes (`yoho-music://` and `yoho-music-dev://`), and data/cache directories are scoped to Yoho Music.

---

<a id="features"></a>
<p align="center">
  <img src="./assets/readme/section-features.svg" width="100%" alt="01 Built for Native Listening — floating shell, interactive cover stages, lyric stage, macOS notch, and on-device podcast captions.">
</p>

| Area | What Yoho Music includes |
| --- | --- |
| **Floating Native Shell** | Sidebarless achromatic paper &amp; dark UI with a frosted top-bar masthead, **Kubai Line** icons with native spring motion, **Spotlight Search** (`⌘K`), **Peek** preview drawer, source switcher, and unified close controls. |
| **Discovery &amp; Cover Stages** | Home **Personal Radio** swipe card stack, expandable **Bento Deck**, strip-to-square **Playlist Showcase**, **3D Coverflow** Playlists (`Mine` / `Saved`), and an **Infinite Canvas** Liked Songs cover wall with momentum pan/wheel, click-to-preview, and **Spin Wall**. |
| **Floating Liquid Playbar** | Hidden at launch and auto-hides after 30s of paused inactivity; hovering the bottom edge reveals a pastel aurora mist and cascading upward chevrons that morph smoothly into a frosted dark waveform scrubber and collapsible compact capsule. |
| **Now Playing &amp; Retro Decks** | Word-by-word synced lyric stage with dynamic cover backdrops, full-screen cover wall, **Retro Vinyl** turntable and **Retro Cassette** deck styles, queue, shuffle, and repeat. |
| **Local Library &amp; Audio Engine** | Plays **MP3**, **FLAC**, **Ogg Vorbis**, **WAV**, and **ALAC / FLAC / AAC** in `.m4a` and `.aac` with embedded tags, artwork, and sidecar `.lrc` lyrics, plus on-disk stream cache, pause/seek crossfades, and loudness normalization. |
| **Desktop Integration** | **macOS Notch** mini player (expands on hover), system tray controls, hardware media keys, achromatic **Settings** window, light/dark/system themes, and full session restore on relaunch. |
| **On-Device Captions** | Real-time podcast transcription running locally via [`sherpa-onnx`](https://github.com/k2-fsa/sherpa-onnx) and **Qwen3-ASR** — audio never leaves your machine. |
| **Languages** | Built-in **English** and **Simplified Chinese (简体中文)** UI, with first-class localization support for plugins. |

---

<a id="plugins"></a>
<p align="center">
  <img src="./assets/readme/section-plugins.svg" width="100%" alt="02 Extensible Plugin System — one folder, plugin.json, and JS/TS with zero build step and scoped permissions.">
</p>

A plugin is just a folder inside Yoho Music's `plugins` directory (**Plugins > + Install > Show Plugins Folder**) containing a `plugin.json` manifest and a single JavaScript or TypeScript entry file. There is **nothing to build**, the same plugin runs across macOS, Windows, and Linux inside the embedded MoeJS runtime, and every host network domain or external binary must be explicitly declared.

- **Community Plugin Market &amp; GitHub Install:** Browse curated plugins in the 2-column **Plugins** market (backed by the official plugin registry and the `yoho-music-plugin` GitHub topic), inspect details and updates in-app, install by `owner/repo` or URL, or link with `yoho-music://install-plugin?repo=owner/repo` (`yoho-music-dev://` during `mygo dev`).
- **Start from a working reference:** Copy [`examples/demo-plugin`](examples/demo-plugin) — it implements every plugin capability with sample data.

### Minimal Plugin Example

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
    { "key": "apiKey", "label": "API Key", "help": "From your account page", "link": "https://example.com/keys" }
  ],
  "navigation": [
    { "builtin": "home" },
    { "title": "Charts", "page": "charts", "icon": "chart" },
    { "title": "Stations", "builtin": "stations" }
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

Export only the functions your source supports — each takes one parameter object and returns a value or Promise. Any unexported capability is automatically omitted from the UI.

<details>
<summary><strong>Plugin Exports API Reference</strong> — accounts, catalog, playlists, podcasts, stations, lyrics, stream &amp; remote playback</summary>

| Export | Parameters | Returns |
| --- | --- | --- |
| `signIn`, `signOut`, `account` | | `{id, name, imageUrl, page}`; `account` returns `null` when signed out. `page` opens as **My Page** in the account menu |
| `setSetting` | `{key, value}` | |
| `home` | | `Browse` |
| `browse` | `{page}` | `Browse` |
| `search` | `{query, kind, offset}` (`tracks`, `albums`, `artists`, `playlists`, `shows`) | `{tracks / albums / ..., more}` |
| `suggest` | `{query}` | `[string]` |
| `recent` | | `[Track]` |
| `played` | `{id}` | |
| `liked` | `{offset}` | `{tracks, more}` |
| `isLiked` | `{ids}` | `{id: bool}` |
| `like`, `likeEpisode` | `{id, on}` | `like` for songs; `likeEpisode` for episodes (hides heart if omitted) |
| `album` | `{id}` | `{album, tracks}` |
| `artist` | `{id}` | `{artist, tracks, albums}` |
| `saveAlbum`, `followArtist`, `savePlaylist`, `subscribeShow` | `{id, on}` | |
| `savedAlbums` | `{offset}` | `{albums, more}` |
| `playlists` | | `[Playlist]` |
| `playlist` | `{id}` | `Playlist` with `tracks` |
| `createPlaylist` | `{name}` | `Playlist` |
| `renamePlaylist` | `{id, name}` | |
| `deletePlaylist` | `{id}` | |
| `addToPlaylist`, `removeFromPlaylist` | `{id, trackIds}` | |
| `movePlaylistTrack` | `{id, from, to}` | |
| `shows` | | `[Show]` |
| `show` | `{id, offset}` | `{show, episodes, more}` |
| `stations` | | `[Station]` |
| `stationNext` | `{id}` | `[Track]` |
| `comments` | `{trackId, offset}` | `{comments, total, more}` |
| `likeComment` | `{trackId, commentId, on}` | |
| `postComment` | `{trackId, text}` | `Comment` |
| `lyrics` | `{id}` | `{lrc, translation}`, or `{lines}` with timed `words` |
| `stream` | `{id, quality}` | `{url, type, headers, size, gain, peak}` where `type` is `mp3`, `flac`, `ogg`, `wav`, `m4a` (ALAC/FLAC/AAC-LC, whole or fragmented DASH), or `aac` (ADTS) |
| `remotePlay` | `{ids, start, position}` | |
| `remotePause`, `remoteResume` | | |
| `remoteSeek` | `{position}` | |
| `remoteVolume` | `{percent}` | |
| `remoteState` | | `{playing, trackId, position, duration, volume, device}` or `null` |
| `remoteDevices` | | `[{id, name, active}]` |
| `remoteUse` | `{deviceId}` | |

#### Data Shapes, Artwork Sizing &amp; Navigation

- **JSON schemas:** Defined in [`internal/music/music.go`](internal/music/music.go). All durations and timestamps are in milliseconds.
- **`Browse` pages:** `{title, subtitle, imageUrl, description, sections}`. Sections can hold `tracks`, `albums`, `artists`, `playlists`, `shows`, `stations`, `links` (`{title, subtitle, imageUrl, page}`), `morePage`, and `empty`. The first `tracks` section on Home leads as the daily picks card (`pageTitle` overrides its header). A show's `publisherPage` opens its publisher's `browse` page.
- **Responsive `imageUrl`:** Use `{size}` (or `%7Bsize%7D`), e.g. `https://img.example.com/cover.jpg?param={size}y{size}`. Yoho Music substitutes the rendered pixel width (`40` in rows, `600` in Now Playing). Requires `minAppVersion: "0.1.20"`. Otherwise return ~800px covers.
- **Playlists:** `mine: true` lists under **My Playlists**; `mine: true` + `fixed: true` marks source-managed playlists (read-only).
- **`navigation`:** Ordered top-bar navigation entries using `page` (custom `browse` page) or `builtin` (`home`, `liked`, `savedAlbums`, `stations`, `shows`). Up to four stations render as the lead swipe deck on Home; more render as a grid.
- **`icon` &amp; `minAppVersion`:** Square PNG/JPEG/WebP ≥ 120px in the plugin folder (falls back to GitHub owner avatar or initial). `minAppVersion` blocks installs on older app versions (≥ `0.1.8`).
- **Playback modes &amp; error codes:** `"playback": "stream"` streams via `stream()`; `"playback": "remote"` delegates playback to `remote*` exports. Throw an `Error` with `.code` set to `signIn`, `setup`, `unavailable`, or `unsupported` to trigger native prompts.

</details>

<details>
<summary><strong>Native Setting Controls &amp; Plugin Localization</strong> — password, boolean, select controls and <code>locales/*.json</code></summary>

#### Setting Controls

Settings support an optional `type` (`text`, `password`, `boolean`, `select`). `host.setting(key)` and `setSetting({key, value})` always use strings:

```json
{
  "settings": [
    { "key": "password", "label": "Password", "type": "password" },
    { "key": "history", "label": "Save listening history", "type": "boolean" },
    {
      "key": "authMode", "label": "Sign-in method", "type": "select",
      "options": [
        { "value": "", "label": "Automatic (token)" },
        { "value": "token", "label": "Token" },
        { "value": "legacy", "label": "Legacy password" }
      ]
    }
  ]
}
```

- `text` (default / unknown types): saves on Enter or blur.
- `password`: masks input and accessibility value; saves only via **Save changes** (stored in plaintext JSON).
- `boolean`: native switch saving `"true"` or `"false"` automatically (unset renders off without writing).
- `select`: displays labels, saves string values automatically; falls back to text on empty/duplicate labels or values.

#### Localization

Place `locales/<language>.json` (e.g. `locales/zh-CN.json`) next to `plugin.json`:

```json
{
  "Example": "示例",
  "API Key": "API 密钥",
  "From your account page": "在你的账号页面获取",
  "Charts": "排行榜"
}
```

Yoho Music automatically translates `name`, setting `label`/`help`, select option labels (never values), and `navigation` titles. Inside JS/TS, call `host.t(text)` and `host.language()` (`en` or `zh-CN`).

</details>

<details>
<summary><strong>Host API, Permissions &amp; Publishing</strong> — <code>host.*</code> helpers, <code>network</code>, <code>requestHeaders</code>, <code>process</code></summary>

#### Host API

Plugins have standard JavaScript globals, timers, `fetch`, `URL`, `console`, and `host`:

| API | Description |
| --- | --- |
| `host.platform`, `host.arch` | Runtime target, e.g. `darwin`, `arm64` |
| `host.dir`, `host.dataDir` | Plugin folder and persistent data directory |
| `host.storage.get(k)`, `.set(k, v)`, `.remove(k)` | Persistent JSON key-value store |
| `host.setting(key)` | Current listener setting string |
| `host.t(text)`, `host.language()` | Localized string from `locales/` and current locale (`en` / `zh-CN`) |
| `host.removeDataDir(name)` | Removes a subdirectory inside `host.dataDir` |
| `host.crypto.md5(text)` | Hex-encoded MD5 hash |
| `host.crypto.aesEcbEncrypt(key, text)` | Hex-encoded AES-ECB with PKCS#7 padding |
| `host.openURL(url)` | Opens a URL in the default browser |
| `host.signInPrompt({qr, text})` | Displays a QR code and instructions during `signIn` |
| `host.waitForRedirect({port, path, timeout, page})` | Listens on `127.0.0.1` for OAuth/browser sign-in callback (requires `network`) |
| `host.webSignIn({url, cookiesOf, until, userAgent})` | Isolated ephemeral sign-in window returning `{cookie}` once `until` cookies appear (`cookiesOf` must match `network`) |
| `host.spawn(command, args)` | Runs a declared helper binary (`process` permission); returns `{pid, write, closeStdin, readLine, wait, kill, errorOutput}` |

#### Permissions (`plugin.json`)

- **`network`:** Allowlisted hosts for `fetch`, e.g. `["api.example.com", "*.example.com"]` or `["*"]`. Omitted = no network access.
- **`requestHeaders`:** Injects dynamic session headers into native artwork (`image`) and audio (`audio`) requests using `{setting:key}` and `{storage:key}` templates (never forwarded across cross-host redirects):

  ```json
  "requestHeaders": [
    { "hosts": ["{setting:server}"], "kinds": ["image", "audio"], "headers": { "cookie": "music-token={storage:token}" } },
    { "hosts": ["img.example.com"], "kinds": ["image"], "headers": { "referer": "https://example.com/" } }
  ]
  ```

- **`process`:** Allowlisted executable paths or `PATH` commands for `host.spawn`, e.g. `["bin/helper-*", "ffmpeg"]`. Listeners must explicitly approve process access in the Plugins page; child processes terminate with the plugin.

#### Publishing on GitHub

Host your plugin in a public GitHub repository with `plugin.json` at the root and add the `yoho-music-plugin` topic. Yoho Music installs from the latest release (preferring platform archives like `plugin-darwin-arm64.zip`, then generic `.zip`, then source) or the default branch HEAD. Permission expansions prompt the listener before updating.

</details>

---

<a id="architecture--development"></a>
<p align="center">
  <img src="./assets/readme/section-development.svg" width="100%" alt="03 Architecture and Development — Go 1.27 toolchain, directory layout, on-device sherpa-onnx libraries, and testing.">
</p>

<p align="center">
  <img src="./assets/readme/architecture.svg" width="100%" alt="Yoho Music three-stage architecture diagram: internal/local and internal/plugin feed internal/music, internal/player, internal/lyrics, and internal/speech, driving the native MyGo UI in internal/app.">
</p>

### Repository Layout

```text
yoho-music/
├── main.go                    # Application entry point
├── mygo.config.ts             # App metadata, URL schemes, update key & macOS/Linux config
├── internal/
│   ├── app/                   # Native MyGo UI (floating shell, cover stages, Playbar, Now Playing, retro decks, notch, tray)
│   ├── local/                 # Local audio scanner, tag/cover reader, format detection
│   ├── music/                 # Shared domain types & HTTP artwork/audio helpers
│   ├── player/                # Decoders (MP3/FLAC/Ogg/WAV/M4A/AAC), cache, fades & remote control
│   ├── plugin/                # MoeJS JS/TS plugin host, permission guard, GitHub installer
│   ├── lyrics/                # LRC & word-timed lyric parser
│   ├── speech/                # On-device podcast captioning (sherpa-onnx, Qwen3-ASR, Silero VAD)
│   └── i18n/                  # English & Simplified Chinese localization strings
├── examples/demo-plugin/      # Full-featured reference plugin with sample audio & locales
├── icon/                      # macOS layered AppIcon (.icon) and tray icon generators
├── resources/                 # Packaged app icons (icon.png, icon-dev.png)
├── scripts/sherpa/            # Native sherpa-onnx library packaging & signing tool
└── assets/readme/             # README visual assets & native UI captures
```

<a id="podcast-captions"></a>
### On-Device Podcast Captions (`sherpa-onnx`)

Podcast episodes are transcribed locally during playback using [`sherpa-onnx`](https://github.com/k2-fsa/sherpa-onnx) (`2.0.1`), **Silero VAD**, and **Qwen3-ASR**. The native runtime libraries are downloaded on demand from Yoho Music's `sherpa-onnx-<version>` prerelease (`internal/speech/natives.go`) and verified by SHA-256 checksum.

To repackage and codesign the native libraries for a new `sherpa-onnx` version:

```bash
go run ./scripts/sherpa -sign "Developer ID Application: …"
gh release create sherpa-onnx-2.0.1 --repo Yohoia/yoho-music --prerelease --latest=false build/sherpa/*
```

### Releases

Managed by [`.github/workflows/release.yml`](.github/workflows/release.yml) — see [`RELEASING.md`](RELEASING.md) for version bumps, tagging, signing secrets, and draft release publishing.

---

## Credits

- **[MyGo](https://github.com/egoist/mygo)** — native Go UI and desktop application framework
- **[folia-major](https://github.com/chthollyphile/folia-major)** — lyric stage animations

<a id="license"></a>
## License

Released under the **AGPL-3.0** license. See [LICENSE](LICENSE) for the full text.
