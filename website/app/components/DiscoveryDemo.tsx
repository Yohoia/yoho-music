'use client';

import Image from 'next/image';
import { AnimatePresence, motion, useInView, useReducedMotion } from 'motion/react';
import { useEffect, useId, useRef, useState, type CSSProperties } from 'react';
import {
  CoverArt, DemoIcon, DemoLyrics, DemoWaveform, Transport, tracks, useDemoPlayer,
} from './DemoPlayer';
import styles from './DiscoveryDemo.module.css';

const stations = [
  { name: '私人漫游', description: '随聆听心境流动的音乐。', track: 0 },
  { name: '熟悉旋律', description: '重听那些想再听一次的旋律。', track: 5 },
  { name: '新发现', description: '沿着新音乐走一段。', track: 1 },
];

const playlists = [
  { name: 'Midnight Architecture', track: 2 },
  { name: 'Evening Walks', track: 3 },
  { name: 'Coastal Fog & Piano', track: 4 },
  { name: 'Quiet Hours', track: 5 },
  { name: 'Last Ferry Home', track: 6 },
  { name: 'Northern Trails', track: 7 },
];

const panelTabs = [
  { value: 'queue', label: '播放队列' },
  { value: 'lyrics', label: '逐字歌词' },
] as const;
type Panel = (typeof panelTabs)[number]['value'];
type Cursor = { x: number; y: number; pressing: boolean };
const entrance = [0.22, 1, 0.36, 1] as const;

