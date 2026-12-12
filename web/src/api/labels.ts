import api, { appBase } from './client'
import type {
  BuiltinLabelIcon,
  Label,
  LabelIcon,
  LabelPayload,
  LabelType,
  LabelTypePayload,
} from './types'

export const labelsApi = {
  listTypes(workspaceId: number) {
    return api.get<LabelType[]>(`/workspaces/${workspaceId}/label-types`).then((r) => r.data)
  },
  createType(workspaceId: number, payload: LabelTypePayload) {
    return api.post<LabelType>(`/workspaces/${workspaceId}/label-types`, payload).then((r) => r.data)
  },
  updateType(workspaceId: number, typeId: number, payload: Partial<LabelTypePayload>) {
    return api
      .patch<LabelType>(`/workspaces/${workspaceId}/label-types/${typeId}`, payload)
      .then((r) => r.data)
  },
  deleteType(workspaceId: number, typeId: number) {
    return api.delete(`/workspaces/${workspaceId}/label-types/${typeId}`)
  },
  tree(workspaceId: number, typeId: number) {
    return api
      .get<Label[]>(`/workspaces/${workspaceId}/label-types/${typeId}/labels`)
      .then((r) => r.data)
  },
  createLabel(workspaceId: number, typeId: number, payload: LabelPayload) {
    return api
      .post<Label>(`/workspaces/${workspaceId}/label-types/${typeId}/labels`, payload)
      .then((r) => r.data)
  },
  updateLabel(workspaceId: number, typeId: number, labelId: number, payload: Partial<LabelPayload>) {
    return api
      .patch<Label>(`/workspaces/${workspaceId}/label-types/${typeId}/labels/${labelId}`, payload)
      .then((r) => r.data)
  },
  deleteLabel(workspaceId: number, typeId: number, labelId: number) {
    return api.delete(`/workspaces/${workspaceId}/label-types/${typeId}/labels/${labelId}`)
  },
  listIcons(workspaceId: number) {
    return api.get<LabelIcon[]>(`/workspaces/${workspaceId}/label-icons`).then((r) => r.data)
  },
  uploadIcon(workspaceId: number, file: File) {
    const form = new FormData()
    form.append('file', file)
    return api
      .post<LabelIcon>(`/workspaces/${workspaceId}/label-icons`, form)
      .then((r) => r.data)
  },
  deleteIcon(workspaceId: number, iconId: number) {
    return api.delete(`/workspaces/${workspaceId}/label-icons/${iconId}`)
  },
  builtinIcons() {
    return api.get<BuiltinLabelIcon[]>('/system/label-icons').then((r) => r.data)
  },
}

export function labelIconUrl(workspaceId: number, iconId: number): string {
  return `${appBase()}api/v1/workspaces/${workspaceId}/label-icons/${iconId}`
}
