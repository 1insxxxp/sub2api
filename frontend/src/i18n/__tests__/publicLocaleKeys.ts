import { posix } from 'node:path'
import { parse } from 'vue/compiler-sfc'
import { preProcessFile } from 'typescript'

export function collectPublicAdminReferences(files: Record<string, string>): string[] {
  const pending = Object.keys(files).filter((path) => path === '../../App.vue' || (
    path.startsWith('../../views/') && !path.includes('/views/admin/')
  ))
  const visited = new Set<string>()
  const keys = new Set<string>()
  while (pending.length) {
    const path = pending.pop()!
    if (visited.has(path) || !files[path] || path.includes('/i18n/') || path.includes('/router/')) continue
    visited.add(path)
    const source = files[path]
    for (const key of source.matchAll(/(?:\bi18n\.t|\$t|\bt)\s*\(\s*['"`](admin\.[A-Za-z0-9_.-]+)/g)) keys.add(key[1])
    for (const call of source.matchAll(/(?:\bi18n\.t|\$t|\bt)\s*\(([^()]*)\)/g)) {
      for (const key of call[1].matchAll(/['"`](admin\.[A-Za-z0-9_.-]+)/g)) keys.add(key[1])
    }
    for (const key of source.matchAll(/(?:keypath|titleKey|descriptionKey)\s*[:=]\s*['"](admin\.[A-Za-z0-9_.-]+)/g)) {
      keys.add(key[1])
    }
    let script = source
    if (path.endsWith('.vue')) {
      const { descriptor } = parse(source, { filename: path })
      script = [descriptor.script?.content, descriptor.scriptSetup?.content].filter(Boolean).join('\n')
    }
    for (const { fileName } of preProcessFile(script, true, true).importedFiles) {
      const target = fileName.startsWith('@/')
        ? '../../' + fileName.slice(2)
        : fileName.startsWith('.') ? posix.normalize(posix.join(posix.dirname(path), fileName)) : ''
      if (!target) continue
      const resolved = [target, target + '.ts', target + '.vue', target + '/index.ts'].find((key) => key in files)
      if (resolved) pending.push(resolved)
    }
  }
  return [...keys].sort()
}
