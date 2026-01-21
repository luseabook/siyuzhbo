# Implementation Plan

- [x] 1. 前端基础架构和类型定义





  - [x] 1.1 创建组件类型定义文件


    - 创建 `components/diy/components/types.ts`
    - 定义 ComponentType、ComponentConfig、BaseComponentProps 等接口
    - 定义所有新增组件的属性接口（CouponProps、SeckillProps、GroupBuyProps、LiveEntryProps、VideoProps、MagicCubeProps 等）
    - 定义 LinkConfig 统一链接配置接口
    - _Requirements: 1.1-1.5, 2.1-2.3, 3.1-3.4, 4.1-4.5, 5.1-5.3_

  - [x] 1.2 创建组件默认配置文件


    - 创建 `components/diy/components/defaults.ts`
    - 为每种组件类型定义默认属性值
    - 定义组件分组配置
    - _Requirements: 1.1-1.5, 2.1-2.3, 3.1-3.4, 4.1-4.5_


  - [x] 1.3 编写组件类型属性测试

    - **Property 2: All Components Have Base Props**
    - **Validates: Requirements 5.1, 5.2**

- [x] 2. 历史管理器实现





  - [x] 2.1 创建 HistoryManager 类


    - 创建 `components/diy/HistoryManager.ts`
    - 实现 push、undo、redo、canUndo、canRedo、clear 方法
    - 实现最大历史记录限制（50条）
    - _Requirements: 8.1-8.6_

  - [x] 2.2 编写历史管理器属性测试


    - **Property 10: History Stack Growth on Edit**
    - **Property 11: Undo Restores Previous State**
    - **Property 12: Redo Restores Next State**
    - **Property 13: Empty Undo Stack Disables Undo**
    - **Property 14: Empty Redo Stack Disables Redo**
    - **Property 15: New Operation Clears Redo Stack**
    - **Validates: Requirements 8.1-8.6**


- [x] 3. Checkpoint - 确保所有测试通过




  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. 新增营销组件





  - [x] 4.1 实现优惠券组件


    - 创建 `preview/CouponPreview.vue` 预览组件
    - 创建 `props/CouponProps.vue` 属性编辑组件
    - 支持 scroll、list、grid 三种布局
    - 支持 auto 和 manual 数据源
    - _Requirements: 1.1, 1.4, 1.5_

  - [x] 4.2 实现秒杀组件


    - 创建 `preview/SeckillPreview.vue` 预览组件
    - 创建 `props/SeckillProps.vue` 属性编辑组件
    - 支持倒计时显示
    - 支持 current、upcoming、manual 数据源
    - _Requirements: 1.2, 1.4, 1.5_

  - [x] 4.3 实现拼团组件


    - 创建 `preview/GroupBuyPreview.vue` 预览组件
    - 创建 `props/GroupBuyProps.vue` 属性编辑组件
    - 支持参与人数显示
    - _Requirements: 1.3, 1.4, 1.5_

  - [x] 4.4 编写营销组件添加属性测试


    - **Property 1: Component Addition Preserves List Integrity**
    - **Validates: Requirements 1.1, 1.2, 1.3**


- [x] 5. 新增直播和媒体组件




  - [x] 5.1 实现直播入口组件


    - 创建 `preview/LivePreview.vue` 预览组件
    - 创建 `props/LiveProps.vue` 属性编辑组件
    - 支持 card、list、float 三种布局
    - 支持直播状态筛选
    - _Requirements: 2.1, 2.2, 2.3_

  - [x] 5.2 实现视频组件


    - 创建 `preview/VideoPreview.vue` 预览组件
    - 创建 `props/VideoProps.vue` 属性编辑组件
    - 支持自动播放、循环、静音配置
    - 支持多种宽高比
    - _Requirements: 3.1, 3.2, 3.3, 3.4_


- [x] 6. 新增布局组件





  - [x] 6.1 实现魔方组件

    - 创建 `preview/MagicCubePreview.vue` 预览组件
    - 创建 `props/MagicCubeProps.vue` 属性编辑组件
    - 支持多种预设布局和自定义网格
    - _Requirements: 4.1, 4.2_



  - [x] 6.2 实现导航菜单组件
    - 创建 `preview/NavMenuPreview.vue` 预览组件
    - 创建 `props/NavMenuProps.vue` 属性编辑组件
    - 支持图标+文字配置
    - _Requirements: 4.3_

  - [x] 6.3 实现分割线和空白组件


    - 创建 `preview/DividerPreview.vue` 预览组件
    - 创建 `props/DividerProps.vue` 属性编辑组件
    - 创建 `preview/BlankPreview.vue` 预览组件
    - 创建 `props/BlankProps.vue` 属性编辑组件
    - _Requirements: 4.4, 4.5_

- [x] 7. Checkpoint - 确保所有测试通过





  - Ensure all tests pass, ask the user if questions arise.

- [x] 8. 组件库面板增强





  - [x] 8.1 重构 ComponentPanel.vue


    - 添加分组折叠功能
    - 更新组件图标为 SVG 图标
    - 添加所有新组件到组件库
    - 实现组件数量限制检查
    - _Requirements: 11.2_

  - [x] 8.2 创建统一链接选择器


    - 创建 `LinkSelector.vue` 组件
    - 支持商品、分类、页面、直播间、外部链接选择
    - 实现搜索和选择界面
    - _Requirements: 9.1-9.6_

  - [x] 8.3 编写链接配置一致性测试


    - **Property 3: Link Configuration Consistency**
    - **Validates: Requirements 5.3**


