# Implementation Plan

## Phase 1: Database Schema & Core Services

- [x] 1. Create database migration for new tables
  - [x] 1.1 Create operators table with all required fields
    - Add id, tenant_id, username, password_hash, name, phone, email, role_id, status, timestamps
    - Add unique constraint on (tenant_id, username)
    - _Requirements: 3.1_
  - [x] 1.2 Create roles table with permissions JSONB field
    - Add id, tenant_id, name, description, permissions, is_system, timestamps
    - Add unique constraint on (tenant_id, name)
    - _Requirements: 3.2_
  - [x] 1.3 Create commission_policies table
    - Add id, tenant_id, name, description, level1_rate, level2_rate, team_rate, director_rate, is_default, status, timestamps
    - _Requirements: 5.1_
  - [x] 1.4 Create promoter_policies association table
    - Add id, tenant_id, promoter_id, policy_id, effective_from, effective_to, timestamps
    - _Requirements: 5.2_
  - [x] 1.5 Create spread_rebind_logs table
    - Add id, tenant_id, operation_type, operator_id, operator_name, target_ids, old_value, new_value, affected_count, remark, timestamps
    - Add index on (tenant_id, created_at)
    - _Requirements: 6.1, 6.4_
  - [x] 1.6 Add extension fields to members table
    - Add parent_promoter_id, policy_id, promoter_level, team_count columns
    - _Requirements: 4.2, 5.2_

- [x] 2. Implement SpreadRebindService
  - [x] 2.1 Implement RebindCustomer method
    - Update customer's spread_uid to new promoter
    - Record rebind log
    - _Requirements: 1.1_
  - [x] 2.2 Write property test for single customer rebind





    - **Property 1: 客户换绑后推广关系正确更新**
    - **Validates: Requirements 1.1**
  - [x] 2.3 Implement BatchRebindCustomers method
    - Batch update all selected customers' spread_uid
    - Record batch rebind log with affected count
    - _Requirements: 1.2_

  - [x] 2.4 Write property test for batch customer rebind




    - **Property 2: 批量换绑影响所有选中客户**
    - **Validates: Requirements 1.2**
  - [x] 2.5 Implement ClearCustomerBinding method
    - Set customer's spread_uid to empty
    - Record clear log
    - _Requirements: 1.3_
  - [x] 2.6 Implement BatchClearCustomerBindings method
    - Batch clear all selected customers' spread_uid
    - Record batch clear log
    - _Requirements: 1.4_

  - [x] 2.7 Write property test for clear binding




    - **Property 3: 清除绑定后推广关系为空**
    - **Validates: Requirements 1.3, 1.4**
  - [x] 2.8 Implement CheckCircularBinding method
    - Traverse relationship chain to detect cycles
    - Return error if cycle detected
    - _Requirements: 1.5, 2.3_
  - [x] 2.9 Write property test for circular binding detection





    - **Property 4: 循环绑定检测**
    - **Validates: Requirements 1.5, 2.3**
  - [x] 2.10 Implement RebindPromoterParent method
    - Update promoter's parent_promoter_id
    - Recalculate team statistics
    - _Requirements: 2.1_
  - [x] 2.11 Implement ClearPromoterParent method
    - Set promoter's parent_promoter_id to null
    - Update team statistics
    - _Requirements: 2.2_


- [x] 3. Checkpoint - Ensure all tests pass




  - Ensure all tests pass, ask the user if questions arise.

## Phase 2: Permission & Policy Services

- [x] 4. Implement OperatorPermissionService





  - [x] 4.1 Implement CreateOperator method


    - Create operator with username, password_hash, name, phone, role_id
    - Hash password using bcrypt
    - _Requirements: 3.1_

  - [x] 4.2 Implement UpdateOperator method

    - Update operator fields
    - Record permission change log if role changed
    - _Requirements: 3.5_
  - [x] 4.3 Implement AssignPermissions method


    - Update operator's role or direct permissions
    - _Requirements: 3.2_
  - [x] 4.4 Implement CheckPermission method


    - Check if operator has specific permission
    - Return boolean result
    - _Requirements: 3.4_
  - [x] 4.5 Write property test for permission check


    - **Property 6: 权限检查正确拒绝无权限操作**
    - **Validates: Requirements 3.4**

  - [x] 4.6 Implement DisableOperator method

    - Set operator status to disabled
    - Terminate all active sessions
    - _Requirements: 3.6_
  - [x] 4.7 Implement GetOperatorPermissions method


    - Return list of permissions for operator
    - _Requirements: 3.3_

