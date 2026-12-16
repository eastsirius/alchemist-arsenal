import type { LabelTemplateOrientation } from '@/api/types'
import archiveIndexLandscape from '@/assets/label-backgrounds/archive-index-landscape.png'
import archiveIndexPortrait from '@/assets/label-backgrounds/archive-index-portrait.png'
import astrolabeSealLandscape from '@/assets/label-backgrounds/astrolabe-seal-landscape.png'
import astrolabeSealPortrait from '@/assets/label-backgrounds/astrolabe-seal-portrait.png'
import parchmentScrollLandscape from '@/assets/label-backgrounds/parchment-scroll-landscape.png'
import parchmentScrollPortrait from '@/assets/label-backgrounds/parchment-scroll-portrait.png'

export interface BuiltinLabelBackground {
  key: string
  labelKey: string
  landscape: string
  portrait: string
}

export const BUILTIN_BACKGROUNDS: BuiltinLabelBackground[] = [
  {
    key: 'parchment-scroll',
    labelKey: 'labelTemplate.backgrounds.parchmentScroll',
    landscape: parchmentScrollLandscape,
    portrait: parchmentScrollPortrait,
  },
  {
    key: 'astrolabe-seal',
    labelKey: 'labelTemplate.backgrounds.astrolabeSeal',
    landscape: astrolabeSealLandscape,
    portrait: astrolabeSealPortrait,
  },
  {
    key: 'archive-index',
    labelKey: 'labelTemplate.backgrounds.archiveIndex',
    landscape: archiveIndexLandscape,
    portrait: archiveIndexPortrait,
  },
]

export function findBuiltinBackground(key?: string | null): BuiltinLabelBackground | null {
  if (!key) return null
  return BUILTIN_BACKGROUNDS.find((entry) => entry.key === key) ?? null
}

export function builtinBackgroundUrl(
  key: string | undefined | null,
  orientation: LabelTemplateOrientation,
): string {
  const entry = findBuiltinBackground(key)
  if (!entry) return ''
  return orientation === 'landscape' ? entry.landscape : entry.portrait
}
