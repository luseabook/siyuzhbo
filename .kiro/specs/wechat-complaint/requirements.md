# Requirements Document

## Introduction

本功能模块用于对接汇付天下（斗拱平台）微信客诉（消费者投诉2.0）系统。商户需通过此功能处理用户的投诉（如申请退款、服务不满等），若超时未处理将影响商户号的交易功能。

系统将提供完整的投诉管理功能，包括投诉单列表查询、投诉详情查看、协商历史记录、回复用户、标记处理完成、投诉通知提醒、自动分配、时效监控、批量处理、数据导出、订单联动退款等核心功能，同时提供前端管理界面供运营人员使用。

## Glossary

- **Complaint System（客诉系统）**: 微信支付消费者投诉2.0系统，用于处理用户对商户的投诉
- **Huifu（汇付天下）**: 第三方支付服务商，提供微信客诉API的聚合接口
- **Complaint ID（投诉单号）**: 微信侧生成的唯一投诉标识
- **Complaint State（投诉状态）**: 投诉单的处理状态，包括 PENDING（待处理）、PROCESSING（处理中）、PROCESSED（已处理）
- **Complainted MchID（被诉商户号）**: 微信侧的商户号，用于标识被投诉的商户
- **Negotiation History（协商历史）**: 投诉单的双方沟通记录
- **Tenant Schema（租户模式）**: 多租户架构中的租户数据库模式
- **SLA（服务等级协议）**: 投诉处理的时效要求，通常为24小时内首次响应
- **Operator（操作员）**: 负责处理投诉的商户运营人员

## Requirements

### Requirement 1: 投诉单列表查询

**User Story:** As a merchant operator, I want to view a list of customer complaints, so that I can monitor and manage all pending complaints in a timely manner.

#### Acceptance Criteria

1. WHEN an operator accesses the complaint management page, THE Complaint System SHALL display a paginated list of complaints within the last 30 days
2. WHEN an operator filters complaints by date range, THE Complaint System SHALL return complaints within the specified date range (maximum 30 days span)
3. WHEN an operator filters complaints by status, THE Complaint System SHALL return complaints matching the selected status (PENDING, PROCESSING, or PROCESSED)
4. WHEN displaying the complaint list, THE Complaint System SHALL show complaint ID, complaint time, complaint content summary, status, problem type, and assigned operator for each item
5. WHEN the complaint list is empty, THE Complaint System SHALL display a clear empty state message
6. WHEN an operator searches by complaint ID or order number, THE Complaint System SHALL return matching complaints

### Requirement 2: 投诉详情查看

**User Story:** As a merchant operator, I want to view the details of a specific complaint, so that I can understand the full context of the customer's issue.

#### Acceptance Criteria

1. WHEN an operator selects a complaint from the list, THE Complaint System SHALL display the complete complaint details including complaint content, user contact information (masked), and related order information
2. WHEN displaying complaint details, THE Complaint System SHALL show all images uploaded by the user as viewable thumbnails
3. WHEN an operator clicks on a complaint image thumbnail, THE Complaint System SHALL download and display the full-size image via the Huifu image download API
4. WHEN displaying related orders, THE Complaint System SHALL show the transaction ID, merchant order number, order amount, and order status for each associated order
5. WHEN displaying complaint details, THE Complaint System SHALL show the remaining time before SLA breach

### Requirement 3: 协商历史查看

**User Story:** As a merchant operator, I want to view the negotiation history of a complaint, so that I can understand the communication context before responding.

#### Acceptance Criteria

1. WHEN an operator views a complaint detail, THE Complaint System SHALL display the complete negotiation history in chronological order
2. WHEN displaying negotiation records, THE Complaint System SHALL show the operator type (user, merchant, or platform), operation time, operation type, and content for each record
3. WHEN a negotiation record contains images, THE Complaint System SHALL display the images as viewable thumbnails

### Requirement 4: 回复用户

**User Story:** As a merchant operator, I want to respond to a customer complaint, so that I can communicate with the customer and resolve their issue.

#### Acceptance Criteria

1. WHEN an operator submits a response to a complaint, THE Complaint System SHALL send the response content to the customer via the Huifu API
2. WHEN an operator enters response content exceeding 200 characters, THE Complaint System SHALL prevent submission and display a character limit warning
3. WHEN an operator submits an empty response, THE Complaint System SHALL prevent submission and display a validation error
4. WHEN the response is successfully submitted, THE Complaint System SHALL refresh the negotiation history to show the new response
5. IF the Huifu API returns an error, THEN THE Complaint System SHALL display the error message to the operator
6. WHEN an operator uses a quick reply template, THE Complaint System SHALL populate the response content with the selected template text

