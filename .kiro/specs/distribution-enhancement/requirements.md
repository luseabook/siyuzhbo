# Requirements Document

## Introduction

本文档定义了分销系统增强功能的需求，包括推广关系换绑、后台管理人员权限控制、推广员后台绑定及分佣政策关联等核心功能。这些功能旨在提供更灵活的分销关系管理能力，确保推广员和总监能够准确获得佣金分成。

## Glossary

- **推广员 (Promoter)**: 参与分销推广的用户，可以获得推广佣金
- **客户 (Customer)**: 被推广员绑定的普通用户，其消费产生的佣金归属于推广员
- **推广关系 (Spread Relationship)**: 推广员与客户之间的绑定关系
- **换绑 (Rebind)**: 将客户从一个推广员转移到另一个推广员
- **清除绑定 (Clear Binding)**: 解除客户与推广员的绑定关系
- **分佣政策 (Commission Policy)**: 定义不同等级推广员的佣金比例规则
- **总监 (Director)**: 高级推广员，可以管理下级推广员并获得团队佣金
- **操作员 (Operator)**: 后台管理人员，拥有不同的操作权限

## Requirements

### Requirement 1: 推广关系换绑

**User Story:** As a 运营管理员, I want to 换绑客户的推广员关系, so that 可以灵活调整分销网络结构并处理推广员离职等情况。

#### Acceptance Criteria

1. WHEN 管理员选择单个客户并指定新推广员 THEN THE 系统 SHALL 将该客户的推广关系更新为新推广员并记录换绑日志
2. WHEN 管理员批量选择多个客户并指定新推广员 THEN THE 系统 SHALL 批量更新所有选中客户的推广关系并记录换绑日志
3. WHEN 管理员选择清除单个客户的推广关系 THEN THE 系统 SHALL 将该客户的推广员字段设为空并记录清除日志
4. WHEN 管理员批量选择多个客户并清除推广关系 THEN THE 系统 SHALL 批量清除所有选中客户的推广关系并记录清除日志
5. WHEN 换绑操作会导致循环推广关系 THEN THE 系统 SHALL 拒绝该操作并返回明确的错误提示
6. WHEN 换绑操作完成 THEN THE 系统 SHALL 记录操作日志包含操作人、操作时间、原推广员、新推广员、受影响客户列表

### Requirement 2: 推广员换绑

**User Story:** As a 运营管理员, I want to 更换推广员的上级推广员, so that 可以调整分销层级结构和团队归属。

#### Acceptance Criteria

1. WHEN 管理员为推广员指定新的上级推广员 THEN THE 系统 SHALL 更新该推广员的上级关系并重新计算团队结构
2. WHEN 管理员清除推广员的上级关系 THEN THE 系统 SHALL 将该推广员设为顶级推广员
3. WHEN 换绑操作会导致循环上下级关系 THEN THE 系统 SHALL 拒绝该操作并返回明确的错误提示
4. WHEN 推广员上级变更 THEN THE 系统 SHALL 更新所有相关的团队统计数据

### Requirement 3: 后台管理人员权限控制

**User Story:** As a 系统管理员, I want to 添加和管理后台操作员并分配不同权限, so that 可以实现精细化的权限控制和职责分离。

#### Acceptance Criteria

1. WHEN 管理员创建新操作员 THEN THE 系统 SHALL 允许设置用户名、密码、姓名、手机号和角色
2. WHEN 管理员为操作员分配权限 THEN THE 系统 SHALL 支持按功能模块选择具体操作权限
3. WHEN 操作员登录系统 THEN THE 系统 SHALL 根据其权限配置显示可访问的菜单和功能
4. WHEN 操作员执行无权限的操作 THEN THE 系统 SHALL 拒绝该操作并返回权限不足提示
5. WHEN 管理员修改操作员权限 THEN THE 系统 SHALL 立即生效并记录权限变更日志
6. WHEN 管理员禁用操作员账号 THEN THE 系统 SHALL 立即终止该操作员的所有会话

### Requirement 4: 推广员后台绑定与上下级管理

**User Story:** As a 运营管理员, I want to 在后台直接创建和绑定推广员并设置上下级关系, so that 可以快速搭建分销网络而无需用户自行申请。

#### Acceptance Criteria

1. WHEN 管理员在后台创建推广员 THEN THE 系统 SHALL 允许选择已有会员或创建新会员作为推广员
2. WHEN 管理员为推广员指定上级 THEN THE 系统 SHALL 建立上下级推广关系并更新团队统计
3. WHEN 管理员为推广员指定下级 THEN THE 系统 SHALL 批量建立下级推广关系
4. WHEN 推广员层级超过系统配置的最大层级 THEN THE 系统 SHALL 拒绝该操作并提示层级限制
5. WHEN 管理员查看推广员详情 THEN THE 系统 SHALL 显示完整的上下级关系树

### Requirement 5: 分佣政策关联

**User Story:** As a 运营管理员, I want to 为推广员关联分佣政策, so that 不同等级的推广员和总监可以按照各自的政策获得准确的佣金。

#### Acceptance Criteria

1. WHEN 管理员创建分佣政策 THEN THE 系统 SHALL 允许设置一级佣金比例、二级佣金比例、团队佣金比例
2. WHEN 管理员为推广员关联分佣政策 THEN THE 系统 SHALL 使用该政策计算该推广员的佣金
3. WHEN 推广员未关联分佣政策 THEN THE 系统 SHALL 使用系统默认的佣金比例
4. WHEN 订单产生佣金 THEN THE 系统 SHALL 根据各级推广员关联的分佣政策分别计算佣金金额
5. WHEN 分佣政策被修改 THEN THE 系统 SHALL 仅影响修改后产生的新订单佣金计算
6. WHEN 管理员查看佣金明细 THEN THE 系统 SHALL 显示使用的分佣政策名称和具体比例

### Requirement 6: 换绑日志与审计

**User Story:** As a 运营管理员, I want to 查看所有推广关系变更的历史记录, so that 可以追溯操作历史并进行审计。

#### Acceptance Criteria

1. WHEN 任何推广关系发生变更 THEN THE 系统 SHALL 记录完整的变更日志
2. WHEN 管理员查询换绑日志 THEN THE 系统 SHALL 支持按时间范围、操作类型、操作人筛选
3. WHEN 管理员导出换绑日志 THEN THE 系统 SHALL 生成包含完整信息的Excel文件
4. WHEN 换绑日志记录 THEN THE 系统 SHALL 包含操作时间、操作人、操作类型、原值、新值、受影响用户ID

### Requirement 7: 团队佣金计算

**User Story:** As a 总监级推广员, I want to 获得团队成员产生的佣金分成, so that 可以激励我发展和管理团队。

#### Acceptance Criteria

1. WHEN 下级推广员的客户产生订单 THEN THE 系统 SHALL 按照总监的分佣政策计算团队佣金
2. WHEN 计算团队佣金 THEN THE 系统 SHALL 支持多级团队佣金（如总监获得下级推广员佣金的一定比例）
3. WHEN 团队佣金发放 THEN THE 系统 SHALL 在佣金记录中明确标注佣金来源和计算依据
4. WHEN 下级推广员被换绑到其他上级 THEN THE 系统 SHALL 从换绑时间点开始按新的团队关系计算佣金
