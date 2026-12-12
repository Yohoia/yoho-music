import Image from 'next/image';
import styles from './Download.module.css';
import shared from './Shared.module.css';

const version = '0.1.26';
const base = `/downloads/${version}`;
const packages = [
  {
    platform: 'macOS',
    detail: 'macOS 13 或更新版本 · Apple 芯片与 Intel',
    files: [{ label: '下载 DMG', name: `yoho-music-${version}.dmg` }],
  },
  {
    platform: 'Windows',
    detail: '64 位便携版 · ZIP',
    files: [
      { label: '下载 x64', name: `yoho-music-${version}-windows-amd64.zip` },
      { label: '下载 ARM64', name: `yoho-music-${version}-windows-arm64.zip` },
    ],
  },
  {
    platform: 'Linux',
    detail: '应用包 · tar.gz',
    files: [
      { label: '下载 x64', name: `yoho-music-${version}-linux-amd64.tar.gz` },
      { label: '下载 ARM64', name: `yoho-music-${version}-linux-arm64.tar.gz` },
    ],
  },
];

export function Download() {
  return (
    <section className={styles.closingSection} id="download-section">
      <div className={shared.container}>
        <div className={styles.closingCard}>
          <div className={styles.closingAurora} aria-hidden="true" />
          <div className={styles.closingRings} aria-hidden="true" />
          <div className={styles.closingContent}>
            <Image className={styles.closingAppIcon} src="/assets/icon.png" alt="" width={56} height={56} />
            <h2 className={styles.closingTitle}>下载 Yoho Music</h2>
            <p className={styles.closingSub}>v{version} · 开源免费，支持本地无损音频。</p>
            <ul className={styles.packages}>
              {packages.map(({ platform, detail, files }) => (
                <li className={styles.packageRow} key={platform}>
                  <div>
                    <h3>{platform}</h3>
                    <span>{detail}</span>
                  </div>
                  <div className={styles.packageLinks}>
                    {files.map(({ label, name }) => (
                      <a
                        key={name}
                        className={`${shared.btn} ${platform === 'macOS' ? shared.btnLight : shared.btnGhostDark}`}
                        href={`${base}/${name}`}
                        download
                        aria-label={`${platform} ${label}`}
                      >
                        {label}
                      </a>
                    ))}
                  </div>
                </li>
              ))}
            </ul>
            <p className={styles.signingNote}>macOS 安装包为预览构建，尚未取得 Apple 公证。</p>
            <div className={styles.downloadLinks}>
              <a href={`${base}/SHA256SUMS`}>SHA-256 校验值</a>
              <a href="https://github.com/Yohoia/yoho-music" target="_blank" rel="noreferrer">查看源码</a>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