export function DiscoveryDemo() {
  const stage = useRef<HTMLDivElement>(null);
  const trackButton = useRef<HTMLButtonElement>(null);
  const deckStart = useRef<number | null>(null);
  const previewHandled = useRef(false);
  const panelId = useId();
  const inView = useInView(stage, { amount: 0.4 });
  const reduced = useReducedMotion();
  const { track, index, playing, liked, select, toggle, toggleLiked } = useDemoPlayer();
  const [stationIndex, setStationIndex] = useState(0);
  const [expanded, setExpanded] = useState(1);
  const [panel, setPanel] = useState<Panel | null>(null);
  const [tour, setTour] = useState(false);
  const [cursor, setCursor] = useState<Cursor | null>(null);
  const station = stations[stationIndex];
  const front = tracks[station.track];

  useEffect(() => {
    if (!inView || reduced || previewHandled.current || !window.matchMedia('(min-width: 921px)').matches) return;
    const timer = setTimeout(() => {
      if (previewHandled.current) return;
      previewHandled.current = true;
      setPanel('lyrics');
    }, 940);
    return () => clearTimeout(timer);
  }, [inView, reduced]);

  useEffect(() => {
    if (!tour || !inView) return;

    const timers: ReturnType<typeof setTimeout>[] = [];
    function after(ms: number, action: () => void) {
      timers.push(setTimeout(action, ms));
    }

    function beat(at: number, target: string, action: () => void) {
      let location: Cursor | undefined;
      after(at, () => {
        const root = stage.current;
        const control = root?.querySelector<HTMLElement>(`[data-tour="${target}"]`);
        if (!root || !control || reduced || !window.matchMedia('(min-width: 721px)').matches) return;
        const base = root.getBoundingClientRect();
        const rect = control.getBoundingClientRect();
        location = { x: rect.left - base.left + rect.width / 2, y: rect.top - base.top + rect.height / 2, pressing: false };
        setCursor(location);
      });
      after(at + 550, () => {
        if (location) setCursor({ ...location, pressing: true });
        action();
      });
      after(at + 825, () => {
        if (location) setCursor({ ...location, pressing: false });
      });
    }

    beat(700, 'station-1', () => setStationIndex(1));
    beat(3100, 'playlist-1', () => {
      setExpanded(1);
      select(playlists[1].track);
      setPanel('queue');
    });
    beat(6500, 'lyrics', () => setPanel('lyrics'));
    after(9900, () => {
      setCursor(null);
      setTour(false);
    });

    return () => timers.forEach(clearTimeout);
  }, [inView, reduced, select, tour]);

  function stopTour() {
    previewHandled.current = true;
    setTour(false);
    setCursor(null);
  }

  function toggleTour() {
    previewHandled.current = true;
    if (tour) {
      stopTour();
      return;
    }
    setStationIndex(0);
    setExpanded(1);
    setPanel(null);
    select(0);
    setTour(true);
  }

  function openPanel(next: Panel) {
    stopTour();
    setPanel(current => current === next ? null : next);
  }

  function closePanel() {
    stopTour();
    setPanel(null);
    trackButton.current?.focus({ preventScroll: true });
  }

  function playPlaylist(playlistIndex: number) {
    stopTour();
    setExpanded(playlistIndex);
    select(playlists[playlistIndex].track, true);
    setPanel('queue');
  }

  function switchStation(next: number) {
    stopTour();
    setStationIndex((next + stations.length) % stations.length);
  }

  return (
    <div className={styles.stage} id="discovery-demo" ref={stage} role="region" aria-label="发现页交互演示">
      <div className={styles.backWindow} aria-hidden="true" />
      <div className={styles.window}>
        <header className={styles.topbar}>
          <div className={styles.brand}>
            <span>Yoho Music</span>
            <span className={styles.source}>Cloud Music</span>
          </div>
          <div className={styles.navigation} role="group" aria-label="演示窗口">
            <button className={styles.navButton} type="button" aria-label="返回发现页" aria-pressed={panel === null} onClick={() => { stopTour(); setPanel(null); }}>
              <DemoIcon name="compass" />
            </button>
            <button className={styles.navButton} type="button" aria-label="打开播放队列" aria-expanded={panel === 'queue'} aria-controls={panel === 'queue' ? panelId : undefined} onClick={() => openPanel('queue')}>
              <DemoIcon name="playlist" />
            </button>
            <button className={styles.navButton} type="button" aria-label="喜欢当前曲目" aria-pressed={liked} onClick={() => { stopTour(); toggleLiked(); }}>
              <DemoIcon name="heart" />
            </button>
            <Image src="/assets/icon.png" alt="" width={24} height={24} className={styles.avatar} />
          </div>
        </header>

        <div className={styles.paper}>
          <div className={styles.heading}>
            <h2>晚上好，Alex</h2>
            <button className={styles.tourButton} type="button" aria-pressed={tour} onClick={toggleTour}>
              <DemoIcon name={tour ? 'pause' : 'play'} size={14} />
              {tour ? '停止演示' : '观看演示'}
            </button>
          </div>

          <div className={styles.radio} style={{ '--radio-tint': front.tint } as CSSProperties}>
            <div className={styles.radioCopy}>
              <div className={styles.radioModes} role="group" aria-label="漫游模式">
                {stations.map(({ name }, i) => (
                  <button key={name} data-tour={`station-${i}`} type="button" aria-pressed={i === stationIndex} onClick={() => switchStation(i)}>{name}</button>
                ))}
              </div>
              <AnimatePresence mode="wait" initial={false}>
                <motion.div
                  key={station.name}
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                  transition={{ duration: reduced ? 0 : 0.14 }}
                >
                  <h3>{station.name}</h3>
                  <p>{station.description}</p>
                </motion.div>
              </AnimatePresence>
              <button className={styles.radioPlay} type="button" onClick={() => {
                stopTour();
                if (index === station.track) toggle();
                else select(station.track, true);
              }}>
                <DemoIcon name={index === station.track && playing ? 'pause' : 'play'} size={14} />
                {index === station.track && playing ? '暂停聆听' : '开始聆听'}
              </button>
            </div>
            <div
              className={styles.deck}
              aria-hidden="true"
              onPointerDown={event => {
                deckStart.current = event.clientX;
                event.currentTarget.setPointerCapture(event.pointerId);
              }}
              onPointerUp={event => {
                if (deckStart.current !== null) {
                  const shift = event.clientX - deckStart.current;
                  if (Math.abs(shift) > 24) switchStation(stationIndex + (shift < 0 ? 1 : -1));
                }
                deckStart.current = null;
              }}
              onPointerCancel={() => { deckStart.current = null; }}
            >
              {stations.map(({ track: trackIndex }, i) => {
                const depth = (i - stationIndex + stations.length) % stations.length;
                return (
                  <motion.div
                    key={trackIndex}
                    className={styles.deckCard}
                    style={{ zIndex: 3 - depth }}
                    initial={false}
                    animate={{ x: depth === 1 ? 21 : depth === 2 ? -21 : 0, rotate: depth === 1 ? 7 : depth === 2 ? -7 : 0, scale: depth ? 0.91 : 1 }}
                    transition={reduced ? { duration: 0 } : { type: 'spring', stiffness: 250, damping: 25 }}
                  >
                    <CoverArt cover={tracks[trackIndex].cover} size={176} />
                  </motion.div>
                );
              })}
            </div>
          </div>

          <section className={styles.playlists} aria-label="推荐歌单">
            <h3>推荐歌单</h3>
            <div className={styles.strips}>
              {playlists.map((playlist, i) => (
                <button
                  key={playlist.name}
                  type="button"
                  className={styles.strip}
                  data-expanded={expanded === i}
                  data-tour={`playlist-${i}`}
                  aria-label={`播放歌单 ${playlist.name}`}
                  onPointerEnter={event => {
                    if (!tour && event.pointerType === 'mouse') setExpanded(i);
                  }}
                  onFocus={() => { if (!tour) setExpanded(i); }}
                  onClick={() => playPlaylist(i)}
                >
                  <CoverArt cover={tracks[playlist.track].cover} size={160} />
                  <span className={styles.stripCaption}>
                    <span>{playlist.name}</span>
                    <DemoIcon name="play" size={14} />
                  </span>
                </button>
              ))}
            </div>
          </section>
        </div>

        <div className={styles.dock}>
          <button ref={trackButton} className={styles.trackButton} type="button" onClick={() => openPanel('lyrics')} aria-label="打开正在播放" aria-expanded={panel === 'lyrics'} aria-controls={panel === 'lyrics' ? panelId : undefined}>
            <CoverArt cover={track.cover} size={38} />
            <span><strong>{track.title}</strong><small>{track.artist}</small></span>
          </button>
          <DemoWaveform onSeek={stopTour} />
          <Transport onInteract={stopTour} />
        </div>

        <AnimatePresence initial={false}>
          {panel && (
            <motion.section
              id={panelId}
              key="now-playing"
              className={styles.panel}
              aria-label="正在播放"
              style={{ '--panel-tint': track.tint } as CSSProperties}
              initial={{ opacity: 0, y: reduced ? 0 : 18, scale: reduced ? 1 : 0.98 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: reduced ? 0 : 8 }}
              transition={{ duration: reduced ? 0 : 0.28, ease: entrance }}
              onKeyDown={event => {
                if (event.key === 'Escape') closePanel();
              }}
            >
              <div className={styles.panelTop}>
                <div className={styles.panelTabs} role="group" aria-label="正在播放视图">
                  {panelTabs.map(({ value, label }) => (
                    <button key={value} data-tour={value} type="button" aria-pressed={panel === value} onClick={() => { stopTour(); setPanel(value); }}>{label}</button>
                  ))}
                </div>
                <button className={styles.close} type="button" aria-label="关闭正在播放" onClick={closePanel}>
                  <DemoIcon name="x" size={16} />
                </button>
              </div>
              <AnimatePresence mode="wait" initial={false}>
                <motion.div
                  className={styles.panelBody}
                  key={panel}
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                  transition={{ duration: reduced ? 0 : 0.14 }}
                >
                  {panel === 'queue' ? (
                    <ol className={styles.queue}>
                      {tracks.map((song, i) => (
                        <li key={song.id}>
                          <button type="button" aria-current={i === index ? 'true' : undefined} onClick={() => { stopTour(); select(i, true); }}>
                            <CoverArt cover={song.cover} size={30} />
                            <span>{song.title}</span>
                            {i === index && <DemoIcon name={playing ? 'pause' : 'play'} size={14} />}
                          </button>
                        </li>
                      ))}
                    </ol>
                  ) : (
                    <div className={styles.lyricPane}>
                      <CoverArt cover={track.cover} size={108} />
                      <div>
                        <strong>{track.title}</strong>
                        <DemoLyrics />
                      </div>
                    </div>
                  )}
                </motion.div>
              </AnimatePresence>
            </motion.section>
          )}
        </AnimatePresence>
      </div>
      {tour && inView && cursor && (
        <motion.div aria-hidden="true" className={styles.cursor} data-pressing={cursor.pressing} initial={false} animate={{ x: cursor.x, y: cursor.y }} transition={{ duration: 0.5, ease: entrance }}>
          <svg width="19" height="21" viewBox="0 0 20 22" fill="#09090b" stroke="#fff" strokeWidth="1.5" strokeLinejoin="round">
            <path d="M2.5 1.8L17.2 11.4L10.3 12.6L7.4 19.2L2.5 1.8Z" />
          </svg>
        </motion.div>
      )}
    </div>
  );
}
