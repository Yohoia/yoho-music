import type { Metadata } from 'next';
import type { ReactNode } from 'react';
import './globals.css';

export const metadata: Metadata = {
  title: 'Yoho Music — 纯粹聆听，轻若无物',
  description: '使用 Go 1.27 与 MyGo 打造的原生桌面音乐播放器。无 WebView，无侧边栏纸感外壳、二维无限封面画布、自动隐藏极光播放条与免构建 JS/TS 插件生态。',
  icons: { icon: '/assets/icon.png' },
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}
