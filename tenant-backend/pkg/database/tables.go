package database

import "fmt"

// getTenantTables returns SQL statements to create tenant tables
func getTenantTables(schema string) []string {
	return []string{
		// Operators table (租户运营人员/管理员)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.operators (
			id VARCHAR(36) PRIMARY KEY,
			username VARCHAR(50) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			name VARCHAR(100),
			phone VARCHAR(20),
			email VARCHAR(100),
			avatar VARCHAR(500),
			role VARCHAR(20) DEFAULT 'admin',
			status VARCHAR(20) DEFAULT 'active',
			last_login_at TIMESTAMP,
			last_login_ip VARCHAR(50),
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Operators indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_operators_username ON %s.operators(username)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_operators_status ON %s.operators(status)`, schema),

		// Categories table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.categories (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			icon VARCHAR(500),
			sort INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Products table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.products (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			main_image VARCHAR(500),
			images JSONB,
			video VARCHAR(500),
			price DECIMAL(10,2) NOT NULL,
			original_price DECIMAL(10,2),
			stock INT DEFAULT 0,
			sales INT DEFAULT 0,
			virtual_sales INT DEFAULT 0,
			status VARCHAR(20) DEFAULT 'draft',
			category_id VARCHAR(36),
			brand_id VARCHAR(36),
			is_virtual BOOLEAN DEFAULT FALSE,
			virtual_fields JSONB,
			limit_buy INT DEFAULT 0,
			min_buy INT DEFAULT 1,
			sort INT DEFAULT 0,
			is_hot BOOLEAN DEFAULT FALSE,
			is_new BOOLEAN DEFAULT FALSE,
			is_best BOOLEAN DEFAULT FALSE,
			is_recommend BOOLEAN DEFAULT FALSE,
			show_stock BOOLEAN DEFAULT TRUE,
			freight_type VARCHAR(20) DEFAULT 'template',
			unified_freight DECIMAL(10,2) DEFAULT 0,
			freight_tpl_id VARCHAR(36),
			labels JSONB,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Product SKUs table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.product_skus (
			id VARCHAR(36) PRIMARY KEY,
			product_id VARCHAR(36) NOT NULL,
			sku_code VARCHAR(100),
			spec_values JSONB,
			price DECIMAL(10,2) NOT NULL,
			stock INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Members table
		// Requirements 25.1, 25.2, 25.3: Member management with details
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.members (
			id VARCHAR(36) PRIMARY KEY,
			openid VARCHAR(100) UNIQUE,
			unionid VARCHAR(100),
			nickname VARCHAR(100),
			avatar VARCHAR(500),
			phone VARCHAR(20),
			real_name VARCHAR(100),
			gender INT DEFAULT 0,
			birthday DATE,
			level VARCHAR(20) DEFAULT 'normal',
			total_spent DECIMAL(12,2) DEFAULT 0,
			order_count INT DEFAULT 0,
			promoter_id VARCHAR(36),
			first_room_id VARCHAR(36),
			first_room_time TIMESTAMP,
			last_login_at TIMESTAMP,
			status VARCHAR(20) DEFAULT 'active',
			remark TEXT,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Member indexes for faster queries
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_members_phone ON %s.members(phone)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_members_level ON %s.members(level)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_members_promoter_id ON %s.members(promoter_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_members_status ON %s.members(status)`, schema),

		// User addresses table (收货地址)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_addresses (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL,
			name VARCHAR(50) NOT NULL,
			phone VARCHAR(20) NOT NULL,
			province VARCHAR(50),
			city VARCHAR(50),
			district VARCHAR(50),
			detail VARCHAR(500),
			is_default BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// User addresses indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_user_addresses_user_id ON %s.user_addresses(user_id)`, schema),

		// Cart items table (购物车)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.cart_items (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			sku_id VARCHAR(36),
			quantity INT DEFAULT 1,
			selected BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Cart items indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_cart_items_user_id ON %s.cart_items(user_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_cart_items_product_id ON %s.cart_items(product_id)`, schema),

		// Orders table
		// Requirements 32.1, 32.2, 32.3: Order creation with items, address, coupon
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.orders (
			id VARCHAR(36) PRIMARY KEY,
			order_no VARCHAR(50) UNIQUE NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			total_amount DECIMAL(10,2) NOT NULL,
			paid_amount DECIMAL(10,2) DEFAULT 0,
			freight_amount DECIMAL(10,2) DEFAULT 0,
			discount_amount DECIMAL(10,2) DEFAULT 0,
			status VARCHAR(20) DEFAULT 'pending',
			pay_method VARCHAR(50),
			pay_transaction_id VARCHAR(100),
			paid_at TIMESTAMP,
			shipped_at TIMESTAMP,
			completed_at TIMESTAMP,
			express_company VARCHAR(100),
			express_no VARCHAR(100),
			receiver_name VARCHAR(50),
			receiver_phone VARCHAR(20),
			receiver_address TEXT,
			remark TEXT,
			seller_remark TEXT,
			source VARCHAR(20) DEFAULT 'shop',
			promoter_id VARCHAR(36),
			room_id VARCHAR(36),
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Order items table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.order_items (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			sku_id VARCHAR(36),
			product_name VARCHAR(255),
			product_img VARCHAR(500),
			sku_spec VARCHAR(255),
			price DECIMAL(10,2) NOT NULL,
			quantity INT NOT NULL,
			is_virtual BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Live rooms table
		// Requirements 11.1-11.14: Live room management with all configurations
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.live_rooms (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			cover VARCHAR(500),
			background VARCHAR(500),
			icon VARCHAR(500),
			description TEXT,
			type VARCHAR(20) DEFAULT 'video',
			display_mode VARCHAR(20) DEFAULT 'vertical',
			view_mode VARCHAR(20) DEFAULT 'free',
			password VARCHAR(100),
			status VARCHAR(20) DEFAULT 'pending',
			scheduled_at TIMESTAMP,
			started_at TIMESTAMP,
			ended_at TIMESTAMP,
			view_count INT DEFAULT 0,
			like_count INT DEFAULT 0,
			sales_amount DECIMAL(12,2) DEFAULT 0,
			order_count INT DEFAULT 0,
			enable_playback BOOLEAN DEFAULT TRUE,
			is_visible BOOLEAN DEFAULT TRUE,
			anchor_id VARCHAR(36),
			use_rts BOOLEAN DEFAULT FALSE,
			features JSONB,
			marquee JSONB,
			sign_in JSONB,
			sensitive_words JSONB,
			url_scheme VARCHAR(500),
			short_link VARCHAR(200),
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Live room URL schemes table
		// Requirements 33.1, 33.2: Mini program URL scheme management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.live_room_schemes (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			scheme VARCHAR(500) NOT NULL,
			short_code VARCHAR(50) NOT NULL,
			short_link VARCHAR(200) NOT NULL,
			expire_time TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (room_id) REFERENCES %s.live_rooms(id) ON DELETE CASCADE
		)`, schema, schema),

		// Room products table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_products (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36),
			product_type VARCHAR(20) DEFAULT 'internal',
			external_url VARCHAR(1000),
			external_title VARCHAR(255),
			external_image VARCHAR(500),
			external_price VARCHAR(64),
			sort INT DEFAULT 0,
			is_online BOOLEAN DEFAULT TRUE,
			is_explaining BOOLEAN DEFAULT FALSE,
			sales_count INT DEFAULT 0,
			in_cart BOOLEAN DEFAULT FALSE,
			is_sold_out BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Promoters table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.promoters (
			id VARCHAR(36) PRIMARY KEY,
			member_id VARCHAR(36) NOT NULL,
			name VARCHAR(100),
			phone VARCHAR(20),
			level VARCHAR(20) DEFAULT 'normal',
			parent_id VARCHAR(36),
			total_commission DECIMAL(12,2) DEFAULT 0,
			withdrawn_commission DECIMAL(12,2) DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Commissions table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.commissions (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			promoter_id VARCHAR(36) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			rate DECIMAL(5,2),
			status VARCHAR(20) DEFAULT 'pending',
			settled_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Robots table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.robots (
			id VARCHAR(36) PRIMARY KEY,
			nickname VARCHAR(100) NOT NULL,
			avatar VARCHAR(500),
			gender INT DEFAULT 1,
			content JSONB,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Room robots table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_robots (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			robot_id VARCHAR(36) NOT NULL,
			content JSONB,
			auto_send BOOLEAN DEFAULT FALSE,
			send_interval INT DEFAULT 30,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Freight templates table
		// Requirements 40.1: Create freight template with name and charge type
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.freight_templates (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			charge_type VARCHAR(20) NOT NULL DEFAULT 'piece',
			is_default BOOLEAN DEFAULT FALSE,
			sort INT DEFAULT 0,
			no_delivery JSONB,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Freight regions table
		// Requirements 40.2: Support different prices for different regions
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.freight_regions (
			id VARCHAR(36) PRIMARY KEY,
			template_id VARCHAR(36) NOT NULL,
			regions JSONB NOT NULL,
			first_unit DECIMAL(10,2) DEFAULT 1,
			first_price DECIMAL(10,2) DEFAULT 0,
			continue_unit DECIMAL(10,2) DEFAULT 1,
			continue_price DECIMAL(10,2) DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Freight free rules table
		// Requirements 40.3: Support free shipping conditions
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.freight_free_rules (
			id VARCHAR(36) PRIMARY KEY,
			template_id VARCHAR(36) NOT NULL,
			regions JSONB NOT NULL,
			free_type VARCHAR(20) NOT NULL,
			free_value DECIMAL(10,2) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Express companies table
		// Requirements 41.1: Express company management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.express_companies (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			code VARCHAR(50) NOT NULL,
			logo VARCHAR(500),
			is_enabled BOOLEAN DEFAULT TRUE,
			is_default BOOLEAN DEFAULT FALSE,
			sort INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Brands table
		// Requirements 42.1, 42.2, 42.3, 42.4: Brand management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.brands (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL UNIQUE,
			logo VARCHAR(500),
			sort INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Product labels table
		// Requirements 43.1, 43.2, 43.3, 43.4: Product label management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.product_labels (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL UNIQUE,
			color VARCHAR(20),
			sort INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Spec templates table
		// Requirements 44.1, 44.2, 44.3, 44.4: Spec template management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.spec_templates (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			spec_values JSONB NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Order status logs table
		// Requirements 10.32: Record order status change history
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.order_status_logs (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			from_status VARCHAR(20),
			to_status VARCHAR(20) NOT NULL,
			operator VARCHAR(100),
			remark TEXT,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Stock locks table
		// For locking stock during order creation
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.stock_locks (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			sku_id VARCHAR(36),
			quantity INT NOT NULL,
			status VARCHAR(20) DEFAULT 'locked',
			created_at TIMESTAMP DEFAULT NOW(),
			expire_at TIMESTAMP NOT NULL
		)`, schema),

		// Order shipments table (for split shipping)
		// Requirements 10.6: Support split shipping
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.order_shipments (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			express_company VARCHAR(100),
			express_no VARCHAR(100),
			shipped_at TIMESTAMP DEFAULT NOW(),
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Order shipment items table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.order_shipment_items (
			id VARCHAR(36) PRIMARY KEY,
			shipment_id VARCHAR(36) NOT NULL,
			order_item_id VARCHAR(36) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Member purchase records table (for limit buy check)
		// Requirements 32.10: Check purchase limit
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.member_purchase_records (
			id VARCHAR(36) PRIMARY KEY,
			member_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			quantity INT NOT NULL,
			order_id VARCHAR(36) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Payment records table
		// Requirements 32.4, 32.5: Payment processing
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.payment_records (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			order_no VARCHAR(50) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			payment_method VARCHAR(20) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			transaction_id VARCHAR(100),
			open_id VARCHAR(100),
			prepay_id VARCHAR(100),
			error_msg TEXT,
			paid_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Refund records table (legacy - for payment refunds)
		// Requirements 10.11, 10.12: Refund processing
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.refund_records (
			id VARCHAR(36) PRIMARY KEY,
			order_id VARCHAR(36) NOT NULL,
			payment_id VARCHAR(36) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			reason TEXT,
			status VARCHAR(20) DEFAULT 'pending',
			refund_id VARCHAR(100),
			error_msg TEXT,
			operator VARCHAR(100),
			refunded_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Refunds table (new comprehensive refund management)
		// Requirements 10.11, 10.12, 10.13, 10.14: Refund application and processing
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.refunds (
			id VARCHAR(36) PRIMARY KEY,
			refund_no VARCHAR(50) UNIQUE NOT NULL,
			order_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			type VARCHAR(20) NOT NULL DEFAULT 'refund_only',
			status VARCHAR(20) DEFAULT 'pending',
			amount DECIMAL(10,2) NOT NULL,
			reason TEXT NOT NULL,
			description TEXT,
			images JSONB,
			reviewed_by VARCHAR(100),
			reviewed_at TIMESTAMP,
			reject_reason TEXT,
			return_address TEXT,
			return_express_no VARCHAR(100),
			return_received_at TIMESTAMP,
			refund_transaction_id VARCHAR(100),
			refunded_at TIMESTAMP,
			commission_rolled_back BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Refund items table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.refund_items (
			id VARCHAR(36) PRIMARY KEY,
			refund_id VARCHAR(36) NOT NULL,
			order_item_id VARCHAR(36) NOT NULL,
			product_id VARCHAR(36) NOT NULL,
			product_name VARCHAR(255),
			sku_spec VARCHAR(255),
			price DECIMAL(10,2) NOT NULL,
			quantity INT NOT NULL,
			refund_amount DECIMAL(10,2) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// After-sales table
		// Requirements 45.1-45.9: After-sale management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.after_sales (
			id VARCHAR(36) PRIMARY KEY,
			after_sale_no VARCHAR(50) UNIQUE NOT NULL,
			order_id VARCHAR(36) NOT NULL,
			order_item_id VARCHAR(36),
			member_id VARCHAR(36) NOT NULL,
			type VARCHAR(20) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			reason TEXT NOT NULL,
			description TEXT,
			images JSONB,
			refund_amount DECIMAL(10,2) DEFAULT 0,
			product_id VARCHAR(36),
			product_name VARCHAR(255),
			product_img VARCHAR(500),
			sku_spec VARCHAR(255),
			price DECIMAL(10,2),
			quantity INT DEFAULT 1,
			processed_by VARCHAR(100),
			processed_at TIMESTAMP,
			process_remark TEXT,
			reject_reason TEXT,
			return_address TEXT,
			return_contact VARCHAR(100),
			return_phone VARCHAR(20),
			return_express_company VARCHAR(100),
			return_express_no VARCHAR(100),
			return_shipped_at TIMESTAMP,
			return_received_at TIMESTAMP,
			exchange_product_id VARCHAR(36),
			exchange_sku_id VARCHAR(36),
			exchange_express_company VARCHAR(100),
			exchange_express_no VARCHAR(100),
			exchange_shipped_at TIMESTAMP,
			refund_id VARCHAR(36),
			refunded_at TIMESTAMP,
			timeout_at TIMESTAMP,
			auto_approved BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// After-sale logs table
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.after_sale_logs (
			id VARCHAR(36) PRIMARY KEY,
			after_sale_id VARCHAR(36) NOT NULL,
			action VARCHAR(50) NOT NULL,
			operator VARCHAR(100),
			remark TEXT,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Commission withdrawal records table (for checking withdrawn status)
		// Requirements 23.8, 10.11: Check commission withdrawal status before refund
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.commission_withdrawals (
			id VARCHAR(36) PRIMARY KEY,
			commission_id VARCHAR(36) NOT NULL,
			promoter_id VARCHAR(36) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			withdrawn_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Room comments table
		// Requirements 12.1, 12.2, 12.3, 12.6: Comment management in live rooms
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_comments (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			nickname VARCHAR(100),
			avatar VARCHAR(500),
			content TEXT NOT NULL,
			status VARCHAR(20) DEFAULT 'normal',
			is_pinned BOOLEAN DEFAULT FALSE,
			is_official BOOLEAN DEFAULT FALSE,
			parent_id VARCHAR(36),
			reply_to VARCHAR(36),
			reply_to_name VARCHAR(100),
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Room user statuses table
		// Requirements 12.4, 12.5: Mute and ban users in live rooms
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_user_statuses (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			nickname VARCHAR(100),
			avatar VARCHAR(500),
			status VARCHAR(20) NOT NULL DEFAULT 'normal',
			reason TEXT,
			expire_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(room_id, member_id)
		)`, schema),

		// Sensitive words table
		// Requirements 12.7: Sensitive word filtering
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.sensitive_words (
			id VARCHAR(36) PRIMARY KEY,
			word VARCHAR(100) NOT NULL,
			is_global BOOLEAN DEFAULT FALSE,
			room_id VARCHAR(36),
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Sensitive words unique index (using COALESCE for nullable room_id)
		fmt.Sprintf(`CREATE UNIQUE INDEX IF NOT EXISTS idx_sensitive_words_unique ON %s.sensitive_words(word, COALESCE(room_id, ''))`, schema),

		// Room users table
		// Requirements 19.5, 19.7, 19.8: Track users in live rooms for real-time data
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_users (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			is_online BOOLEAN DEFAULT TRUE,
			province VARCHAR(50),
			city VARCHAR(50),
			device_type VARCHAR(20),
			joined_at TIMESTAMP DEFAULT NOW(),
			left_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(room_id, member_id)
		)`, schema),

		// Room statistics table
		// Requirements 19.5: Store real-time statistics for live screen
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_statistics (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL UNIQUE,
			online_count INT DEFAULT 0,
			peak_online INT DEFAULT 0,
			total_views INT DEFAULT 0,
			like_count INT DEFAULT 0,
			share_count INT DEFAULT 0,
			danmaku_count INT DEFAULT 0,
			sales_amount DECIMAL(12,2) DEFAULT 0,
			order_count INT DEFAULT 0,
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Playbacks table
		// Requirements 18.1, 18.2, 18.3, 18.4, 18.5: Live playback management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.playbacks (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			title VARCHAR(255) NOT NULL,
			cover VARCHAR(500),
			description TEXT,
			video_url VARCHAR(1000),
			duration INT DEFAULT 0,
			file_size BIGINT DEFAULT 0,
			status VARCHAR(20) DEFAULT 'processing',
			visibility VARCHAR(20) DEFAULT 'public',
			view_count INT DEFAULT 0,
			live_start_at TIMESTAMP,
			live_end_at TIMESTAMP,
			error_message TEXT,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (room_id) REFERENCES %s.live_rooms(id) ON DELETE CASCADE
		)`, schema, schema),

		// Playback index for faster queries
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_playbacks_room_id ON %s.playbacks(room_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_playbacks_status ON %s.playbacks(status)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_playbacks_visibility ON %s.playbacks(visibility)`, schema),

		// Watch rewards table
		// Requirements 13.1, 13.2: Watch reward configuration with time, amount, and member level differentiation
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.watch_rewards (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			name VARCHAR(255) NOT NULL,
			type VARCHAR(20) NOT NULL DEFAULT 'cash',
			status VARCHAR(20) DEFAULT 'draft',
			start_time TIMESTAMP NOT NULL,
			end_time TIMESTAMP NOT NULL,
			watch_duration INT NOT NULL DEFAULT 60,
			auto_claim BOOLEAN DEFAULT FALSE,
			auto_claim_delay INT DEFAULT 0,
			total_budget DECIMAL(12,2) NOT NULL DEFAULT 0,
			used_budget DECIMAL(12,2) DEFAULT 0,
			max_participants INT DEFAULT 0,
			participants INT DEFAULT 0,
			level_rewards JSONB NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (room_id) REFERENCES %s.live_rooms(id) ON DELETE CASCADE
		)`, schema, schema),

		// Watch reward records table
		// Requirements 13.3, 13.5, 13.6: Track user participation and claim details
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.watch_reward_records (
			id VARCHAR(36) PRIMARY KEY,
			reward_id VARCHAR(36) NOT NULL,
			room_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			watch_duration INT DEFAULT 0,
			amount DECIMAL(10,2) DEFAULT 0,
			status VARCHAR(20) DEFAULT 'pending',
			joined_at TIMESTAMP NOT NULL,
			eligible_at TIMESTAMP,
			claimed_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (reward_id) REFERENCES %s.watch_rewards(id) ON DELETE CASCADE,
			UNIQUE(reward_id, member_id)
		)`, schema, schema),

		// Watch reward indexes for faster queries
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_watch_rewards_room_id ON %s.watch_rewards(room_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_watch_rewards_status ON %s.watch_rewards(status)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_watch_reward_records_reward_id ON %s.watch_reward_records(reward_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_watch_reward_records_member_id ON %s.watch_reward_records(member_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_watch_reward_records_status ON %s.watch_reward_records(status)`, schema),

		// User tags table
		// Requirements 48.1, 48.2, 48.3: User tag management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_tags (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL UNIQUE,
			color VARCHAR(20),
			description VARCHAR(500),
			user_count BIGINT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Member tags table (association between members and tags)
		// Requirements 48.4, 48.5, 48.6: User-tag association
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.member_tags (
			id VARCHAR(36) PRIMARY KEY,
			member_id VARCHAR(36) NOT NULL,
			tag_id VARCHAR(36) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(member_id, tag_id),
			FOREIGN KEY (member_id) REFERENCES %s.members(id) ON DELETE CASCADE,
			FOREIGN KEY (tag_id) REFERENCES %s.user_tags(id) ON DELETE CASCADE
		)`, schema, schema, schema),

		// Member tags indexes for faster queries
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_member_tags_member_id ON %s.member_tags(member_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_member_tags_tag_id ON %s.member_tags(tag_id)`, schema),

		// Auto tag rules table
		// Requirements 48.8, 48.9: Auto-tag rules based on conditions
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.auto_tag_rules (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			tag_id VARCHAR(36) NOT NULL,
			conditions JSONB NOT NULL,
			is_enabled BOOLEAN DEFAULT TRUE,
			last_run_at TIMESTAMP,
			affected_count BIGINT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (tag_id) REFERENCES %s.user_tags(id) ON DELETE CASCADE
		)`, schema, schema),

		// Auto tag rules indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_auto_tag_rules_tag_id ON %s.auto_tag_rules(tag_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_auto_tag_rules_is_enabled ON %s.auto_tag_rules(is_enabled)`, schema),

		// User groups table
		// Requirements 49.1, 49.2, 49.6, 49.8: User group management with static and dynamic types
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_groups (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL UNIQUE,
			description VARCHAR(500),
			type VARCHAR(20) NOT NULL DEFAULT 'static',
			conditions JSONB,
			member_count BIGINT DEFAULT 0,
			is_enabled BOOLEAN DEFAULT TRUE,
			last_sync_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Group members table (association between members and groups)
		// Requirements 49.3, 49.4, 49.5: Group member management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.group_members (
			id VARCHAR(36) PRIMARY KEY,
			group_id VARCHAR(36) NOT NULL,
			member_id VARCHAR(36) NOT NULL,
			added_type VARCHAR(20) NOT NULL DEFAULT 'manual',
			created_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(group_id, member_id),
			FOREIGN KEY (group_id) REFERENCES %s.user_groups(id) ON DELETE CASCADE,
			FOREIGN KEY (member_id) REFERENCES %s.members(id) ON DELETE CASCADE
		)`, schema, schema, schema),

		// Group members indexes for faster queries
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_group_members_group_id ON %s.group_members(group_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_group_members_member_id ON %s.group_members(member_id)`, schema),

		// Group activities table
		// Requirements 49.10: Group-exclusive activities
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.group_activities (
			id VARCHAR(36) PRIMARY KEY,
			group_id VARCHAR(36) NOT NULL,
			activity_id VARCHAR(36) NOT NULL,
			start_time TIMESTAMP NOT NULL,
			end_time TIMESTAMP NOT NULL,
			description VARCHAR(500),
			status VARCHAR(20) DEFAULT 'pending',
			created_at TIMESTAMP DEFAULT NOW(),
			FOREIGN KEY (group_id) REFERENCES %s.user_groups(id) ON DELETE CASCADE
		)`, schema, schema),

		// Group activities indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_group_activities_group_id ON %s.group_activities(group_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_group_activities_status ON %s.group_activities(status)`, schema),

		// User groups indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_user_groups_type ON %s.user_groups(type)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_user_groups_is_enabled ON %s.user_groups(is_enabled)`, schema),

		// ============================================
		// 补充缺失的表 - 分销、营销、主播等
		// ============================================

		// Anchors table (主播表)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.anchors (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			avatar VARCHAR(500),
			phone VARCHAR(20),
			description TEXT,
			status VARCHAR(20) DEFAULT 'active',
			live_count INT DEFAULT 0,
			total_sales DECIMAL(12,2) DEFAULT 0,
			total_viewers INT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Room anchors table (直播间主播关联)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.room_anchors (
			id VARCHAR(36) PRIMARY KEY,
			room_id VARCHAR(36) NOT NULL,
			anchor_id VARCHAR(36) NOT NULL,
			is_online BOOLEAN DEFAULT FALSE,
			joined_at TIMESTAMP DEFAULT NOW(),
			left_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// User brokerages table (用户佣金记录)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_brokerages (
			id VARCHAR(36) PRIMARY KEY,
			uid VARCHAR(36) NOT NULL,
			link_id VARCHAR(36),
			order_uid VARCHAR(36),
			order_price DECIMAL(10,2) DEFAULT 0,
			type VARCHAR(20) DEFAULT 'order',
			title VARCHAR(200),
			number DECIMAL(10,2) NOT NULL DEFAULT 0,
			balance DECIMAL(10,2) DEFAULT 0,
			mark TEXT,
			status INT DEFAULT 1,
			frozen_time INT DEFAULT 0,
			pm INT DEFAULT 1,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// User extracts table (用户提现记录)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_extracts (
			id VARCHAR(36) PRIMARY KEY,
			uid VARCHAR(36) NOT NULL,
			real_name VARCHAR(100),
			extract_type VARCHAR(20) DEFAULT 'weixin',
			bank_code VARCHAR(50),
			bank_name VARCHAR(100),
			bank_address TEXT,
			alipay_code VARCHAR(100),
			wechat VARCHAR(100),
			qrcode_url VARCHAR(500),
			extract_price DECIMAL(10,2) NOT NULL DEFAULT 0,
			balance DECIMAL(10,2) DEFAULT 0,
			mark TEXT,
			status INT DEFAULT 0,
			fail_msg TEXT,
			fail_time TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Roles table (角色表)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.roles (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			description TEXT,
			permissions TEXT[],
			is_system BOOLEAN DEFAULT FALSE,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Capital flows table (资金流水)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.capital_flows (
			id VARCHAR(36) PRIMARY KEY,
			type VARCHAR(20) NOT NULL,
			trading_type VARCHAR(50) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			before_balance DECIMAL(10,2) NOT NULL DEFAULT 0,
			after_balance DECIMAL(10,2) NOT NULL DEFAULT 0,
			order_id VARCHAR(36),
			order_no VARCHAR(50),
			user_id VARCHAR(36),
			user_name VARCHAR(100),
			related_id VARCHAR(36),
			mark TEXT,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Coupons table (优惠券)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.coupons (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(20) NOT NULL DEFAULT 'fixed',
			value DECIMAL(10,2) NOT NULL,
			min_amount DECIMAL(10,2) DEFAULT 0,
			min_price DECIMAL(10,2) DEFAULT 0,
			total_count INT DEFAULT 0,
			total INT DEFAULT 0,
			remain INT DEFAULT 0,
			used_count INT DEFAULT 0,
			use_count INT DEFAULT 0,
			receive_count INT DEFAULT 0,
			per_limit INT DEFAULT 1,
			start_time TIMESTAMP,
			end_time TIMESTAMP,
			use_start_time TIMESTAMP,
			use_end_time TIMESTAMP,
			coupon_type VARCHAR(20) DEFAULT 'general',
			receive_type VARCHAR(20) DEFAULT 'manual',
			scope VARCHAR(20) DEFAULT 'all',
			scope_ids TEXT[],
			description TEXT,
			sort INT DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Red packets table (红包)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.red_packets (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(20) NOT NULL DEFAULT 'fixed',
			cashout_type VARCHAR(20) DEFAULT 'balance',
			total_amount DECIMAL(10,2) NOT NULL,
			remain_amount DECIMAL(10,2) DEFAULT 0,
			total_count INT NOT NULL,
			total_num INT DEFAULT 0,
			remain_num INT DEFAULT 0,
			claimed_count INT DEFAULT 0,
			claimed_amount DECIMAL(10,2) DEFAULT 0,
			receive_num INT DEFAULT 0,
			receive_amount DECIMAL(10,2) DEFAULT 0,
			min_amount DECIMAL(10,2) DEFAULT 0.01,
			max_amount DECIMAL(10,2),
			countdown INT DEFAULT 10,
			start_time TIMESTAMP,
			end_time TIMESTAMP,
			room_id VARCHAR(36),
			scheduled_at TIMESTAMP,
			sent_at TIMESTAMP,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Agent levels table (分销等级)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.agent_levels (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(50) NOT NULL,
			level INT NOT NULL DEFAULT 1,
			commission_rate DECIMAL(5,2) DEFAULT 0,
			upgrade_condition JSONB,
			icon VARCHAR(500),
			description TEXT,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Commission policies table (分佣政策)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.commission_policies (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(64) NOT NULL,
			description TEXT,
			level1_rate DECIMAL(5,2) DEFAULT 0,
			level2_rate DECIMAL(5,2) DEFAULT 0,
			team_rate DECIMAL(5,2) DEFAULT 0,
			director_rate DECIMAL(5,2) DEFAULT 0,
			is_default BOOLEAN DEFAULT FALSE,
			status INT DEFAULT 1,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Spread rebind logs table (换绑日志)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.spread_rebind_logs (
			id VARCHAR(36) PRIMARY KEY,
			operation_type VARCHAR(32) NOT NULL,
			operator_id VARCHAR(36) NOT NULL,
			operator_name VARCHAR(64),
			target_ids TEXT[],
			old_value VARCHAR(64),
			new_value VARCHAR(64),
			affected_count INT DEFAULT 0,
			remark TEXT,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Shop configs table (店铺配置)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.shop_configs (
			id VARCHAR(36) PRIMARY KEY DEFAULT 'default',
			shop_name VARCHAR(200) DEFAULT '我的店铺',
			shop_logo VARCHAR(500),
			shop_description TEXT,
			contact_phone VARCHAR(20),
			contact_email VARCHAR(100),
			contact_address TEXT,
			business_hours VARCHAR(100),
			customer_service_corp_id VARCHAR(100),
			customer_service_url VARCHAR(500),
			payment_wechat_enabled BOOLEAN DEFAULT FALSE,
			payment_alipay_enabled BOOLEAN DEFAULT FALSE,
			order_auto_cancel_minutes INTEGER DEFAULT 30,
			order_auto_receive_days INTEGER DEFAULT 15,
			order_auto_complete_days INTEGER DEFAULT 7,
			refund_auto_agree_days INTEGER DEFAULT 7,
			refund_return_address TEXT,
			refund_return_phone VARCHAR(20),
			refund_return_name VARCHAR(100),
			shipping_free_amount DECIMAL(10,2) DEFAULT 0,
			shipping_default_template_id VARCHAR(36),
			settings JSONB DEFAULT '{}',
			jwt_operator_secret VARCHAR(256),
			jwt_user_secret VARCHAR(256),
			jwt_operator_expire_hours INTEGER DEFAULT 168,
			jwt_user_expire_hours INTEGER DEFAULT 168,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// User coupons table (用户优惠券)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_coupons (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL,
			coupon_id VARCHAR(36) NOT NULL,
			status VARCHAR(20) DEFAULT 'unused',
			used_at TIMESTAMP,
			order_id VARCHAR(36),
			expire_time TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// User red packets table (用户红包)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.user_red_packets (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(36) NOT NULL,
			red_packet_id VARCHAR(36) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			status VARCHAR(20) DEFAULT 'received',
			created_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Distribution settings table (分销设置)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.distribution_settings (
			id VARCHAR(36) PRIMARY KEY DEFAULT 'default',
			is_enabled BOOLEAN DEFAULT TRUE,
			auto_become_promoter BOOLEAN DEFAULT FALSE,
			become_promoter_condition VARCHAR(50) DEFAULT 'apply',
			become_promoter_amount DECIMAL(10,2) DEFAULT 0,
			commission_type VARCHAR(20) DEFAULT 'percent',
			level1_rate DECIMAL(5,2) DEFAULT 10,
			level2_rate DECIMAL(5,2) DEFAULT 5,
			settlement_days INT DEFAULT 7,
			extract_min_price DECIMAL(10,2) DEFAULT 10,
			extract_max_price DECIMAL(10,2) DEFAULT 5000,
			extract_fee_rate DECIMAL(5,2) DEFAULT 0,
			extract_methods JSONB DEFAULT '["wechat"]',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Feedbacks table (意见反馈)
		// Requirements 29.2, 29.3, 29.4, 29.5, 29.6: Feedback submission and management
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.feedbacks (
			id VARCHAR(36) PRIMARY KEY,
			member_id VARCHAR(36) NOT NULL,
			nickname VARCHAR(100),
			avatar VARCHAR(500),
			phone VARCHAR(20),
			type VARCHAR(20) NOT NULL DEFAULT 'suggestion',
			content TEXT NOT NULL,
			images JSONB DEFAULT '[]',
			contact VARCHAR(50),
			status VARCHAR(20) DEFAULT 'pending',
			reply_content TEXT,
			replied_by VARCHAR(100),
			replied_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Feedbacks indexes for faster queries
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_feedbacks_member_id ON %s.feedbacks(member_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_feedbacks_type ON %s.feedbacks(type)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_feedbacks_status ON %s.feedbacks(status)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_feedbacks_created_at ON %s.feedbacks(created_at DESC)`, schema),

		// Share records table (分享记录)
		// Requirements 23.3, 23.4: Share tracking for distribution
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.share_records (
			id VARCHAR(36) PRIMARY KEY,
			promoter_id VARCHAR(36) NOT NULL,
			share_type VARCHAR(20) NOT NULL DEFAULT 'product',
			target_id VARCHAR(36) NOT NULL,
			share_channel VARCHAR(20) NOT NULL DEFAULT 'friend',
			click_count INT DEFAULT 0,
			order_count INT DEFAULT 0,
			order_amount DECIMAL(12,2) DEFAULT 0,
			commission_amount DECIMAL(10,2) DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Share records indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_share_records_promoter_id ON %s.share_records(promoter_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_share_records_share_type ON %s.share_records(share_type)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_share_records_target_id ON %s.share_records(target_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_share_records_created_at ON %s.share_records(created_at DESC)`, schema),

		// DIY Pages table (店铺装修页面)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.diy_pages (
			id VARCHAR(64) PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(20) NOT NULL DEFAULT 'home',
			config JSONB NOT NULL DEFAULT '{}',
			is_published BOOLEAN NOT NULL DEFAULT false,
			is_home BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// DIY Pages indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_diy_pages_type ON %s.diy_pages(type)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_diy_pages_is_home ON %s.diy_pages(is_home)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_diy_pages_is_published ON %s.diy_pages(is_published)`, schema),

		// Shop DIY Configs table (店铺装修配置)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.shop_diy_configs (
			id SERIAL PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL DEFAULT 'default',
			config_type VARCHAR(50) NOT NULL,
			config JSONB NOT NULL DEFAULT '{}',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW(),
			UNIQUE(tenant_id, config_type)
		)`, schema),

		// Shop DIY Configs index
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_shop_diy_configs_type ON %s.shop_diy_configs(config_type)`, schema),

		// Product reviews table (商品评价)
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.product_reviews (
			id VARCHAR(36) PRIMARY KEY,
			product_id VARCHAR(36) NOT NULL,
			order_id VARCHAR(36),
			order_item_id VARCHAR(36),
			member_id VARCHAR(36) NOT NULL,
			member_nickname VARCHAR(100),
			member_avatar VARCHAR(500),
			rating INT NOT NULL DEFAULT 5,
			content TEXT,
			images JSONB DEFAULT '[]',
			spec_text VARCHAR(200),
			is_anonymous BOOLEAN DEFAULT FALSE,
			reply_content TEXT,
			reply_at TIMESTAMP,
			status VARCHAR(20) DEFAULT 'approved',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`, schema),

		// Product reviews indexes
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_product_id ON %s.product_reviews(product_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_member_id ON %s.product_reviews(member_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_order_id ON %s.product_reviews(order_id)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_status ON %s.product_reviews(status)`, schema),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_product_reviews_created_at ON %s.product_reviews(created_at DESC)`, schema),
	}
}
