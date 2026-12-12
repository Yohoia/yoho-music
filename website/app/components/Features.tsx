'use client';

import { motion, useReducedMotion } from 'motion/react';
import { useRef, useState, type KeyboardEvent } from 'react';
import { CoverWall } from './CoverWall';
import { PlayerModes } from './PlayerModes';
import { PluginDemo } from './PluginDemo';
import styles from './Features.module.css';
import shared from './Shared.module.css';

const features = [
  {
    key: 'canvas',
    label: '无限画布',
    title: ['二维封面墙，', '自由漫游。'],
    description: '拖动封面墙，或用方向键继续漫游。点一张封面选曲，也可以转一转，让画布替你选。',
  },
  {
    key: 'lyrics',
    label: '歌词与唱机',
    title: ['逐字歌词，', '与复古唱机。'],
    description: '切换歌词、黑胶或磁带。播放器的底色随封面变化，进度、歌词高亮和唱机一起响应播放。',
  },
  {
    key: 'plugins',
    label: '插件生态',
    title: ['一个文件夹，', '扩展任意音源。'],
    description: '在社区列表里挑一个示例插件，查看它申请访问的域名，再体验安装和授权流程。',
  },
] as const;

const demos = {
  canvas: CoverWall,
  lyrics: PlayerModes,
  plugins: PluginDemo,
};

export function Features() {
  const [selected, setSelected] = useState(0);
  const tabs = useRef<Array<HTMLButtonElement | null>>([]);
  const reduced = useReducedMotion();
  const feature = features[selected];

  function navigateTabs(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    const last = features.length - 1;
    const destinations: Record<string, number> = {
      ArrowLeft: (index + last) % features.length,
      ArrowRight: (index + 1) % features.length,
      Home: 0,
      End: last,
    };
    const next = destinations[event.key];
    if (next === undefined) return;
    event.preventDefault();
    setSelected(next);
    tabs.current[next]?.focus();
  }

  return (
    <section className={shared.section} id="canvas-section">
      <div className={`${shared.container} ${styles.splitGrid}`}>
        <div>
          <div className={styles.hairlineTabs} role="tablist" aria-label="核心体验切换">
            {features.map(({ key, label }, index) => (
              <button
                key={key}
                ref={element => { tabs.current[index] = element; }}
                className={`${styles.tabBtn} ${selected === index ? styles.isActive : ''}`}
                id={`feature-tab-${key}`}
                role="tab"
                type="button"
                aria-selected={selected === index}
                aria-controls={`feature-panel-${key}`}
                tabIndex={selected === index ? 0 : -1}
                onClick={() => setSelected(index)}
                onKeyDown={event => navigateTabs(event, index)}
              >
                <span className={styles.tabDot} aria-hidden="true" />
                {label}
              </button>
            ))}
          </div>

          <h2 className={shared.sectionTitle}>
            <span className={shared.titlePrimary}>{feature.title[0]}</span>
            <span className={shared.titleMuted}>{feature.title[1]}</span>
          </h2>
          <p className={styles.sectionDesc}>{feature.description}</p>
        </div>

        <div className={styles.splitStageWrap}>
          <div className={styles.stageAurora} aria-hidden="true" />
          <div className={styles.darkStage}>
            {features.map(({ key }, index) => {
              const Demo = demos[key];
              return (
                <motion.div
                  key={key}
                  className={styles.stagePanel}
                  id={`feature-panel-${key}`}
                  role="tabpanel"
                  aria-labelledby={`feature-tab-${key}`}
                  hidden={index !== selected}
                  initial={false}
                  animate={{ opacity: index === selected ? 1 : 0 }}
                  transition={{ duration: reduced ? 0 : 0.18 }}
                >
                  <Demo />
                </motion.div>
              );
            })}
          </div>
        </div>
      </div>
    </section>
  );
}
