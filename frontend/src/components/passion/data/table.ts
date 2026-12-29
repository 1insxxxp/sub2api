import type { Column } from '@/components/common/types'

export type PDataTableKey = string | number
export type PDataTableMobileRole = 'identity' | 'status' | 'summary' | 'detail' | 'actions' | 'hidden'

export interface PDataTableColumn<Row = any> {
  key: string
  label: string
  align?: 'start' | 'end' | 'center'
  width?: number
  minWidth?: number
  maxWidth?: number
  sortable?: boolean
  mobileRole: PDataTableMobileRole
  formatter?: (row: Row) => string
}

export interface PDataTableSort {
  key: string
  direction: 'asc' | 'desc'
}

export function toDataTableColumns<Row>(columns: readonly PDataTableColumn<Row>[]): Column[] {
  return columns.map(column => ({
    key: column.mobileRole === 'actions' ? 'actions' : column.key,
    label: column.label,
    align: column.align,
    width: column.width,
    minWidth: column.minWidth,
    maxWidth: column.maxWidth,
    sortable: column.sortable,
    mobileHidden: column.mobileRole === 'hidden',
    formatter: column.formatter ? (_value: unknown, row: any) => column.formatter!(row) : undefined
  }))
}

export function toMobileRecordLayout<Row>(columns: readonly PDataTableColumn<Row>[]) {
  const find = (role: PDataTableMobileRole) => columns.find(column => column.mobileRole === role)?.key
  const firstVisible = columns.find(column => column.mobileRole !== 'actions' && column.mobileRole !== 'hidden')?.key
  return {
    title: find('identity') ?? firstVisible ?? '',
    status: find('status'),
    summary: columns.filter(column => column.mobileRole === 'summary').map(column => column.key),
    detailsOpen: false
  }
}

function isEmpty(value: unknown) {
  return value === null || value === undefined || value === ''
}

function compare(a: unknown, b: unknown): number {
  if (typeof a === 'number' && typeof b === 'number') return a - b
  return String(a).localeCompare(String(b), undefined, { numeric: true, sensitivity: 'base' })
}

export function sortRows<Row>(rows: Row[], sort: PDataTableSort): Row[] {
  return rows.map((row, index) => ({ row, index })).sort((left, right) => {
    const a = (left.row as Record<string, unknown>)[sort.key]
    const b = (right.row as Record<string, unknown>)[sort.key]
    const aEmpty = isEmpty(a)
    const bEmpty = isEmpty(b)
    if (aEmpty !== bEmpty) return aEmpty ? 1 : -1
    if (aEmpty && bEmpty) return left.index - right.index
    const result = compare(a, b)
    return result === 0 ? left.index - right.index : sort.direction === 'asc' ? result : -result
  }).map(item => item.row)
}
