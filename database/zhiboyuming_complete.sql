-- =====================================================
-- zhiboyuming 直播电商系统完整数据库
-- 基于项目代码反推生成
-- 生成时间: 2025-12-10
-- =====================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ===================================
-- 直播相关表
-- ===================================

-- 直播间表
DROP TABLE IF EXISTS `fa_room`;
CREATE TABLE `fa_room` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `title` varchar(255) DEFAULT '' COMMENT '直播间标题',
  `cover_image` varchar(255) DEFAULT '' COMMENT '封面图',
  `anchor_id` int(11) DEFAULT '0' COMMENT '主播ID',
  `group_id` varchar(50) DEFAULT '' COMMENT '群组ID(阿里云)',
  `type` tinyint(1) DEFAULT '0' COMMENT '类型:0=真人直播,1=录播',
  `wei_play_file` varchar(500) DEFAULT '' COMMENT '录播文件',
  `screen_style` tinyint(1) DEFAULT '1' COMMENT '屏幕样式:1=竖屏,2=横屏',
  `status` tinyint(1) DEFAULT '0' COMMENT '状态:0=未开始,1=直播中,2=已结束',
  `start_time` int(10) DEFAULT NULL COMMENT '计划开始时间',
  `end_time` int(10) DEFAULT NULL COMMENT '实际结束时间',
  `plan_end_time` int(10) DEFAULT NULL COMMENT '计划结束时间(录播)',
  `notice` text COMMENT '直播间公告',
  `share_title` varchar(255) DEFAULT '' COMMENT '分享标题',
  `share_image` varchar(255) DEFAULT '' COMMENT '分享图片',
  `share_desc` varchar(500) DEFAULT '' COMMENT '分享描述',
  `point_content` text COMMENT '打点内容(JSON)',
  `is_show_goods` tinyint(1) DEFAULT '1' COMMENT '是否显示商品:0=否,1=是',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL COMMENT '创建时间',
  `updatetime` int(10) DEFAULT NULL COMMENT '更新时间',
  `deletetime` int(10) DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `group_id` (`group_id`),
  KEY `status` (`status`),
  KEY `start_time` (`start_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间表';

-- 直播间主播表
DROP TABLE IF EXISTS `fa_room_anchor`;
CREATE TABLE `fa_room_anchor` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `anchor_id` int(11) DEFAULT NULL COMMENT '主播ID',
  `nickname` varchar(50) DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) DEFAULT '' COMMENT '头像',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`),
  KEY `anchor_id` (`anchor_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间主播表';

-- 直播间商品表
DROP TABLE IF EXISTS `fa_room_goods`;
CREATE TABLE `fa_room_goods` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `goods_id` int(11) DEFAULT NULL COMMENT '商品ID',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`),
  KEY `goods_id` (`goods_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间商品表';

-- 直播间消息表
DROP TABLE IF EXISTS `fa_room_group_message`;
CREATE TABLE `fa_room_group_message` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `group_id` varchar(50) DEFAULT '' COMMENT '群组ID',
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `nickname` varchar(50) DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) DEFAULT '' COMMENT '头像',
  `message` text COMMENT '消息内容',
  `msg_type` varchar(20) DEFAULT 'text' COMMENT '消息类型',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`),
  KEY `group_id` (`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间消息表';

-- 直播间用户表
DROP TABLE IF EXISTS `fa_room_group_user`;
CREATE TABLE `fa_room_group_user` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `group_id` varchar(50) DEFAULT '' COMMENT '群组ID',
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `user_no` varchar(50) DEFAULT '' COMMENT '用户编号',
  `nickname` varchar(50) DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) DEFAULT '' COMMENT '头像',
  `role` varchar(20) DEFAULT 'normal' COMMENT '角色:normal=普通,anchor=主播,admin=管理员',
  `is_online` tinyint(1) DEFAULT '1' COMMENT '是否在线',
  `join_time` int(10) DEFAULT NULL COMMENT '加入时间',
  `leave_time` int(10) DEFAULT NULL COMMENT '离开时间',
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间用户表';

-- 直播推流数据表
DROP TABLE IF EXISTS `fa_room_live_push_data`;
CREATE TABLE `fa_room_live_push_data` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `group_id` varchar(50) DEFAULT '' COMMENT '群组ID',
  `duration` int(11) DEFAULT '0' COMMENT '时长(秒)',
  `is_record` tinyint(1) DEFAULT '0' COMMENT '是否录制',
  `start_time` int(10) DEFAULT NULL COMMENT '开始时间',
  `end_time` int(10) DEFAULT NULL COMMENT '结束时间',
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播推流数据表';

-- 直播录制视频表
DROP TABLE IF EXISTS `fa_room_record_video`;
CREATE TABLE `fa_room_record_video` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `url` varchar(500) DEFAULT '' COMMENT '视频地址',
  `duration` int(11) DEFAULT '0' COMMENT '时长(秒)',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播录制视频表';

-- 直播流地址表
DROP TABLE IF EXISTS `fa_room_stream_url`;
CREATE TABLE `fa_room_stream_url` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `type` varchar(20) DEFAULT '' COMMENT '类型:push=推流,pull=拉流',
  `format_type` varchar(20) DEFAULT '' COMMENT '格式:rtmp,flv,m3u8,artc',
  `url` varchar(500) DEFAULT '' COMMENT '地址',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播流地址表';

-- 直播间机器人表
DROP TABLE IF EXISTS `fa_room_robot`;
CREATE TABLE `fa_room_robot` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `robot_id` int(11) DEFAULT NULL COMMENT '机器人ID',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间机器人表';

-- 直播间敏感词表
DROP TABLE IF EXISTS `fa_room_filter_keywords`;
CREATE TABLE `fa_room_filter_keywords` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `keywords` varchar(255) DEFAULT '' COMMENT '关键词',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间敏感词表';

-- 直播间积分规则表
DROP TABLE IF EXISTS `fa_room_point_rule`;
CREATE TABLE `fa_room_point_rule` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `point` int(10) DEFAULT '0' COMMENT '积分',
  `content` varchar(255) DEFAULT '' COMMENT '规则内容',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间积分规则表';

-- 直播间分享模板表
DROP TABLE IF EXISTS `fa_room_share_template`;
CREATE TABLE `fa_room_share_template` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `template_id` int(11) DEFAULT NULL COMMENT '模板ID',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间分享模板表';

-- ===================================
-- 商品相关表
-- ===================================

-- 商品表
DROP TABLE IF EXISTS `fa_goods`;
CREATE TABLE `fa_goods` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `category_id` int(11) DEFAULT '0' COMMENT '分类ID',
  `title` varchar(255) DEFAULT '' COMMENT '商品标题',
  `image` varchar(255) DEFAULT '' COMMENT '商品图片',
  `images` text COMMENT '商品轮播图(多图)',
  `type` tinyint(1) DEFAULT '1' COMMENT '类型:1=实物,2=虚拟',
  `original_price` decimal(10,2) DEFAULT '0.00' COMMENT '原价',
  `price` decimal(10,2) DEFAULT '0.00' COMMENT '现价',
  `stock` int(10) DEFAULT '0' COMMENT '库存',
  `sales` int(10) DEFAULT '0' COMMENT '销量',
  `is_post` tinyint(1) DEFAULT '0' COMMENT '是否包邮:0=否,1=是',
  `post_fee` decimal(10,2) DEFAULT '0.00' COMMENT '邮费',
  `is_hot` tinyint(1) DEFAULT '0' COMMENT '是否热门:0=否,1=是',
  `content` text COMMENT '商品详情',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL COMMENT '创建时间',
  `updatetime` int(10) DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `category_id` (`category_id`),
  KEY `weigh` (`weigh`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品表';

-- 商品分销模板表
DROP TABLE IF EXISTS `fa_goods_fx_template`;
CREATE TABLE `fa_goods_fx_template` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `goods_id` int(11) DEFAULT NULL COMMENT '商品ID',
  `level` tinyint(1) DEFAULT '1' COMMENT '等级:1=一级,2=二级',
  `commission_type` tinyint(1) DEFAULT '1' COMMENT '佣金类型:1=固定,2=比例',
  `commission_value` decimal(10,2) DEFAULT '0.00' COMMENT '佣金值',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `goods_id` (`goods_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='商品分销模板表';

-- ===================================
-- 订单相关表
-- ===================================

-- 订单表
DROP TABLE IF EXISTS `fa_order`;
CREATE TABLE `fa_order` (
  `id` int(11) NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `order_no` varchar(50) DEFAULT '' COMMENT '订单号',
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `room_id` int(11) DEFAULT '0' COMMENT '直播间ID',
  `goods_id` int(11) DEFAULT NULL COMMENT '商品ID',
  `goods_title` varchar(255) DEFAULT '' COMMENT '商品标题',
  `goods_image` varchar(255) DEFAULT '' COMMENT '商品图片',
  `goods_price` decimal(10,2) DEFAULT '0.00' COMMENT '商品单价',
  `num` int(10) DEFAULT '1' COMMENT '数量',
  `total_price` decimal(10,2) DEFAULT '0.00' COMMENT '总价',
  `post_fee` decimal(10,2) DEFAULT '0.00' COMMENT '邮费',
  `pay_price` decimal(10,2) DEFAULT '0.00' COMMENT '实付金额',
  `pay_type` tinyint(1) DEFAULT '1' COMMENT '支付方式:1=微信,2=余额',
  `pay_time` int(10) DEFAULT NULL COMMENT '支付时间',
  `is_post` tinyint(1) DEFAULT '0' COMMENT '是否发货:0=否,1=是',
  `post_time` int(10) DEFAULT NULL COMMENT '发货时间',
  `post_no` varchar(50) DEFAULT '' COMMENT '快递单号',
  `post_company` varchar(50) DEFAULT '' COMMENT '快递公司',
  `sign_time` int(10) DEFAULT NULL COMMENT '签收时间',
  `status` tinyint(1) DEFAULT '1' COMMENT '状态:1=待付款,2=待发货,3=待收货,4=已完成',
  `cancel_time` int(10) DEFAULT NULL COMMENT '取消时间',
  `receiver_name` varchar(50) DEFAULT '' COMMENT '收货人',
  `receiver_mobile` varchar(20) DEFAULT '' COMMENT '收货电话',
  `receiver_address` varchar(500) DEFAULT '' COMMENT '收货地址',
  `remark` varchar(500) DEFAULT '' COMMENT '备注',
  `createtime` int(10) DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `order_no` (`order_no`),
  KEY `user_id` (`user_id`),
  KEY `room_id` (`room_id`),
  KEY `status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';

-- 订单退款表
DROP TABLE IF EXISTS `fa_order_refund`;
CREATE TABLE `fa_order_refund` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `order_id` int(11) DEFAULT NULL COMMENT '订单ID',
  `order_no` varchar(50) DEFAULT '' COMMENT '订单号',
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `refund_price` decimal(10,2) DEFAULT '0.00' COMMENT '退款金额',
  `reason` varchar(500) DEFAULT '' COMMENT '退款原因',
  `images` text COMMENT '凭证图片',
  `status` tinyint(1) DEFAULT '0' COMMENT '状态:0=待审核,1=已同意,2=已拒绝',
  `reject_reason` varchar(500) DEFAULT '' COMMENT '拒绝原因',
  `handle_time` int(10) DEFAULT NULL COMMENT '处理时间',
  `createtime` int(10) DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `order_id` (`order_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单退款表';

-- ===================================
-- 用户相关表
-- ===================================

-- 主播表
DROP TABLE IF EXISTS `fa_anchor`;
CREATE TABLE `fa_anchor` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `nickname` varchar(50) DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) DEFAULT '' COMMENT '头像',
  `mobile` varchar(20) DEFAULT '' COMMENT '手机号',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='主播表';

-- 机器人表
DROP TABLE IF EXISTS `fa_robot`;
CREATE TABLE `fa_robot` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `nickname` varchar(50) DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) DEFAULT '' COMMENT '头像',
  `level_text` varchar(20) DEFAULT '' COMMENT '等级文本',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='机器人表';

