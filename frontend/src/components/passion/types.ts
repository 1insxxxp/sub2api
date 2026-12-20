import type Icon from '../icons/Icon.vue'

export type IconName = InstanceType<typeof Icon>['$props']['name']
export type Tone = 'neutral' | 'brand' | 'info' | 'success' | 'warning' | 'danger'
export type ControlSize = 'compact' | 'default' | 'comfortable'
export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'
export type OptionValue = string | number
export interface Option<T extends OptionValue = OptionValue> {
  value: T
  label: string
  disabled?: boolean
}
