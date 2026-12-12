import { Screenshot } from './Screenshot';
import styles from './Gallery.module.css';

const plates = [
  {
    src: '/assets/plate-discovery.png',
    width: 1800,
    height: 1974,
    alt: 'Yoho Music 发现页与交互封面舞台实机截图',
    label: '放大查看发现页实机截图',
    caption: '发现页与交互封面舞台 · 私人漫游、竖条展方歌单与 3D 透视轮播',
    title: '发现页与 3D 透视歌单',
    detail: '无侧边栏悬浮顶栏 · 竖条展方画廊',
  },
  {
    src: '/assets/plate-canvas-playbar.png',
    width: 1800,
    height: 1755,
    alt: 'Yoho Music 无限封面画布与极光液态播放条实机截图',
    label: '放大查看无限画布实机截图',
    caption: '无限封面画布与自动隐藏极光液态播放条四态演进',
    title: '无限画布与极光播放条',
    detail: '2D 惯性漫游 · 转一转浮岛与四态形变',
  },
  {
    src: '/assets/plate-players.png',
    width: 1800,
    height: 1974,
    alt: 'Yoho Music 逐字歌词舞台与复古唱机实机截图',
    label: '放大查看歌词舞台与复古唱机实机截图',
    caption: '逐字歌词舞台、复古黑胶唱盘与复古磁带卡座',
    title: '逐字歌词与复古唱机',
    detail: '封面动态取色 · 黑胶唱盘与磁带卡座',
  },
];

export function Gallery() {
  return (
    <>
      <div className={styles.galleryHead} id="gallery-section">
        <h3 className={styles.galleryLabel}>实机界面一览（点击任意画面查看高清大图）</h3>
      </div>
      <div className={styles.platesGrid3}>
        {plates.map(plate => (
          <figure className={styles.plateCard} key={plate.src}>
            <Screenshot image={plate} className={styles.plateImgBtn} />
            <figcaption className={styles.plateCaption}>
              <strong>{plate.title}</strong>
              <span>{plate.detail}</span>
            </figcaption>
          </figure>
        ))}
      </div>
    </>
  );
}
