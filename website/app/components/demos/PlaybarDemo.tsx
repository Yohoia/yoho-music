'use client';

import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { useEffect, useRef, useState } from 'react';
import {
  CoverArt, DemoIcon, DemoWaveform, Transport, formatDemoTime, useDemoPlayer,
} from './DemoPlayer';
import styles from './PlaybarDemo.module.css';
import shared from '../Shared.module.css';

const previews = [
  { value: 'hidden', label: '极光唤醒' },
  { value: 'drop', label: '液滴' },
  { value: 'full', label: '波形播放条' },
  { value: 'compact', label: '紧凑胶囊' },
] as const;
type Preview = (typeof previews)[number]['value'];
const idlePreviewDelay = 5000;

export function PlaybarDemo() {
  const { track, elapsed, duration, playing } = useDemoPlayer();
  const reduced = useReducedMotion();
  const [preview, setPreview] = useState<Preview>('hidden');
  const [hovered, setHovered] = useState(false);
  const [keyboardWithin, setKeyboardWithin] = useState(false);
  const [activity, setActivity] = useState(0);
  const delay = useRef<ReturnType<typeof setTimeout> | null>(null);
  const shell = useRef<HTMLDivElement>(null);
  const restoreFocus = useRef(false);

  useEffect(() => {
    if (playing) setPreview(current => current === 'hidden' ? 'full' : current);
  }, [playing]);

  useEffect(() => {
    if (playing || hovered || keyboardWithin || preview === 'hidden' || preview === 'drop') return;
    const timer = setTimeout(() => setPreview('hidden'), idlePreviewDelay);
    return () => clearTimeout(timer);
  }, [activity, hovered, keyboardWithin, playing, preview]);

  useEffect(() => () => {
    if (delay.current !== null) clearTimeout(delay.current);
  }, []);

  useEffect(() => {
    if (preview !== 'full' || !restoreFocus.current) return;
    restoreFocus.current = false;
    shell.current?.querySelector('input')?.focus();
  }, [preview]);

  function choose(next: Preview) {
    if (delay.current !== null) clearTimeout(delay.current);
    setPreview(next);
    setActivity(value => value + 1);
  }

  function reveal(moveFocus: boolean) {
    restoreFocus.current = moveFocus;
    choose(reduced ? 'full' : 'drop');
    if (!reduced) delay.current = setTimeout(() => setPreview('full'), 240);
  }

  return (
    <>
      <div className={styles.sectionRowHead}>
        <h2 className={shared.sectionTitle}>
          <span className={shared.titlePrimary}>静止时隐去，</span>
          <span className={shared.titleMuted}>触碰时浮现。</span>
        </h2>
        <p className={styles.sectionRowSub}>
          点亮底边的极光，展开播放条，再拖动波形定位。暂停后移开指针，演示会在 5 秒后收起。
        </p>
      </div>

      <div className={styles.stage}>
        <div
          className={styles.viewport}
          id="playbar-preview"
          data-state={preview}
          onMouseEnter={() => setHovered(true)}
          onMouseLeave={() => setHovered(false)}
          onFocusCapture={event => setKeyboardWithin(event.target.matches(':focus-visible'))}
          onBlurCapture={event => {
            if (!event.currentTarget.contains(event.relatedTarget)) setKeyboardWithin(false);
          }}
        >
          <div className={styles.aurora} aria-hidden="true" />
          {preview === 'hidden' && (
            <button type="button" className={styles.wake} aria-label="唤出播放条" onClick={event => reveal(event.detail === 0)}>
              <DemoIcon name="chevron-down" size={16} />
              <span>唤出播放条</span>
            </button>
          )}
          <AnimatePresence initial={false}>
            {preview !== 'hidden' && (
              <motion.div
                ref={shell}
                className={styles.shell}
                data-size={preview}
                initial={{ opacity: 0, y: reduced ? 0 : 16 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: reduced ? 0 : 16 }}
                transition={{ duration: reduced ? 0 : 0.24 }}
              >
                {preview === 'drop' ? (
                  <button type="button" className={styles.dropButton} aria-label="展开波形播放条" onClick={() => choose('full')}>
                    <DemoIcon name="chevron-down" size={17} />
                  </button>
                ) : (
                  <>
                    <div className={styles.track}>
                      <CoverArt cover={track.cover} size={34} />
                      <span><strong>{track.title}</strong><small>{track.artist}</small></span>
                    </div>
                    {preview === 'full' && (
                      <div className={styles.timeline}>
                        <span>{formatDemoTime(elapsed)}</span>
                        <DemoWaveform label="悬浮播放条进度" onSeek={() => setActivity(value => value + 1)} />
                        <span>{formatDemoTime(duration)}</span>
                      </div>
                    )}
                    <Transport onInteract={() => setActivity(value => value + 1)} />
                  </>
                )}
              </motion.div>
            )}
          </AnimatePresence>
        </div>

        <div className={styles.states} role="group" aria-label="播放条状态">
          {previews.map(({ value, label }) => (
            <button key={value} type="button" aria-pressed={preview === value} aria-controls="playbar-preview" onClick={() => choose(value)}>{label}</button>
          ))}
        </div>
      </div>
    </>
  );
}
