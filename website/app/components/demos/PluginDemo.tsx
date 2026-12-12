'use client';

import { useId, useRef, useState } from 'react';
import { DemoIcon } from './DemoPlayer';
import styles from './PluginDemo.module.css';

const plugins = [
  { name: '本地电台', kind: '音乐源', host: 'radio.example', detail: '浏览精选电台与节目。' },
  { name: '播客目录', kind: '播客源', host: 'podcasts.example', detail: '通过目录发现播客节目。' },
] as const;
type Plugin = (typeof plugins)[number];

export function PluginDemo() {
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const [installedOnly, setInstalledOnly] = useState(false);
  const [installed, setInstalled] = useState<string[]>([]);
  const [pending, setPending] = useState<Plugin | null>(null);
  const visible = installedOnly ? plugins.filter(plugin => installed.includes(plugin.name)) : plugins;

  function showPermissions(plugin: Plugin) {
    setPending(plugin);
    dialog.current?.showModal();
  }

  function approve() {
    if (pending) setInstalled(items => items.includes(pending.name) ? items : [...items, pending.name]);
    dialog.current?.close();
  }

  return (
    <div className={styles.market}>
      <div className={styles.top}>
        <h3>插件市场</h3>
        <div className={styles.filters} role="group" aria-label="插件列表">
          <button type="button" aria-pressed={!installedOnly} onClick={() => setInstalledOnly(false)}>社区</button>
          <button type="button" aria-pressed={installedOnly} onClick={() => setInstalledOnly(true)}>已安装</button>
        </div>
      </div>
      {visible.length ? (
        <div className={styles.cards}>
          {visible.map(plugin => (
            <article key={plugin.name} className={styles.card}>
              <span className={styles.icon}><DemoIcon name={plugin.kind === '播客源' ? 'radio-tower' : 'music-2'} size={18} /></span>
              <h4>{plugin.name}</h4>
              <p>{plugin.detail}</p>
              {installed.includes(plugin.name)
                ? <span className={styles.status}>已安装</span>
                : <button type="button" onClick={() => showPermissions(plugin)}>查看权限</button>}
            </article>
          ))}
        </div>
      ) : <p className={styles.empty}>还没有安装示例插件。</p>}

      <dialog className={styles.permissions} ref={dialog} aria-labelledby={titleId} onClose={() => setPending(null)}>
        <h3 id={titleId}>{pending?.name}请求网络权限</h3>
        <p>安装前可查看插件请求访问的域名。</p>
        <code>{pending?.host}</code>
        <div className={styles.dialogActions}>
          <button type="button" onClick={() => dialog.current?.close()}>取消</button>
          <button type="button" onClick={approve}>允许并模拟安装</button>
        </div>
      </dialog>
    </div>
  );
}
