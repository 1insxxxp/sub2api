import { provide, shallowRef, type ComputedRef, type InjectionKey, type ShallowRef } from 'vue'

interface WorkspaceSections {
  title: ComputedRef<string>
  target: ShallowRef<HTMLElement | null>
}

export const workspaceSectionsKey: InjectionKey<WorkspaceSections> = Symbol('workspace-sections')

// The page owns its navigation state. Only the list moves, never the form or its draft.
export function provideWorkspaceSections(title: ComputedRef<string>) {
  const target = shallowRef<HTMLElement | null>(null)
  provide(workspaceSectionsKey, { title, target })
  return target
}
