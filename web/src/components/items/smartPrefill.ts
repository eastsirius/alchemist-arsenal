import type { SmartItemClassFields } from '@/api/types'

export interface SmartItemClassPrefill {
  fields: SmartItemClassFields
  warnings: string[]
  text: string
  images: File[]
  previewFile: File | null
}
