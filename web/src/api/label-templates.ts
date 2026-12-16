import api, { apiBase } from './client'
import type {
  LabelTemplate,
  LabelTemplateCreatePayload,
  LabelTemplateKind,
  LabelTemplateUpdatePayload,
} from './types'

export const labelTemplatesApi = {
  list(workspaceId: number, kind?: LabelTemplateKind) {
    return api
      .get<LabelTemplate[]>(`/workspaces/${workspaceId}/label-templates`, {
        params: kind ? { kind } : undefined,
      })
      .then((r) => r.data)
  },
  get(workspaceId: number, templateId: number) {
    return api
      .get<LabelTemplate>(`/workspaces/${workspaceId}/label-templates/${templateId}`)
      .then((r) => r.data)
  },
  create(workspaceId: number, payload: LabelTemplateCreatePayload) {
    return api
      .post<LabelTemplate>(`/workspaces/${workspaceId}/label-templates`, payload)
      .then((r) => r.data)
  },
  update(workspaceId: number, templateId: number, payload: LabelTemplateUpdatePayload) {
    return api
      .patch<LabelTemplate>(`/workspaces/${workspaceId}/label-templates/${templateId}`, payload)
      .then((r) => r.data)
  },
  remove(workspaceId: number, templateId: number) {
    return api.delete(`/workspaces/${workspaceId}/label-templates/${templateId}`)
  },
  uploadBackground(workspaceId: number, templateId: number, file: File | Blob, fileName = 'background.png') {
    const form = new FormData()
    form.append('file', file, fileName)
    return api
      .post<LabelTemplate>(
        `/workspaces/${workspaceId}/label-templates/${templateId}/background`,
        form,
      )
      .then((r) => r.data)
  },
}

export function labelTemplateBackgroundUrl(
  workspaceId: number,
  templateId: number,
  version?: string,
): string {
  const suffix = version ? `?v=${encodeURIComponent(version)}` : ''
  return `${apiBase()}/workspaces/${workspaceId}/label-templates/${templateId}/background${suffix}`
}