- [x] 5. Implement CommissionPolicyService
  - [x] 5.1 Implement CreatePolicy method
    - Create policy with all rate fields
    - _Requirements: 5.1_
  - [x] 5.2 Implement UpdatePolicy method
    - Update policy fields
    - _Requirements: 5.5_
  - [x] 5.3 Implement DeletePolicy method
    - Check no promoters associated before delete
    - _Requirements: 5.1_
  - [x] 5.4 Implement AssociatePromoterPolicy method
    - Link promoter to policy
    - Set effective_from timestamp
    - _Requirements: 5.2_
  - [x] 5.5 Implement GetPromoterPolicy method
    - Return policy for promoter or default policy
    - _Requirements: 5.3_

  - [x] 5.6 Write property test for policy fallback




    - **Property 8: 未关联政策使用默认比例**
    - **Validates: Requirements 5.3**

  - [x] 5.7 Implement CalculateOrderCommission method




    - Calculate commission using promoter's policy rates
    - Support multi-level commission calculation
    - _Requirements: 5.4, 7.1, 7.2_

  - [x] 5.8 Write property test for commission calculation




    - **Property 7: 分佣政策正确应用于佣金计算**
    - **Validates: Requirements 5.2, 5.4**

  - [x] 5.9 Write property test for team commission




    - **Property 9: 团队佣金按层级正确计算**
    - **Validates: Requirements 7.1, 7.2**

- [x] 6. Implement RebindLogService
  - [x] 6.1 Implement LogRebind method
    - Insert log record with all required fields
    - _Requirements: 6.1, 6.4_

  - [x] 6.2 Write property test for log completeness




    - **Property 5: 换绑操作产生完整日志**
    - **Validates: Requirements 1.6, 6.1, 6.4**
  - [x] 6.3 Implement QueryLogs method
    - Support filtering by time range, operation type, operator
    - Return paginated results
    - _Requirements: 6.2_
  - [x] 6.4 Implement ExportLogs method





    - Generate Excel file with log data
    - _Requirements: 6.3_

- [x] 7. Checkpoint - Ensure all tests pass





  - Ensure all tests pass, ask the user if questions arise.

## Phase 3: API Handlers

- [x] 8. Create SpreadRebindHandler
  - [x] 8.1 Implement POST /distribution/customers/:id/rebind endpoint
    - Single customer rebind API
    - _Requirements: 1.1_
  - [x] 8.2 Implement POST /distribution/customers/batch-rebind endpoint
    - Batch customer rebind API
    - _Requirements: 1.2_
  - [x] 8.3 Implement POST /distribution/customers/:id/clear endpoint
    - Single customer clear binding API
    - _Requirements: 1.3_
  - [x] 8.4 Implement POST /distribution/customers/batch-clear endpoint
    - Batch customer clear binding API
    - _Requirements: 1.4_
  - [x] 8.5 Implement PUT /distribution/promoters/:id/parent endpoint
    - Promoter parent rebind API
    - _Requirements: 2.1_
  - [x] 8.6 Implement DELETE /distribution/promoters/:id/parent endpoint
    - Clear promoter parent API
    - _Requirements: 2.2_
  - [x] 8.7 Implement GET /distribution/spread-customers endpoint
    - List customers with spread relationship
    - Support filtering and pagination
    - _Requirements: 1.1_

- [x] 9. Create OperatorHandler





  - [x] 9.1 Implement CRUD endpoints for operators


    - GET /operators, POST /operators, PUT /operators/:id, DELETE /operators/:id
    - _Requirements: 3.1_
  - [x] 9.2 Implement POST /operators/:id/permissions endpoint


    - Assign permissions to operator
    - _Requirements: 3.2_
  - [x] 9.3 Implement POST /operators/:id/disable endpoint


    - Disable operator account
    - _Requirements: 3.6_
  - [x] 9.4 Implement permission middleware


    - Check operator permission before handler execution
    - _Requirements: 3.4_

- [x] 10. Create CommissionPolicyHandler
  - [x] 10.1 Implement CRUD endpoints for policies
    - GET /commission-policies, POST /commission-policies, PUT /commission-policies/:id, DELETE /commission-policies/:id
    - _Requirements: 5.1_
  - [x] 10.2 Implement POST /promoters/:id/policy endpoint
    - Associate promoter with policy
    - _Requirements: 5.2_
  - [x] 10.3 Implement GET /promoters/:id/policy endpoint
    - Get promoter's current policy
    - _Requirements: 5.3_

- [x] 11. Create RebindLogHandler
  - [x] 11.1 Implement GET /distribution/rebind-logs endpoint
    - List rebind logs with filtering
    - _Requirements: 6.2_

  - [x] 11.2 Implement POST /distribution/rebind-logs/export endpoint




    - Export logs to Excel
    - _Requirements: 6.3_

- [x] 12. Register routes in router.go
  - Add all new endpoints to distribution group
  - Add operator endpoints to settings group
  - _Requirements: All_


- [x] 13. Checkpoint - Ensure all tests pass




  - Ensure all tests pass, ask the user if questions arise.

## Phase 4: Frontend Implementation

