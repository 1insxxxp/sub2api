import type Icon from '../icons/Icon.vue'

export type IconName = InstanceType<typeof Icon>['$props']['name']
export type Tone = 'neutral' | 'brand' | 'info' | 'success' | 'warning' | 'danger'
export type ControlSize = 'compact' | 'default' | 'comfortable'
export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'
export type Placement = 'top' | 'top-start' | 'top-end' | 'bottom' | 'bottom-start' | 'bottom-end' | 'left' | 'left-start' | 'right' | 'right-start'
export type OptionValue = string | number
export type IllustrationScene = 'empty' | 'search' | 'offline' | 'complete' | 'locked' | 'missing' | 'workspace'
export interface ToastMessage {
  id: string
  title?: string
  tone?: Tone
  message: string
  duration?: number
  action?: { label: string }
  dismissLabel: string
  urgent?: boolean
}
export interface Option<T extends OptionValue = OptionValue> {
  value: T
  label: string
  displayLabel?: string
  disabled?: boolean
  group?: string
}
export interface RadioOption<T extends OptionValue = OptionValue> extends Option<T> {
  description?: string
}
export interface Tab<T extends OptionValue = OptionValue> extends Option<T> {
  count?: number
  countLabel?: string
}
