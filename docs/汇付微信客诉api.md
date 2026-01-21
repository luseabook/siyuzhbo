这是一份整理好的汇付天下（斗拱平台）**微信客诉 (消费者投诉2.0)** API 对接文档。

这份文档基于汇付天下 V2 接口规范整理，包含了核心的**查询**、**详情**、**协商历史**及**处理投诉**接口。你可以直接复制发给 Kiro 使用。

---

### 汇付天下：微信客诉 API 对接文档

**文档说明**：
本模块用于对接微信支付“消费者投诉2.0”系统。商户需通过此接口处理用户的投诉（如申请退款、服务不满等），若超时未处理将影响商户号的交易功能。

**基础信息**：

* **请求方式**：`POST`
* **字符集**：`UTF-8`
* **Content-Type**：`application/json`
* **公共请求头**：标准汇付 V2 签名报文头 (sys_id, sign, etc.)

---

### 1. 查询投诉单列表及详情

**接口功能**：查询指定时间段内的投诉单列表，或根据投诉单号查询详情。
**接口地址**：`/v2/risk/complaint/list/query` (示例路径，请以控制台实际显示的 Request Path 为准)

#### 请求参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| **汇付商户号** | `huifu_id` | String | Y | 汇付分配的商户号 |
| **请求日期** | `req_date` | String | Y | `YYYYMMDD` |
| **请求流水号** | `req_seq_id` | String | Y | 唯一流水号 |
| **开始日期** | `begin_date` | String | Y | 格式 `YYYY-MM-DD` (跨度不超过30天) |
| **结束日期** | `end_date` | String | Y | 格式 `YYYY-MM-DD` |
| 分页大小 | `limit` | Number | N | 默认10，最大50 |
| 分页偏移 | `offset` | Number | N | 默认0 |
| 投诉单号 | `complaint_id` | String | N | 若传入则查询单笔详情，忽略日期范围 |
| 被诉商户号 | `complainted_mchid` | String | N | 微信侧商户号 (服务商模式下指定子商户时使用) |

#### 响应参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 说明 |
| --- | --- | --- | --- |
| **投诉单列表** | `data_list` | Array | 投诉单详情列表 (结构见下表) |
| 记录总数 | `total_count` | Number | 符合条件的总记录数 |
| 分页偏移 | `offset` | Number | 当前页偏移 |
| 分页大小 | `limit` | Number | 当前页大小 |

**`data_list` 内部结构 (核心字段):**

* `complaint_id`: 投诉单号
* `complaint_time`: 投诉时间 (yyyy-MM-ddTHH:mm:ss+08:00)
* `complaint_detail`: 投诉内容描述
* `complaint_state`: 状态 (`PENDING`:待处理, `PROCESSING`:处理中, `PROCESSED`:已处理)
* `payer_phone`: 用户联系电话 (掩码)
* `payer_openid`: 用户 OpenID
* `problem_description`: 投诉类型描述 (如"申请退款")
* `order_info`: 关联订单信息列表 (`transaction_id`, `out_trade_no`)
* `complaint_media_list`: 用户上传的图片列表 (包含 `media_url`)

---

### 2. 查询投诉协商历史

**接口功能**：获取指定投诉单的双方协商沟通记录。
**接口地址**：`/v2/risk/complaint/negotiation/history/query`

#### 请求参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| **汇付商户号** | `huifu_id` | String | Y | - |
| **投诉单号** | `complaint_id` | String | Y | 微信侧投诉单号 |
| 被诉商户号 | `complainted_mchid` | String | N | 微信侧商户号 |
| 分页大小 | `limit` | Number | N | 默认 50 |
| 分页偏移 | `offset` | Number | N | 默认 0 |

#### 响应参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 说明 |
| --- | --- | --- | --- |
| **协商历史** | `data_list` | Array | 历史记录列表 |

**`data_list` 内部结构:**

* `log_id`: 操作流水号
* `operate_time`: 操作时间
* `operator`: 操作人 (用户/商户/平台客服)
* `operate_type`: 操作类型 (如 `USER_CREATE_COMPLAINT`, `MERCHANT_RESPONSE`)
* `operate_details`: 操作内容 (回复的文字)
* `image_list`: 图片凭证 URL 列表

---

### 3. 回复用户 (处理投诉)

**接口功能**：商户向用户留言、回复处理意见。通常用于"处理中"状态。
**接口地址**：`/v2/risk/complaint/response`

#### 请求参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| **汇付商户号** | `huifu_id` | String | Y | - |
| **投诉单号** | `complaint_id` | String | Y | - |
| **被诉商户号** | `complainted_mchid` | String | Y | 微信侧商户号 |
| **回复内容** | `response_content` | String | Y | 回复给用户的文字 (200字以内) |
| 跳转链接 | `jump_url` | String | N | 小程序跳转链接 (用于引导用户处理) |
| 链接文案 | `jump_url_text` | String | N | 跳转链接显示的文字 |
| 图片列表 | `response_images` | Array | N | 图片 Media ID 列表 (需先调用图片上传接口) |

---

### 4. 反馈处理完成

**接口功能**：投诉处理完毕，向微信反馈"已处理完成"。
**接口地址**：`/v2/risk/complaint/complete`

#### 请求参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| **汇付商户号** | `huifu_id` | String | Y | - |
| **投诉单号** | `complaint_id` | String | Y | - |
| **被诉商户号** | `complainted_mchid` | String | Y | - |

> **注意**：调用此接口后，投诉单状态将变更为 `PROCESSED`。若用户不满意，仍可评价或申请平台介入。

---

### 5. 投诉图片下载

**接口功能**：下载用户上传的投诉凭证图片（微信返回的 `media_url` 通常无法直接访问，需通过此接口转存或获取流）。
**接口地址**：`/v2/risk/complaint/image/download`

#### 请求参数 (`data` 字段)

| 字段名 | 变量名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- | --- |
| **汇付商户号** | `huifu_id` | String | Y | - |
| **媒体链接** | `media_url` | String | Y | 查询详情接口返回的图片 URL |

#### 响应参数 (`data` 字段)

* 返回图片的 Base64 字符串或二进制流下载链接 (视具体实现而定)。

---

### JSON 请求示例 (回复用户)

```json
{
  "sys_id": "YOUR_SYS_ID",
  "sign_type": "RSA2",
  "sign": "SIGN_STRING...",
  "data": {
    "req_seq_id": "20231027001",
    "req_date": "20231027",
    "huifu_id": "6666000123456789",
    "complaint_id": "20000000000000000000",
    "complainted_mchid": "1234567890",
    "response_content": "您好，您的退款申请已通过，预计1-3个工作日到账，请留意。",
    "jump_url": "weixin://dl/business/?t=xxxxxx",
    "jump_url_text": "查看退款进度"
  }
}

```