import api, { appBase } from './client'
import type {
  BuiltinContainerIcon,
  Container,
  ContainerIcon,
  ContainerPayload,
  ContainerType,
  ContainerTypePayload,
} from './types'

export const containersApi = {
  listTypes(workspaceId: number) {
    return api.get<ContainerType[]>(`/workspaces/${workspaceId}/container-types`).then((r) => r.data)
  },
  createType(workspaceId: number, payload: ContainerTypePayload) {
    return api
      .post<ContainerType>(`/workspaces/${workspaceId}/container-types`, payload)
      .then((r) => r.data)
  },
  updateType(workspaceId: number, typeId: number, payload: Partial<ContainerTypePayload>) {
    return api
      .patch<ContainerType>(`/workspaces/${workspaceId}/container-types/${typeId}`, payload)
      .then((r) => r.data)
  },
  deleteType(workspaceId: number, typeId: number) {
    return api.delete(`/workspaces/${workspaceId}/container-types/${typeId}`)
  },
  tree(workspaceId: number) {
    return api.get<Container[]>(`/workspaces/${workspaceId}/containers`).then((r) => r.data)
  },
  createContainer(workspaceId: number, payload: ContainerPayload) {
    return api.post<Container>(`/workspaces/${workspaceId}/containers`, payload).then((r) => r.data)
  },
  updateContainer(
    workspaceId: number,
    containerId: number,
    payload: Partial<Pick<ContainerPayload, 'name' | 'description' | 'container_type_id'>>,
  ) {
    return api
      .patch<Container>(`/workspaces/${workspaceId}/containers/${containerId}`, payload)
      .then((r) => r.data)
  },
  moveContainer(workspaceId: number, containerId: number, parentId: number) {
    return api
      .post<Container>(`/workspaces/${workspaceId}/containers/${containerId}/move`, {
        parent_id: parentId,
      })
      .then((r) => r.data)
  },
  deleteContainer(workspaceId: number, containerId: number) {
    return api.delete(`/workspaces/${workspaceId}/containers/${containerId}`)
  },
  listIcons(workspaceId: number) {
    return api.get<ContainerIcon[]>(`/workspaces/${workspaceId}/container-icons`).then((r) => r.data)
  },
  uploadIcon(workspaceId: number, file: File) {
    const form = new FormData()
    form.append('file', file)
    return api
      .post<ContainerIcon>(`/workspaces/${workspaceId}/container-icons`, form)
      .then((r) => r.data)
  },
  deleteIcon(workspaceId: number, iconId: number) {
    return api.delete(`/workspaces/${workspaceId}/container-icons/${iconId}`)
  },
  builtinIcons() {
    return api.get<BuiltinContainerIcon[]>('/system/container-icons').then((r) => r.data)
  },
}

export function containerIconUrl(workspaceId: number, iconId: number): string {
  return `${appBase()}api/v1/workspaces/${workspaceId}/container-icons/${iconId}`
}
