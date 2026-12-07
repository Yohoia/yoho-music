// The configuration of the app, which `mygo dev` and `mygo build` evaluate with
// Bun, of the command running. The development app (`mygo dev`) opens links of a
// scheme of its own, for the installed app to keep yoho-music:// links.
export default ({ command }: { command: string }) => ({
  name: "Yoho Music",
  identifier: "dev.yoho.music",
  slug: "yoho-music",
  version: "0.1.26",
  out: "build",
  urlSchemes: [command === "dev" ? "yoho-music-dev" : "yoho-music"],
  updates: {
    // Yoho Music signs its own updates. Generate the pair with `go tool mygo
    // keygen` and keep the private key out of the repository: replace this
    // public key with it before publishing a release, or installed apps will
    // not accept an update.
    publicKey: "WzJsOGNIuf6mcEqo5ff8jub+NoQQOEk4JXreLPYjgyQ=",
    github: "Yohoia/yoho-music",
  },
  macos: {
    icon: "icon/AppIcon.icon",
    minimumSystemVersion: "13.0",
    // Signing and notarization are the fork owner's: set `signingIdentity`
    // ("Developer ID Application: …") and `notarize` (a notarytool keychain
    // profile) here before releasing a build, with the certificate in the
    // release workflow.
  },
  linux: {
    comment: "A music player for your files and more",
    categories: ["AudioVideo", "Audio", "Player"],
    webview: false,
  },
});
