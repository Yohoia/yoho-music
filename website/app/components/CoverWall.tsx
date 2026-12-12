'use client';

import { animate, motion, useMotionValue, useReducedMotion } from 'motion/react';
import { useLayoutEffect, useRef, useState } from 'react';
import { CoverArt, DemoIcon, tracks, useDemoPlayer } from './DemoPlayer';
import styles from './CoverWall.module.css';

type Cell = { col: number; row: number };
const offsets = Array.from({ length: 35 }, (_, i) => ({ col: i % 7 - 3, row: Math.floor(i / 7) - 2 }));
const spring = { type: 'spring', stiffness: 165, damping: 24 } as const;

function trackAt(col: number, row: number) {
  const index = col + row * 3;
  return ((index % tracks.length) + tracks.length) % tracks.length;
}

export function CoverWall() {
  const { track, index, playing, select, toggle } = useDemoPlayer();
  const [origin, setOrigin] = useState<Cell>({ col: 0, row: 0 });
  const [pitch, setPitch] = useState(112);
  const viewport = useRef<HTMLDivElement>(null);
  const dragEnded = useRef(-Infinity);
  const sequence = useRef(0);
  const reduced = useReducedMotion();
  const x = useMotionValue(0);
  const y = useMotionValue(0);

  useLayoutEffect(() => {
    const element = viewport.current;
    if (!element) return;
    function measure() {
      if (element && element.clientWidth > 0) setPitch(element.clientWidth / 4.1);
    }
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  useLayoutEffect(() => {
    x.jump(0);
    y.jump(0);
  }, [origin, x, y]);

  function pan(col: number, row: number) {
    const request = ++sequence.current;
    if (reduced) {
      setOrigin(current => ({ col: current.col + col, row: current.row + row }));
      return;
    }
    void Promise.all([animate(x, -col * pitch, spring), animate(y, -row * pitch, spring)]).then(() => {
      if (request === sequence.current) setOrigin(current => ({ col: current.col + col, row: current.row + row }));
    });
  }

  function spin() {
    const direction = Math.random() < 0.5 ? -1 : 1;
    const col = direction * (1 + Math.floor(Math.random() * 2));
    let row = Math.random() < 0.5 ? -1 : 1;
    if (trackAt(origin.col + col, origin.row + row) === index) row *= -1;
    select(trackAt(origin.col + col, origin.row + row), true);
    pan(col, row);
  }

  return (
    <div
      ref={viewport}
      className={styles.viewport}
      role="region"
      aria-label="可拖动的封面墙"
      tabIndex={0}
      onKeyDown={event => {
        if (event.target !== event.currentTarget && !event.key.startsWith('Arrow')) return;
        const moves: Record<string, Cell> = {
          ArrowLeft: { col: -1, row: 0 }, ArrowRight: { col: 1, row: 0 },
          ArrowUp: { col: 0, row: -1 }, ArrowDown: { col: 0, row: 1 },
        };
        const move = moves[event.key];
        if (!move) return;
        event.preventDefault();
        pan(move.col, move.row);
      }}
      onWheel={event => {
        if (Math.abs(event.deltaX) < 12) return;
        pan(Math.sign(event.deltaX), 0);
      }}
    >
      <motion.div
        className={styles.board}
        style={{ x, y }}
        drag
        dragMomentum={false}
        dragElastic={0}
        dragConstraints={{ top: -pitch, bottom: pitch, left: -pitch * 2, right: pitch * 2 }}
        onDragStart={() => { sequence.current++; }}
        onDragEnd={(_event, info) => {
          dragEnded.current = performance.now();
          const inertia = reduced ? 0 : 0.13;
          const columns = Math.round((x.get() + info.velocity.x * inertia) / pitch);
          const rows = Math.round((y.get() + info.velocity.y * inertia) / pitch);
          pan(-Math.max(-2, Math.min(2, columns)), -Math.max(-1, Math.min(1, rows)));
        }}
      >
        {offsets.map(({ col, row }) => {
          const world = { col: origin.col + col, row: origin.row + row };
          const tileIndex = trackAt(world.col, world.row);
          const tile = tracks[tileIndex];
          const centered = col === 0 && row === 0;
          const inside = Math.abs(col) <= 1 && Math.abs(row) <= 1;

          return (
            <button
              key={`${world.col}:${world.row}`}
              type="button"
              className={styles.tile}
              aria-label={`播放 ${tile.title}`}
              aria-pressed={index === tileIndex && playing}
              data-centered={centered}
              data-current={index === tileIndex}
              tabIndex={inside ? 0 : -1}
              style={{ width: pitch - 12, left: col * pitch, top: row * pitch }}
              onClick={event => {
                if (event.detail && performance.now() - dragEnded.current < 130) return;
                if (index === tileIndex) toggle();
                else select(tileIndex, true);
              }}
            >
              <CoverArt cover={tile.cover} size={160} />
              {index === tileIndex && <span className={styles.tileStatus}><DemoIcon name={playing ? 'pause' : 'play'} size={15} /></span>}
            </button>
          );
        })}
      </motion.div>
      <div className={styles.fade} aria-hidden="true" />
      <div className={styles.spinBar}>
        <CoverArt cover={track.cover} size={29} />
        <span>{track.title}</span>
        <button type="button" onClick={spin}><DemoIcon name="shuffle" size={13} />转一转</button>
      </div>
    </div>
  );
}