-- 用户签到表
DROP TABLE IF EXISTS `fa_user_room_sign`;
CREATE TABLE `fa_user_room_sign` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `sign_date` date DEFAULT NULL COMMENT '签到日期',
  `point` int(10) DEFAULT '0' COMMENT '获得积分',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户签到表';

-- 用户反馈表
DROP TABLE IF EXISTS `fa_user_feedback`;
CREATE TABLE `fa_user_feedback` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `content` text COMMENT '反馈内容',
  `images` text COMMENT '图片',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户反馈表';

-- 用户消费金日志表
DROP TABLE IF EXISTS `fa_user_xfj_log`;
CREATE TABLE `fa_user_xfj_log` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `type` tinyint(1) DEFAULT '1' COMMENT '类型:1=增加,2=减少',
  `xfj` decimal(10,2) DEFAULT '0.00' COMMENT '消费金',
  `before` decimal(10,2) DEFAULT '0.00' COMMENT '变动前',
  `after` decimal(10,2) DEFAULT '0.00' COMMENT '变动后',
  `remark` varchar(255) DEFAULT '' COMMENT '备注',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户消费金日志表';

-- ===================================
-- 团长相关表（分销体系）
-- ===================================

-- 团长表
DROP TABLE IF EXISTS `fa_leader`;
CREATE TABLE `fa_leader` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `parent_id` int(11) DEFAULT '0' COMMENT '上级ID',
  `level_id` int(11) DEFAULT '1' COMMENT '等级ID',
  `total_commission` decimal(10,2) DEFAULT '0.00' COMMENT '总佣金',
  `can_withdraw` decimal(10,2) DEFAULT '0.00' COMMENT '可提现佣金',
  `status` tinyint(1) DEFAULT '1' COMMENT '状态:0=禁用,1=正常',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`),
  KEY `parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长表';

