# Yoho Music 官网

[music.yohoia.cn](https://music.yohoia.cn/) 使用 Next.js App Router、React、TypeScript、CSS Modules 和 Motion for React。首页的发现、封面舞台、悬浮播放条、插件和播放器演示在浏览器内运行。支持试听的演示共用一套示例曲目与播放状态。页面以静态文件部署，交互资源位于 `public/assets/`。

首页由 `app/page.tsx` 组合，页面区块位于 `app/components/`。交互演示、共用播放器和各自的 CSS Modules 集中在 `app/components/demos/`，示例音频、封面和图标位于 `public/assets/demo/`。

## 本地开发

在 `website/` 下使用 Node.js 20.9 或更新版本。

```sh
npm ci
npm run dev
```

打开 [localhost:3000](http://localhost:3000)。发布前运行生产构建和类型检查，静态产物位于 `website/out/`。

```sh
npm run build
npm run typecheck
```

## 准备客户端下载

下载页的版本定义在 [`app/components/Download.tsx`](app/components/Download.tsx)，与桌面端的 [`mygo.config.ts`](../mygo.config.ts) 保持一致。更新下载版本后重新构建官网。

在安装了 Go、Bun 和 Xcode 工具的 Mac 上，从仓库根目录构建五个目标。

```sh
version=0.1.26
packages="$(mktemp -d)"
go tool mygo build \
  -platform darwin/universal,windows/amd64,windows/arm64,linux/amd64,linux/arm64 \
  -skip-installer -o "$packages"
```

继续从仓库根目录操作，把导出文件和对应版本的下载包放进同一份发布目录。macOS DMG 和 Linux 压缩包由 MyGo 生成，Windows ZIP 包含对应架构的 EXE、图标与许可证。

```sh
stage="$(mktemp -d)"
rsync -a website/out/ "$stage/"
downloads="$stage/downloads/$version"
mkdir -p "$downloads"
cp "$packages/darwin-universal/yoho-music-$version.dmg" "$downloads/"
for arch in amd64 arm64; do
  cp "$packages/linux-$arch/yoho-music-$version-linux-$arch.tar.gz" "$downloads/"
  zip -j "$downloads/yoho-music-$version-windows-$arch.zip" \
    "$packages/windows-$arch/Yoho Music.exe" \
    "$packages/windows-$arch/icon.png" LICENSE
done
(
  cd "$downloads" &&
  shasum -a 256 ./*.dmg ./*.zip ./*.tar.gz > SHA256SUMS &&
  shasum -a 256 -c SHA256SUMS
)
```

当前 macOS 下载为预览构建，尚未取得 Apple 公证。签名、公证及客户端自动更新的发布流程见 [`RELEASING.md`](../RELEASING.md)。

## 部署到阿里云

阿里云 DNS 中的 `music` A 记录指向 ECS。Nginx 的站点配置位于 `/etc/nginx/sites-available/music.yohoia.cn`，站点根目录为 `/var/www/music.yohoia.cn/current`。Certbot 使用 `/var/lib/letsencrypt` 响应 HTTP-01 验证，其他 HTTP 请求会跳转到 HTTPS。证书续期后由 `reload-music-nginx` 钩子重新加载 Nginx。

每次部署先上传到新的发布目录。仅更新网页时，可从线上复制现有的 `downloads/` 到发布目录，继续提供原版本的下载。发布新版时也可保留旧版本目录，让已分享的下载链接继续有效。

以下命令沿用当前维护环境中的 SSH 别名 `Aliyun-server`。从上一步的发布目录上传，在服务器验证校验值，再原子切换 `current`。

```sh
host=Aliyun-server
site=/var/www/music.yohoia.cn
release_id="$(date -u +%Y%m%dT%H%M%SZ)-website"
release="$site/releases/$release_id"
ssh "$host" "mkdir -p '$site/releases' && mkdir '$release'"
rsync -a --chmod=Du=rwx,Dgo=rx,Fu=rw,Fgo=r "$stage/" "$host:$release/"
ssh "$host" "test -s '$release/index.html' &&
  cd '$release/downloads/$version' && sha256sum -c SHA256SUMS &&
  ln -s '$release' '$site/.$release_id' &&
  mv -Tf '$site/.$release_id' '$site/current'"
```

切换后检查 HTTP 跳转、HTTPS 首页和[下载区](https://music.yohoia.cn/#download-section)的每个文件。需要回滚时，将 `current` 原子切换回上一个发布目录。构建产物和客户端包存放在服务器，Git 只跟踪官网源码与交互演示资源。
