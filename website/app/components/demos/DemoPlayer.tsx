'use client';

import Image from 'next/image';
import {
  createContext, useCallback, useContext, useRef, useState,
  type CSSProperties, type ReactNode,
} from 'react';
import styles from './DemoPlayer.module.css';

export const tracks = [
  { id: 'northern-lights', title: 'Northern Lights', artist: 'The Polar Lights', cover: '00', tint: '#613952' },
  { id: 'slow-tide', title: 'Slow Tide', artist: 'The Polar Lights', cover: '01', tint: '#20555c' },
  { id: 'long-way-north', title: 'A Long Way North', artist: 'The Polar Lights', cover: '02', tint: '#874555' },
  { id: 'paper-boats', title: 'Paper Boats', artist: 'The Polar Lights', cover: '03', tint: '#564075' },
  { id: 'harbor', title: 'The Harbor at Night', artist: 'The Polar Lights', cover: '04', tint: '#325d8c' },
  { id: 'quiet-hours', title: 'Quiet Hours', artist: 'The Polar Lights', cover: '05', tint: '#85552e' },
  { id: 'last-ferry', title: 'Last Ferry Home', artist: 'The Polar Lights', cover: '06', tint: '#507451' },
  { id: 'snowfield', title: 'Snowfield', artist: 'The Polar Lights', cover: '07', tint: '#6c3d82' },
] as const;

export type DemoTrack = (typeof tracks)[number];
const sampleDuration = 16;

type Player = {
  track: DemoTrack;
  index: number;
  elapsed: number;
  duration: number;
  playing: boolean;
  liked: boolean;
  select: (index: number, play?: boolean) => void;
  toggle: () => void;
  step: (direction: number) => void;
  seek: (seconds: number) => void;
  toggleLiked: () => void;
};

const PlayerContext = createContext<Player | null>(null);

