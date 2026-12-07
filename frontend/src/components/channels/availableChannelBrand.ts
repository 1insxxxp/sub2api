import type { GroupPlatform } from '@/types'

export interface AvailableChannelBrand {
  key: GroupPlatform | 'generic'
  label: string
  platform?: GroupPlatform
}

const brands: Record<AvailableChannelBrand['key'], AvailableChannelBrand> = {
  openai: { key: 'openai', label: 'OpenAI', platform: 'openai' },
  anthropic: { key: 'anthropic', label: 'Anthropic', platform: 'anthropic' },
  gemini: { key: 'gemini', label: 'Gemini', platform: 'gemini' },
  antigravity: { key: 'antigravity', label: 'Antigravity', platform: 'antigravity' },
  grok: { key: 'grok', label: 'Grok', platform: 'grok' },
  kimi: { key: 'kimi', label: 'Kimi', platform: 'kimi' },
  zhipu: { key: 'zhipu', label: 'Zhipu', platform: 'zhipu' },
  deepseek: { key: 'deepseek', label: 'DeepSeek', platform: 'deepseek' },
  minimax: { key: 'minimax', label: 'MiniMax', platform: 'minimax' },
  opencode_go: { key: 'opencode_go', label: 'OpenCode', platform: 'opencode_go' },
  ollama_cloud: { key: 'ollama_cloud', label: 'Ollama Cloud', platform: 'ollama_cloud' },
  composite: { key: 'composite', label: 'Composite', platform: 'composite' },
  typesafe: { key: 'typesafe', label: 'TypeSafe / Jev', platform: 'typesafe' },
  command_code: { key: 'command_code', label: 'Command Code', platform: 'command_code' },
  cline: { key: 'cline', label: 'Cline', platform: 'cline' },
  generic: { key: 'generic', label: 'AI' },
}

export function resolveAvailableChannelBrand(platform: string): AvailableChannelBrand {
  const value = platform.trim().toLowerCase()
  if (value.includes('command') || value.includes('codex')) return brands.command_code
  if (value.includes('cline')) return brands.cline
  if (value.includes('openai')) return brands.openai
  if (value.includes('anthropic') || value.includes('claude')) return brands.anthropic
  if (value.includes('gemini') || value.includes('google')) return brands.gemini
  if (value.includes('antigravity')) return brands.antigravity
  if (value.includes('grok') || value.includes('xai')) return brands.grok
  if (value.includes('kimi') || value.includes('moonshot')) return brands.kimi
  if (value.includes('zhipu') || value.includes('glm')) return brands.zhipu
  if (value.includes('deepseek')) return brands.deepseek
  if (value.includes('minimax')) return brands.minimax
  if (value.includes('opencode')) return brands.opencode_go
  if (value === 'ollama_cloud') return brands.ollama_cloud
  if (value.includes('typesafe')) return brands.typesafe
  if (value.includes('composite')) return brands.composite
  return brands.generic
}
