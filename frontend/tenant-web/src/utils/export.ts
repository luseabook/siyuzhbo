/**
 * Excel export utility functions
 */
import * as XLSX from 'xlsx'

export interface ExportColumn {
  key: string
  title: string
  width?: number
  formatter?: (value: any, row: any) => string
}

/**
 * Export data to Excel file
 */
export function exportToExcel(
  data: any[],
  columns: ExportColumn[],
  filename: string = 'export'
): void {
  // Transform data according to columns
  const exportData = data.map(row => {
    const exportRow: Record<string, any> = {}
    columns.forEach(col => {
      const value = row[col.key]
      exportRow[col.title] = col.formatter ? col.formatter(value, row) : value
    })
    return exportRow
  })

  // Create worksheet
  const worksheet = XLSX.utils.json_to_sheet(exportData)

  // Set column widths
  const colWidths = columns.map(col => ({ wch: col.width || 15 }))
  worksheet['!cols'] = colWidths

  // Create workbook
  const workbook = XLSX.utils.book_new()
  XLSX.utils.book_append_sheet(workbook, worksheet, 'Sheet1')

  // Generate filename with timestamp
  const timestamp = new Date().toISOString().slice(0, 10)
  const fullFilename = `${filename}_${timestamp}.xlsx`

  // Download file
  XLSX.writeFile(workbook, fullFilename)
}

/**
 * Download blob as file
 */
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
