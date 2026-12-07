# Website

The home page of Yoho Music, written with TanStack Start and Solid. It's prerendered into static files at build time and deployed to Cloudflare (Workers static assets, no Worker script).

```bash
bun install          # at the root of the repository
bun run dev          # http://localhost:3000
bun run build        # into website/dist/client
bun run deploy       # build, and deploy with wrangler
```

The download page links to the installers of the latest release of [`Yohoia/yoho-music`](https://github.com/Yohoia/yoho-music), fetched from GitHub as the site is built, so deploy again after publishing a release. Until the first release exists the page says so and links to the source. Set `GH_TOKEN` or `GITHUB_TOKEN` for the API's rate limit, or to read the releases while the repository is private.