-- 团长申请表
DROP TABLE IF EXISTS `fa_leader_apply`;
CREATE TABLE `fa_leader_apply` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `realname` varchar(50) DEFAULT '' COMMENT '真实姓名',
  `mobile` varchar(20) DEFAULT '' COMMENT '手机号',
  `reason` varchar(500) DEFAULT '' COMMENT '申请理由',
  `status` tinyint(1) DEFAULT '0' COMMENT '状态:0=待审核,1=已通过,2=已拒绝',
  `reject_reason` varchar(255) DEFAULT '' COMMENT '拒绝原因',
  `handle_time` int(10) DEFAULT NULL COMMENT '处理时间',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长申请表';

-- 团长等级表
DROP TABLE IF EXISTS `fa_leader_level`;
CREATE TABLE `fa_leader_level` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(50) DEFAULT '' COMMENT '等级名称',
  `commission_rate` decimal(5,2) DEFAULT '0.00' COMMENT '佣金比例(%)',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长等级表';

-- 团长佣金记录表
DROP TABLE IF EXISTS `fa_leader_commission`;
CREATE TABLE `fa_leader_commission` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `leader_id` int(11) DEFAULT NULL COMMENT '团长ID',
  `order_id` int(11) DEFAULT NULL COMMENT '订单ID',
  `commission` decimal(10,2) DEFAULT '0.00' COMMENT '佣金',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `leader_id` (`leader_id`),
  KEY `order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长佣金记录表';

-- 团长商品佣金配置表
DROP TABLE IF EXISTS `fa_leader_goods_commission`;
CREATE TABLE `fa_leader_goods_commission` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `goods_id` int(11) DEFAULT NULL COMMENT '商品ID',
  `commission_type` tinyint(1) DEFAULT '1' COMMENT '佣金类型:1=固定,2=比例',
  `commission_value` decimal(10,2) DEFAULT '0.00' COMMENT '佣金值',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `goods_id` (`goods_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长商品佣金配置表';

