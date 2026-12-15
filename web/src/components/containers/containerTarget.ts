import type { Container } from '@/api/types'
import type { ContainerLabelTarget } from '@/platform/printer/label-template'

export interface ContainerPathEntry {
  container: Container
  path: string
}

export function buildContainerPathMap(nodes: Container[]): Map<number, ContainerPathEntry> {
  const map = new Map<number, ContainerPathEntry>()
  const walk = (list: Container[], parentPath: string) => {
    for (const node of list) {
      const path = parentPath ? `${parentPath} / ${node.name}` : node.name
      map.set(node.id, { container: node, path })
      if (node.children?.length) walk(node.children, path)
    }
  }
  walk(nodes, '')
  return map
}

export function findContainerEntry(
  nodes: Container[],
  containerId: number,
): ContainerPathEntry | null {
  return buildContainerPathMap(nodes).get(containerId) ?? null
}

export function toContainerLabelTarget(
  container: Container,
  nodes: Container[],
): ContainerLabelTarget {
  const entry = buildContainerPathMap(nodes).get(container.id)
  return {
    id: container.id,
    name: container.name,
    type_name: container.type?.name || '',
    path: entry?.path || container.name,
    description: container.description || '',
    created_at: container.created_at,
  }
}
