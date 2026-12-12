'use client';

import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { useState, type CSSProperties } from 'react';
import { CoverArt, DemoLyrics, DemoWaveform, Transport, formatDemoTime, useDemoPlayer } from './DemoPlayer';
import styles from './PlayerModes.module.css';

const modes = [
  { value: 'lyrics', label: '逐字歌词' },
  { value: 'vinyl', label: '复古黑胶' },
  { value: 'cassette', label: '磁带卡座' },
] as const;

export function PlayerModes() {
  const [mode, setMode] = useState<(typeof modes)[number]['value']>('lyrics');
  const { track, elapsed, duration, playing } = useDemoPlayer();
  const reduced = useReducedMotion();

  return (
    <div className={styles.playerModesStage} style={{ '--stage-tint': track.tint } as CSSProperties}>
      <div className={styles.deckPills} role="group" aria-label="播放器样式">
        {modes.map(({ value, label }) => (
          <button key={value} type="button" className={`${styles.deckPill} ${mode === value ? styles.isOn : ''}`} aria-pressed={mode === value} onClick={() => setMode(value)}>
            {label}
          </button>
        ))}
      </div>

      <AnimatePresence mode="wait" initial={false}>
        <motion.div className={styles.playerBody} key={mode} data-mode={mode} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={{ duration: reduced ? 0 : 0.15 }}>
          {mode === 'lyrics' && (
            <div className={styles.lyricStage}>
              <CoverArt cover={track.cover} size={170} />
              <DemoLyrics />
            </div>
          )}
          {mode === 'vinyl' && (
            <div className={`${styles.turntableUnit} ${playing ? styles.isSpinning : ''}`} style={{ '--arm-angle': `${24 + elapsed / duration * 12}deg` } as CSSProperties}>
              <div className={styles.vinylPlatter}>
                <div className={styles.vinylDisc} style={{ transform: `rotate(${reduced ? 0 : elapsed * 200}deg)` }}>
                  <span className={styles.vinylLabel}><CoverArt cover={track.cover} size={60} /></span>
                </div>
              </div>
              <div className={styles.tonearmAssembly} aria-hidden="true">
                <span className={styles.tonearmPivot} />
                <span className={styles.tonearmRod} />
                <span className={styles.tonearmHead} />
              </div>
            </div>
          )}
          {mode === 'cassette' && (
            <div className={styles.cassetteShell}>
              <div className={styles.cassetteLabel}>
                <div className={styles.cassetteLabelTop}><span>{track.title}</span><span>SIDE A</span></div>
                <div className={styles.cassetteWindow}>
                  <span className={styles.tapeReel} style={{ transform: `rotate(${reduced ? 0 : elapsed * 150}deg)` }}><i /><i /><i /></span>
                  <span className={styles.tapeBridge} />
                  <span className={styles.tapeReel} style={{ transform: `rotate(${reduced ? 0 : elapsed * 150}deg)` }}><i /><i /><i /></span>
                </div>
              </div>
            </div>
          )}
        </motion.div>
      </AnimatePresence>

      <div className={styles.deckFooter}>
        <div className={styles.deckSong}>
          <span><strong>{track.title}</strong><small>{track.artist}</small></span>
          <Transport />
        </div>
        <div className={styles.deckSeek}>
          <span>{formatDemoTime(elapsed)}</span>
          <DemoWaveform label="唱机播放进度" />
          <span>{formatDemoTime(duration)}</span>
        </div>
      </div>
    </div>
  );
}
