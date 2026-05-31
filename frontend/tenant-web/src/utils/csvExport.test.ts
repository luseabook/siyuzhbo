import { describe, expect, it } from 'vitest'
import { buildCsv } from './csvExport'

describe('buildCsv', () => {
  it('writes headers and escapes values for spreadsheet-safe CSV output', () => {
    const csv = buildCsv(
      [
        { header: '商品名称', key: 'name' },
        { header: '销售额', key: 'amount' },
        { header: '备注', key: 'note' }
      ],
      [
        {
          name: 'A款, "限量"',
          amount: 12.5,
          note: '第一行\n第二行'
        }
      ]
    )

    expect(csv).toBe('商品名称,销售额,备注\r\n"A款, ""限量""",12.5,"第一行\n第二行"')
  })

  it('keeps a header-only file when the current query has no rows', () => {
    const csv = buildCsv([{ header: '日期', key: 'date' }], [])

    expect(csv).toBe('日期')
  })
})
