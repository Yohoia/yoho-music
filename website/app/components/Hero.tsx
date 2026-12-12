import { DiscoveryDemo } from './demos/DiscoveryDemo';
import styles from './Hero.module.css';
import shared from './Shared.module.css';

export function Hero() {
  return (
    <section className={styles.hero} id="hero-stage">
      <div className={shared.container}>
        <div className={styles.intro}>
          <h1>纯粹聆听，<span>轻若无物。</span></h1>
          <p>无侧边栏的原生桌面音乐播放器。在发现页选一首歌，听听看。</p>
          <div className={styles.actions}>
            <a className={`${shared.btn} ${shared.btnPrimary}`} href="#download-section">下载 macOS</a>
            <a className={`${shared.btn} ${shared.btnSecondary}`} href="#discovery-demo">体验交互演示</a>
          </div>
        </div>
        <div className={styles.stageWrap}>
          <DiscoveryDemo />
        </div>
      </div>
    </section>
  );
}
