export interface ExportColumn {
  key: string
  title: string
  width?: number
  formatter?: (value: any, row: any) => string
}

async function getXLSX() {
  return import('xlsx')
}

export async function exportToExcel(
  data: any[],
  columns: ExportColumn[],
  filename: string = 'export'
): Promise<void> {
  const exportData = data.map(row => {
    const exportRow: Record<string, any> = {}
    columns.forEach(col => {
      const value = row[col.key]
      exportRow[col.title] = col.formatter ? col.formatter(value, row) : value
    })
    return exportRow
  })

  const XLSX = await getXLSX()
  const worksheet = XLSX.utils.json_to_sheet(exportData)
  worksheet['!cols'] = columns.map(col => ({ wch: col.width || 15 }))

  const workbook = XLSX.utils.book_new()
  XLSX.utils.book_append_sheet(workbook, worksheet, 'Sheet1')

  const timestamp = new Date().toISOString().slice(0, 10)
  const fullFilename = `${filename}_${timestamp}.xlsx`
  XLSX.writeFile(workbook, fullFilename)
}

export function downloadBlob(blob: Blob, filename: string): void {
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}
