import Image from 'next/image';
import { DemoPlayer } from './components/demos/DemoPlayer';
import { Download } from './components/Download';
import { Features } from './components/Features';
import { Gallery } from './components/Gallery';
import { Hero } from './components/Hero';
import { PlaybarDemo } from './components/demos/PlaybarDemo';
import styles from './components/Shared.module.css';

export default function Home() {
  return (
    <>
      <header className={styles.navbar} id="top">
        <div className={`${styles.container} ${styles.navbarInner}`}>
          <a href="#top" className={styles.brand} aria-label="Yoho Music 首页">
            <Image className={styles.brandLogo} src="/assets/icon.png" alt="" width={28} height={28} />
            <span>Yoho Music</span>
          </a>
          <div className={styles.navActions}>
            <a className={styles.navTextLink} href="https://github.com/Yohoia/yoho-music" target="_blank" rel="noreferrer">GitHub</a>
            <a className={`${styles.btn} ${styles.btnPrimary} ${styles.btnSm}`} href="#download-section">下载客户端</a>
          </div>
        </div>
      </header>

      <main>
        <DemoPlayer>
          <Hero />
          <Features />
          <section className={styles.section} id="playbar-section">
            <div className={styles.container}>
              <PlaybarDemo />
              <Gallery />
            </div>
          </section>
        </DemoPlayer>
        <Download />
      </main>

      <footer className={styles.footer}>
        <div className={`${styles.container} ${styles.footerBottom}`}>
          <span>© 2026 Yoho Music</span>
          <span>Built with Go 1.27 &amp; MyGo · Zero WebView</span>
        </div>
      </footer>
    </>
  );
}
