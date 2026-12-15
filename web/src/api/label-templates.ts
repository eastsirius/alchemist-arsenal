import api from './client'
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
}