- [x] 14. Create spread-customer.vue page
  - [x] 14.1 Implement customer list with search and filter
    - Display customer info, current promoter, binding time
    - Support keyword search, promoter filter, date range filter
    - _Requirements: 1.1_
  - [x] 14.2 Implement single/batch selection
    - Add checkbox column for selection
    - Track selected customers
    - _Requirements: 1.2, 1.4_
  - [x] 14.3 Implement rebind dialog and actions
    - Create RebindDialog component
    - Handle single and batch rebind
    - _Requirements: 1.1, 1.2_
  - [x] 14.4 Implement clear binding actions
    - Handle single and batch clear
    - Show confirmation dialog
    - _Requirements: 1.3, 1.4_


- [x] 15. Create promoter-detail.vue page


  - [x] 15.1 Implement promoter info display


    - Show basic info, commission stats
    - _Requirements: 4.5_

  - [x] 15.2 Implement hierarchy tree display
    - Create PromoterTree component
    - Show parent and subordinates

    - _Requirements: 4.5_
  - [x] 15.3 Implement parent rebind functionality
    - Add rebind parent button and dialog
    - _Requirements: 2.1_

  - [x] 15.4 Implement add subordinate functionality
    - Add subordinate button and dialog
    - _Requirements: 4.3_

  - [x] 15.5 Implement policy association

    - Add policy selector
    - Handle policy association
    - _Requirements: 5.2_

- [x] 16. Create commission-policy.vue page
  - [x] 16.1 Implement policy list
    - Display all policies with rates
    - _Requirements: 5.1_
  - [x] 16.2 Implement create/edit policy dialog
    - Form with all rate fields
    - _Requirements: 5.1_
  - [x] 16.3 Implement set default policy
    - Toggle default policy
    - _Requirements: 5.3_
  - [x] 16.4 Implement delete policy
    - Check associations before delete
    - _Requirements: 5.1_

- [x] 17. Create rebind-log.vue page
  - [x] 17.1 Implement log list with filters
    - Display logs with all fields
    - Support time range, operation type, operator filters
    - _Requirements: 6.2_
  - [x] 17.2 Implement export functionality





    - Export to Excel button
    - _Requirements: 6.3_

- [x] 18. Create operator-list.vue page





  - [x] 18.1 Implement operator list


    - Display operators with status
    - _Requirements: 3.1_

  - [x] 18.2 Implement create/edit operator dialog

    - Form with all fields including role selection
    - _Requirements: 3.1_

  - [x] 18.3 Implement disable/enable operator

    - Toggle operator status
    - _Requirements: 3.6_


- [x] 19. Create role-permission.vue page




  - [x] 19.1 Implement role list


    - Display roles with permission count
    - _Requirements: 3.2_
  - [x] 19.2 Implement create/edit role dialog

    - Form with permission tree selection
    - _Requirements: 3.2_
  - [x] 19.3 Implement permission tree component


    - Hierarchical permission selection
    - _Requirements: 3.2_

- [x] 20. Create shared components





  - [x] 20.1 Create PromoterSelect component


    - Remote search promoter selector
    - _Requirements: 1.1, 2.1_
  - [x] 20.2 Create RebindDialog component


    - Reusable rebind dialog
    - _Requirements: 1.1, 1.2_
  - [x] 20.3 Create PromoterTree component


    - Hierarchy tree display
    - _Requirements: 4.5_

- [x] 21. Update router and menu
  - [x] 21.1 Add new routes to router/index.ts
    - Add all new page routes
    - _Requirements: All_
  - [x] 21.2 Update menu in layouts/default.vue
    - Add new menu items for distribution and settings
    - _Requirements: All_

- [x] 22. Create API functions in distribution.ts





  - [x] 22.1 Add spread customer API functions


    - getSpreadCustomers, rebindCustomer, batchRebindCustomers, clearCustomerBinding, batchClearCustomerBindings
    - _Requirements: 1.1-1.4_
  - [x] 22.2 Add promoter hierarchy API functions

    - getPromoterDetail, rebindPromoterParent, clearPromoterParent, addSubordinate
    - _Requirements: 2.1, 2.2, 4.2, 4.3_
  - [x] 22.3 Add commission policy API functions

    - getPolicies, createPolicy, updatePolicy, deletePolicy, associatePromoterPolicy
    - _Requirements: 5.1, 5.2_
  - [x] 22.4 Add rebind log API functions

    - getRebindLogs, exportRebindLogs
    - _Requirements: 6.2, 6.3_


- [x] 23. Create API functions for operators




  - [x] 23.1 Add operator API functions in new operator.ts file


    - getOperators, createOperator, updateOperator, deleteOperator, disableOperator
    - _Requirements: 3.1, 3.6_
  - [x] 23.2 Add role API functions

    - getRoles, createRole, updateRole, deleteRole
    - _Requirements: 3.2_


- [x] 24. Final Checkpoint - Ensure all tests pass




  - Ensure all tests pass, ask the user if questions arise.
