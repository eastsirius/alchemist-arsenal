import labelFontUrl from '@/assets/fonts/AlibabaPuHuiTi-Heavy.ttf?url'

const FONT_NAME = 'ArsenalLabelHeavy'

export const LABEL_FONT_FAMILY = `"${FONT_NAME}", "PingFang SC", "Noto Sans SC", "Microsoft YaHei", "Source Han Sans SC", sans-serif`

let fontPromise: Promise<void> | null = null

/**
 * 懒加载内置矢量字体（阿里巴巴普惠体 3.0 Heavy），用于标签文字渲染。
 * 该字体笔画粗壮，在 203 DPI 热敏二值化后仍能保持清晰的字形。
 */
export function ensureLabelFont(): Promise<void> {
  if (typeof document === 'undefined' || typeof FontFace === 'undefined') {
    return Promise.resolve()
  }
  if (fontPromise) return fontPromise
  fontPromise = (async () => {
    try {
      const regular = new FontFace(FONT_NAME, `url("${labelFontUrl}")`, {
        weight: '400',
        style: 'normal',
      })
      const bold = new FontFace(FONT_NAME, `url("${labelFontUrl}")`, {
        weight: '700',
        style: 'normal',
      })
      await Promise.all([regular.load(), bold.load()])
      document.fonts.add(regular)
      document.fonts.add(bold)
      await document.fonts.ready
    } catch {
      // 字体加载失败时回退到系统字体栈，避免影响模版预览与打印。
      fontPromise = null
    }
  })()
  return fontPromise
}