- [x] 9. 手机预览区增强





  - [x] 9.1 重构 PhonePreview.vue

    - 添加手机外框和状态栏
    - 实现组件拖拽排序
    - 添加拖拽占位提示
    - 实现组件选中高亮
    - _Requirements: 11.3, 11.4, 11.5_

  - [x] 9.2 实现组件操作功能


    - 添加上移、下移、复制、删除、隐藏按钮
    - 实现悬停显示操作按钮
    - 实现平滑动画效果
    - _Requirements: 12.1-12.5_

  - [x] 9.3 编写组件操作属性测试


    - **Property 18: Component Move Changes Order**
    - **Property 19: Component Copy Creates Duplicate**
    - **Property 20: Component Delete Removes from List**
    - **Property 21: Component Hide Toggles State**
    - **Validates: Requirements 12.2-12.5**

- [x] 10. 属性面板增强






  - [x] 10.1 重构 PropertyPanel.vue

    - 添加页面设置面板
    - 添加底部导航配置面板
    - 实现组件通用属性（边距、背景）编辑
    - _Requirements: 13.1-13.4, 14.1-14.4_


  - [x] 10.2 增强现有组件属性

    - 为轮播图添加指示器样式配置
    - 为商品列表添加卡片样式配置
    - 为所有组件添加边距和背景配置
    - _Requirements: 5.4, 5.5_


  - [x] 10.3 编写底部导航修改测试

    - **Property 22: Footer Items Can Be Modified**
    - **Validates: Requirements 14.4**


- [x] 11. Checkpoint - 确保所有测试通过




  - Ensure all tests pass, ask the user if questions arise.

- [x] 12. 主编辑器集成





  - [x] 12.1 创建 DiyEditor.vue 主容器


    - 集成组件库、预览区、属性面板
    - 实现三栏布局
    - 集成历史管理器
    - 实现 Ctrl+Z/Ctrl+Y 快捷键
    - _Requirements: 8.2, 8.3, 11.1_

  - [x] 12.2 实现配置序列化

    - 实现组件配置序列化为 JSON
    - 实现 JSON 反序列化为组件配置
    - 处理特殊字符和中文编码
    - _Requirements: 10.1-10.4_

  - [x] 12.3 编写序列化往返属性测试


    - **Property 16: Configuration Serialization Round Trip**
    - **Property 17: Special Characters Preserved in Serialization**
    - **Validates: Requirements 10.1-10.4**


- [x] 13. 后端模板服务



  - [x] 13.1 创建模板数据库表

    - 创建 diy_templates 表
    - 添加迁移脚本
    - _Requirements: 7.1, 7.5_


  - [x] 13.2 实现模板 CRUD API
    - 实现 GET /api/diy/templates 获取模板列表
    - 实现 GET /api/diy/templates/:id 获取模板详情
    - 实现 POST /api/diy/templates 创建模板
    - 实现 DELETE /api/diy/templates/:id 删除模板
    - 实现 POST /api/diy/pages/:id/apply-template 应用模板
    - _Requirements: 7.1-7.5_

  - [x] 13.3 编写模板应用属性测试



    - **Property 8: Template Application Replaces Configuration**
    - **Property 9: Save As Template Preserves Configuration**
    - **Validates: Requirements 7.3, 7.5**

- [x] 14. 前端模板功能






  - [x] 14.1 创建模板库组件

    - 创建 `TemplateLibrary.vue` 组件
    - 实现模板分类展示
    - 实现模板预览
    - 实现模板应用确认
    - _Requirements: 7.1-7.4_


  - [x] 14.2 实现保存为模板功能

    - 在编辑器中添加"另存为模板"按钮
    - 实现模板命名和分类选择
    - _Requirements: 7.5_


- [x] 15. 多页面管理





  - [x] 15.1 创建页面管理列表

    - 创建页面列表视图
    - 显示首页、分类页、个人中心、自定义页面
    - 实现页面类型筛选
    - _Requirements: 6.1_


  - [x] 15.2 实现页面 CRUD 操作

    - 实现创建自定义页面
    - 实现删除自定义页面（系统页面不可删除）
    - 实现复制页面
    - _Requirements: 6.2-6.5_


  - [x] 15.3 编写页面管理属性测试

    - **Property 4: Page Loading Returns Valid Configuration**
    - **Property 5: Page Creation Generates Unique ID**
    - **Property 6: Page Deletion Removes Page**
    - **Property 7: Page Copy Creates Equivalent Configuration**



    - **Validates: Requirements 6.2-6.5**




- [x] 16. 预览和发布功能



  - [x] 16.1 实现预览功能





    - 添加预览按钮
    - 生成预览二维码


    - _Requirements: 15.1_



  - [x] 16.2 实现保存和发布功能



    - 实现保存按钮（仅保存不发布）
    - 实现发布按钮（保存并发布）
    - 添加成功/失败提示

    - _Requirements: 15.2-15.4_




  - [x] 16.3 编写保存发布属性测试




    - **Property 23: Save Updates Page Without Publishing**
    - **Property 24: Publish Sets Published Flag**
    - **Validates: Requirements 15.2, 15.3**

- [x] 17. Checkpoint - 确保所有测试通过







  - Ensure all tests pass, ask the user if questions arise.

- [x] 18. 路由和页面集成




  - [x] 18.1 更新路由配置


    - 添加装修编辑器路由
    - 添加页面管理路由
    - 添加模板管理路由
    - _Requirements: 6.1, 7.1_


  - [x] 18.2 更新菜单配置

    - 在设置菜单中添加装修管理入口
    - 添加页面管理、模板管理子菜单
    - _Requirements: 6.1_

- [x] 19. Final Checkpoint - 确保所有测试通过







  - Ensure all tests pass, ask the user if questions arise.
