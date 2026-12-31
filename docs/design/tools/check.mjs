import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { styles, themeData } from './styles.mjs'
import { validateSpecification } from './contracts.mjs'

const directory = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const root = resolve(directory, '../..')
const read = path => readFileSync(path, 'utf8')
const tokens = JSON.parse(read(join(directory, 'tokens.json')))
const catalog = JSON.parse(read(join(directory, 'catalog.json')))
const specification = JSON.parse(read(join(directory, 'specification.json')))
const references = JSON.parse(read(join(directory, 'reference-adoptions.json')))
const failures = []
const check = (condition, message) => { if (!condition) failures.push(message) }
const walk = path => readdirSync(path, { withFileTypes: true }).flatMap(entry => entry.isDirectory()
  ? walk(join(path, entry.name)) : [join(path, entry.name)])
const luminance = hex => {
  assert.match(hex, /^#[0-9a-f]{6}$/i)
  const [r, g, b] = [1, 3, 5].map(start => {
    const channel = Number.parseInt(hex.slice(start, start + 2), 16) / 255
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}
const contrast = (foreground, background) => {
  const pair = [luminance(foreground), luminance(background)].sort((a, b) => b - a)
  return (pair[0] + 0.05) / (pair[1] + 0.05)
}
assert.equal(contrast('#000000', '#ffffff'), 21)
assert.equal(contrast('#ffffff', '#ffffff'), 1)
const library = join(root, 'frontend/src/components/passion')
const entry = read(join(library, 'index.ts'))
check(tokens.status === 'preview' && catalog.status === tokens.status, 'Library stage differs')
check(tokens.specVersion === catalog.specVersion && read(join(directory, 'README.md')).includes(`\`${tokens.specVersion}\``), 'Review spec version across README, tokens and catalog')
check(specification.schemaVersion === 1 && specification.status === 'specified', 'Review detailed specification metadata')
check(read(join(directory, 'README.md')).includes(`\`${specification.version}\``), 'Document detailed specification version in README')
check(specification.tokenVersion === tokens.specVersion && specification.libraryVersion === catalog.specVersion, 'Detailed specification references a different preview baseline')
check(references.schemaVersion === 1, 'Unsupported reference ledger version')
check(references.lastReviewed && /^\d{4}-\d{2}-\d{2}$/.test(references.lastReviewed), 'Reference ledger needs a review date')
for (const field of ['adopt', 'doNotCopy', 'requiredUpdates']) check(Array.isArray(references.policy?.[field]) && references.policy[field].length > 0, `Reference policy is missing ${field}`)
const referenceIds = new Set()
const catalogPatterns = new Map((catalog.patterns ?? []).map(pattern => [pattern.name, pattern]))
for (const reference of references.entries ?? []) {
  check(!referenceIds.has(reference.id), `Duplicate reference entry ${reference.id}`)
  referenceIds.add(reference.id)
  check(/^vercel-[a-z0-9-]+$/.test(reference.id), `Invalid reference id ${reference.id}`)
  check(/^https:\/\/vercel\.com\//.test(reference.source), `Reference source must be an official Vercel URL ${reference.id}`)
  for (const field of ['observed', 'patterns', 'components', 'implementation', 'evidence']) {
    check(Array.isArray(reference[field]) && reference[field].length > 0, `Reference ${reference.id} is missing ${field}`)
  }
  check(typeof reference.passionRule === 'string' && reference.passionRule.length > 20, `Reference ${reference.id} needs a Passion rule`)
  for (const patternName of reference.patterns ?? []) {
    const source = catalogPatterns.get(patternName)?.source
    check(Array.isArray(source) ? source.includes(reference.id) : source === reference.id, `Pattern ${patternName} is not mapped to ${reference.id}`)
  }
  for (const source of reference.implementation ?? []) check(existsSync(join(root, source)), `Missing reference implementation ${source}`)
  for (const evidence of reference.evidence ?? []) check(existsSync(join(root, evidence)), `Missing reference evidence ${evidence}`)
}
check(read(join(directory, 'README.md')).includes('Vercel 参考采纳规范'), 'README must link the reference adoption rules')
failures.push(...validateSpecification({ directory, catalog, specification }))
check(read(join(library, 'tokens.css')) === styles(tokens), 'Regenerate tokens.css with node docs/design/tools/styles.mjs')
check(read(join(library, 'theme-colors.json')) === themeData(tokens), 'Regenerate theme-colors.json with node docs/design/tools/styles.mjs')
const css = read(join(library, 'passion.css'))
const variables = new Set([...styles(tokens).matchAll(/(--p-[\w-]+):/g), ...css.matchAll(/(--p-[\w-]+):/g)].map(match => match[1]))
for (const [, name] of css.matchAll(/var\((--p-[\w-]+)/g)) check(variables.has(name), `Undefined variable ${name}`)
check(!/(?:gradient\(|backdrop-filter|#[\da-f]{3,8}\b|!important)/i.test(css), 'Use tokens and flat surfaces in Passion UI')
const exports = [...entry.matchAll(/export \{ default as (P\w+) \} from '([^']+)'/g)]
check(JSON.stringify(exports.map(match => match[1]).sort()) === JSON.stringify([...catalog.preview].sort()), 'Preview registry differs from public exports')
for (const [, name, source] of exports) {
  const component = catalog.components.find(item => item.name === name)
  check(component && source === `./${component.layer}/${name}.vue` && existsSync(join(library, source)), `Invalid export ${name}`)
}
check(tokens.type.letterSpacing === 0, 'Letter spacing must be zero')
check(tokens.size.touchTarget >= 44, 'Touch targets must be at least 44px')
check(tokens.type.mobileInputFontSize >= 16, 'Mobile input font size must be at least 16px')
check(tokens.radius.surface <= 8 && tokens.radius.control <= 8, 'Surface and control radius must be at most 8px')
check(tokens.motion.maxTranslate <= 4, 'Default overlay movement must be at most 4px')
check(JSON.stringify(tokens.breakpoints) === JSON.stringify({ sm: 640, md: 768, lg: 1024, xl: 1280, '2xl': 1536 }), 'Breakpoint contract changed')
check(tokens.layers.popover < tokens.layers.modalBase && tokens.layers.modalBase + tokens.layers.modalMaxDepth * tokens.layers.modalStep < tokens.layers.toast, 'Overlay layer bands overlap')
check(new Set(tokens.spacing).size === tokens.spacing.length && tokens.spacing.every((value, index, list) => index === 0 || value > list[index - 1]), 'Spacing scale must be unique and sorted')
check(JSON.stringify(Object.keys(tokens.themes.light).sort()) === JSON.stringify(Object.keys(tokens.themes.dark).sort()), 'Theme keys differ')
check(tokens.defaultPalette === 'blue' && tokens.palettes?.blue, 'Default palette must retain the blue compatibility key')
const paletteKeys = ['brand', 'brandHover', 'onBrand', 'brandRgb', 'brandSoft', 'chart1']
for (const [name, palette] of Object.entries(tokens.palettes)) {
  check(/^[a-z]+$/.test(name), `Invalid palette id ${name}`)
  check(JSON.stringify(Object.keys(palette.light).sort()) === JSON.stringify(Object.keys(palette.dark).sort()), `Palette keys differ for ${name}`)
  for (const mode of ['light', 'dark']) {
    check(Object.keys(palette[mode]).every(key => paletteKeys.includes(key)), `Palette ${name}/${mode} overrides protected semantic colors`)
  }
}
const variants = Object.entries(tokens.palettes).flatMap(([palette, modes]) =>
  Object.entries(tokens.themes).map(([mode, base]) => [`${palette}/${mode}`, { ...base, ...modes[mode] }]))
let colorPairs = 0
for (const [name, theme] of variants) {
  const pair = (foreground, background, minimum) => {
    const result = contrast(theme[foreground], theme[background])
    colorPairs += 1
    check(result >= minimum, `${name} ${foreground}/${background} is ${result.toFixed(2)}, requires ${minimum}`)
  }
  for (const background of ['canvas', 'surface', 'surfaceRaised', 'surfaceMuted', 'hover', 'active', 'brandSoft']) {
    pair('text', background, 4.5)
    pair('textSecondary', background, 4.5)
  }
  pair('onBrand', 'brand', 4.5)
  pair('onBrand', 'brandHover', 4.5)
  pair('onDanger', 'danger', 4.5)
  pair('onSuccess', 'success', 4.5)
  pair('onPrimary', 'primary', 4.5)
  pair('onPrimary', 'primaryHover', 4.5)
  for (const background of ['surface', 'canvas', 'brandSoft', 'surfaceRaised', 'hover']) pair('brand', background, 4.5)
  for (const foreground of ['success', 'warning', 'danger', 'info', 'opsHealthy', 'opsCritical']) {
    pair(foreground, `${foreground}Soft`, 4.5)
    pair(foreground, 'surface', 4.5)
  }
  for (const background of ['canvas', 'surface', 'surfaceRaised']) {
    pair('borderControl', background, 3)
    pair('focus', background, 3)
  }
  for (let index = 1; index <= 6; index += 1) pair(`chart${index}`, 'surface', 3)
}
const contract = read(join(directory, 'components.md'))
const architecture = read(join(directory, 'architecture.md'))
check(new Set(catalog.components.map(component => component.name)).size === catalog.components.length, 'Duplicate public component names')
for (const component of catalog.components) {
  check(/^P[A-Z][A-Za-z]+$/.test(component.name), `Invalid public name ${component.name}`)
  check(['controls', 'feedback', 'overlays', 'data', 'layout'].includes(component.layer), `Invalid layer for ${component.name}`)
  check(['extend', 'extract', 'adapt', 'pattern', 'consolidate'].includes(component.action), `Invalid action for ${component.name}`)
  check(contract.split('\n').filter(line => line.startsWith(`| \`${component.name}\` | `) && /^\| `P\w+` \| .+? \| .+? \|$/.test(line)).length === 1, `Expected one contract row for ${component.name}`)
  for (const source of component.existing) check(existsSync(join(root, 'frontend/src', source)), `Missing source ${source}`)
}
const common = readdirSync(join(root, 'frontend/src/components/common')).filter(path => path.endsWith('.vue'))
for (const file of common) check(architecture.includes(`| ${file.replace('.vue', '')} |`), `Missing common disposition ${file}`)

const markdown = [
  ...walk(directory).filter(path => path.endsWith('.md')),
  join(root, 'docs/plans/2026-12-15-passion-design-system.md'),
  join(root, 'docs/plans/2026-12-20-passion-ui-specification.md'),
]
let localLinks = 0
let localAnchors = 0
const anchors = path => {
  const text = read(path).replace(/```[^\n]*\n[\s\S]*?```/g, '')
  const ids = [...text.matchAll(/<a\s+id="([^"]+)"[^>]*>/g)].map(match => match[1])
  const counts = new Map()
  for (const [, heading] of text.matchAll(/^#{1,6}\s+(.+)$/gm)) {
    const base = heading.toLowerCase().replace(/<[^>]*>/g, '').replace(/[^\p{L}\p{N}\p{M}_ -]/gu, '').trim().replace(/ /g, '-')
    const count = counts.get(base) ?? 0
    ids.push(count ? `${base}-${count}` : base)
    counts.set(base, count + 1)
  }
  return new Set(ids)
}
for (const path of markdown) {
  check(existsSync(path), `Missing document ${path}`)
  if (!existsSync(path)) continue
  const content = read(path)
  check(!/\u2014/.test(content), `Use plain punctuation in ${path}`)
  const withoutCode = content.replace(/```[^\n]*\n[\s\S]*?```/g, '')
  // This checks the inline links used by these documents, not arbitrary Markdown.
  for (const match of withoutCode.matchAll(/!?\[[^\]]*\]\(([^)]+)\)/g)) {
    const href = match[1].replace(/^<|>$/g, '')
    if (/^(https?:|mailto:)/.test(href)) continue
    const [relative, anchor] = href.split('#')
    const target = relative ? resolve(dirname(path), decodeURIComponent(relative)) : path
    localLinks += 1
    check(existsSync(target), `Broken link ${href} in ${path}`)
    if (anchor && existsSync(target) && target.endsWith('.md')) {
      localAnchors += 1
      check(anchors(target).has(decodeURIComponent(anchor)), `Broken anchor ${href} in ${path}`)
    }
  }
}
if (failures.length) {
  console.error(failures.join('\n'))
  process.exitCode = 1
} else {
  console.log(`Verified ${markdown.length} Markdown files, ${localLinks} local links (${localAnchors} anchors), ${catalog.components.length} detailed contracts, ${common.length} common dispositions, ${colorPairs} opaque color pairs`)
  console.log(`Specification ${specification.version} / ${specification.status}; preview baseline ${tokens.specVersion}: ${exports.length} preview exports, ${catalog.components.length - exports.length} planned`)
  console.log('Does not verify browser rendering, complete WCAG conformance, network links, or application tests.')
}
