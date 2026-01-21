/**
 * Print utility functions
 */

export interface PrintOptions {
  title?: string
  styles?: string
}

/**
 * Open print preview in new window
 */
export function openPrintWindow(content: string, options: PrintOptions = {}): void {
  const printWindow = window.open('', '_blank')
  if (!printWindow) {
    console.error('Failed to open print window')
    return
  }

  const html = `
    <!DOCTYPE html>
    <html>
    <head>
      <title>${options.title || '打印'}</title>
      <style>
        ${getDefaultPrintStyles()}
        ${options.styles || ''}
      </style>
    </head>
    <body>
      ${content}
    </body>
    </html>
  `

  printWindow.document.write(html)
  printWindow.document.close()
  
  // Wait for content to load before printing
  printWindow.onload = () => {
    printWindow.print()
  }
}

/**
 * Get default print styles
 */
function getDefaultPrintStyles(): string {
  return `
    * {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
    }
    body {
      font-family: 'Microsoft YaHei', Arial, sans-serif;
      font-size: 12px;
      line-height: 1.5;
      padding: 20px;
      color: #333;
    }
    .print-header {
      text-align: center;
      margin-bottom: 20px;
      padding-bottom: 15px;
      border-bottom: 2px solid #333;
    }
    .print-header h1 {
      font-size: 18px;
      margin-bottom: 8px;
    }
    .print-header .order-no {
      font-size: 14px;
      color: #666;
    }
    .print-section {
      margin-bottom: 15px;
    }
    .print-section-title {
      font-weight: bold;
      font-size: 13px;
      margin-bottom: 8px;
      padding-bottom: 5px;
      border-bottom: 1px solid #ddd;
    }
    .info-grid {
      display: grid;
      grid-template-columns: repeat(2, 1fr);
      gap: 8px;
    }
    .info-row {
      display: flex;
    }
    .info-label {
      font-weight: bold;
      min-width: 80px;
      color: #666;
    }
    .info-value {
      flex: 1;
    }
    .info-row.full-width {
      grid-column: span 2;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      margin: 10px 0;
    }
    th, td {
      border: 1px solid #ddd;
      padding: 8px;
      text-align: left;
    }
    th {
      background-color: #f5f5f5;
      font-weight: bold;
    }
    .text-right {
      text-align: right;
    }
    .text-center {
      text-align: center;
    }
    .total-row {
      font-weight: bold;
      background-color: #fafafa;
    }
    .print-footer {
      margin-top: 20px;
      padding-top: 15px;
      border-top: 1px dashed #ddd;
      font-size: 11px;
      color: #999;
      text-align: center;
    }
    @media print {
      body {
        padding: 10px;
      }
      .no-print {
        display: none;
      }
    }
  `
}

/**
 * Generate order receipt HTML
 */
export function generateOrderReceiptHtml(order: any): string {
  const items = order.items || []
  const itemsHtml = items.map((item: any) => `
    <tr>
      <td>${item.product_name}</td>
      <td class="text-center">${item.sku_spec || '-'}</td>
      <td class="text-right">¥${(item.price || 0).toFixed(2)}</td>
      <td class="text-center">${item.quantity}</td>
      <td class="text-right">¥${(item.total_amount || 0).toFixed(2)}</td>
    </tr>
  `).join('')

  return `
    <div class="print-header">
      <h1>订单小票</h1>
      <div class="order-no">订单号：${order.order_no}</div>
    </div>

    <div class="print-section">
      <div class="print-section-title">订单信息</div>
      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">下单时间：</span>
          <span class="info-value">${order.created_at || '-'}</span>
        </div>
        <div class="info-row">
          <span class="info-label">支付时间：</span>
          <span class="info-value">${order.paid_at || '-'}</span>
        </div>
        <div class="info-row">
          <span class="info-label">支付方式：</span>
          <span class="info-value">${order.pay_method || '-'}</span>
        </div>
        <div class="info-row">
          <span class="info-label">订单来源：</span>
          <span class="info-value">${getSourceText(order.source)}</span>
        </div>
      </div>
    </div>

    <div class="print-section">
      <div class="print-section-title">收货信息</div>
      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">收货人：</span>
          <span class="info-value">${order.receiver_name}</span>
        </div>
        <div class="info-row">
          <span class="info-label">联系电话：</span>
          <span class="info-value">${order.receiver_phone}</span>
        </div>
        <div class="info-row full-width">
          <span class="info-label">收货地址：</span>
          <span class="info-value">${order.receiver_address}</span>
        </div>
      </div>
    </div>

    <div class="print-section">
      <div class="print-section-title">商品明细</div>
      <table>
        <thead>
          <tr>
            <th>商品名称</th>
            <th class="text-center" style="width: 100px;">规格</th>
            <th class="text-right" style="width: 80px;">单价</th>
            <th class="text-center" style="width: 60px;">数量</th>
            <th class="text-right" style="width: 80px;">小计</th>
          </tr>
        </thead>
        <tbody>
          ${itemsHtml}
          <tr class="total-row">
            <td colspan="4" class="text-right">商品金额：</td>
            <td class="text-right">¥${(order.total_amount || 0).toFixed(2)}</td>
          </tr>
          <tr>
            <td colspan="4" class="text-right">运费：</td>
            <td class="text-right">¥${(order.freight_amount || 0).toFixed(2)}</td>
          </tr>
          <tr>
            <td colspan="4" class="text-right">优惠：</td>
            <td class="text-right">-¥${(order.discount_amount || 0).toFixed(2)}</td>
          </tr>
          <tr class="total-row">
            <td colspan="4" class="text-right">实付金额：</td>
            <td class="text-right" style="color: #f56c6c; font-size: 14px;">¥${(order.paid_amount || 0).toFixed(2)}</td>
          </tr>
        </tbody>
      </table>
    </div>

    ${order.remark ? `
    <div class="print-section">
      <div class="print-section-title">用户备注</div>
      <div>${order.remark}</div>
    </div>
    ` : ''}

    <div class="print-footer">
      打印时间：${new Date().toLocaleString()}
    </div>
  `
}

