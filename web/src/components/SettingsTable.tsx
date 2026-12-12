import type { ComponentProps, HTMLAttributes } from 'react'
import { Table } from 'antd'
import type { TableColumnsType, TableProps } from 'antd'

function SemanticTable(props: ComponentProps<'table'>) {
  return <table {...props} role="table" />
}

type Props<Row> = Omit<TableProps<Row>, 'columns'> & {
  columns: TableColumnsType<Row>
  labels?: Readonly<Record<number, string>>
}

/** 保留 Ant Design 的排序、分页和行操作，在窄屏为同一行数据补足字段名称。 */
export function SettingsTable<Row extends object>({ columns, labels, className, onRow, ...props }: Props<Row>) {
  const labelledColumns = columns.map((column, index) => ({
    ...column,
    onCell: (record: Row, rowIndex?: number): HTMLAttributes<HTMLTableCellElement> => ({
      ...column.onCell?.(record, rowIndex),
      role: 'cell',
      ...{ 'data-cell-label': labels?.[index] ?? (typeof column.title === 'string' ? column.title : undefined) },
    }),
    onHeaderCell: () => ({ role: 'columnheader' }),
  }))
  return <Table<Row> {...props} className={`settings-table ${className ?? ''}`} columns={labelledColumns}
    components={{ table: SemanticTable }}
    onRow={(record, index) => ({ ...onRow?.(record, index), role: 'row' })} />
}