### Requirement 5: 标记处理完成

**User Story:** As a merchant operator, I want to mark a complaint as resolved, so that I can close the complaint after the issue has been addressed.

#### Acceptance Criteria

1. WHEN an operator marks a complaint as complete, THE Complaint System SHALL call the Huifu complete API to update the complaint status
2. WHEN the complete operation succeeds, THE Complaint System SHALL update the complaint status to PROCESSED in the UI
3. IF the Huifu API returns an error, THEN THE Complaint System SHALL display the error message and maintain the current status
4. WHEN a complaint is already in PROCESSED status, THE Complaint System SHALL disable the complete button

### Requirement 6: 投诉统计仪表盘

**User Story:** As a merchant operator, I want to see complaint statistics, so that I can understand the overall complaint situation and response performance.

#### Acceptance Criteria

1. WHEN an operator views the complaint dashboard, THE Complaint System SHALL display the count of complaints by status (pending, processing, processed)
2. WHEN displaying statistics, THE Complaint System SHALL show the total number of complaints within the selected date range
3. WHEN there are pending complaints, THE Complaint System SHALL highlight the pending count with a warning color
4. WHEN displaying statistics, THE Complaint System SHALL show the average response time and SLA compliance rate
5. WHEN displaying statistics, THE Complaint System SHALL show a trend chart of complaints over the past 7 days

### Requirement 7: 投诉通知提醒

**User Story:** As a merchant operator, I want to receive notifications when new complaints arrive, so that I can respond to customers promptly.

#### Acceptance Criteria

1. WHEN a new complaint is detected during periodic sync, THE Complaint System SHALL send a notification to the assigned operator or all operators if unassigned
2. WHEN a complaint is approaching SLA breach (within 4 hours), THE Complaint System SHALL send an urgent reminder notification
3. WHEN a complaint has breached SLA, THE Complaint System SHALL send an escalation notification to the supervisor
4. WHEN displaying the complaint list, THE Complaint System SHALL show a badge indicating the number of unread/new complaints
5. WHEN an operator logs in, THE Complaint System SHALL display a summary of pending complaints requiring attention

### Requirement 8: 投诉自动分配

**User Story:** As a system administrator, I want complaints to be automatically assigned to operators, so that workload is distributed evenly and no complaint is left unattended.

#### Acceptance Criteria

1. WHEN a new complaint is synced, THE Complaint System SHALL automatically assign it to an available operator based on workload balancing
2. WHEN all operators have equal workload, THE Complaint System SHALL assign using round-robin distribution
3. WHEN an operator is unavailable (offline or on leave), THE Complaint System SHALL skip that operator in the assignment queue
4. WHEN an operator manually reassigns a complaint, THE Complaint System SHALL update the assignment and notify the new assignee
5. WHEN displaying the complaint list, THE Complaint System SHALL allow filtering by assigned operator

### Requirement 9: 投诉处理时效监控

**User Story:** As a supervisor, I want to monitor complaint handling timeliness, so that I can ensure SLA compliance and identify bottlenecks.

#### Acceptance Criteria

1. WHEN displaying a complaint, THE Complaint System SHALL show the elapsed time since complaint creation
2. WHEN a complaint exceeds 24 hours without first response, THE Complaint System SHALL mark it as SLA breached
3. WHEN displaying the dashboard, THE Complaint System SHALL show the number of complaints at risk of SLA breach (within 4 hours)
4. WHEN displaying the dashboard, THE Complaint System SHALL show the number of complaints that have breached SLA
5. WHEN an operator views their workload, THE Complaint System SHALL sort complaints by urgency (SLA remaining time)

### Requirement 10: 批量处理投诉

**User Story:** As a merchant operator, I want to perform batch operations on multiple complaints, so that I can handle similar complaints efficiently.

#### Acceptance Criteria

