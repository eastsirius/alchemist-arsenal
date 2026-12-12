import type { Container } from '@/api/types'

export interface ContainerOption {
  value: number
  label: string
  children?: ContainerOption[]
}

export function toContainerOptions(nodes: Container[]): ContainerOption[] {
  return nodes.map((node) => ({
    value: node.id,
    label: node.name,
    children: toContainerOptions(node.children || []),
  }))
}