export function DemoPlayer({ children }: { children: ReactNode }) {
  const audio = useRef<HTMLAudioElement>(null);
  const loadedTrack = useRef<number | null>(null);
  const elapsedRef = useRef(0);
  const playRequest = useRef(0);
  const [index, setIndex] = useState(0);
  const [elapsed, setElapsed] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [favorites, setFavorites] = useState<Set<number>>(() => new Set());
  const [error, setError] = useState(false);

  function setPosition(seconds: number) {
    elapsedRef.current = seconds;
    setElapsed(seconds);
  }

  const play = useCallback((next: number, start: number) => {
    const media = audio.current;
    if (!media) return;
    const request = ++playRequest.current;
    setError(false);
    if (loadedTrack.current !== next) {
      loadedTrack.current = next;
      media.src = `/assets/demo/audio/${tracks[next].id}.mp3`;
    }
    media.currentTime = start;
    void media.play().catch(() => {
      if (request !== playRequest.current) return;
      setPlaying(false);
      setError(true);
    });
  }, []);

  const select = useCallback((next: number, playNow = false) => {
    playRequest.current++;
    audio.current?.pause();
    setError(false);
    setPlaying(false);
    setIndex(next);
    setPosition(0);
    if (playNow) play(next, 0);
  }, [play]);

  function toggle() {
    if (audio.current?.paused === false) {
      playRequest.current++;
      audio.current.pause();
      setPosition(audio.current.currentTime);
      return;
    }
    play(index, elapsedRef.current >= sampleDuration ? 0 : elapsedRef.current);
  }

  function step(direction: number) {
    select((index + direction + tracks.length) % tracks.length, playing);
  }

  function seek(seconds: number) {
    const next = Math.max(0, Math.min(sampleDuration, seconds));
    if (audio.current && loadedTrack.current === index) audio.current.currentTime = next;
    setPosition(next);
  }

  function toggleLiked() {
    setFavorites(current => {
      const next = new Set(current);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  }

  return (
    <PlayerContext.Provider value={{ track: tracks[index], index, elapsed, duration: sampleDuration, playing, liked: favorites.has(index), select, toggle, step, seek, toggleLiked }}>
      <audio
        ref={audio}
        preload="none"
        onPlay={() => setPlaying(true)}
        onPause={() => setPlaying(false)}
        onTimeUpdate={() => {
          const media = audio.current;
          if (loadedTrack.current === index && media && !media.seeking) setPosition(media.currentTime);
        }}
        onEnded={() => select((index + 1) % tracks.length, true)}
      />
      {children}
      {error && <p className={styles.audioError} role="status">样曲暂时无法播放，请重试。</p>}
    </PlayerContext.Provider>
  );
}

export function useDemoPlayer() {
  const player = useContext(PlayerContext);
  if (!player) throw new Error('Demo player controls need a DemoPlayer provider.');
  return player;
}

type IconName = 'compass' | 'playlist' | 'heart' | 'play' | 'pause' | 'skip-back' | 'skip-forward' | 'x' | 'music-2' | 'chevron-down' | 'shuffle' | 'radio-tower';

export function DemoIcon({ name, size = 16 }: { name: IconName; size?: number }) {
  const path = `url(/assets/demo/icons/${name}.svg)`;
  return (
    <span
      aria-hidden="true"
      className={styles.icon}
      style={{ width: size, height: size, maskImage: path }}
    />
  );
}

export function CoverArt({ cover, size, className = '' }: { cover: string; size: number; className?: string }) {
  return (
    <Image
      className={`${styles.cover} ${className}`}
      src={`/assets/demo/covers/${cover}.webp`}
      width={size}
      height={size}
      alt=""
      draggable={false}
    />
  );
}

const heights = [
  28, 44, 66, 40, 78, 58, 94, 50, 76, 34, 87, 63, 51, 86, 72, 36, 94, 58, 44,
  76, 62, 86, 52, 69, 46, 80, 58, 72, 39, 83, 61, 45, 68, 52, 35, 63, 42, 26,
];

export function formatDemoTime(seconds: number) {
  const whole = Math.floor(seconds);
  return `${Math.floor(whole / 60)}:${String(whole % 60).padStart(2, '0')}`;
}

export function DemoWaveform({ onSeek, label = '播放进度' }: { onSeek?: () => void; label?: string }) {
  const { elapsed, duration, seek } = useDemoPlayer();
  const progress = Math.min(100, elapsed / duration * 100);
  const rangeValue = Math.round(elapsed * 4) / 4;

  function seekTo(seconds: number) {
    onSeek?.();
    seek(seconds);
  }

  return (
    <label className={styles.waveform} style={{ '--progress': `${progress}%` } as CSSProperties}>
      <span className={styles.bars} aria-hidden="true">
        {heights.map((height, index) => (
          <i key={index} className={index / (heights.length - 1) * 100 <= progress ? styles.played : undefined} style={{ height: `${height}%` }} />
        ))}
      </span>
      <span className={styles.playhead} aria-hidden="true" />
      <input
        type="range"
        aria-label={label}
        aria-valuetext={`${formatDemoTime(elapsed)} / ${formatDemoTime(duration)}`}
        min={0}
        max={duration}
        step={0.25}
        value={Math.min(rangeValue, duration)}
        onChange={event => seekTo(event.currentTarget.valueAsNumber)}
        onKeyDown={event => {
          const positions: Record<string, number> = {
            Home: 0,
            End: duration,
            ArrowLeft: rangeValue - 0.25,
            ArrowDown: rangeValue - 0.25,
            ArrowRight: rangeValue + 0.25,
            ArrowUp: rangeValue + 0.25,
          };
          if (positions[event.key] === undefined) return;
          event.preventDefault();
          seekTo(positions[event.key]);
        }}
      />
    </label>
  );
}

export function Transport({ onInteract }: { onInteract?: () => void }) {
  const { playing, toggle, step } = useDemoPlayer();
  return (
    <div className={styles.transport}>
      <button type="button" aria-label="上一首" onClick={() => { onInteract?.(); step(-1); }}>
        <DemoIcon name="skip-back" />
      </button>
      <button type="button" aria-label={playing ? '暂停播放' : '开始播放'} onClick={() => { onInteract?.(); toggle(); }}>
        <DemoIcon name={playing ? 'pause' : 'play'} size={18} />
      </button>
      <button type="button" aria-label="下一首" onClick={() => { onInteract?.(); step(1); }}>
        <DemoIcon name="skip-forward" />
      </button>
    </div>
  );
}

const lyricLines = [
  'The sky goes green at the edges',
  'And everyone stops to look',
  'Nobody says a word',
  'We stand out on the ice',
  'Until the light goes home',
];

export function DemoLyrics({ className = '' }: { className?: string }) {
  const { elapsed, duration } = useDemoPlayer();
  const linePosition = elapsed / duration * lyricLines.length;
  const active = Math.min(lyricLines.length - 1, Math.floor(linePosition));
  return (
    <div className={`${styles.lyrics} ${className}`}>
      {lyricLines.map((line, index) => {
        const words = line.split(' ');
        const sung = Math.floor((linePosition - active) * words.length);
        return (
          <p key={line} data-active={index === active}>
            {index === active
              ? words.map((word, i) => <span className={i <= sung ? styles.sung : undefined} key={i}>{i > 0 && ' '}{word}</span>)
              : line}
          </p>
        );
      })}
    </div>
  );
}