1. WHEN an operator selects multiple complaints, THE Complaint System SHALL enable batch operation buttons
2. WHEN an operator performs batch reply, THE Complaint System SHALL send the same response to all selected complaints
3. WHEN an operator performs batch complete, THE Complaint System SHALL mark all selected complaints as processed
4. WHEN batch operation partially fails, THE Complaint System SHALL display which complaints succeeded and which failed
5. WHEN performing batch operations, THE Complaint System SHALL limit the maximum selection to 50 complaints

### Requirement 11: 投诉数据导出

**User Story:** As a merchant operator, I want to export complaint data, so that I can analyze complaint trends and generate reports.

#### Acceptance Criteria

1. WHEN an operator clicks export, THE Complaint System SHALL generate an Excel file containing the filtered complaint data
2. WHEN exporting data, THE Complaint System SHALL include complaint ID, time, content, status, response content, response time, and operator information
3. WHEN the export data exceeds 10000 records, THE Complaint System SHALL split into multiple files or provide async download
4. WHEN export is complete, THE Complaint System SHALL provide a download link valid for 24 hours

### Requirement 12: 订单联动退款

**User Story:** As a merchant operator, I want to initiate refunds directly from the complaint detail page, so that I can quickly resolve refund-related complaints.

#### Acceptance Criteria

1. WHEN viewing a complaint with associated orders, THE Complaint System SHALL display a refund button for each refundable order
2. WHEN an operator initiates a refund, THE Complaint System SHALL call the existing refund service with the order information
3. WHEN the refund is successfully initiated, THE Complaint System SHALL auto-generate a response message informing the customer
4. IF the refund fails, THEN THE Complaint System SHALL display the error reason and allow retry
5. WHEN an order has already been refunded, THE Complaint System SHALL disable the refund button and show refund status

### Requirement 13: 操作日志审计

**User Story:** As a system administrator, I want the complaint data to be properly logged, so that I can audit complaint handling activities.

#### Acceptance Criteria

1. WHEN any complaint API is called, THE Complaint System SHALL log the request and response details for auditing purposes
2. WHEN an operator responds to a complaint, THE Complaint System SHALL record the operator ID, response time, and response content in the local database
3. WHEN an operator marks a complaint as complete, THE Complaint System SHALL record the completion time and operator ID in the local database
4. WHEN viewing complaint details, THE Complaint System SHALL display the operation history log

### Requirement 14: 前端界面 - 投诉列表页

**User Story:** As a merchant operator, I want a clear and intuitive complaint list interface, so that I can efficiently browse and manage complaints.

#### Acceptance Criteria

1. WHEN the complaint list page loads, THE Frontend SHALL display a data table with sortable columns for complaint time, status, and urgency
2. WHEN displaying the list, THE Frontend SHALL use color-coded status badges (red for pending, yellow for processing, green for processed)
3. WHEN displaying the list, THE Frontend SHALL show urgency indicators (red for SLA breached, orange for at risk, normal otherwise)
4. WHEN an operator hovers over a complaint row, THE Frontend SHALL highlight the row and show quick action buttons
5. WHEN the page loads, THE Frontend SHALL display filter controls for date range, status, and assigned operator at the top

### Requirement 15: 前端界面 - 投诉详情页

**User Story:** As a merchant operator, I want a comprehensive complaint detail interface, so that I can view all information and take actions in one place.

#### Acceptance Criteria

1. WHEN the detail page loads, THE Frontend SHALL display complaint information in a structured layout with clear sections
2. WHEN displaying the page, THE Frontend SHALL show a left panel for complaint info and a right panel for negotiation history
3. WHEN displaying images, THE Frontend SHALL show thumbnails that expand to full size on click in a lightbox
4. WHEN displaying the response form, THE Frontend SHALL show a character counter and quick reply template selector
5. WHEN displaying related orders, THE Frontend SHALL show order cards with refund action buttons

### Requirement 16: 前端界面 - 统计仪表盘

**User Story:** As a merchant operator, I want a visual dashboard, so that I can quickly understand the complaint situation at a glance.

#### Acceptance Criteria

1. WHEN the dashboard loads, THE Frontend SHALL display summary cards showing counts for each complaint status
2. WHEN displaying the dashboard, THE Frontend SHALL show a line chart for complaint trends over the past 7 days
3. WHEN displaying the dashboard, THE Frontend SHALL show a pie chart for complaint type distribution
4. WHEN displaying the dashboard, THE Frontend SHALL show SLA compliance metrics with progress indicators
5. WHEN clicking on a summary card, THE Frontend SHALL navigate to the filtered complaint list