/**
 * Generate shipping label HTML
 */
export function generateShippingLabelHtml(order: any): string {
  const items = order.items || []
  const itemsHtml = items.map((item: any) => `
    <tr>
      <td>${item.product_name}</td>
      <td class="text-center">${item.sku_spec || '-'}</td>
      <td class="text-center">${item.quantity}</td>
    </tr>
  `).join('')

  return `
    <div class="print-header">
      <h1>发货单</h1>
      <div class="order-no">订单号：${order.order_no}</div>
    </div>

    <div class="print-section">
      <div class="print-section-title">收货信息</div>
      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">收货人：</span>
          <span class="info-value" style="font-size: 14px; font-weight: bold;">${order.receiver_name}</span>
        </div>
        <div class="info-row">
          <span class="info-label">联系电话：</span>
          <span class="info-value" style="font-size: 14px; font-weight: bold;">${order.receiver_phone}</span>
        </div>
        <div class="info-row full-width">
          <span class="info-label">收货地址：</span>
          <span class="info-value" style="font-size: 14px;">${order.receiver_address}</span>
        </div>
      </div>
    </div>

    ${order.express_company ? `
    <div class="print-section">
      <div class="print-section-title">物流信息</div>
      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">快递公司：</span>
          <span class="info-value">${order.express_company}</span>
        </div>
        <div class="info-row">
          <span class="info-label">运单号：</span>
          <span class="info-value">${order.express_no || '-'}</span>
        </div>
      </div>
    </div>
    ` : ''}

    <div class="print-section">
      <div class="print-section-title">商品清单</div>
      <table>
        <thead>
          <tr>
            <th>商品名称</th>
            <th class="text-center" style="width: 120px;">规格</th>
            <th class="text-center" style="width: 80px;">数量</th>
          </tr>
        </thead>
        <tbody>
          ${itemsHtml}
        </tbody>
      </table>
    </div>

    <div class="print-section">
      <div class="info-grid">
        <div class="info-row">
          <span class="info-label">下单时间：</span>
          <span class="info-value">${order.created_at || '-'}</span>
        </div>
        <div class="info-row">
          <span class="info-label">发货时间：</span>
          <span class="info-value">${order.shipped_at || new Date().toLocaleString()}</span>
        </div>
      </div>
    </div>

    ${order.seller_remark ? `
    <div class="print-section">
      <div class="print-section-title">卖家备注</div>
      <div>${order.seller_remark}</div>
    </div>
    ` : ''}

    <div class="print-footer">
      打印时间：${new Date().toLocaleString()}
    </div>
  `
}

/**
 * Get source text
 */
function getSourceText(source: string): string {
  const sourceMap: Record<string, string> = {
    live: '直播间',
    shop: '商城',
    share: '分享链接'
  }
  return sourceMap[source] || source || '-'
}
