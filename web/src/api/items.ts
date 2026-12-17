import api, { apiBase } from './client'
import type {
  Attachment,
  Item,
  ItemClass,
  ItemClassPayload,
  ItemCreatePayload,
  ItemLog,
  ItemWithClassPayload,
  ItemWithClassResult,
  PageResult,
} from './types'

export interface ItemClassListParams {
  q?: string
  show_deprecated?: boolean
  page?: number
  page_size?: number
}

export interface ItemListParams extends ItemClassListParams {
  class_id?: number
  container_id?: number
  outbound_status?: string
}

export const itemsApi = {
  listClasses(workspaceId: number, params: ItemClassListParams = {}) {
    return api
      .get<PageResult<ItemClass>>(`/workspaces/${workspaceId}/item-classes`, { params })
      .then((r) => r.data)
  },
  createClass(workspaceId: number, payload: ItemClassPayload) {
    return api
      .post<ItemClass>(`/workspaces/${workspaceId}/item-classes`, payload)
      .then((r) => r.data)
  },
  getClass(workspaceId: number, classId: number) {
    return api
      .get<ItemClass>(`/workspaces/${workspaceId}/item-classes/${classId}`)
      .then((r) => r.data)
  },
  updateClass(workspaceId: number, classId: number, payload: Partial<ItemClassPayload>) {
    return api
      .patch<ItemClass>(`/workspaces/${workspaceId}/item-classes/${classId}`, payload)
      .then((r) => r.data)
  },
  deprecateClass(workspaceId: number, classId: number, remark = '') {
    return api
      .post<ItemClass>(`/workspaces/${workspaceId}/item-classes/${classId}/deprecate`, { remark })
      .then((r) => r.data)
  },
  restoreClass(workspaceId: number, classId: number) {
    return api
      .post<ItemClass>(`/workspaces/${workspaceId}/item-classes/${classId}/restore`)
      .then((r) => r.data)
  },
  uploadPreview(workspaceId: number, classId: number, file: File) {
    const form = new FormData()
    form.append('file', file)
    return api.post(`/workspaces/${workspaceId}/item-classes/${classId}/preview`, form)
  },
  deletePreview(workspaceId: number, classId: number) {
    return api.delete(`/workspaces/${workspaceId}/item-classes/${classId}/preview`)
  },
  listAttachments(workspaceId: number, classId: number) {
    return api
      .get<Attachment[]>(`/workspaces/${workspaceId}/item-classes/${classId}/attachments`)
      .then((r) => r.data)
  },
  uploadAttachment(workspaceId: number, classId: number, file: File, name = '') {
    const form = new FormData()
    if (name) form.append('name', name)
    form.append('file', file)
    return api
      .post<Attachment>(`/workspaces/${workspaceId}/item-classes/${classId}/attachments`, form, {
        timeout: 600000,
      })
      .then((r) => r.data)
  },
  addReferenceAttachment(
    workspaceId: number,
    classId: number,
    payload: { name: string; ref_path: string },
  ) {
    return api
      .post<Attachment>(`/workspaces/${workspaceId}/item-classes/${classId}/attachments/reference`, payload)
      .then((r) => r.data)
  },
  deleteAttachment(workspaceId: number, classId: number, attachmentId: number) {
    return api.delete(
      `/workspaces/${workspaceId}/item-classes/${classId}/attachments/${attachmentId}`,
    )
  },
  listItems(workspaceId: number, params: ItemListParams = {}) {
    return api
      .get<PageResult<Item>>(`/workspaces/${workspaceId}/items`, { params })
      .then((r) => r.data)
  },
  createItems(workspaceId: number, payload: ItemCreatePayload) {
    return api.post<Item[]>(`/workspaces/${workspaceId}/items`, payload).then((r) => r.data)
  },
  createWithClass(workspaceId: number, payload: ItemWithClassPayload) {
    return api
      .post<ItemWithClassResult>(`/workspaces/${workspaceId}/items/with-class`, payload)
      .then((r) => r.data)
  },
  getItem(workspaceId: number, itemId: number) {
    return api.get<Item>(`/workspaces/${workspaceId}/items/${itemId}`).then((r) => r.data)
  },
  updateRemark(workspaceId: number, itemId: number, remark: string) {
    return api
      .patch<Item>(`/workspaces/${workspaceId}/items/${itemId}`, { remark })
      .then((r) => r.data)
  },
  stockIn(workspaceId: number, itemId: number, containerId: number) {
    return api
      .post<Item>(`/workspaces/${workspaceId}/items/${itemId}/stock-in`, {
        container_id: containerId,
      })
      .then((r) => r.data)
  },
  stockOut(workspaceId: number, itemId: number, remark = '') {
    return api
      .post<Item>(`/workspaces/${workspaceId}/items/${itemId}/stock-out`, { remark })
      .then((r) => r.data)
  },
  attach(workspaceId: number, itemId: number, targetItemId: number) {
    return api
      .post<Item>(`/workspaces/${workspaceId}/items/${itemId}/attach`, {
        target_item_id: targetItemId,
      })
      .then((r) => r.data)
  },
  detach(
    workspaceId: number,
    itemId: number,
    payload: { status: string; container_id: number; outbound_status: string },
  ) {
    return api
      .post<Item>(`/workspaces/${workspaceId}/items/${itemId}/detach`, payload)
      .then((r) => r.data)
  },
  deprecate(workspaceId: number, itemId: number, remark = '') {
    return api
      .post<Item>(`/workspaces/${workspaceId}/items/${itemId}/deprecate`, { remark })
      .then((r) => r.data)
  },
  restore(workspaceId: number, itemId: number) {
    return api
      .post<Item>(`/workspaces/${workspaceId}/items/${itemId}/restore`)
      .then((r) => r.data)
  },
  itemLogs(workspaceId: number, itemId: number, page = 1, pageSize = 20) {
    return api
      .get<PageResult<ItemLog>>(`/workspaces/${workspaceId}/items/${itemId}/logs`, {
        params: { page, page_size: pageSize },
      })
      .then((r) => r.data)
  },
  classLogs(workspaceId: number, classId: number, page = 1, pageSize = 20) {
    return api
      .get<PageResult<ItemLog>>(`/workspaces/${workspaceId}/item-classes/${classId}/logs`, {
        params: { page, page_size: pageSize },
      })
      .then((r) => r.data)
  },
}

export function itemClassPreviewUrl(workspaceId: number, classId: number, version?: string): string {
  const suffix = version ? `?v=${encodeURIComponent(version)}` : ''
  return `${apiBase()}/workspaces/${workspaceId}/item-classes/${classId}/preview${suffix}`
}

export function attachmentContentUrl(
  workspaceId: number,
  classId: number,
  attachmentId: number,
  download = false,
): string {
  const suffix = download ? '?download=1' : ''
  return `${apiBase()}/workspaces/${workspaceId}/item-classes/${classId}/attachments/${attachmentId}/content${suffix}`
}
