export interface SidebarNavigationEntry {
  path: string
  label: string
  children?: SidebarNavigationEntry[]
}

export function filterSidebarNavigationEntries<T extends SidebarNavigationEntry>(
  entries: readonly T[],
  query: string,
): T[] {
  const normalizedQuery = query.trim().toLocaleLowerCase()
  if (!normalizedQuery) return [...entries]

  return entries.flatMap((entry) => {
    const searchableText = `${entry.label} ${entry.path}`.toLocaleLowerCase()
    if (searchableText.includes(normalizedQuery)) return [entry]

    const children = entry.children ? filterSidebarNavigationEntries(entry.children, normalizedQuery) : []
    return children.length ? [{ ...entry, children } as T] : []
  })
}
