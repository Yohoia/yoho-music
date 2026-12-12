'use client';

import Image from 'next/image';
import { useId, useRef, useState } from 'react';
import styles from './Screenshot.module.css';

export type ScreenshotDetails = {
  src: string;
  width: number;
  height: number;
  alt: string;
  label: string;
  caption: string;
};

export function Screenshot({ image, className }: { image: ScreenshotDetails; className: string }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const caption = useId();
  const [open, setOpen] = useState(false);

  function showScreenshot() {
    dialog.current?.showModal();
    setOpen(true);
  }

  return (
    <>
      <button type="button" className={className} aria-label={image.label} onClick={showScreenshot}>
        <Image src={image.src} width={image.width} height={image.height} alt={image.alt} />
      </button>
      <dialog
        ref={dialog}
        className={styles.lightbox}
        aria-labelledby={caption}
        onClose={() => setOpen(false)}
        onClick={event => {
          if (event.target === event.currentTarget) dialog.current?.close();
        }}
      >
        <div className={styles.lightboxBar}>
          <span id={caption} className={styles.lightboxCaption}>{image.caption}</span>
          <button className={styles.lightboxClose} type="button" aria-label="关闭大图预览" onClick={() => dialog.current?.close()}>✕</button>
        </div>
        {open && (
          <div className={styles.lightboxImgBox}>
            <Image src={image.src} width={image.width} height={image.height} alt={image.alt} />
          </div>
        )}
      </dialog>
    </>
  );
}
