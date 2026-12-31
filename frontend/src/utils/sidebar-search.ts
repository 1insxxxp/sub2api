export interface SidebarNavigationEntry {
  path: string
  label: string
  children?: SidebarNavigationEntry[]
}

export interface SidebarSearchItem extends SidebarNavigationEntry {
  icon: unknown
  iconSvg?: string
  externalUrl?: string
  expandOnly?: boolean
  children?: SidebarSearchItem[]
}

export interface SidebarSearchSection {
  label: string
  items: SidebarSearchItem[]
}

export function sidebarSearchResults(sections: SidebarSearchSection[], query: string) {
  const results: { item: SidebarSearchItem; group: string }[] = []
  const seen = new Set<string>()
  function collect(items: SidebarSearchItem[], group: string) {
    for (const item of items) {
      if (!item.expandOnly && !seen.has(item.path)) {
        seen.add(item.path)
        results.push({ item, group })
      }
      if (item.children) collect(item.children, item.label)
    }
  }
  for (const section of sections) collect(filterSidebarNavigationEntries(section.items, query), section.label)
  return results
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