-- 团长关系表
DROP TABLE IF EXISTS `fa_leader_relation`;
CREATE TABLE `fa_leader_relation` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `leader_id` int(11) DEFAULT NULL COMMENT '团长ID',
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `level` tinyint(1) DEFAULT '1' COMMENT '层级:1=一级,2=二级',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `leader_id` (`leader_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长关系表';

-- 团长卡片表
DROP TABLE IF EXISTS `fa_leader_card`;
CREATE TABLE `fa_leader_card` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `category_id` int(11) DEFAULT '0' COMMENT '分类ID',
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `image` varchar(255) DEFAULT '' COMMENT '图片',
  `price` decimal(10,2) DEFAULT '0.00' COMMENT '价格',
  `content` text COMMENT '内容',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长卡片表';

-- 团长卡片分类表
DROP TABLE IF EXISTS `fa_leader_card_category`;
CREATE TABLE `fa_leader_card_category` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(50) DEFAULT '' COMMENT '分类名称',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长卡片分类表';

-- 团长用户卡片表
DROP TABLE IF EXISTS `fa_leader_user_card`;
CREATE TABLE `fa_leader_user_card` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `card_id` int(11) DEFAULT NULL COMMENT '卡片ID',
  `status` tinyint(1) DEFAULT '1' COMMENT '状态:1=正常,2=已使用',
  `use_time` int(10) DEFAULT NULL COMMENT '使用时间',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长用户卡片表';

-- 团长环信账号表
DROP TABLE IF EXISTS `fa_leader_hx`;
CREATE TABLE `fa_leader_hx` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `leader_id` int(11) DEFAULT NULL COMMENT '团长ID',
  `hx_username` varchar(50) DEFAULT '' COMMENT '环信用户名',
  `hx_password` varchar(50) DEFAULT '' COMMENT '环信密码',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `leader_id` (`leader_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='团长环信账号表';

-- ===================================
-- 系统相关表
-- ===================================

-- 轮播图表
DROP TABLE IF EXISTS `fa_banner`;
CREATE TABLE `fa_banner` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `image` varchar(255) DEFAULT '' COMMENT '图片',
  `url` varchar(500) DEFAULT '' COMMENT '跳转链接',
  `type` tinyint(1) DEFAULT '1' COMMENT '类型:1=首页,2=其他',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `weigh` (`weigh`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='轮播图表';

-- 地址表
DROP TABLE IF EXISTS `fa_address`;
CREATE TABLE `fa_address` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `name` varchar(50) DEFAULT '' COMMENT '收货人',
  `mobile` varchar(20) DEFAULT '' COMMENT '手机号',
  `province` varchar(50) DEFAULT '' COMMENT '省',
  `city` varchar(50) DEFAULT '' COMMENT '市',
  `district` varchar(50) DEFAULT '' COMMENT '区',
  `address` varchar(500) DEFAULT '' COMMENT '详细地址',
  `is_default` tinyint(1) DEFAULT '0' COMMENT '是否默认:0=否,1=是',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='地址表';

-- 反馈表
DROP TABLE IF EXISTS `fa_feedback`;
CREATE TABLE `fa_feedback` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `type` tinyint(1) DEFAULT '1' COMMENT '类型:1=建议,2=投诉,3=其他',
  `content` text COMMENT '内容',
  `contact` varchar(255) DEFAULT '' COMMENT '联系方式',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='反馈表';

-- 链接表
DROP TABLE IF EXISTS `fa_link`;
CREATE TABLE `fa_link` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `url` varchar(500) DEFAULT '' COMMENT '链接',
  `image` varchar(255) DEFAULT '' COMMENT '图片',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='链接表';

-- 公告表
DROP TABLE IF EXISTS `fa_notice`;
CREATE TABLE `fa_notice` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `content` text COMMENT '内容',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公告表';

-- 课程表
DROP TABLE IF EXISTS `fa_course`;
CREATE TABLE `fa_course` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT '' COMMENT '课程标题',
  `image` varchar(255) DEFAULT '' COMMENT '封面图',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='课程表';

-- 课程列表表
DROP TABLE IF EXISTS `fa_course_list`;
CREATE TABLE `fa_course_list` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `course_id` int(11) DEFAULT NULL COMMENT '课程ID',
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `video_url` varchar(500) DEFAULT '' COMMENT '视频地址',
  `duration` int(10) DEFAULT '0' COMMENT '时长(秒)',
  `weigh` int(10) DEFAULT '0' COMMENT '权重',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `course_id` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='课程列表表';

-- 提现表
DROP TABLE IF EXISTS `fa_withdraw`;
CREATE TABLE `fa_withdraw` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `money` decimal(10,2) DEFAULT '0.00' COMMENT '提现金额',
  `realname` varchar(50) DEFAULT '' COMMENT '真实姓名',
  `account` varchar(100) DEFAULT '' COMMENT '账号',
  `account_type` tinyint(1) DEFAULT '1' COMMENT '账号类型:1=微信,2=支付宝,3=银行卡',
  `status` tinyint(1) DEFAULT '0' COMMENT '状态:0=待审核,1=已通过,2=已拒绝',
  `reject_reason` varchar(255) DEFAULT '' COMMENT '拒绝原因',
  `handle_time` int(10) DEFAULT NULL COMMENT '处理时间',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='提现表';

-- 分享模板表
DROP TABLE IF EXISTS `fa_share_template`;
CREATE TABLE `fa_share_template` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(255) DEFAULT '' COMMENT '标题',
  `image` varchar(255) DEFAULT '' COMMENT '图片',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分享模板表';

-- 支付配置表
DROP TABLE IF EXISTS `fa_pay_config`;
CREATE TABLE `fa_pay_config` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `type` varchar(20) DEFAULT '' COMMENT '类型:wechat,alipay',
  `config` text COMMENT '配置(JSON)',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付配置表';

-- 短信模板消息表
DROP TABLE IF EXISTS `fa_sms_template_message`;
CREATE TABLE `fa_sms_template_message` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(50) DEFAULT '' COMMENT '名称',
  `template_code` varchar(50) DEFAULT '' COMMENT '模板代码',
  `content` text COMMENT '内容',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='短信模板消息表';

-- 微信模板消息表
DROP TABLE IF EXISTS `fa_wx_template_message`;
CREATE TABLE `fa_wx_template_message` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(50) DEFAULT '' COMMENT '名称',
  `template_id` varchar(100) DEFAULT '' COMMENT '模板ID',
  `content` text COMMENT '内容',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='微信模板消息表';

-- 站点表（单机版用）
DROP TABLE IF EXISTS `fa_site`;
CREATE TABLE `fa_site` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `money` decimal(10,2) DEFAULT '0.00' COMMENT '剩余流量积分',
  `createtime` int(10) DEFAULT NULL,
  `updatetime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='站点表';

-- 站点流量日志表
DROP TABLE IF EXISTS `fa_site_money_log`;
CREATE TABLE `fa_site_money_log` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `type` tinyint(1) DEFAULT '1' COMMENT '类型:1=增加,2=减少',
  `money` decimal(10,2) DEFAULT '0.00' COMMENT '金额',
  `before` decimal(10,2) DEFAULT '0.00' COMMENT '变动前',
  `after` decimal(10,2) DEFAULT '0.00' COMMENT '变动后',
  `remark` varchar(255) DEFAULT '' COMMENT '备注',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='站点流量日志表';

-- 用户进出直播间数据表
DROP TABLE IF EXISTS `fa_room_user_in_out_data`;
CREATE TABLE `fa_room_user_in_out_data` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `user_id` int(11) DEFAULT NULL COMMENT '用户ID',
  `view_duration` int(11) DEFAULT '0' COMMENT '观看时长(秒)',
  `in_time` int(10) DEFAULT NULL COMMENT '进入时间',
  `out_time` int(10) DEFAULT NULL COMMENT '离开时间',
  `createtime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户进出直播间数据表';

-- 直播间录制配置表
DROP TABLE IF EXISTS `fa_room_record_config`;
CREATE TABLE `fa_room_record_config` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `room_id` int(11) DEFAULT NULL COMMENT '直播间ID',
  `group_id` varchar(50) DEFAULT '' COMMENT '群组ID',
  `is_record` tinyint(1) DEFAULT '0' COMMENT '是否录制:0=否,1=是',
  `createtime` int(10) DEFAULT NULL,
  `updatetime` int(10) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `room_id` (`room_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='直播间录制配置表';

SET FOREIGN_KEY_CHECKS = 1;
