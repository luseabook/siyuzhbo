export interface CsvColumn<T extends Record<string, unknown> = Record<string, unknown>> {
  header: string
  key: keyof T & string
  formatter?: (value: unknown, row: T) => string | number | boolean | null | undefined
}

function escapeCsvValue(value: unknown): string {
  if (value === null || value === undefined) return ''

  const text = String(value)
  if (/[",\r\n]/.test(text)) {
    return `"${text.replace(/"/g, '""')}"`
  }
  return text
}

export function buildCsv<T extends Record<string, unknown>>(columns: CsvColumn<T>[], rows: T[]): string {
  const header = columns.map((column) => escapeCsvValue(column.header)).join(',')
  const body = rows.map((row) => {
    return columns.map((column) => {
      const rawValue = row[column.key]
      const value = column.formatter ? column.formatter(rawValue, row) : rawValue
      return escapeCsvValue(value)
    }).join(',')
  })

  return [header, ...body].join('\r\n')
}

export function downloadCsv(filename: string, csv: string) {
  const blob = new Blob(['\ufeff', csv], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename.endsWith('.csv') ? filename : `${filename}.csv`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}

export function exportRowsToCsv<T extends Record<string, unknown>>(
  filename: string,
  columns: CsvColumn<T>[],
  rows: T[]
) {
  downloadCsv(filename, buildCsv(columns, rows))
}
