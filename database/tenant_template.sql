--
-- PostgreSQL database dump
--

\restrict 9xIzSJTqr77QNpONDbBWX5DkkmPRgL81WYml3hyOYO1iXZCMzpdhUBkgW2iwBb8

-- Dumped from database version 17.6
-- Dumped by pg_dump version 17.7 (Ubuntu 17.7-3.pgdg24.04+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: TENANT_SCHEMA_PLACEHOLDER; Type: SCHEMA; Schema: -; Owner: live_user
--

CREATE SCHEMA TENANT_SCHEMA_PLACEHOLDER;


ALTER SCHEMA TENANT_SCHEMA_PLACEHOLDER OWNER TO live_user;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: addresses; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.addresses (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    name character varying(50) NOT NULL,
    phone character varying(20) NOT NULL,
    province character varying(50),
    city character varying(50),
    district character varying(50),
    detail text NOT NULL,
    is_default boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.addresses OWNER TO live_user;

--
-- Name: after_sale_logs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.after_sale_logs (
    id character varying(36) NOT NULL,
    after_sale_id character varying(36) NOT NULL,
    action character varying(50) NOT NULL,
    operator character varying(100),
    remark text,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.after_sale_logs OWNER TO live_user;

--
-- Name: after_sales; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.after_sales (
    id character varying(36) NOT NULL,
    after_sale_no character varying(50) NOT NULL,
    order_id character varying(36) NOT NULL,
    order_item_id character varying(36),
    member_id character varying(36) NOT NULL,
    type character varying(20) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    reason text NOT NULL,
    description text,
    images jsonb,
    refund_amount numeric(10,2) DEFAULT 0,
    product_id character varying(36),
    product_name character varying(255),
    product_img character varying(500),
    sku_spec character varying(255),
    price numeric(10,2),
    quantity integer DEFAULT 1,
    processed_by character varying(100),
    processed_at timestamp without time zone,
    process_remark text,
    reject_reason text,
    return_address text,
    return_contact character varying(100),
    return_phone character varying(20),
    return_express_company character varying(100),
    return_express_no character varying(100),
    return_shipped_at timestamp without time zone,
    return_received_at timestamp without time zone,
    exchange_product_id character varying(36),
    exchange_sku_id character varying(36),
    exchange_express_company character varying(100),
    exchange_express_no character varying(100),
    exchange_shipped_at timestamp without time zone,
    refund_id character varying(36),
    refunded_at timestamp without time zone,
    timeout_at timestamp without time zone,
    auto_approved boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.after_sales OWNER TO live_user;

--
-- Name: agent_level_tasks; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.agent_level_tasks (
    id character varying(36) NOT NULL,
    level_id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    type character varying(50) NOT NULL,
    number numeric(12,2) DEFAULT 0 NOT NULL,
    description character varying(255),
    status integer DEFAULT 1,
    is_del integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.agent_level_tasks OWNER TO live_user;

--
-- Name: agent_levels; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.agent_levels (
    id character varying(36) NOT NULL,
    name character varying(50) NOT NULL,
    grade integer DEFAULT 0 NOT NULL,
    icon character varying(255),
    image character varying(255),
    one_brokerage numeric(5,2) DEFAULT 0,
    two_brokerage numeric(5,2) DEFAULT 0,
    status integer DEFAULT 1,
    is_del integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    upgrade_type character varying(20) DEFAULT 'manual'::character varying,
    upgrade_sales numeric(12,2) DEFAULT 0,
    upgrade_orders integer DEFAULT 0,
    upgrade_sub_count integer DEFAULT 0
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.agent_levels OWNER TO live_user;

--
-- Name: alipay_config; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.alipay_config (
    id character varying(36) DEFAULT (gen_random_uuid())::text NOT NULL,
    app_id character varying(100) DEFAULT ''::character varying,
    private_key text DEFAULT ''::text,
    public_key text DEFAULT ''::text,
    alipay_public_key text DEFAULT ''::text,
    notify_url character varying(500) DEFAULT ''::character varying,
    return_url character varying(500) DEFAULT ''::character varying,
    sign_type character varying(20) DEFAULT 'RSA2'::character varying,
    enabled boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.alipay_config OWNER TO live_user;

--
-- Name: anchors; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.anchors (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    avatar character varying(500),
    phone character varying(20),
    description text,
    status character varying(20) DEFAULT 'active'::character varying,
    live_count integer DEFAULT 0,
    total_sales numeric(12,2) DEFAULT 0,
    total_viewers integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.anchors OWNER TO live_user;

--
-- Name: auto_tag_rules; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    tag_id character varying(36) NOT NULL,
    conditions jsonb NOT NULL,
    is_enabled boolean DEFAULT true,
    last_run_at timestamp without time zone,
    affected_count bigint DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules OWNER TO live_user;

--
-- Name: brands; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.brands (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    logo character varying(500),
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.brands OWNER TO live_user;

--
-- Name: brokerages; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.brokerages (
    id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    order_id character varying(36),
    order_no character varying(50),
    amount numeric(10,2) NOT NULL,
    type character varying(20) DEFAULT 'order'::character varying,
    status character varying(20) DEFAULT 'pending'::character varying,
    level integer DEFAULT 1,
    created_at timestamp without time zone DEFAULT now(),
    title character varying(200),
    user_id character varying(36),
    link_id character varying(36),
    mark text,
    frozen_time integer DEFAULT 0,
    thaw_time timestamp without time zone
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.brokerages OWNER TO live_user;

--
-- Name: capital_flows; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.capital_flows (
    id character varying(36) NOT NULL,
    type character varying(20) NOT NULL,
    trading_type character varying(50) NOT NULL,
    amount numeric(10,2) NOT NULL,
    before_balance numeric(10,2) DEFAULT 0 NOT NULL,
    after_balance numeric(10,2) DEFAULT 0 NOT NULL,
    order_id character varying(36),
    order_no character varying(50),
    user_id character varying(36),
    user_name character varying(100),
    related_id character varying(36),
    mark text,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.capital_flows OWNER TO live_user;

--
-- Name: cart_items; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.cart_items (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    quantity integer DEFAULT 1,
    selected boolean DEFAULT true,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.cart_items OWNER TO live_user;

--
-- Name: carts; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.carts (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    quantity integer DEFAULT 1 NOT NULL,
    selected boolean DEFAULT true,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.carts OWNER TO live_user;

--
-- Name: categories; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.categories (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    icon character varying(500),
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.categories OWNER TO live_user;

--
-- Name: collections; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.collections (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.collections OWNER TO live_user;

--
-- Name: commission_policies; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.commission_policies (
    id character varying(36) NOT NULL,
    name character varying(64) NOT NULL,
    description text,
    level1_rate numeric(5,2) DEFAULT 0,
    level2_rate numeric(5,2) DEFAULT 0,
    team_rate numeric(5,2) DEFAULT 0,
    director_rate numeric(5,2) DEFAULT 0,
    is_default boolean DEFAULT false,
    status integer DEFAULT 1,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.commission_policies OWNER TO live_user;

--
-- Name: commission_withdrawals; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.commission_withdrawals (
    id character varying(36) NOT NULL,
    commission_id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    withdrawn_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.commission_withdrawals OWNER TO live_user;

--
-- Name: commissions; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.commissions (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    rate numeric(5,2),
    status character varying(20) DEFAULT 'pending'::character varying,
    settled_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    order_no character varying(50),
    promoter_name character varying(100),
    order_amount numeric(10,2) DEFAULT 0,
    commission_rate numeric(5,2) DEFAULT 0,
    level integer DEFAULT 1,
    user_id character varying(36),
    user_name character varying(100),
    user_avatar character varying(500),
    from_user_id character varying(36),
    from_user_name character varying(100),
    title character varying(200),
    pm integer DEFAULT 1
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.commissions OWNER TO live_user;

--
-- Name: complaint_media; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_media (
    id character varying(36) NOT NULL,
    complaint_id character varying(64) NOT NULL,
    media_url text NOT NULL,
    media_type character varying(20) DEFAULT 'image'::character varying,
    local_path text,
    downloaded_at timestamp without time zone,
    download_error text,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_media OWNER TO live_user;

--
-- Name: complaint_notifications; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_notifications (
    id character varying(36) NOT NULL,
    complaint_id character varying(64) NOT NULL,
    notification_type character varying(32) NOT NULL,
    target_operator_id character varying(36),
    title character varying(100) NOT NULL,
    content text,
    is_read boolean DEFAULT false,
    read_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_notifications OWNER TO live_user;

--
-- Name: complaint_operation_logs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs (
    id character varying(36) NOT NULL,
    complaint_id character varying(64) NOT NULL,
    operator_id character varying(36),
    operator_name character varying(100),
    operation_type character varying(32) NOT NULL,
    operation_content text,
    operation_result character varying(20) DEFAULT 'success'::character varying,
    error_message text,
    request_data jsonb,
    response_data jsonb,
    ip_address character varying(50),
    user_agent text,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs OWNER TO live_user;

--
-- Name: complaint_orders; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_orders (
    id character varying(36) NOT NULL,
    complaint_id character varying(64) NOT NULL,
    transaction_id character varying(64),
    out_trade_no character varying(64),
    order_id character varying(36),
    order_amount numeric(10,2),
    order_status character varying(20),
    refund_status character varying(20),
    refund_id character varying(36),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_orders OWNER TO live_user;

--
-- Name: complaint_quick_replies; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_quick_replies (
    id character varying(36) NOT NULL,
    title character varying(64) NOT NULL,
    content character varying(200) NOT NULL,
    category character varying(32),
    sort_order integer DEFAULT 0,
    is_active boolean DEFAULT true,
    use_count integer DEFAULT 0,
    created_by character varying(36),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.complaint_quick_replies OWNER TO live_user;

--
-- Name: complaints; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.complaints (
    id character varying(36) NOT NULL,
    complaint_id character varying(64) NOT NULL,
    complaint_time timestamp without time zone NOT NULL,
    complaint_detail text,
    complaint_state character varying(20) DEFAULT 'PENDING'::character varying NOT NULL,
    payer_phone character varying(20),
    payer_openid character varying(64),
    problem_description character varying(255),
    complainted_mchid character varying(32),
    assigned_operator_id character varying(36),
    assigned_operator_name character varying(100),
    assigned_at timestamp without time zone,
    first_response_at timestamp without time zone,
    sla_deadline timestamp without time zone,
    sla_breached boolean DEFAULT false,
    sla_warning_sent boolean DEFAULT false,
    completed_at timestamp without time zone,
    completed_by character varying(36),
    completed_by_name character varying(100),
    last_synced_at timestamp without time zone,
    is_read boolean DEFAULT false,
    read_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.complaints OWNER TO live_user;

--
-- Name: coupons; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.coupons (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    type character varying(20) DEFAULT 'fixed'::character varying NOT NULL,
    value numeric(10,2) NOT NULL,
    min_amount numeric(10,2) DEFAULT 0,
    total_count integer DEFAULT 0,
    used_count integer DEFAULT 0,
    per_limit integer DEFAULT 1,
    start_time timestamp without time zone,
    end_time timestamp without time zone,
    status character varying(20) DEFAULT 'active'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    min_price numeric(10,2) DEFAULT 0,
    receive_count integer DEFAULT 0,
    is_permanent boolean DEFAULT false,
    use_start_time timestamp without time zone,
    use_end_time timestamp without time zone,
    coupon_type character varying(20) DEFAULT 'general'::character varying,
    sort integer DEFAULT 0,
    total integer DEFAULT 0,
    remain integer DEFAULT 0,
    scope character varying(20) DEFAULT 'all'::character varying,
    scope_ids text[],
    description text,
    receive_type character varying(20) DEFAULT 'manual'::character varying,
    use_count integer DEFAULT 0,
    amount numeric(10,2) DEFAULT 0 NOT NULL
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.coupons OWNER TO live_user;

--
-- Name: distribution_settings; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.distribution_settings (
    id character varying(36) DEFAULT 'default'::character varying NOT NULL,
    is_enabled boolean DEFAULT true,
    auto_become_promoter boolean DEFAULT false,
    become_promoter_condition character varying(50) DEFAULT 'apply'::character varying,
    become_promoter_amount numeric(10,2) DEFAULT 0,
    commission_type character varying(20) DEFAULT 'percent'::character varying,
    level1_rate numeric(5,2) DEFAULT 10,
    level2_rate numeric(5,2) DEFAULT 5,
    settlement_days integer DEFAULT 7,
    extract_min_price numeric(10,2) DEFAULT 10,
    extract_max_price numeric(10,2) DEFAULT 5000,
    extract_fee_rate numeric(5,2) DEFAULT 0,
    extract_methods jsonb DEFAULT '["wechat"]'::jsonb,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.distribution_settings OWNER TO live_user;

--
-- Name: diy_pages; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.diy_pages (
    id character varying(64) NOT NULL,
    name character varying(100) NOT NULL,
    type character varying(20) DEFAULT 'custom'::character varying NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_published boolean DEFAULT false NOT NULL,
    is_home boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.diy_pages OWNER TO live_user;

--
-- Name: express_companies; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.express_companies (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    code character varying(50) NOT NULL,
    logo character varying(500),
    is_enabled boolean DEFAULT true,
    is_default boolean DEFAULT false,
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.express_companies OWNER TO live_user;

--
-- Name: extracts; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.extracts (
    id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    remark text,
    reject_reason text,
    reviewed_by character varying(36),
    reviewed_at timestamp without time zone,
    paid_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    extract_type character varying(20) DEFAULT 'wechat'::character varying,
    bank_name character varying(100),
    bank_code character varying(50),
    alipay_code character varying(100),
    wechat_no character varying(100),
    real_name character varying(50),
    fail_msg text,
    fail_time timestamp without time zone,
    balance numeric(10,2) DEFAULT 0,
    user_id character varying(36),
    user_name character varying(100),
    user_phone character varying(20),
    user_avatar character varying(500),
    account_info jsonb,
    bank_address text,
    wechat_code character varying(100),
    qrcode_url character varying(500)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.extracts OWNER TO live_user;

--
-- Name: feature_switch_configs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.feature_switch_configs (
    id character varying(50) DEFAULT 'default'::character varying NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.feature_switch_configs OWNER TO live_user;

--
-- Name: feedbacks; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.feedbacks (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    nickname character varying(100),
    avatar character varying(500),
    phone character varying(20),
    type character varying(20) DEFAULT 'suggestion'::character varying NOT NULL,
    content text NOT NULL,
    images jsonb DEFAULT '[]'::jsonb,
    contact character varying(50),
    status character varying(20) DEFAULT 'pending'::character varying,
    reply_content text,
    replied_by character varying(100),
    replied_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.feedbacks OWNER TO live_user;

--
-- Name: finance_withdraws; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.finance_withdraws (
    id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    remark text,
    reject_reason text,
    payment_proof text,
    reviewed_by character varying(36),
    reviewed_at timestamp without time zone,
    paid_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.finance_withdraws OWNER TO live_user;

--
-- Name: freight_free_rules; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.freight_free_rules (
    id character varying(36) NOT NULL,
    template_id character varying(36) NOT NULL,
    regions jsonb NOT NULL,
    free_type character varying(20) NOT NULL,
    free_value numeric(10,2) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.freight_free_rules OWNER TO live_user;

--
-- Name: freight_regions; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.freight_regions (
    id character varying(36) NOT NULL,
    template_id character varying(36) NOT NULL,
    regions jsonb NOT NULL,
    first_unit numeric(10,2) DEFAULT 1,
    first_price numeric(10,2) DEFAULT 0,
    continue_unit numeric(10,2) DEFAULT 1,
    continue_price numeric(10,2) DEFAULT 0,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.freight_regions OWNER TO live_user;

--
-- Name: freight_templates; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.freight_templates (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    charge_type character varying(20) DEFAULT 'piece'::character varying NOT NULL,
    is_default boolean DEFAULT false,
    sort integer DEFAULT 0,
    no_delivery jsonb,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.freight_templates OWNER TO live_user;

--
-- Name: group_activities; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.group_activities (
    id character varying(36) NOT NULL,
    group_id character varying(36) NOT NULL,
    activity_id character varying(36) NOT NULL,
    start_time timestamp without time zone NOT NULL,
    end_time timestamp without time zone NOT NULL,
    description character varying(500),
    status character varying(20) DEFAULT 'pending'::character varying,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.group_activities OWNER TO live_user;

--
-- Name: group_members; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.group_members (
    id character varying(36) NOT NULL,
    group_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    added_type character varying(20) DEFAULT 'manual'::character varying NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.group_members OWNER TO live_user;

--
-- Name: groupon_activities; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.groupon_activities (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    groupon_price numeric(10,2) NOT NULL,
    original_price numeric(10,2) NOT NULL,
    group_size integer DEFAULT 2 NOT NULL,
    time_limit integer DEFAULT 24 NOT NULL,
    stock integer NOT NULL,
    sold integer DEFAULT 0,
    limit_per_user integer DEFAULT 1,
    start_time timestamp without time zone NOT NULL,
    end_time timestamp without time zone NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.groupon_activities OWNER TO live_user;

--
-- Name: groupon_groups; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.groupon_groups (
    id character varying(36) NOT NULL,
    activity_id character varying(36) NOT NULL,
    leader_id character varying(36) NOT NULL,
    order_id character varying(36),
    current_count integer DEFAULT 1,
    target_count integer NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    expire_at timestamp without time zone NOT NULL,
    success_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.groupon_groups OWNER TO live_user;

--
-- Name: groupon_members; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.groupon_members (
    id character varying(36) NOT NULL,
    group_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    is_leader boolean DEFAULT false,
    joined_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.groupon_members OWNER TO live_user;

--
-- Name: huifu_pay_config; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.huifu_pay_config (
    id character varying(36) DEFAULT (gen_random_uuid())::text NOT NULL,
    sys_id character varying(100) DEFAULT ''::character varying,
    product_id character varying(100) DEFAULT ''::character varying,
    huifu_id character varying(100) DEFAULT ''::character varying,
    private_key text DEFAULT ''::text,
    public_key text DEFAULT ''::text,
    notify_url character varying(500) DEFAULT ''::character varying,
    sub_appid character varying(100) DEFAULT ''::character varying,
    enabled boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.huifu_pay_config OWNER TO live_user;

--
-- Name: live_room_schemes; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.live_room_schemes (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    scheme character varying(500) NOT NULL,
    short_code character varying(50) NOT NULL,
    short_link character varying(200) NOT NULL,
    expire_time timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.live_room_schemes OWNER TO live_user;

--
-- Name: live_rooms; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.live_rooms (
    id character varying(36) NOT NULL,
    name character varying(255) NOT NULL,
    cover character varying(500),
    background character varying(500),
    icon character varying(500),
    description text,
    type character varying(20) DEFAULT 'video'::character varying,
    display_mode character varying(20) DEFAULT 'vertical'::character varying,
    view_mode character varying(20) DEFAULT 'free'::character varying,
    password character varying(100),
    status character varying(20) DEFAULT 'pending'::character varying,
    scheduled_at timestamp without time zone,
    started_at timestamp without time zone,
    ended_at timestamp without time zone,
    view_count integer DEFAULT 0,
    like_count integer DEFAULT 0,
    sales_amount numeric(12,2) DEFAULT 0,
    order_count integer DEFAULT 0,
    enable_playback boolean DEFAULT true,
    is_visible boolean DEFAULT true,
    features jsonb,
    marquee jsonb,
    sign_in jsonb,
    sensitive_words jsonb,
    url_scheme character varying(500),
    short_link character varying(200),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    anchor_id character varying(36),
    use_rts boolean DEFAULT false
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.live_rooms OWNER TO live_user;

--
-- Name: live_rtc_participants; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.live_rtc_participants (
    id character varying(36) NOT NULL,
    session_id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    role character varying(20) NOT NULL,
    stream_id character varying(100),
    status character varying(20) DEFAULT 'invited'::character varying,
    video_enabled boolean DEFAULT true,
    audio_enabled boolean DEFAULT true,
    joined_at timestamp without time zone,
    left_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    CONSTRAINT live_rtc_participants_role_check CHECK (((role)::text = ANY ((ARRAY['anchor'::character varying, 'guest'::character varying])::text[]))),
    CONSTRAINT live_rtc_participants_status_check CHECK (((status)::text = ANY ((ARRAY['invited'::character varying, 'requesting'::character varying, 'connected'::character varying, 'disconnected'::character varying])::text[])))
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.live_rtc_participants OWNER TO live_user;

--
-- Name: live_rtc_requests; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests (
    id character varying(36) NOT NULL,
    tenant_id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    request_type character varying(20) NOT NULL,
    invite_code character varying(20),
    status character varying(20) DEFAULT 'pending'::character varying,
    processed_by character varying(36),
    processed_at timestamp without time zone,
    reject_reason character varying(200),
    expires_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    CONSTRAINT live_rtc_requests_request_type_check CHECK (((request_type)::text = ANY ((ARRAY['apply'::character varying, 'invite'::character varying])::text[]))),
    CONSTRAINT live_rtc_requests_status_check CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying, 'cancelled'::character varying, 'expired'::character varying])::text[])))
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests OWNER TO live_user;

--
-- Name: live_rtc_sessions; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.live_rtc_sessions (
    id character varying(36) NOT NULL,
    tenant_id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    session_type character varying(20) DEFAULT 'one_to_one'::character varying,
    max_participants integer DEFAULT 2,
    status character varying(20) DEFAULT 'waiting'::character varying,
    anchor_user_id character varying(36) NOT NULL,
    anchor_stream_id character varying(100),
    invite_code character varying(20),
    invite_code_expires_at timestamp without time zone,
    started_at timestamp without time zone,
    ended_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    CONSTRAINT live_rtc_sessions_max_participants_check CHECK (((max_participants >= 2) AND (max_participants <= 6))),
    CONSTRAINT live_rtc_sessions_session_type_check CHECK (((session_type)::text = ANY ((ARRAY['one_to_one'::character varying, 'multi'::character varying])::text[]))),
    CONSTRAINT live_rtc_sessions_status_check CHECK (((status)::text = ANY ((ARRAY['waiting'::character varying, 'active'::character varying, 'ended'::character varying])::text[])))
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.live_rtc_sessions OWNER TO live_user;

--
-- Name: member_coupons; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.member_coupons (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    coupon_id character varying(36) NOT NULL,
    status character varying(20) DEFAULT 'unused'::character varying,
    used_at timestamp without time zone,
    order_id character varying(36),
    expire_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.member_coupons OWNER TO live_user;

--
-- Name: member_purchase_records; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.member_purchase_records (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    quantity integer NOT NULL,
    order_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.member_purchase_records OWNER TO live_user;

--
-- Name: member_tags; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.member_tags (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    tag_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.member_tags OWNER TO live_user;

--
-- Name: members; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.members (
    id character varying(36) NOT NULL,
    openid character varying(100),
    unionid character varying(100),
    nickname character varying(100),
    avatar character varying(500),
    phone character varying(20),
    real_name character varying(100),
    gender integer DEFAULT 0,
    birthday date,
    level character varying(20) DEFAULT 'normal'::character varying,
    total_spent numeric(12,2) DEFAULT 0,
    order_count integer DEFAULT 0,
    promoter_id character varying(36),
    first_room_id character varying(36),
    first_room_time timestamp without time zone,
    last_login_at timestamp without time zone,
    status character varying(20) DEFAULT 'active'::character varying,
    remark text,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    policy_id character varying(36),
    brokerage_price numeric(10,2) DEFAULT 0,
    total_brokerage numeric(10,2) DEFAULT 0,
    agent_level character varying(36),
    spread_uid character varying(36),
    spread_time timestamp without time zone,
    spread_count integer DEFAULT 0,
    promoter_time timestamp without time zone,
    frozen_brokerage numeric(10,2) DEFAULT 0,
    withdraw_brokerage numeric(10,2) DEFAULT 0,
    is_promoter integer DEFAULT 0,
    wx_openid character varying(100),
    wx_mp_openid character varying(100),
    wx_unionid character varying(100),
    wx_session_key character varying(200),
    register_source character varying(50),
    deleted_at timestamp without time zone,
    balance numeric(10,2) DEFAULT 0,
    invite_code character varying(20)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.members OWNER TO live_user;

--
-- Name: operators; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.operators (
    id character varying(36) NOT NULL,
    username character varying(50) NOT NULL,
    password character varying(255) NOT NULL,
    name character varying(100),
    phone character varying(20),
    email character varying(100),
    avatar character varying(500),
    role character varying(20) DEFAULT 'admin'::character varying,
    status character varying(20) DEFAULT 'active'::character varying,
    last_login_at timestamp without time zone,
    last_login_ip character varying(50),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    role_id character varying(36),
    permissions text[],
    tenant_id character varying(36)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.operators OWNER TO live_user;

--
-- Name: order_items; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.order_items (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    product_name character varying(255),
    product_img character varying(500),
    sku_spec character varying(255),
    price numeric(10,2) NOT NULL,
    quantity integer NOT NULL,
    is_virtual boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    total_amount numeric(10,2) DEFAULT 0
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.order_items OWNER TO live_user;

--
-- Name: order_shipment_items; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.order_shipment_items (
    id character varying(36) NOT NULL,
    shipment_id character varying(36) NOT NULL,
    order_item_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.order_shipment_items OWNER TO live_user;

--
-- Name: order_shipments; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.order_shipments (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    express_company character varying(100),
    express_no character varying(100),
    shipped_at timestamp without time zone DEFAULT now(),
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.order_shipments OWNER TO live_user;

--
-- Name: order_status_logs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.order_status_logs (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    from_status character varying(20),
    to_status character varying(20) NOT NULL,
    operator character varying(100),
    remark text,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.order_status_logs OWNER TO live_user;

--
-- Name: orders; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.orders (
    id character varying(36) NOT NULL,
    order_no character varying(50) NOT NULL,
    member_id character varying(36) NOT NULL,
    total_amount numeric(10,2) NOT NULL,
    paid_amount numeric(10,2) DEFAULT 0,
    freight_amount numeric(10,2) DEFAULT 0,
    discount_amount numeric(10,2) DEFAULT 0,
    status character varying(20) DEFAULT 'pending'::character varying,
    pay_method character varying(50),
    pay_transaction_id character varying(100),
    paid_at timestamp without time zone,
    shipped_at timestamp without time zone,
    completed_at timestamp without time zone,
    express_company character varying(100),
    express_no character varying(100),
    receiver_name character varying(50),
    receiver_phone character varying(20),
    receiver_address text,
    remark text,
    seller_remark text,
    source character varying(20) DEFAULT 'shop'::character varying,
    promoter_id character varying(36),
    room_id character varying(36),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    spread_uid character varying(36),
    pay_amount numeric(10,2) DEFAULT 0,
    spread_two_uid character varying(36),
    one_brokerage numeric(10,2) DEFAULT 0,
    two_brokerage numeric(10,2) DEFAULT 0,
    commission_amount numeric(10,2) DEFAULT 0,
    is_commission boolean DEFAULT false,
    is_deleted boolean DEFAULT false,
    deleted_at timestamp without time zone
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.orders OWNER TO live_user;

--
-- Name: payment_records; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.payment_records (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    order_no character varying(50) NOT NULL,
    amount numeric(10,2) NOT NULL,
    original_amount numeric(10,2),
    actual_amount numeric(10,2),
    random_cents integer DEFAULT 0,
    merchant_account_id character varying(36),
    payment_method character varying(20) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    transaction_id character varying(100),
    open_id character varying(100),
    prepay_id character varying(100),
    error_msg text,
    paid_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.payment_records OWNER TO live_user;

--
-- Name: playbacks; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.playbacks (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    title character varying(255) NOT NULL,
    cover character varying(500),
    description text,
    video_url character varying(1000),
    duration integer DEFAULT 0,
    file_size bigint DEFAULT 0,
    status character varying(20) DEFAULT 'processing'::character varying,
    visibility character varying(20) DEFAULT 'public'::character varying,
    view_count integer DEFAULT 0,
    live_start_at timestamp without time zone,
    live_end_at timestamp without time zone,
    error_message text,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.playbacks OWNER TO live_user;

--
-- Name: product_commission_policy; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.product_commission_policy (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tenant_id uuid NOT NULL,
    product_id uuid NOT NULL,
    enabled boolean DEFAULT false,
    first_rate numeric(5,2) DEFAULT 0,
    second_rate numeric(5,2) DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT product_commission_policy_first_rate_check CHECK (((first_rate >= (0)::numeric) AND (first_rate <= (100)::numeric))),
    CONSTRAINT product_commission_policy_second_rate_check CHECK (((second_rate >= (0)::numeric) AND (second_rate <= (100)::numeric)))
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_commission_policy OWNER TO live_user;

--
-- Name: product_labels; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.product_labels (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    color character varying(20),
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_labels OWNER TO live_user;

--
-- Name: product_reviews; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews (
    id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    order_id character varying(36),
    order_item_id character varying(36),
    member_id character varying(36) NOT NULL,
    member_nickname character varying(100),
    member_avatar character varying(500),
    rating integer DEFAULT 5 NOT NULL,
    content text,
    images jsonb DEFAULT '[]'::jsonb,
    spec_text character varying(200),
    is_anonymous boolean DEFAULT false,
    reply_content text,
    reply_at timestamp without time zone,
    status character varying(20) DEFAULT 'approved'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_reviews OWNER TO live_user;

--
-- Name: product_skus; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.product_skus (
    id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_code character varying(100),
    spec_values jsonb,
    price numeric(10,2) NOT NULL,
    stock integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_skus OWNER TO live_user;

--
-- Name: products; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.products (
    id character varying(36) NOT NULL,
    name character varying(255) NOT NULL,
    description text,
    main_image character varying(500),
    images jsonb,
    video character varying(500),
    price numeric(10,2) NOT NULL,
    original_price numeric(10,2),
    stock integer DEFAULT 0,
    sales integer DEFAULT 0,
    virtual_sales integer DEFAULT 0,
    status character varying(20) DEFAULT 'draft'::character varying,
    category_id character varying(36),
    brand_id character varying(36),
    is_virtual boolean DEFAULT false,
    virtual_fields jsonb,
    limit_buy integer DEFAULT 0,
    min_buy integer DEFAULT 1,
    sort integer DEFAULT 0,
    is_hot boolean DEFAULT false,
    is_new boolean DEFAULT false,
    is_best boolean DEFAULT false,
    is_recommend boolean DEFAULT false,
    show_stock boolean DEFAULT true,
    freight_tpl_id character varying(36),
    labels jsonb,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    commission_rate numeric(5,2) DEFAULT 0,
    is_commission boolean DEFAULT false,
    freight_type character varying(20) DEFAULT 'template'::character varying,
    unified_freight numeric(10,2) DEFAULT 0
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.products OWNER TO live_user;

--
-- Name: promoter_levels; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.promoter_levels (
    id character varying(36) NOT NULL,
    name character varying(50) NOT NULL,
    commission_rate numeric(5,2) DEFAULT 10,
    level2_rate numeric(5,2) DEFAULT 5,
    sort_order integer DEFAULT 1,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.promoter_levels OWNER TO live_user;

--
-- Name: promoters; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.promoters (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    name character varying(100),
    phone character varying(20),
    level character varying(20) DEFAULT 'normal'::character varying,
    parent_id character varying(36),
    total_commission numeric(12,2) DEFAULT 0,
    withdrawn_commission numeric(12,2) DEFAULT 0,
    status character varying(20) DEFAULT 'active'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    invite_code character varying(50),
    level_id character varying(36),
    total_sales numeric(12,2) DEFAULT 0,
    withdrawn_amount numeric(12,2) DEFAULT 0,
    pending_amount numeric(12,2) DEFAULT 0,
    customer_count integer DEFAULT 0,
    sub_promoter_count integer DEFAULT 0
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.promoters OWNER TO live_user;

--
-- Name: red_packet_claims; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.red_packet_claims (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    red_packet_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    claimed_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.red_packet_claims OWNER TO live_user;

--
-- Name: red_packets; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.red_packets (
    id character varying(36) DEFAULT (gen_random_uuid())::character varying NOT NULL,
    name character varying(100) DEFAULT ''::character varying NOT NULL,
    type character varying(20) DEFAULT 'random'::character varying NOT NULL,
    total_amount numeric(10,2) DEFAULT 0 NOT NULL,
    total_count integer DEFAULT 0 NOT NULL,
    claimed_count integer DEFAULT 0,
    claimed_amount numeric(10,2) DEFAULT 0,
    min_amount numeric(10,2) DEFAULT 0.01,
    max_amount numeric(10,2),
    start_time timestamp without time zone,
    end_time timestamp without time zone,
    status character varying(20) DEFAULT 'active'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    remain_amount numeric(10,2) DEFAULT 0,
    cashout_type character varying(20) DEFAULT 'balance'::character varying,
    total_num integer DEFAULT 0,
    receive_num integer DEFAULT 0,
    receive_amount numeric(10,2) DEFAULT 0,
    remain_num integer DEFAULT 0,
    room_id character varying(36),
    scheduled_at timestamp without time zone,
    sent_at timestamp without time zone,
    countdown integer DEFAULT 10
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.red_packets OWNER TO live_user;

--
-- Name: refund_items; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.refund_items (
    id character varying(36) NOT NULL,
    refund_id character varying(36) NOT NULL,
    order_item_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    product_name character varying(255),
    sku_spec character varying(255),
    price numeric(10,2) NOT NULL,
    quantity integer NOT NULL,
    refund_amount numeric(10,2) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.refund_items OWNER TO live_user;

--
-- Name: refund_records; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.refund_records (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    payment_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    reason text,
    status character varying(20) DEFAULT 'pending'::character varying,
    refund_id character varying(100),
    error_msg text,
    operator character varying(100),
    refunded_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.refund_records OWNER TO live_user;

--
-- Name: refunds; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.refunds (
    id character varying(36) NOT NULL,
    refund_no character varying(50) NOT NULL,
    order_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    type character varying(20) DEFAULT 'refund_only'::character varying NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    amount numeric(10,2) NOT NULL,
    reason text NOT NULL,
    description text,
    images jsonb,
    reviewed_by character varying(100),
    reviewed_at timestamp without time zone,
    reject_reason text,
    return_address text,
    return_express_no character varying(100),
    return_received_at timestamp without time zone,
    refund_transaction_id character varying(100),
    refunded_at timestamp without time zone,
    commission_rolled_back boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.refunds OWNER TO live_user;

--
-- Name: reviews; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.reviews (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    order_item_id character varying(36),
    product_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    rating integer DEFAULT 5 NOT NULL,
    content text,
    images text[],
    is_anonymous boolean DEFAULT false,
    reply text,
    replied_at timestamp without time zone,
    status character varying(20) DEFAULT 'pending'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.reviews OWNER TO live_user;

--
-- Name: robots; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.robots (
    id character varying(36) NOT NULL,
    nickname character varying(100) NOT NULL,
    avatar character varying(500),
    gender integer DEFAULT 1,
    content jsonb,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.robots OWNER TO live_user;

--
-- Name: roles; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.roles (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    description text,
    permissions text[],
    is_system boolean DEFAULT false,
    status character varying(20) DEFAULT 'active'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    tenant_id character varying(36)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.roles OWNER TO live_user;

--
-- Name: room_anchors; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_anchors (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    anchor_id character varying(36) NOT NULL,
    is_online boolean DEFAULT false,
    joined_at timestamp without time zone DEFAULT now(),
    left_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_anchors OWNER TO live_user;

--
-- Name: room_comments; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_comments (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    member_id character varying(100) NOT NULL,
    nickname character varying(100),
    avatar character varying(500),
    content text NOT NULL,
    status character varying(20) DEFAULT 'normal'::character varying,
    is_pinned boolean DEFAULT false,
    is_official boolean DEFAULT false,
    parent_id character varying(36),
    reply_to character varying(36),
    reply_to_name character varying(100),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_comments OWNER TO live_user;

--
-- Name: room_live_push_data; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_live_push_data (
    id integer NOT NULL,
    room_id character varying(36) NOT NULL,
    group_id character varying(50) NOT NULL,
    start_time bigint,
    end_time bigint,
    duration integer DEFAULT 0,
    peak_viewers integer DEFAULT 0,
    total_viewers integer DEFAULT 0,
    traffic_used bigint DEFAULT 0,
    is_synced smallint DEFAULT 0,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    aliyun_traffic_bytes bigint DEFAULT 0,
    aliyun_bandwidth_peak bigint DEFAULT 0,
    sync_status smallint DEFAULT 0,
    synced_at timestamp without time zone,
    sync_error text,
    estimated_traffic_bytes bigint DEFAULT 0,
    actual_traffic_bytes bigint DEFAULT 0,
    avg_bitrate_kbps integer DEFAULT 0,
    width integer DEFAULT 0,
    height integer DEFAULT 0,
    actual_sync_status integer DEFAULT 0,
    actual_synced_at timestamp without time zone,
    billing_status integer DEFAULT 0,
    billed_at timestamp without time zone,
    billed_traffic_bytes bigint DEFAULT 0
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_live_push_data OWNER TO live_user;

--
-- Name: COLUMN room_live_push_data.estimated_traffic_bytes; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.estimated_traffic_bytes IS '预估流量(字节) - 基于码率×时长计算';


--
-- Name: COLUMN room_live_push_data.actual_traffic_bytes; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.actual_traffic_bytes IS '实际流量(字节) - 从阿里云日志/账单获取';


--
-- Name: COLUMN room_live_push_data.avg_bitrate_kbps; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.avg_bitrate_kbps IS '平均码率(Kbps)';


--
-- Name: COLUMN room_live_push_data.width; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.width IS '视频宽度';


--
-- Name: COLUMN room_live_push_data.height; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.height IS '视频高度';


--
-- Name: COLUMN room_live_push_data.actual_sync_status; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.actual_sync_status IS '实际流量同步状态:0=未同步,1=同步中,2=已同步,3=同步失败';


--
-- Name: COLUMN room_live_push_data.actual_synced_at; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.actual_synced_at IS '实际流量同步时间';


--
-- Name: COLUMN room_live_push_data.billing_status; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.billing_status IS '扣费状态:0=未扣费,1=已扣费(预估),2=已扣费(实际)';


--
-- Name: COLUMN room_live_push_data.billed_at; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.billed_at IS '扣费时间';


--
-- Name: COLUMN room_live_push_data.billed_traffic_bytes; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.billed_traffic_bytes IS '已扣费流量(字节)';


--
-- Name: room_live_push_data_id_seq; Type: SEQUENCE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE SEQUENCE TENANT_SCHEMA_PLACEHOLDER.room_live_push_data_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.room_live_push_data_id_seq OWNER TO live_user;

--
-- Name: room_live_push_data_id_seq; Type: SEQUENCE OWNED BY; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.room_live_push_data_id_seq OWNED BY TENANT_SCHEMA_PLACEHOLDER.room_live_push_data.id;


--
-- Name: room_products; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_products (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sort integer DEFAULT 0,
    is_online boolean DEFAULT true,
    is_explaining boolean DEFAULT false,
    sales_count integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    in_cart boolean DEFAULT false
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_products OWNER TO live_user;

--
-- Name: room_robots; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_robots (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    robot_id character varying(36) NOT NULL,
    content jsonb,
    auto_send boolean DEFAULT false,
    send_interval integer DEFAULT 30,
    created_at timestamp without time zone DEFAULT now(),
    is_active boolean DEFAULT false,
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_robots OWNER TO live_user;

--
-- Name: room_statistics; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_statistics (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    online_count integer DEFAULT 0,
    peak_online integer DEFAULT 0,
    total_views integer DEFAULT 0,
    like_count integer DEFAULT 0,
    share_count integer DEFAULT 0,
    danmaku_count integer DEFAULT 0,
    sales_amount numeric(12,2) DEFAULT 0,
    order_count integer DEFAULT 0,
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_statistics OWNER TO live_user;

--
-- Name: room_traffic_detail; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail (
    id integer NOT NULL,
    room_id integer NOT NULL,
    group_id character varying(50) NOT NULL,
    stream_name character varying(100) NOT NULL,
    time_point timestamp without time zone NOT NULL,
    traffic_bytes bigint DEFAULT 0,
    bandwidth_bps bigint DEFAULT 0,
    source character varying(20) DEFAULT 'aliyun'::character varying,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail OWNER TO live_user;

--
-- Name: room_traffic_detail_id_seq; Type: SEQUENCE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE SEQUENCE TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail_id_seq OWNER TO live_user;

--
-- Name: room_traffic_detail_id_seq; Type: SEQUENCE OWNED BY; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail_id_seq OWNED BY TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail.id;


--
-- Name: room_user_statuses; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_user_statuses (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    member_id character varying(100) NOT NULL,
    nickname character varying(100),
    avatar character varying(500),
    status character varying(20) DEFAULT 'normal'::character varying NOT NULL,
    reason text,
    expire_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_user_statuses OWNER TO live_user;

--
-- Name: room_users; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.room_users (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    is_online boolean DEFAULT true,
    province character varying(50),
    city character varying(50),
    device_type character varying(20),
    joined_at timestamp without time zone DEFAULT now(),
    left_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.room_users OWNER TO live_user;

--
-- Name: seckill_activities; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.seckill_activities (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    start_time timestamp without time zone NOT NULL,
    end_time timestamp without time zone NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    sort_order integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.seckill_activities OWNER TO live_user;

--
-- Name: seckill_orders; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.seckill_orders (
    id character varying(36) NOT NULL,
    activity_id character varying(36) NOT NULL,
    seckill_product_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    quantity integer NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.seckill_orders OWNER TO live_user;

--
-- Name: seckill_products; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.seckill_products (
    id character varying(36) NOT NULL,
    activity_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    seckill_price numeric(10,2) NOT NULL,
    original_price numeric(10,2) NOT NULL,
    stock integer NOT NULL,
    sold integer DEFAULT 0,
    limit_per_user integer DEFAULT 1,
    sort_order integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.seckill_products OWNER TO live_user;

--
-- Name: sensitive_words; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.sensitive_words (
    id character varying(36) NOT NULL,
    word character varying(100) NOT NULL,
    is_global boolean DEFAULT false,
    room_id character varying(36),
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.sensitive_words OWNER TO live_user;

--
-- Name: share_records; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.share_records (
    id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    share_type character varying(20) DEFAULT 'product'::character varying NOT NULL,
    target_id character varying(36) NOT NULL,
    share_channel character varying(20) DEFAULT 'friend'::character varying NOT NULL,
    click_count integer DEFAULT 0,
    order_count integer DEFAULT 0,
    order_amount numeric(12,2) DEFAULT 0,
    commission_amount numeric(10,2) DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.share_records OWNER TO live_user;

--
-- Name: shop_configs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.shop_configs (
    id character varying(36) DEFAULT 'default'::character varying NOT NULL,
    shop_name character varying(200) DEFAULT '我的店铺'::character varying,
    shop_logo character varying(500),
    shop_description text,
    contact_phone character varying(20),
    contact_email character varying(100),
    contact_address text,
    business_hours character varying(100),
    payment_wechat_enabled boolean DEFAULT false,
    payment_alipay_enabled boolean DEFAULT false,
    order_auto_cancel_minutes integer DEFAULT 30,
    order_auto_receive_days integer DEFAULT 15,
    order_auto_complete_days integer DEFAULT 7,
    refund_auto_agree_days integer DEFAULT 7,
    refund_return_address text,
    refund_return_phone character varying(20),
    refund_return_name character varying(100),
    shipping_free_amount numeric(10,2) DEFAULT 0,
    shipping_default_template_id character varying(36),
    settings jsonb DEFAULT '{}'::jsonb,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    shop_slogan character varying(200) DEFAULT '精选好物 品质购物'::character varying,
    shop_notices jsonb DEFAULT '["欢迎光临本店"]'::jsonb,
    wechat_app_id character varying(100),
    wechat_app_secret character varying(200),
    mini_app_id character varying(100),
    mini_app_secret character varying(200),
    share_title character varying(200),
    share_desc character varying(500),
    share_image character varying(500),
    service_qr_code character varying(500),
    jwt_operator_secret character varying(256),
    jwt_user_secret character varying(256),
    jwt_operator_expire_hours integer DEFAULT 168,
    jwt_user_expire_hours integer DEFAULT 168
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.shop_configs OWNER TO live_user;

--
-- Name: COLUMN shop_configs.jwt_operator_secret; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.shop_configs.jwt_operator_secret IS '租户运营端JWT密钥';


--
-- Name: COLUMN shop_configs.jwt_user_secret; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.shop_configs.jwt_user_secret IS '租户用户端JWT密钥';


--
-- Name: COLUMN shop_configs.jwt_operator_expire_hours; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.shop_configs.jwt_operator_expire_hours IS '运营端JWT过期时间(小时)';


--
-- Name: COLUMN shop_configs.jwt_user_expire_hours; Type: COMMENT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COMMENT ON COLUMN TENANT_SCHEMA_PLACEHOLDER.shop_configs.jwt_user_expire_hours IS '用户端JWT过期时间(小时)';


--
-- Name: shop_diy_configs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs (
    id integer NOT NULL,
    tenant_id character varying(64) DEFAULT 'default'::character varying NOT NULL,
    config_type character varying(50) NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs OWNER TO live_user;

--
-- Name: shop_diy_configs_id_seq; Type: SEQUENCE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE SEQUENCE TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs_id_seq OWNER TO live_user;

--
-- Name: shop_diy_configs_id_seq; Type: SEQUENCE OWNED BY; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs_id_seq OWNED BY TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs.id;


--
-- Name: site_traffic_log; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.site_traffic_log (
    id integer NOT NULL,
    type character varying(20) NOT NULL,
    traffic bigint NOT NULL,
    before_traffic bigint NOT NULL,
    after_traffic bigint NOT NULL,
    memo text,
    remark text,
    room_id integer,
    group_id character varying(50),
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.site_traffic_log OWNER TO live_user;

--
-- Name: site_traffic_log_id_seq; Type: SEQUENCE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE SEQUENCE TENANT_SCHEMA_PLACEHOLDER.site_traffic_log_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.site_traffic_log_id_seq OWNER TO live_user;

--
-- Name: site_traffic_log_id_seq; Type: SEQUENCE OWNED BY; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.site_traffic_log_id_seq OWNED BY TENANT_SCHEMA_PLACEHOLDER.site_traffic_log.id;


--
-- Name: spec_templates; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.spec_templates (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    spec_values jsonb NOT NULL,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.spec_templates OWNER TO live_user;

--
-- Name: spread_rebind_logs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.spread_rebind_logs (
    id character varying(36) NOT NULL,
    operation_type character varying(32) NOT NULL,
    operator_id character varying(36) NOT NULL,
    operator_name character varying(64),
    target_ids text[],
    old_value character varying(64),
    new_value character varying(64),
    affected_count integer DEFAULT 0,
    remark text,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.spread_rebind_logs OWNER TO live_user;

--
-- Name: stock_locks; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.stock_locks (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    quantity integer NOT NULL,
    status character varying(20) DEFAULT 'locked'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    expire_at timestamp without time zone NOT NULL
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.stock_locks OWNER TO live_user;

--
-- Name: system_configs; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.system_configs (
    key character varying(100) NOT NULL,
    value text NOT NULL,
    description character varying(255),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.system_configs OWNER TO live_user;

--
-- Name: tenant_traffic; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.tenant_traffic (
    id integer NOT NULL,
    total_traffic bigint DEFAULT 0,
    used_traffic bigint DEFAULT 0,
    remaining_traffic bigint DEFAULT 0,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.tenant_traffic OWNER TO live_user;

--
-- Name: tenant_traffic_id_seq; Type: SEQUENCE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE SEQUENCE TENANT_SCHEMA_PLACEHOLDER.tenant_traffic_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.tenant_traffic_id_seq OWNER TO live_user;

--
-- Name: tenant_traffic_id_seq; Type: SEQUENCE OWNED BY; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER SEQUENCE TENANT_SCHEMA_PLACEHOLDER.tenant_traffic_id_seq OWNED BY TENANT_SCHEMA_PLACEHOLDER.tenant_traffic.id;


--
-- Name: user_addresses; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_addresses (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    name character varying(50) NOT NULL,
    phone character varying(20) NOT NULL,
    province character varying(50),
    city character varying(50),
    district character varying(50),
    detail character varying(500),
    is_default boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_addresses OWNER TO live_user;

--
-- Name: user_brokerages; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_brokerages (
    id character varying(36) NOT NULL,
    uid character varying(36) NOT NULL,
    link_id character varying(36),
    order_uid character varying(36),
    order_price numeric(10,2) DEFAULT 0,
    type character varying(20) DEFAULT 'order'::character varying,
    title character varying(200),
    number numeric(10,2) DEFAULT 0 NOT NULL,
    balance numeric(10,2) DEFAULT 0,
    mark text,
    status integer DEFAULT 1,
    frozen_time integer DEFAULT 0,
    pm integer DEFAULT 1,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_brokerages OWNER TO live_user;

--
-- Name: user_collections; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_collections (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_collections OWNER TO live_user;

--
-- Name: user_coupons; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_coupons (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    coupon_id character varying(36) NOT NULL,
    status character varying(20) DEFAULT 'unused'::character varying,
    used_at timestamp without time zone,
    order_id character varying(36),
    expire_time timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    used_order_id character varying(36)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_coupons OWNER TO live_user;

--
-- Name: user_extracts; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_extracts (
    id character varying(36) NOT NULL,
    uid character varying(36) NOT NULL,
    real_name character varying(100),
    extract_type character varying(20) DEFAULT 'weixin'::character varying,
    bank_code character varying(50),
    bank_name character varying(100),
    bank_address text,
    alipay_code character varying(100),
    wechat character varying(100),
    qrcode_url character varying(500),
    extract_price numeric(10,2) DEFAULT 0 NOT NULL,
    balance numeric(10,2) DEFAULT 0,
    mark text,
    status integer DEFAULT 0,
    fail_msg text,
    fail_time timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_extracts OWNER TO live_user;

--
-- Name: user_groups; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_groups (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    description character varying(500),
    type character varying(20) DEFAULT 'static'::character varying NOT NULL,
    conditions jsonb,
    member_count bigint DEFAULT 0,
    is_enabled boolean DEFAULT true,
    last_sync_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_groups OWNER TO live_user;

--
-- Name: user_red_packets; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_red_packets (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    red_packet_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    status character varying(20) DEFAULT 'received'::character varying,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_red_packets OWNER TO live_user;

--
-- Name: user_tags; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.user_tags (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    color character varying(20),
    description character varying(500),
    user_count bigint DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.user_tags OWNER TO live_user;

--
-- Name: watch_reward_records; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.watch_reward_records (
    id character varying(36) NOT NULL,
    reward_id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    watch_duration integer DEFAULT 0,
    amount numeric(10,2) DEFAULT 0,
    status character varying(20) DEFAULT 'pending'::character varying,
    joined_at timestamp without time zone NOT NULL,
    eligible_at timestamp without time zone,
    claimed_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.watch_reward_records OWNER TO live_user;

--
-- Name: watch_rewards; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.watch_rewards (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    name character varying(255) NOT NULL,
    type character varying(20) DEFAULT 'cash'::character varying NOT NULL,
    status character varying(20) DEFAULT 'draft'::character varying,
    start_time timestamp without time zone NOT NULL,
    end_time timestamp without time zone NOT NULL,
    watch_duration integer DEFAULT 60 NOT NULL,
    auto_claim boolean DEFAULT false,
    auto_claim_delay integer DEFAULT 0,
    total_budget numeric(12,2) DEFAULT 0 NOT NULL,
    used_budget numeric(12,2) DEFAULT 0,
    max_participants integer DEFAULT 0,
    participants integer DEFAULT 0,
    level_rewards jsonb NOT NULL,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    coupon_id character varying(36)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.watch_rewards OWNER TO live_user;

--
-- Name: wechat_pay_config; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.wechat_pay_config (
    id character varying(36) DEFAULT (gen_random_uuid())::text NOT NULL,
    app_id character varying(100) DEFAULT ''::character varying,
    mch_id character varying(100) DEFAULT ''::character varying,
    api_key character varying(100) DEFAULT ''::character varying,
    api_key_v3 character varying(100) DEFAULT ''::character varying,
    serial_no character varying(100) DEFAULT ''::character varying,
    private_key text DEFAULT ''::text,
    certificate text DEFAULT ''::text,
    notify_url character varying(500) DEFAULT ''::character varying,
    enabled boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.wechat_pay_config OWNER TO live_user;

--
-- Name: withdraws; Type: TABLE; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE TABLE TENANT_SCHEMA_PLACEHOLDER.withdraws (
    id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    promoter_name character varying(100),
    promoter_phone character varying(20),
    promoter_avatar character varying(500),
    amount numeric(10,2) NOT NULL,
    balance numeric(10,2) DEFAULT 0,
    status character varying(20) DEFAULT 'pending'::character varying,
    remark text,
    reject_reason text,
    payment_proof character varying(500),
    reviewed_by character varying(36),
    reviewed_at timestamp without time zone,
    paid_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.withdraws OWNER TO live_user;

--
-- Name: room_live_push_data id; Type: DEFAULT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_live_push_data ALTER COLUMN id SET DEFAULT nextval('TENANT_SCHEMA_PLACEHOLDER.room_live_push_data_id_seq'::regclass);


--
-- Name: room_traffic_detail id; Type: DEFAULT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail ALTER COLUMN id SET DEFAULT nextval('TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail_id_seq'::regclass);


--
-- Name: shop_diy_configs id; Type: DEFAULT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs ALTER COLUMN id SET DEFAULT nextval('TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs_id_seq'::regclass);


--
-- Name: site_traffic_log id; Type: DEFAULT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.site_traffic_log ALTER COLUMN id SET DEFAULT nextval('TENANT_SCHEMA_PLACEHOLDER.site_traffic_log_id_seq'::regclass);


--
-- Name: tenant_traffic id; Type: DEFAULT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.tenant_traffic ALTER COLUMN id SET DEFAULT nextval('TENANT_SCHEMA_PLACEHOLDER.tenant_traffic_id_seq'::regclass);


--
-- Data for Name: agent_level_tasks; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.agent_level_tasks (id, level_id, name, type, number, description, status, is_del, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: agent_levels; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.agent_levels (id, name, grade, icon, image, one_brokerage, two_brokerage, status, is_del, created_at, updated_at, upgrade_type, upgrade_sales, upgrade_orders, upgrade_sub_count) FROM stdin;
level_default	普通分销员	0	\N	\N	0.00	0.00	1	1	2025-12-30 17:15:08.477941	2025-12-30 18:00:36.731478	manual	0.00	0	0
level_silver	银牌分销员	1			1.00	0.50	1	1	2025-12-30 17:15:08.477941	2025-12-30 20:21:42.851509	manual	0.00	0	0
e2a85a75-7291-4b5e-96f7-a0f74db6e0f2	总监	1			2.00	3.00	0	1	2025-12-30 17:16:36.326342	2025-12-30 21:41:21.367837	manual	400.00	0	0
level_gold	金牌分销员	2	\N	\N	10.00	10.00	1	1	2025-12-30 17:15:08.477941	2025-12-30 21:41:23.167601	manual	0.00	0	0
913dfd69-5b88-40e2-ac26-02ddd147766c	总监	0			10.00	5.00	1	1	2026-01-04 16:01:35.000702	2026-01-04 16:11:48.446351	manual	0.00	0	0
002a17fc-de84-45b0-bd53-7a46b808f434	推广员	0			10.00	5.00	1	1	2026-01-04 16:02:01.540587	2026-01-04 16:11:51.312242	manual	0.00	0	0
\.


--
-- Data for Name: alipay_config; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.alipay_config (id, app_id, private_key, public_key, alipay_public_key, notify_url, return_url, sign_type, enabled, created_at, updated_at) FROM stdin;
default							RSA2	f	2026-01-01 14:58:43.740333	2026-01-01 14:58:43.740333
\.


--
-- Data for Name: anchors; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.anchors (id, name, avatar, phone, description, status, live_count, total_sales, total_viewers, created_at, updated_at) FROM stdin;
098fc79c-8f45-4625-ac07-aaca51b56c8d	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png			active	0	0.00	0	2025-12-27 04:49:27.317526	2025-12-28 02:00:37.084604
\.


--
-- Data for Name: auto_tag_rules; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules (id, name, tag_id, conditions, is_enabled, last_run_at, affected_count, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: brands; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.brands (id, name, logo, sort, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: categories; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.categories (id, name, icon, sort, created_at, updated_at) FROM stdin;
111f1165-b147-4aa7-a67e-7f1c194b70d8	服饰鞋包	👗	1	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
0773e174-8684-48c1-9f83-5dc163048474	美妆护肤	💄	2	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
de7c4f82-0b67-4f23-a25d-060469a11701	食品生鲜	🍎	3	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
e12f3326-4c82-4667-8683-3406d7940b51	数码家电	📱	4	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
b6eb34eb-2a1b-4746-90b0-ad21042e4af5	家居日用	🏠	5	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
bd4710d7-9f89-4569-b1dd-86c5ce9889ee	母婴用品	👶	6	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
f9367161-f1f5-4564-b67b-5bb878f37dba	运动户外	⚽	7	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
909af87d-e89b-4259-a18e-867b5a4b8995	珠宝配饰	💎	8	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
039e19d4-9ac6-4528-a43a-8d3c45bf9745	女装	👚	9	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
ba053357-6b6b-41b2-91aa-125f8704ca5d	男装	👔	10	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
1e41e7f9-170e-4323-abd0-1f398e191b67	内衣	👙	11	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
5fdde988-128c-4085-b539-230fe88b2108	女鞋	👠	12	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
1fa65131-a337-402a-b7fd-4f8361b9ad61	男鞋	👞	13	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
91399bf6-2cda-43f7-9b17-8f2c1adc54dd	箱包	👜	14	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
484dc6c7-571b-410b-a845-ad5cabd4b0c7	童装	🧒	15	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
68c0f80d-043e-480e-9571-716490484a0e	面部护肤	🧴	16	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
1df4a2d1-5d56-4278-9fed-904b2de3e25d	彩妆	💋	17	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
081147ae-e431-441d-a031-4ad662924711	香水	🌸	18	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
303aa9d7-16c3-4ec5-8be6-01cec29ce7eb	零食糖果	🍬	19	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
d8aa067b-36f8-4d64-bf13-db5d4726cd19	饮料冲调	🥤	20	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
ffdae0f8-dc90-4224-b91e-e398ad9d7e4f	水果	🍇	21	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
b708ac75-cfa5-4ac9-9dda-271102ef3131	蔬菜	🥬	22	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
d3cadac1-f072-45fd-abaa-3b40f6a0ea8f	肉禽蛋	🥩	23	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
e5e9d9de-60e1-4627-9dab-52ae220389b7	海鲜水产	🦐	24	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
9b03714a-672b-4b6a-836c-230860ffe976	手机	📱	25	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
0c178bd2-9252-4838-b6c6-3457c64189aa	电脑	💻	26	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
ddc4fc27-cb7f-443c-ad95-3af44ddc8dc1	平板	📲	27	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
426c9f9f-3b3d-4adc-9822-668421820bf7	耳机音箱	🎧	28	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
56a0c46a-4bc4-4d30-b356-ddc2bd729484	家纺	🛏️	29	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
713a70be-d3a0-46a3-a894-71fb770609d4	厨具	🍳	30	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
90e14ea4-605e-4144-85b4-a42912109282	清洁用品	🧹	31	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
106ec749-e9ce-43ee-be57-c4431647ea67	奶粉	🍼	32	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
0e60f00e-4aab-496e-9e7d-344a01a51d3b	纸尿裤	👶	33	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
794ff077-64eb-409f-9c09-81904c6a3add	玩具	🧸	34	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
4201f563-3061-48dc-8fdb-70cd9492dee4	运动服饰	🏃	35	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
2afc7248-f3f5-431a-ba0a-3e7e0ebc050c	运动鞋	👟	36	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
e1f1730f-f8ba-4859-9e67-68ee76ab465c	健身器材	🏋️	37	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
e4fd4414-c3f1-472e-af4c-2bf2cd2eceff	项链	📿	38	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
56af2173-a239-447c-b9f7-e3a42f9f82c0	手表	⌚	39	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
6b96222f-108c-4269-8785-e4b7f0f48a28	眼镜	👓	40	2025-12-27 06:29:18.266786	2025-12-27 06:29:18.266786
e7ac61d8-880c-4577-b435-5c9c362ce8c9	默认分类	🛒	0	2025-12-27 05:34:05.825685	2026-01-05 02:14:06.351904
\.


--
-- Data for Name: collections; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.collections (id, member_id, product_id, created_at) FROM stdin;
\.


--
-- Data for Name: coupons; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.coupons (id, name, type, value, min_amount, total_count, used_count, per_limit, start_time, end_time, status, created_at, updated_at, min_price, receive_count, is_permanent, use_start_time, use_end_time, coupon_type, sort, total, remain, scope, scope_ids, description, receive_type, use_count, amount) FROM stdin;
\.


--
-- Data for Name: distribution_settings; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.distribution_settings (id, is_enabled, auto_become_promoter, become_promoter_condition, become_promoter_amount, commission_type, level1_rate, level2_rate, settlement_days, extract_min_price, extract_max_price, extract_fee_rate, extract_methods, created_at, updated_at) FROM stdin;
default	t	f	apply	0.00	percent	10.00	5.00	7	10.00	5000.00	0.00	["wechat"]	2025-12-26 03:37:32.036298	2025-12-26 03:37:32.036298
\.


--
-- Data for Name: diy_pages; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.diy_pages (id, name, type, config, is_published, is_home, created_at, updated_at) FROM stdin;
17e727b9-1cce-4a55-b05a-7e99bb91bff3	77	custom	{"page": {"title": "77", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": []}	t	f	2026-01-05 04:41:08.5586+08	2026-01-05 04:46:21.48357+08
afbde55b-08c5-4fdd-bd07-5ec36363308b	66		{"page": {"title": "66", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767563294395_56j560eni", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767563295354_14ivaa10r", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767563297842_msesbuqzd", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767563300890_ppycps7o1", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767563304370_8117ivsel", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "list", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	f	2026-01-05 05:48:11.693832+08	2026-01-05 05:48:46.213035+08
cf310d10-c07f-40b8-8b5e-1b9b3fe1f0b2	5555		{"page": {"title": "5555", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767564988265_ct20penfi", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767564989633_ycovpnl62", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767564990321_tamshicks", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767564992049_z3svb3olo", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767564993889_q92wke2br", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	f	2026-01-05 06:16:27.918774+08	2026-01-05 06:16:49.979546+08
1d53246d-90d6-4e29-bf89-5b4e1fa3157b	000		{"page": {"title": "000", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767567224896_mwsrg6l43", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767567225672_jbfscnn6y", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767567226384_r0x3j08xx", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767567227767_dps17a9nb", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767567239127_bn91z0ewz", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	f	2026-01-05 06:53:43.945774+08	2026-01-05 07:26:57.720897+08
d3c84479-0a4a-4a36-8183-22b12d5e31a6	555511		{"page": {"title": "555511", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767675645410_buhgw29nt", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767675647042_gn7x0q4x6", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767675649793_re5aus1kn", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767675653258_9tadst6n9", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767675655162_s2ktub33k", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "list", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	t	2026-01-06 13:00:44.393097+08	2026-01-06 13:01:15.517157+08
b78e899d-c2ee-4366-b728-a4e512c235cf	77		{"page": {"title": "77", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767560373436_piqvmc6wa", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767560374564_r0e241f5d", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767560375124_8e6j62s70", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767560379468_7zgaj36m1", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767560380974_bq6ylekmf", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}, {"id": "comp_1767563348658_0guh9rv7g", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	f	2026-01-05 04:59:30.862321+08	2026-01-05 05:49:28.571867+08
1b650a83-45fc-463a-a406-ab9676148aa3	777		{"page": {"title": "777", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767565025489_nf78z1gzx", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767565026841_z9c31p15q", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767565027505_lsgd0j0op", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767565029505_3v2ye9vk6", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767565033681_4dzonwxm0", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}, {"id": "comp_1767607817613_358im6wxu", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	f	2026-01-05 06:17:03.232683+08	2026-01-05 18:10:37.268546+08
aead7d9d-4c61-4a40-bc63-315e15868eca	666		{"page": {"title": "666", "backgroundColor": "#f5f5f5", "backgroundImage": ""}, "components": [{"id": "comp_1767564953073_hni3glcaj", "name": "搜索框", "type": "search", "props": {"iconColor": "#999999", "marginTop": 0, "textAlign": "left", "textColor": "#999999", "marginLeft": 0, "marginRight": 0, "placeholder": "搜索商品", "borderRadius": 20, "marginBottom": 0, "backgroundColor": "#f5f5f5", "backgroundImage": ""}}, {"id": "comp_1767564953993_vx236xqz8", "name": "轮播图", "type": "banner", "props": {"height": 200, "images": [], "autoplay": true, "interval": 3000, "marginTop": 0, "marginLeft": 0, "marginRight": 0, "borderRadius": 0, "marginBottom": 0, "indicatorType": "dot", "indicatorColor": "#ffffff", "backgroundColor": "", "backgroundImage": "", "indicatorPosition": "center", "indicatorActiveColor": "#e93323"}}, {"id": "comp_1767564954689_x2pjdsv4m", "name": "公告", "type": "notice", "props": {"speed": 50, "notices": [{"link": {"type": "none", "title": "", "value": ""}, "text": "欢迎光临本店"}], "showIcon": true, "iconColor": "#de8c17", "marginTop": 0, "textColor": "#de8c17", "marginLeft": 0, "marginRight": 0, "marginBottom": 0, "backgroundColor": "#fffbe8", "backgroundImage": ""}}, {"id": "comp_1767564958457_s29tn8bpd", "name": "商品列表", "type": "productList", "props": {"limit": 10, "title": "热门商品", "layout": "two", "source": "manual", "showCart": true, "cardStyle": "shadow", "marginTop": 0, "showPrice": true, "showSales": true, "showTitle": true, "categoryId": 0, "marginLeft": 0, "priceColor": "#e93323", "productIds": [], "buttonColor": "#e93323", "marginRight": 0, "borderRadius": 8, "marginBottom": 0, "backgroundColor": "", "backgroundImage": "", "showOriginalPrice": false}}, {"id": "comp_1767564962249_a16pn2gdt", "name": "直播入口", "type": "liveEntry", "props": {"limit": 4, "title": "直播间", "layout": "card", "source": "live", "marginTop": 0, "showTitle": true, "marginLeft": 0, "showStatus": true, "themeColor": "#e93323", "marginRight": 0, "showViewers": true, "marginBottom": 0, "floatPosition": "right-bottom", "backgroundColor": "", "backgroundImage": ""}}]}	t	f	2026-01-05 06:15:51.958288+08	2026-01-05 06:16:12.900897+08
\.


--
-- Data for Name: express_companies; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.express_companies (id, name, code, logo, is_enabled, is_default, sort, created_at, updated_at) FROM stdin;
e332e95d-70f5-4c79-85d6-2056ade52c5c	顺丰速运	SF		t	t	1	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
5218a897-20cf-4c3a-a096-1f4d488b7946	中通快递	ZTO		t	f	2	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
e1089096-f354-4b81-b398-f63a200d5c5e	圆通速递	YTO		t	f	3	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
76046467-14bc-4b49-b7b8-1c54416061a9	韵达快递	YD		t	f	4	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
5bd6efce-d70c-4b50-9661-b04c32b6fbf0	申通快递	STO		t	f	5	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
b167f114-bbf5-433e-b325-3ae5d21aa54c	极兔速递	JTSD		t	f	6	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
a7d4b936-218e-442c-a364-3dc674b2c7d7	邮政快递包裹	YZPY		t	f	7	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
eef1ad47-9b0e-4a8f-ab31-b1f5f735f3d6	EMS	EMS		t	f	8	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
c52eade5-77ee-48a5-839c-df48e250b247	京东快递	JD		t	f	9	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
7ed0c7d9-a66b-410b-9152-3b9756ab729f	德邦快递	DBL		t	f	10	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
d27a11cc-463f-42d2-a7ff-546a15d3a4a4	百世快递	HTKY		t	f	11	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
cd6551e2-b69e-4a6a-8039-c42285072f12	天天快递	HHTT		t	f	12	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
06a4def8-05a9-4781-99c4-2d80d5ed7317	宅急送	ZJS		t	f	13	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
3c408570-379d-4279-958b-40231f2d48af	丰网速运	FWX		t	f	14	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
8226c112-c64b-4f4e-8527-2c1adbb3e3a3	菜鸟速递	CNSD		t	f	15	2026-01-04 06:44:14.381185	2026-01-04 06:44:14.381185
\.


--
-- Data for Name: feature_switch_configs; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.feature_switch_configs (id, config, created_at, updated_at) FROM stdin;
default	{"enable_live": true, "review_mode": true, "enable_coupon": true, "enable_bargain": false, "enable_lottery": false, "enable_seckill": false, "enable_feedback": true, "enable_integral": false, "enable_newcomer": false, "enable_promotion": false, "enable_red_packet": true, "enable_combination": false, "enable_distribution": true, "enable_customer_service": false}	2025-12-29 07:22:57.757895+08	2026-01-08 21:56:01.193964+08
\.


--
-- Data for Name: freight_free_rules; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.freight_free_rules (id, template_id, regions, free_type, free_value, created_at) FROM stdin;
29c3e6bc-418c-4eb2-a958-37f77159a37d	8da4fb8b-a733-4c39-beaa-37fdf475d57e	["全国"]	amount	99.00	2026-01-04 06:47:01.948238
\.


--
-- Data for Name: freight_regions; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.freight_regions (id, template_id, regions, first_unit, first_price, continue_unit, continue_price, created_at) FROM stdin;
be31b02b-d89a-4dc1-b49e-a6ed69b4181f	8da4fb8b-a733-4c39-beaa-37fdf475d57e	["全国"]	1.00	0.00	1.00	0.00	2026-01-04 06:47:01.944017
\.


--
-- Data for Name: freight_templates; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.freight_templates (id, name, charge_type, is_default, sort, no_delivery, created_at, updated_at) FROM stdin;
8da4fb8b-a733-4c39-beaa-37fdf475d57e	测试	piece	f	0	["山东省"]	2026-01-04 06:47:01.940044	2026-01-04 06:47:01.940044
\.


--
-- Data for Name: group_activities; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.group_activities (id, group_id, activity_id, start_time, end_time, description, status, created_at) FROM stdin;
\.


--
-- Data for Name: groupon_activities; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.groupon_activities (id, name, product_id, sku_id, groupon_price, original_price, group_size, time_limit, stock, sold, limit_per_user, start_time, end_time, status, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: huifu_pay_config; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.huifu_pay_config (id, sys_id, product_id, huifu_id, private_key, public_key, notify_url, sub_appid, enabled, created_at, updated_at) FROM stdin;
d1a2536f-a088-4a59-b087-0b1bb0258f8a	6666000186813834	PAYUN	6666000187372784	MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQCl6sdio1Hg20fNlI4+23Zi1AR6yNdO6K3PJL61FkBWtJtGIH6h0t8tWfzP+IsK1ItNqx8AIpnjbIsT+/G/xXU1TnMkAKOTT7kPmBXfMO9od7gNijKnHL2XvvHE+ZiiAMDSzHHXGt7abPeqeep5v6BW20M8VNnQvxqZzR6nNywgsGoZ3RxUNaolDc07d5Pm3OMqWZ25b9TJ8ucC7ro8vri4ScIEryjFGa4RFEZCh1h6jwcSfTiOR31tzPYEk/S6yhbNGvwpoyYRfWgNb/LqDHFdbph/iKiJhhWWUpRt/VnPvdcHYTOZIqatAiXEhOeriGTB5qxxtAjn//Vjlv+b49jLAgMBAAECggEAf7Om5wqhWJouN9MhcMvl4Mci84ZmAbwhGxBDIIoR1yqHYIBeNxtg3z0l0sSP8DQLTCprX+VB4MOIgEcomNvYDMFm6cz8GcQAwjnii7jUa+nJZdJ6jhkW7BbxaxRZIEfIIfdtn4x0/lVkgnf3uuF8/Z0hsOv2Ai80wDAaacWTV0xzMvBUVsopz9LfhZZxzpnro7/IfOYwCo+l2pmx+KAtnA+wfMd+uejo/D+++hoSP2sZ76uEMiXe5DA5YkLvd8jzIEj21fcbihngvqMBUGe1UCi0dvAX3M3ztgqcHj2okoZpjdoutme5bcx0EHxS6VkbFoDM5jXCY2gAHp7VpjKXYQKBgQDdIZvewFQ2wH+luRomjt2wU187oejgsWJEu0unqgd7gdRIHjFMLlgXW8e4nqGRiTDel6XfkwSguOQIbk5UZgVe0MC7qXq2laH0kvflabQHzgn3LBC0OInT3wHpddUU7hIo0uYrJxorUPWd0kARu13r7HkCulhjFkfIqSKYtTOVYwKBgQDAFFfRgx65kmPz7FgXVc5IgIqRCykj0ZiJ8shz/mjOiG+geBEibP/1I/QeLk0lTWdTvIQoGXfSK58tqcd4ThEvq+aqRZnwNq0KLUcEW+P64dqSu1VeSnB8HurUUTeH7FLLTfLvbqQGha+bIsE4XfN+9NBGn8klVMcbsWqGPWvfeQKBgQDdDAOsH8YPFU6EcwxZDuc8o5rHGYqZUbhRzIhMCgOAyr9ReBz/cjRM5Uo4mxoXSXS4jg8Z9vThVPFeHCXg6DrmFPcUoM4yRlGnEmMLySZVxvjfRAVOolXknUBkB44BZhpxBKFg8a2PL1bXdJznHM0+URyGRZClPFh1ld0nmbr+0QKBgEsP6B21Gu20OqFZLDe6TYnhycTS0rnvr6fBG/rQYg7MHKteIHwOkpwu97hPqdA5BncfxZmSElQsveDvZ0cpYuf5SoQh/P11sHu4o/cdHeOuHWeYE81sU7b9shFUx9mzTcurY5OT7j+qQKzkkRPBC2YCr93ZlZakIcc9tv5MxHopAoGAdtPb7/lBUEtWwPoY4GYFRk/nUvchbIfRWjW0t+fuaNZeYDPtvSm6/wFZLPr75/B7auiPDIsjJAbmZQnIDgVXKL3HipqVwtBcLVdS9VM1nMS/TwajVpnpmW/XAUS7ypC3U301hZ4vjXFS2nOVD21F+AkFs74NC8SlsIHyQ1WqlWg=	MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqrFKqagPffFDBrZZ5G3HRR3WfTGwm7/JdrkC8JukV1WKLL+MF+TrWQvigTuYW+KVK1ukKXfktCiOBIKy/am4k4SpmcEStPLFniNufV8xSPSho5BwH2dsOrFnBDDqWkGVjVp+BsBu8iF1MyuFpTt+kDuQe7qaE7IAVlT7YeCsup0cJMacDvQqeJjDrxUulf/N11Ez3lNHN9bk/PSxDg86vnUWeVKyfZaGQb80KRB6aGfQFKTW4G2USz9VCsMhcXEXPgLtsYLu43fR/fBM9WBfMQVXNW2W4JvDOaqOR/TKeATsbMZsZzBn101wIVjTTpfmy4kyNX3tOfwgXacQOGPISwIDAQAB	https://h5.hezechenxiu.cn/api/v1/payment/huifu/notify	wxdf483ef8b08a46d9	t	2026-01-08 05:20:29.947347	2026-01-08 06:07:33.358956
\.


--
-- Data for Name: live_room_schemes; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.live_room_schemes (id, room_id, scheme, short_code, short_link, expire_time, created_at) FROM stdin;
\.


--
-- Data for Name: live_rooms; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.live_rooms (id, name, cover, background, icon, description, type, display_mode, view_mode, password, status, scheduled_at, started_at, ended_at, view_count, like_count, sales_amount, order_count, enable_playback, is_visible, features, marquee, sign_in, sensitive_words, url_scheme, short_link, created_at, updated_at, anchor_id, use_rts) FROM stdin;
70e1ef21-5b88-42f8-a748-60fc40fe3e02	资产处置瞎操心	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png				video	vertical	free		ended	2025-12-28 00:00:00	2025-12-27 23:29:24.69386	2025-12-27 23:30:27.695247	3	0	0.00	0	t	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	null	null	null			2025-12-27 23:26:55.834138	2025-12-27 23:31:56.066799	\N	f
b1733f58-82a7-4a9e-834b-a8d6ab9d40b3	原生	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png				video	vertical	free		ended	2025-12-31 06:00:00	2025-12-31 15:08:21.812522	2025-12-31 15:31:10.741672	8	0	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	null	null	null			2025-12-31 13:58:23.853578	2025-12-31 13:58:23.853578	\N	f
cd0b0954-aee3-4bca-b238-48b38f0740f9	测试直播链接	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/cover/2025/12/29/24f8932c-ad27-47bc-9d59-4ae7b30c7b1a.jpg	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/cover/2025/12/29/24f8932c-ad27-47bc-9d59-4ae7b30c7b1a.jpg	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/cover/2025/12/29/24f8932c-ad27-47bc-9d59-4ae7b30c7b1a.jpg	测试链接	video	vertical	free		ended	2025-12-29 03:00:00	2025-12-29 19:28:57.906295	2025-12-29 19:53:35.595566	1	0	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	null	null	null	weixin://dl/business/?t=c265d189c24c296a	#小程序://直播间/c265d189c24c296a	2025-12-29 10:34:21.663218	2025-12-29 10:45:59.821628	\N	f
51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	测试	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/cover/2025/12/29/24f8932c-ad27-47bc-9d59-4ae7b30c7b1a.jpg			666	video	vertical	free		ended	2025-12-31 08:00:00	2025-12-31 16:49:19.14084	2025-12-31 16:59:53.666875	25	33	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	null	null	null			2025-12-31 15:00:59.142052	2025-12-31 15:00:59.142052	\N	f
ac2f1949-a478-4561-9651-fa6080cb9821	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png				video	vertical	free		ended	2025-12-31 16:00:00	2025-12-31 23:22:18.942348	2025-12-31 23:22:22.141762	3	13	0.00	0	t	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	null	null	null			2025-12-31 23:01:28.691993	2025-12-31 23:01:28.691993	\N	f
10997453-eeb3-4837-857f-7a73d6d9bff3	赵丽颖 - 副本	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png				video	vertical	free		ended	2026-01-01 00:19:06	2026-01-01 00:20:19.79291	2026-01-01 01:14:53.136134	5	13	0.00	0	t	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	{"color": "", "speed": 0, "content": "", "position": ""}	{}	null			2026-01-01 00:19:08.619884	2026-01-01 00:19:08.619884	\N	f
39ec6140-64cd-4399-ba05-9f4c64febc5b	赵丽颖 - 副本 - 副本	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png				video	vertical	free		ended	\N	2026-01-01 01:54:51.982061	2026-01-01 02:07:55.570927	1	14	0.00	0	t	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	{"color": "", "speed": 0, "content": "", "position": ""}	{}	null			2026-01-01 01:54:09.839155	2026-01-01 01:54:09.839155	\N	f
b02c46d0-2e5d-4414-991d-f515f0e1632a	原生 - 副本	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png				video	vertical	free		ended	\N	2026-01-01 03:49:34.0003	2026-01-01 04:05:04.753001	14	66	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	{"color": "", "speed": 0, "content": "", "position": ""}	{}	null			2026-01-01 02:29:34.27135	2026-01-01 02:29:34.27135	\N	f
81159507-4348-42eb-92a6-8b2174885c4a	家家户户就回家	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png				video	vertical	free		ended	2026-01-01 07:00:00	2026-01-01 14:29:45.657056	2026-01-01 14:40:59.63191	8	20	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	null	null	null			2026-01-01 14:29:24.57625	2026-01-01 14:29:24.57625	\N	f
ad8ef659-8d34-43d3-aff4-cc9461348cde	订单单	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png				video	vertical	free		ended	2025-12-31 21:00:00	2026-01-01 13:42:02.861615	2026-01-01 13:49:35.337323	34	127	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": true, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	{"color": "rgb(230, 23, 23)", "speed": 10, "content": "太让人如一日v", "position": "top"}	null	null			2026-01-01 04:30:38.648236	2026-01-01 05:42:26.223294	\N	f
6d87a976-638b-4550-9528-c10006e91ebd	家家户户就回家 - 副本	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png				video	vertical	free		ended	\N	2026-01-08 15:45:44.605404	2026-01-08 15:54:44.153267	3	6	0.00	0	f	t	{"enable_like": true, "enable_emoji": true, "enable_share": true, "enable_video": true, "enable_coupon": true, "enable_co_host": false, "enable_marquee": false, "enable_sign_in": false, "enable_withdraw": true, "enable_anti_idle": false, "enable_my_orders": true, "enable_mini_share": true, "show_order_avatar": true, "enable_invite_card": false, "enable_coupon_entry": true, "enable_prize_record": true, "show_order_nickname": true, "show_order_quantity": true, "enable_enter_message": true, "enable_member_center": true, "enable_order_message": true, "enable_red_packet_record": true}	{"color": "", "speed": 0, "content": "", "position": ""}	{}	null			2026-01-08 15:39:46.534569	2026-01-08 15:39:46.534569	\N	f
\.


--
-- Data for Name: operators; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.operators (id, username, password, name, phone, email, avatar, role, status, last_login_at, last_login_ip, created_at, updated_at, role_id, permissions, tenant_id) FROM stdin;
cd423ff1-021f-4edb-b79a-916d797a1116	18053376318	$2a$10$pV8WqvwQZV4j/7YrbHKbKuvtW7ewx3Sm/g9ySbLABKJoXiEbY92Nu	李四	18053376318		\N	admin	active	2026-01-09 17:10:40.727139	182.34.183.15	2025-12-26 01:37:25.695433	2026-01-09 17:10:40.727139	\N	\N	\N
\.


--
-- Data for Name: playbacks; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.playbacks (id, room_id, title, cover, description, video_url, duration, file_size, status, visibility, view_count, live_start_at, live_end_at, error_message, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: product_commission_policy; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.product_commission_policy (id, tenant_id, product_id, enabled, first_rate, second_rate, created_at, updated_at) FROM stdin;
1c7149c0-4311-474f-9c8f-af23bd6cc6eb	69947e17-bf10-cf53-de12-a6082a1fe610	7a92c773-50aa-42f1-8ee9-b76a61eae507	t	11.00	5.00	2026-01-04 20:12:39.020087+08	2026-01-04 20:12:39.020087+08
d261ec0d-77ca-4700-990e-2c208d27ae3e	69947e17-bf10-cf53-de12-a6082a1fe610	8145ef73-4009-45ed-81f1-eff0b394b61c	t	6.20	3.10	2026-01-05 17:58:37.117425+08	2026-01-06 19:36:12.694804+08
ef54e90b-d02e-44fd-86c3-0418113ef076	69947e17-bf10-cf53-de12-a6082a1fe610	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0	t	6.00	1.00	2026-01-05 05:46:42.348305+08	2026-01-08 06:00:01.275476+08
\.


--
-- Data for Name: product_labels; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.product_labels (id, name, color, sort, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: product_skus; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.product_skus (id, product_id, sku_code, spec_values, price, stock, created_at) FROM stdin;
\.


--
-- Data for Name: products; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.products (id, name, description, main_image, images, video, price, original_price, stock, sales, virtual_sales, status, category_id, brand_id, is_virtual, virtual_fields, limit_buy, min_buy, sort, is_hot, is_new, is_best, is_recommend, show_stock, freight_tpl_id, labels, created_at, updated_at, commission_rate, is_commission, freight_type, unified_freight) FROM stdin;
eb0c027a-476b-4947-83c9-92181c991ebb	玻尿酸补水面膜套装	深层补水，修复肌肤，20片装	https://picsum.photos/400/400?random=4	\N	\N	89.00	168.00	997	2356	5000	online	0773e174-8684-48c1-9f83-5dc163048474	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2026-01-01 14:35:04.516415	0.00	f	template	0.00
7a92c773-50aa-42f1-8ee9-b76a61eae507	2024新款春季连衣裙(副本)	优雅气质，修身显瘦，适合各种场合穿着	https://picsum.photos/400/400?random=1	[]		299.00	599.00	500	0	0	online	111f1165-b147-4aa7-a67e-7f1c194b70d8	\N	f	[]	0	1	0	t	t	f	t	t	\N	[]	2026-01-04 20:07:30.256482	2026-01-05 08:32:17.95234	0.00	f	template	0.00
092419f2-445f-4b95-85dd-01adf595538b	大大的			[]		2.00	0.00	0	0	0	online	e7ac61d8-880c-4577-b435-5c9c362ce8c9	\N	f	[]	0	1	0	f	f	f	f	t	\N	[]	2025-12-27 04:56:34.199176	2025-12-27 06:36:36.155098	0.00	f	template	0.00
717b7b8c-cc55-4774-958c-6bbc340b4d1d	2024新款春季连衣裙	优雅气质，修身显瘦，适合各种场合穿着	https://picsum.photos/400/400?random=1	\N	\N	299.00	599.00	500	128	1000	online	111f1165-b147-4aa7-a67e-7f1c194b70d8	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
ccafbc6e-1005-419c-a518-f1b854005629	真皮女士手提包	头层牛皮，时尚百搭，大容量设计	https://picsum.photos/400/400?random=3	\N	\N	459.00	899.00	150	89	800	online	111f1165-b147-4aa7-a67e-7f1c194b70d8	\N	f	\N	0	1	0	f	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
6a8a47d6-4f14-4f7e-bfd0-c483499cc43f	持久哑光口红礼盒	6色套装，显白不拔干，持久不脱色	https://picsum.photos/400/400?random=5	\N	\N	199.00	399.00	300	567	2000	online	0773e174-8684-48c1-9f83-5dc163048474	\N	f	\N	0	1	0	t	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	男士控油洁面乳	深层清洁，控油保湿，温和不刺激	https://picsum.photos/400/400?random=6	\N	\N	59.00	99.00	800	432	1500	online	0773e174-8684-48c1-9f83-5dc163048474	\N	f	\N	0	1	0	f	t	f	f	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
5841c58e-1a2d-4bc7-95c1-3909da37cf60	男士商务休闲西装	高端面料，精致剪裁，彰显品味	https://picsum.photos/400/400?random=2	\N	\N	899.00	1599.00	200	56	500	online	bd4710d7-9f89-4569-b1dd-86c5ce9889ee	\N	f	\N	0	1	0	t	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-30 20:19:04.002676	0.00	f	template	0.00
ab9785f0-b7f9-43aa-a9a0-04eaf97027e0	测试链接(副本)		https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg	["https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/ebd12741-d28c-4dc6-9815-4c142d8db876.jpg"]		1.01	0.00	9999	0	0	online	e7ac61d8-880c-4577-b435-5c9c362ce8c9	\N	f	[]	0	1	0	t	f	f	f	t	\N	[]	2026-01-05 05:46:29.858337	2026-01-08 16:09:14.07841	0.00	f	template	0.00
651843d3-887b-42ac-b7f9-847a6ce08505	智能手表运动版	心率监测，GPS定位，50米防水	https://picsum.photos/400/400?random=11	\N	\N	899.00	1299.00	150	234	1000	online	e12f3326-4c82-4667-8683-3406d7940b51	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
ae535ba7-fd41-4e40-8ea0-5b739e5f1e8e	全棉四件套床品	60支长绒棉，亲肤透气，多色可选	https://picsum.photos/400/400?random=13	\N	\N	399.00	799.00	200	345	1200	online	b6eb34eb-2a1b-4746-90b0-ad21042e4af5	\N	f	\N	0	1	0	t	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
337f2570-798c-4954-a1e9-f6f286782dd4	不粘锅炒锅套装	麦饭石涂层，无油烟，易清洗	https://picsum.photos/400/400?random=14	\N	\N	199.00	399.00	300	678	2000	online	b6eb34eb-2a1b-4746-90b0-ad21042e4af5	\N	f	\N	0	1	0	f	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
153933bb-fc00-4c5b-b1b4-e295444ec67a	婴儿纸尿裤L码	超薄透气，12小时干爽，不红屁屁	https://picsum.photos/400/400?random=15	\N	\N	139.00	199.00	800	2345	8000	online	bd4710d7-9f89-4569-b1dd-86c5ce9889ee	\N	f	\N	0	1	0	t	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
c0952da1-b4df-4954-8286-a356378e0af3	儿童益智积木玩具	环保材质，200片装，开发智力	https://picsum.photos/400/400?random=16	\N	\N	89.00	159.00	500	567	2000	online	bd4710d7-9f89-4569-b1dd-86c5ce9889ee	\N	f	\N	0	1	0	f	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
91f25582-8444-427d-8760-835dba69453e	专业跑步鞋男款	缓震回弹，透气网面，轻量设计	https://picsum.photos/400/400?random=17	\N	\N	359.00	599.00	400	789	2500	online	f9367161-f1f5-4564-b67b-5bb878f37dba	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
9fa17477-2430-49d5-89c9-baebc81b47b8	瑜伽垫加厚防滑	NBR材质，15mm加厚，送收纳袋	https://picsum.photos/400/400?random=18	\N	\N	79.00	149.00	600	1234	4000	online	f9367161-f1f5-4564-b67b-5bb878f37dba	\N	f	\N	0	1	0	f	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
8414dcc4-cbf6-427e-ba5d-f3aafed95ae5	925银项链锁骨链	简约时尚，不过敏，送礼佳品	https://picsum.photos/400/400?random=19	\N	\N	199.00	399.00	200	456	1500	online	909af87d-e89b-4259-a18e-867b5a4b8995	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
a5a9a4f9-2f64-4306-80d0-a1b4335cf81d	无线蓝牙耳机Pro	主动降噪，超长续航，Hi-Fi音质	https://picsum.photos/400/400?random=10	\N	\N	399.00	699.00	300	892	3500	online	bd4710d7-9f89-4569-b1dd-86c5ce9889ee	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-30 20:19:04.002752	0.00	f	template	0.00
004a887c-2670-413d-9e0e-2dfcb91d78e8	时尚太阳镜偏光镜	UV400防护，轻盈舒适，多款可选	https://picsum.photos/400/400?random=20	\N	\N	159.00	299.00	300	234	800	online	909af87d-e89b-4259-a18e-867b5a4b8995	\N	f	\N	0	1	0	f	t	f	f	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
e8523bf1-b085-4717-8c06-f9ab061d1d9a	进口车厘子2斤装	智利进口，JJ级大果，新鲜直达	https://picsum.photos/400/400?random=7	\N	\N	128.00	198.00	200	789	3000	online	de7c4f82-0b67-4f23-a25d-060469a11701	\N	f	\N	0	1	0	t	t	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
c1bdbf88-5076-4304-a1eb-8a3746cf020e	坚果礼盒大礼包	6种坚果，每日坚果，健康零食	https://picsum.photos/400/400?random=8	\N	\N	168.00	298.00	500	1234	4000	online	de7c4f82-0b67-4f23-a25d-060469a11701	\N	f	\N	0	1	0	t	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
121da026-d12b-4b72-a1ef-3190e511294a	有机五常大米10斤	东北黑土地，颗粒饱满，香糯可口	https://picsum.photos/400/400?random=9	\N	\N	79.00	129.00	1000	567	2000	online	de7c4f82-0b67-4f23-a25d-060469a11701	\N	f	\N	0	1	0	f	f	f	t	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
320d30ee-ddd9-4e94-b105-656c78c88185	便携式蓝牙音箱	360°环绕音效，IPX7防水，20小时续航	https://picsum.photos/400/400?random=12	\N	\N	259.00	399.00	400	456	1500	online	e12f3326-4c82-4667-8683-3406d7940b51	\N	f	\N	0	1	0	f	t	f	f	t	\N	\N	2025-12-27 06:32:42.601351	2025-12-27 06:36:36.155098	0.00	f	template	0.00
8145ef73-4009-45ed-81f1-eff0b394b61c	测试链接(副本)(副本)	6666	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg	["https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/ebd12741-d28c-4dc6-9815-4c142d8db876.jpg"]		0.01	0.00	9995	0	0	online	e7ac61d8-880c-4577-b435-5c9c362ce8c9	\N	f	[]	0	1	0	t	f	f	f	t	\N	[]	2026-01-05 17:56:56.455864	2026-01-08 07:24:22.649219	0.00	f	unified	0.00
b7a0f7b0-6fac-4034-b91a-2517e191bed7	测试链接		https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg	["https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/ebd12741-d28c-4dc6-9815-4c142d8db876.jpg"]		99.00	0.00	9995	0	0	online	e7ac61d8-880c-4577-b435-5c9c362ce8c9	\N	f	[]	0	1	0	t	f	f	f	t	\N	[]	2025-12-29 11:04:08.172772	2026-01-08 05:22:18.329637	0.00	f	template	0.00
\.


--
-- Data for Name: promoter_levels; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.promoter_levels (id, name, commission_rate, level2_rate, sort_order, created_at, updated_at) FROM stdin;
64bac41b-32de-4496-aa0e-86fa1080724d	普通推广员	10.00	5.00	1	2026-01-07 20:41:15.075952	2026-01-07 20:41:15.075952
\.


--
-- Data for Name: promoters; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.promoters (id, member_id, name, phone, level, parent_id, total_commission, withdrawn_commission, status, created_at, updated_at, invite_code, level_id, total_sales, withdrawn_amount, pending_amount, customer_count, sub_promoter_count) FROM stdin;
f821d874-bb5f-471d-bdf7-8c6a19270822	dfe2fdbf243ba22e4f966d44340fae59	张三	18053376318	normal	\N	0.00	0.00	pending	2026-01-07 20:41:47.128114	2026-01-07 20:41:47.128114	\N	\N	0.00	0.00	0.00	0	0
\.


--
-- Data for Name: red_packets; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.red_packets (id, name, type, total_amount, total_count, claimed_count, claimed_amount, min_amount, max_amount, start_time, end_time, status, created_at, updated_at, remain_amount, cashout_type, total_num, receive_num, receive_amount, remain_num, room_id, scheduled_at, sent_at, countdown) FROM stdin;
adc18b9f-5095-40f0-a6cc-b80780615042	随即测试	random	60.00	9	0	0.00	0.01	\N	\N	\N	sent	2025-12-29 20:21:38.138173	2025-12-29 20:21:55.679171	60.00	balance	9	0	0.00	9		\N	2025-12-29 20:21:55.679171	10
eced3704-e7be-42fd-b3d4-d39007dff110	test	random	10.00	5	0	0.00	0.01	\N	\N	\N	sent	2025-12-29 20:20:52.594026	2025-12-30 16:04:00.114069	10.00	balance	5	0	0.00	5		\N	2025-12-30 16:04:00.114069	10
b8b86106-ad77-4891-b38f-8e9b21334111	随机	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2025-12-29 20:21:18.039533	2025-12-31 16:14:28.267434	100.00	balance	10	0	0.00	10		\N	2025-12-31 16:14:28.267434	10
03bfa35f-65f0-48f2-afe3-29628dbe3796	666	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2025-12-31 16:27:48.838996	2026-01-01 01:58:27.16686	100.00	balance	10	0	0.00	10		\N	2026-01-01 01:58:27.16686	10
7292ebf7-8a77-48b8-a3fe-985bf0632b18	555	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 02:31:13.042066	2026-01-01 02:34:40.419699	100.00	balance	10	0	0.00	10		\N	2026-01-01 02:34:40.419699	10
eae8cf50-a882-4eef-ab7f-6981e7ffd962	99999	fixed	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 02:31:20.659635	2026-01-01 02:34:53.697289	100.00	balance	10	0	0.00	10		\N	2026-01-01 02:34:53.697289	10
8ac88ad5-6ee2-4388-90ef-8d779413d08d	123313	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 02:44:00.692587	2026-01-01 02:45:53.643549	100.00	balance	10	0	0.00	10		\N	2026-01-01 02:45:53.643549	10
7f3f1f16-3436-4914-a6e7-4140e2647cff	3633	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 02:43:53.414993	2026-01-01 02:46:03.383622	100.00	balance	10	0	0.00	10		\N	2026-01-01 02:46:03.383622	10
5cdf2c39-4773-4d94-a512-b55e66dac086	4564	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 03:16:32.220431	2026-01-01 03:17:18.5113	100.00	balance	10	0	0.00	10		\N	2026-01-01 03:17:18.5113	10
f9249348-3ae9-496c-b7e6-45a1f6e3faed	9999	fixed	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 03:18:00.103457	2026-01-01 03:18:06.120922	100.00	balance	10	0	0.00	10		\N	2026-01-01 03:18:06.120922	10
bf709e16-04dc-4091-809b-c0a37d46f6e2	7777	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 03:19:02.010192	2026-01-01 03:19:10.417627	100.00	balance	10	0	0.00	10		\N	2026-01-01 03:19:10.417627	10
bfa6fd13-1b26-42a0-96cf-f9fffe3a47fa	988955	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 03:57:02.190284	2026-01-01 04:03:02.828364	100.00	balance	10	0	0.00	10		\N	2026-01-01 04:03:02.828364	10
ef8d9c60-90a2-4c02-9036-1300aa1f784b	8787	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 03:56:54.166734	2026-01-01 04:34:55.590987	100.00	balance	10	0	0.00	10		\N	2026-01-01 04:34:55.590987	10
e8bddaea-cb42-40ae-b83f-eb43e22a0456	多单订单	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 04:35:22.702296	2026-01-01 04:35:42.932926	100.00	balance	10	0	0.00	10		\N	2026-01-01 04:35:42.932926	10
31476ee2-7ef9-4cf3-a2f6-2fe9ddea1dad	1	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 05:11:46.651366	2026-01-01 05:11:57.727753	100.00	balance	10	0	0.00	10		\N	2026-01-01 05:11:57.727753	10
e6368778-c380-4d3a-8f52-cb2670e51284	3	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 05:30:41.557174	2026-01-01 05:30:52.464608	100.00	balance	10	0	0.00	10		\N	2026-01-01 05:30:52.464608	10
1f7253cf-54d0-4b6e-bead-a18cc08f0c93	2	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 05:30:25.34263	2026-01-01 05:31:11.830217	100.00	balance	10	0	0.00	10		\N	2026-01-01 05:31:11.830217	10
c6a60ee0-fb3b-4231-bab1-f28d6fb39b39	5	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 05:43:55.199971	2026-01-01 05:44:03.584658	100.00	balance	10	0	0.00	10		\N	2026-01-01 05:44:03.584658	10
119b921a-ebb6-4639-a2e8-04984c0d5cf7	110	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 05:53:15.095407	2026-01-01 05:53:20.432074	100.00	balance	10	0	0.00	10		\N	2026-01-01 05:53:20.432074	10
6e6ce312-4cfd-4295-83fd-3fc4532b9320	999	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 12:13:42.221923	2026-01-01 12:17:52.902267	100.00	balance	10	0	0.00	10		\N	2026-01-01 12:17:52.902267	10
c6f36927-e450-45d1-bbce-102ae0159d53	565	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 12:25:09.467926	2026-01-01 12:29:51.91415	100.00	balance	10	0	0.00	10		\N	2026-01-01 12:29:51.91415	10
9525f3a8-f2c0-4134-ac48-d2be3d857b17	654	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 13:05:01.997078	2026-01-01 13:06:46.168991	72.46	balance	10	0	0.00	8		\N	2026-01-01 13:06:29.631729	10
8001a36d-6c09-4f4a-b81d-3fe33c6a358a	231313	random	100.00	10	0	0.00	0.01	\N	\N	\N	sent	2026-01-01 14:30:51.960362	2026-01-01 14:31:12.935496	95.74	balance	10	0	0.00	9		\N	2026-01-01 14:31:00.488512	10
\.


--
-- Data for Name: robots; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.robots (id, nickname, avatar, gender, content, created_at) FROM stdin;
3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	2	["主播好帅", "非常好"]	2025-12-29 20:24:31.995814
0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	2	["我爱你"]	2026-01-01 02:00:10.639471
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.roles (id, name, description, permissions, is_system, status, created_at, updated_at, tenant_id) FROM stdin;
role-admin	超级管理员	拥有所有权限	{*}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
role-operator	运营人员	运营相关权限	{product:view,product:edit,order:view,order:edit,live:view,live:edit}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
role-customer-service	客服人员	客服相关权限	{order:view,refund:view,refund:edit,member:view}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
role-finance	财务人员	财务相关权限	{finance:view,finance:edit,withdraw:view,withdraw:edit}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
\.


--
-- Data for Name: room_anchors; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.room_anchors (id, room_id, anchor_id, is_online, joined_at, left_at, created_at) FROM stdin;
\.


--
-- Data for Name: room_products; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.room_products (id, room_id, product_id, sort, is_online, is_explaining, sales_count, created_at, in_cart) FROM stdin;
a6a22f70-94d1-4558-81d2-540cba706e8a	31085cb2-a6e5-4b35-b8da-376fc726e272	320d30ee-ddd9-4e94-b105-656c78c88185	1	t	f	0	2025-12-27 06:37:14.730096	f
d8e9d7ef-ab59-4e50-bd57-0a8d498eb5a1	31085cb2-a6e5-4b35-b8da-376fc726e272	717b7b8c-cc55-4774-958c-6bbc340b4d1d	2	t	f	0	2025-12-27 06:37:14.748312	f
7852153a-3a4f-4738-9cea-d44b3913d8df	31085cb2-a6e5-4b35-b8da-376fc726e272	5841c58e-1a2d-4bc7-95c1-3909da37cf60	3	t	f	0	2025-12-27 06:37:14.759081	f
7f95d853-5f9e-4de9-873a-b65fec691e5b	31085cb2-a6e5-4b35-b8da-376fc726e272	ccafbc6e-1005-419c-a518-f1b854005629	4	t	f	0	2025-12-27 06:37:14.76987	f
8a6e7c58-8e91-4d49-ac25-dbebdc971618	31085cb2-a6e5-4b35-b8da-376fc726e272	eb0c027a-476b-4947-83c9-92181c991ebb	5	t	f	0	2025-12-27 06:37:14.780612	f
66734c15-4908-4f17-9fab-60b9ce713747	31085cb2-a6e5-4b35-b8da-376fc726e272	6a8a47d6-4f14-4f7e-bfd0-c483499cc43f	6	t	f	0	2025-12-27 06:37:14.791373	f
efc4ac57-5976-4e2e-bb5e-048cdb15dd5b	31085cb2-a6e5-4b35-b8da-376fc726e272	4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	7	t	f	0	2025-12-27 06:37:14.802007	f
984f232d-1a19-4ba0-ada0-12300fb8dba6	31085cb2-a6e5-4b35-b8da-376fc726e272	a5a9a4f9-2f64-4306-80d0-a1b4335cf81d	8	t	f	0	2025-12-27 06:37:14.812535	f
4ba1719c-7428-4bda-bec3-1a1fa44d936b	31085cb2-a6e5-4b35-b8da-376fc726e272	651843d3-887b-42ac-b7f9-847a6ce08505	9	t	f	0	2025-12-27 06:37:14.823028	f
72acab71-9479-4c10-9da3-b8f25c4dda18	31085cb2-a6e5-4b35-b8da-376fc726e272	ae535ba7-fd41-4e40-8ea0-5b739e5f1e8e	10	t	f	0	2025-12-27 06:37:14.833535	f
b050585d-1a68-44f7-aa42-684146c85cdf	31085cb2-a6e5-4b35-b8da-376fc726e272	337f2570-798c-4954-a1e9-f6f286782dd4	11	t	f	0	2025-12-27 06:37:14.844087	f
158c974d-e18a-479a-905a-b273ec9edb41	31085cb2-a6e5-4b35-b8da-376fc726e272	153933bb-fc00-4c5b-b1b4-e295444ec67a	12	t	f	0	2025-12-27 06:37:14.854848	f
ccae9c00-1cdf-4578-a553-c25f5c3a3465	31085cb2-a6e5-4b35-b8da-376fc726e272	c0952da1-b4df-4954-8286-a356378e0af3	13	t	f	0	2025-12-27 06:37:14.865469	f
46f2831e-8579-4746-8287-79c60dab6f39	31085cb2-a6e5-4b35-b8da-376fc726e272	91f25582-8444-427d-8760-835dba69453e	14	t	f	0	2025-12-27 06:37:14.876103	f
371002b7-54b0-4e4f-8639-8e59bce21613	31085cb2-a6e5-4b35-b8da-376fc726e272	9fa17477-2430-49d5-89c9-baebc81b47b8	15	t	f	0	2025-12-27 06:37:14.886684	f
102087aa-d773-415f-8675-069a4d8691c9	31085cb2-a6e5-4b35-b8da-376fc726e272	8414dcc4-cbf6-427e-ba5d-f3aafed95ae5	16	t	f	0	2025-12-27 06:37:14.897283	f
a49ab76f-16bc-4efe-9e92-8cf99512a945	31085cb2-a6e5-4b35-b8da-376fc726e272	004a887c-2670-413d-9e0e-2dfcb91d78e8	17	t	f	0	2025-12-27 06:37:14.907832	f
6c3e0a32-5b69-4770-8f1a-b8bb69b6dc54	31085cb2-a6e5-4b35-b8da-376fc726e272	e8523bf1-b085-4717-8c06-f9ab061d1d9a	18	t	f	0	2025-12-27 06:37:14.918379	f
53f40a88-7c8f-4540-a61f-ea39955ecca5	31085cb2-a6e5-4b35-b8da-376fc726e272	c1bdbf88-5076-4304-a1eb-8a3746cf020e	19	t	f	0	2025-12-27 06:37:14.928873	f
0dc94671-d963-4f04-b3fc-757cd751e024	31085cb2-a6e5-4b35-b8da-376fc726e272	121da026-d12b-4b72-a1ef-3190e511294a	20	t	f	0	2025-12-27 06:37:14.939363	f
e0ed66a9-96b4-4422-9122-5664c6997a5a	10997453-eeb3-4837-857f-7a73d6d9bff3	4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	5	t	f	0	2026-01-01 01:00:12.085938	f
0b7db4a4-1cca-4ac4-bb47-b89f27e7f158	cd0b0954-aee3-4bca-b238-48b38f0740f9	b7a0f7b0-6fac-4034-b91a-2517e191bed7	3	t	f	0	2025-12-29 11:11:44.354322	f
189185d2-dce9-459a-8e2b-9001b3053abe	b02c46d0-2e5d-4414-991d-f515f0e1632a	153933bb-fc00-4c5b-b1b4-e295444ec67a	3	t	f	0	2026-01-01 02:45:17.628632	f
141c1bcf-2bfa-4b87-aa24-4d7eebf40090	39ec6140-64cd-4399-ba05-9f4c64febc5b	b7a0f7b0-6fac-4034-b91a-2517e191bed7	4	t	f	0	2026-01-01 01:57:39.658055	f
251f46ee-849c-4f2c-9c23-8b93d637e0f0	cd0b0954-aee3-4bca-b238-48b38f0740f9	4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	2	t	f	0	2025-12-29 10:43:23.94368	f
9eab8094-2b7a-4ac8-bbcf-a03a4e0ec8f9	582d742d-f2ab-460d-95e1-13a296475437	651843d3-887b-42ac-b7f9-847a6ce08505	8	t	f	0	2025-12-29 20:22:19.608434	f
bb158ba6-11b8-4594-b345-54c6c5ddf474	582d742d-f2ab-460d-95e1-13a296475437	ccafbc6e-1005-419c-a518-f1b854005629	1	t	f	0	2025-12-29 20:22:19.552985	f
d240a6e4-4910-457f-8ddc-869a580daacf	582d742d-f2ab-460d-95e1-13a296475437	5841c58e-1a2d-4bc7-95c1-3909da37cf60	2	t	f	0	2025-12-29 20:22:19.541812	f
cb2b502e-2962-4048-b0f3-45bc094f7a44	582d742d-f2ab-460d-95e1-13a296475437	717b7b8c-cc55-4774-958c-6bbc340b4d1d	3	t	f	0	2025-12-29 20:22:19.530639	f
b8537e3a-c994-4a0c-8a46-9249306f2726	582d742d-f2ab-460d-95e1-13a296475437	eb0c027a-476b-4947-83c9-92181c991ebb	4	t	f	0	2025-12-29 20:22:19.564129	f
cdd330e7-ca8d-4eec-bb7d-7ae8c4cb2d6c	582d742d-f2ab-460d-95e1-13a296475437	6a8a47d6-4f14-4f7e-bfd0-c483499cc43f	5	t	f	0	2025-12-29 20:22:19.575254	f
64d1ca13-0133-4582-a3ac-5581a37f4283	582d742d-f2ab-460d-95e1-13a296475437	4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	6	t	f	0	2025-12-29 20:22:19.586647	f
3f313ff6-4e8f-4766-ae7c-31163d7c7d6d	582d742d-f2ab-460d-95e1-13a296475437	a5a9a4f9-2f64-4306-80d0-a1b4335cf81d	7	t	f	0	2025-12-29 20:22:19.597533	f
fca66595-e412-4020-8e1f-a4a227a6dc60	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	9fa17477-2430-49d5-89c9-baebc81b47b8	13	t	f	0	2025-12-31 15:42:38.606336	f
6a2e15db-cfe1-4660-9917-b1571ff56da0	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	8414dcc4-cbf6-427e-ba5d-f3aafed95ae5	14	t	f	0	2025-12-31 15:42:38.616789	f
7c078289-2e6d-4d88-ae72-8afc85b055f7	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	a5a9a4f9-2f64-4306-80d0-a1b4335cf81d	15	t	f	0	2025-12-31 15:42:38.62725	f
48ad64d6-4d24-4748-853c-c814d9c7f678	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	004a887c-2670-413d-9e0e-2dfcb91d78e8	16	t	f	0	2025-12-31 15:42:38.63772	f
988f16ea-1236-4605-b108-5a380def40da	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	e8523bf1-b085-4717-8c06-f9ab061d1d9a	17	t	f	0	2025-12-31 15:42:38.648276	f
1707de57-7cdd-4587-bdb0-3a145686557b	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	c1bdbf88-5076-4304-a1eb-8a3746cf020e	18	t	f	0	2025-12-31 15:42:38.658711	f
989a961c-2eb4-47e1-81a4-165017ee9567	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	121da026-d12b-4b72-a1ef-3190e511294a	19	t	f	0	2025-12-31 15:42:38.669182	f
ca1ed5a4-5194-4231-8db0-5715b9901ffe	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	320d30ee-ddd9-4e94-b105-656c78c88185	20	t	f	0	2025-12-31 15:42:38.679677	f
6fc94d46-1d79-47f7-9a52-82dabb2a109f	824f54cd-df88-4c00-8f84-32bdd3757c57	ccafbc6e-1005-419c-a518-f1b854005629	3	t	f	0	2025-12-31 20:37:06.887856	f
b3a5dcab-061b-4bd6-8c45-d3c9fdc70eb9	824f54cd-df88-4c00-8f84-32bdd3757c57	eb0c027a-476b-4947-83c9-92181c991ebb	4	t	f	0	2025-12-31 20:37:06.898778	f
8e6766d7-d552-4659-bc9c-911ed3ff8b06	824f54cd-df88-4c00-8f84-32bdd3757c57	6a8a47d6-4f14-4f7e-bfd0-c483499cc43f	5	t	f	0	2025-12-31 20:37:06.91004	f
e9634ef7-3250-4914-80cb-c9cf8da017d7	582d742d-f2ab-460d-95e1-13a296475437	ae535ba7-fd41-4e40-8ea0-5b739e5f1e8e	9	t	f	0	2025-12-29 20:22:19.619307	f
5e05f9ee-7634-4f5b-9fff-2c27e7e2af47	582d742d-f2ab-460d-95e1-13a296475437	337f2570-798c-4954-a1e9-f6f286782dd4	10	t	f	0	2025-12-29 20:22:19.630315	f
c17678b5-b635-4543-bd53-4015e2f315e7	582d742d-f2ab-460d-95e1-13a296475437	c0952da1-b4df-4954-8286-a356378e0af3	11	t	f	0	2025-12-29 20:22:19.641181	f
ffe78888-2388-489c-9b00-ba2ffce9969b	582d742d-f2ab-460d-95e1-13a296475437	91f25582-8444-427d-8760-835dba69453e	12	t	f	0	2025-12-29 20:22:19.65205	f
b705e534-9afa-4f1b-b933-8bf177dd8f3f	582d742d-f2ab-460d-95e1-13a296475437	9fa17477-2430-49d5-89c9-baebc81b47b8	13	t	f	0	2025-12-29 20:22:19.662938	f
95ec3487-9a8b-4251-8a4f-c203ee19e073	582d742d-f2ab-460d-95e1-13a296475437	8414dcc4-cbf6-427e-ba5d-f3aafed95ae5	14	t	f	0	2025-12-29 20:22:19.673833	f
a55cf22e-280c-45b6-8f4e-3666f600b197	582d742d-f2ab-460d-95e1-13a296475437	004a887c-2670-413d-9e0e-2dfcb91d78e8	15	t	f	0	2025-12-29 20:22:19.684729	f
d6131682-9f1e-4c54-8353-e1c9e70b3344	582d742d-f2ab-460d-95e1-13a296475437	e8523bf1-b085-4717-8c06-f9ab061d1d9a	16	t	f	0	2025-12-29 20:22:19.695581	f
11c1c536-5ad1-4ed2-b338-d7508dd5344d	582d742d-f2ab-460d-95e1-13a296475437	c1bdbf88-5076-4304-a1eb-8a3746cf020e	17	t	f	0	2025-12-29 20:22:19.706427	f
ef391c97-b317-4dc4-9378-478457ca99c7	582d742d-f2ab-460d-95e1-13a296475437	121da026-d12b-4b72-a1ef-3190e511294a	18	t	f	0	2025-12-29 20:22:19.717427	f
36c255f9-9097-4234-8127-4e8555a68250	582d742d-f2ab-460d-95e1-13a296475437	320d30ee-ddd9-4e94-b105-656c78c88185	19	t	f	0	2025-12-29 20:22:19.728507	f
3e873fad-c03f-4e05-8a0a-749df5dd85c3	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	ccafbc6e-1005-419c-a518-f1b854005629	3	t	f	0	2025-12-31 15:42:38.50047	f
2755baa8-f545-451c-acd0-70ef5529ebdb	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	eb0c027a-476b-4947-83c9-92181c991ebb	4	t	f	0	2025-12-31 15:42:38.511204	f
f51e5d4e-e0d4-47b6-b9ba-ecf68365ee60	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	6a8a47d6-4f14-4f7e-bfd0-c483499cc43f	5	t	f	0	2025-12-31 15:42:38.522073	f
1235cd5e-2b98-4d6e-9358-699de3ca8271	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	6	t	f	0	2025-12-31 15:42:38.532882	f
1d937ac8-6eac-476b-8cea-ac57257485f9	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	5841c58e-1a2d-4bc7-95c1-3909da37cf60	7	t	f	0	2025-12-31 15:42:38.543508	f
56d9ceec-45c0-493c-8ecc-dd08e2db537b	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	651843d3-887b-42ac-b7f9-847a6ce08505	8	t	f	0	2025-12-31 15:42:38.553991	f
ba3f4489-91ed-4345-9e53-e902471c8c24	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	ae535ba7-fd41-4e40-8ea0-5b739e5f1e8e	9	t	f	0	2025-12-31 15:42:38.564426	f
a11fc563-2936-4f94-9fbb-2cbd26db9193	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	337f2570-798c-4954-a1e9-f6f286782dd4	10	t	f	0	2025-12-31 15:42:38.574915	f
8e7da174-61c1-4f9a-841f-7df7d959f846	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	153933bb-fc00-4c5b-b1b4-e295444ec67a	11	t	f	0	2025-12-31 15:42:38.585417	f
732e577c-87f5-43ad-8d16-61fe3d328eb2	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	91f25582-8444-427d-8760-835dba69453e	12	t	f	0	2025-12-31 15:42:38.595901	f
fd4bb6b1-4e1e-4988-b170-608cdbf91d5d	824f54cd-df88-4c00-8f84-32bdd3757c57	4ac2b0fb-03d6-4308-b6ac-2180e7979f8e	6	t	f	0	2025-12-31 20:37:06.920655	f
e28541ae-1bb5-420d-a538-5a4e1860b68f	824f54cd-df88-4c00-8f84-32bdd3757c57	5841c58e-1a2d-4bc7-95c1-3909da37cf60	7	t	f	0	2025-12-31 20:37:06.931197	f
43d345ba-a055-454f-8172-5fcb0e847aea	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	717b7b8c-cc55-4774-958c-6bbc340b4d1d	2	t	f	0	2025-12-31 15:42:38.489626	f
0519ff09-34bb-4191-8fcd-e23da40d79b9	824f54cd-df88-4c00-8f84-32bdd3757c57	651843d3-887b-42ac-b7f9-847a6ce08505	8	t	f	0	2025-12-31 20:37:06.941618	f
f0ea414f-d25a-4040-8ea4-edb94910b1ea	824f54cd-df88-4c00-8f84-32bdd3757c57	337f2570-798c-4954-a1e9-f6f286782dd4	10	t	f	0	2025-12-31 20:37:06.962176	f
5ce526cd-126c-4cf2-85a4-7a8511ff2c11	824f54cd-df88-4c00-8f84-32bdd3757c57	153933bb-fc00-4c5b-b1b4-e295444ec67a	11	t	f	0	2025-12-31 20:37:06.972467	f
3db6795d-349a-4279-b69b-44e2c8bcde2f	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	b7a0f7b0-6fac-4034-b91a-2517e191bed7	1	t	f	0	2025-12-31 15:42:38.47147	f
48a3df4a-a569-4119-bbb2-fe1fff7dd800	824f54cd-df88-4c00-8f84-32bdd3757c57	9fa17477-2430-49d5-89c9-baebc81b47b8	13	t	f	0	2025-12-31 20:37:06.993124	f
2a78097b-1de5-49af-b33b-b6e534ef49e1	824f54cd-df88-4c00-8f84-32bdd3757c57	8414dcc4-cbf6-427e-ba5d-f3aafed95ae5	14	t	f	0	2025-12-31 20:37:07.003417	f
1c2ee886-d2f5-4643-80be-70f235ecd2ca	824f54cd-df88-4c00-8f84-32bdd3757c57	a5a9a4f9-2f64-4306-80d0-a1b4335cf81d	15	t	f	0	2025-12-31 20:37:07.013682	f
6ff34b26-c7bf-48ea-bc65-1895e3fd50f5	824f54cd-df88-4c00-8f84-32bdd3757c57	004a887c-2670-413d-9e0e-2dfcb91d78e8	16	t	f	0	2025-12-31 20:37:07.02396	f
50966094-5e20-4e6b-8e10-295ccd9862e8	824f54cd-df88-4c00-8f84-32bdd3757c57	e8523bf1-b085-4717-8c06-f9ab061d1d9a	17	t	f	0	2025-12-31 20:37:07.034284	f
a9d2eae7-b9e8-458b-8653-b7fdcbdbe614	824f54cd-df88-4c00-8f84-32bdd3757c57	c1bdbf88-5076-4304-a1eb-8a3746cf020e	18	t	f	0	2025-12-31 20:37:07.044605	f
147ae981-45b9-461b-8d5a-c51d543a6a6e	10997453-eeb3-4837-857f-7a73d6d9bff3	eb0c027a-476b-4947-83c9-92181c991ebb	6	t	f	0	2026-01-01 01:00:40.911372	f
4aafb61e-9c5e-4bb3-8c89-d9377909e012	824f54cd-df88-4c00-8f84-32bdd3757c57	ae535ba7-fd41-4e40-8ea0-5b739e5f1e8e	9	t	f	0	2025-12-31 20:37:06.951947	f
12818d7b-59e2-49dc-8b88-9a59d573cf0f	824f54cd-df88-4c00-8f84-32bdd3757c57	91f25582-8444-427d-8760-835dba69453e	12	t	f	0	2025-12-31 20:37:06.982829	f
476dc30a-4d3c-41f4-bb34-570118f3171e	824f54cd-df88-4c00-8f84-32bdd3757c57	121da026-d12b-4b72-a1ef-3190e511294a	19	t	f	0	2025-12-31 20:37:07.054853	f
65859162-2b2d-400d-819d-b2321258d5ac	824f54cd-df88-4c00-8f84-32bdd3757c57	320d30ee-ddd9-4e94-b105-656c78c88185	20	t	f	0	2025-12-31 20:37:07.065436	f
309cd741-92a4-4bb9-9d46-def79c29b072	824f54cd-df88-4c00-8f84-32bdd3757c57	717b7b8c-cc55-4774-958c-6bbc340b4d1d	2	t	f	0	2025-12-31 20:37:06.877235	f
b3ecc473-a27b-4936-bea7-6221d1874aa1	10997453-eeb3-4837-857f-7a73d6d9bff3	ccafbc6e-1005-419c-a518-f1b854005629	3	t	f	0	2026-01-01 00:22:23.490179	f
e4825d59-0b3a-4d1c-827b-db8c644766a0	824f54cd-df88-4c00-8f84-32bdd3757c57	b7a0f7b0-6fac-4034-b91a-2517e191bed7	1	t	f	0	2025-12-31 20:37:06.859238	f
e39e309d-8794-4f01-b425-3b80b5a81ec0	10997453-eeb3-4837-857f-7a73d6d9bff3	b7a0f7b0-6fac-4034-b91a-2517e191bed7	2	t	f	0	2026-01-01 00:22:23.479088	f
6adb3257-269a-4e80-8647-599e93194683	ac2f1949-a478-4561-9651-fa6080cb9821	ccafbc6e-1005-419c-a518-f1b854005629	2	t	f	0	2025-12-31 23:05:48.056342	f
b0e09d09-15b5-4838-9973-32fb53bbcd26	10997453-eeb3-4837-857f-7a73d6d9bff3	717b7b8c-cc55-4774-958c-6bbc340b4d1d	1	t	f	0	2026-01-01 00:22:23.459525	f
49b35bb7-d44f-470f-9fa6-6e8ff72680f4	ac2f1949-a478-4561-9651-fa6080cb9821	717b7b8c-cc55-4774-958c-6bbc340b4d1d	1	t	f	0	2025-12-31 23:05:48.037897	f
f5298bcb-d206-4669-ae64-cc3a24df93b1	6d87a976-638b-4550-9528-c10006e91ebd	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0	1	t	t	0	2026-01-08 15:46:24.743981	t
53f79d91-4a78-4aef-a007-25afd4b32750	39ec6140-64cd-4399-ba05-9f4c64febc5b	9fa17477-2430-49d5-89c9-baebc81b47b8	1	t	f	0	2026-01-01 01:56:29.232521	f
17c5da2c-ca21-4d95-8218-d2a06f09b49a	b02c46d0-2e5d-4414-991d-f515f0e1632a	eb0c027a-476b-4947-83c9-92181c991ebb	2	t	f	0	2026-01-01 02:33:29.10207	f
2895ae03-a664-4840-861e-112de01d9538	ad8ef659-8d34-43d3-aff4-cc9461348cde	717b7b8c-cc55-4774-958c-6bbc340b4d1d	2	t	f	0	2026-01-01 04:36:06.122886	f
29f9017e-41b4-483b-ba44-250cdb90c7a2	39ec6140-64cd-4399-ba05-9f4c64febc5b	91f25582-8444-427d-8760-835dba69453e	2	t	f	0	2026-01-01 01:56:29.253123	f
2dfe0766-8e50-4b93-baa1-bc7534120d7e	10997453-eeb3-4837-857f-7a73d6d9bff3	6a8a47d6-4f14-4f7e-bfd0-c483499cc43f	4	t	f	0	2026-01-01 00:27:00.442059	f
5f46d302-ffd8-498f-bfdc-bbbfcc6072ae	b02c46d0-2e5d-4414-991d-f515f0e1632a	717b7b8c-cc55-4774-958c-6bbc340b4d1d	1	t	f	0	2026-01-01 02:31:42.097472	f
89ffe70c-9149-4db0-ab9e-d9423892d374	39ec6140-64cd-4399-ba05-9f4c64febc5b	8414dcc4-cbf6-427e-ba5d-f3aafed95ae5	3	t	f	0	2026-01-01 01:56:29.266385	f
1b60f91f-697e-4fc9-992d-4242fc55f0d2	ad8ef659-8d34-43d3-aff4-cc9461348cde	ccafbc6e-1005-419c-a518-f1b854005629	3	t	f	0	2026-01-01 04:36:06.134595	f
4d058f67-1c2a-4902-9a09-0e53f1a8d1a8	ad8ef659-8d34-43d3-aff4-cc9461348cde	b7a0f7b0-6fac-4034-b91a-2517e191bed7	1	t	f	0	2026-01-01 04:36:06.103776	f
\.


--
-- Data for Name: room_robots; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.room_robots (id, room_id, robot_id, content, auto_send, send_interval, created_at, is_active, updated_at) FROM stdin;
6404b086-bffb-4b04-8290-473c821603b4	ad8ef659-8d34-43d3-aff4-cc9461348cde	0b4f5424-aded-472a-ba71-1a3ceeccf27f	["我爱你"]	f	5	2026-01-01 04:39:09.507032	f	2026-01-01 05:31:44.731151
02266cc5-1114-4a37-a7a9-81d4134381c0	ad8ef659-8d34-43d3-aff4-cc9461348cde	3b2ad83a-e70f-490c-b9db-47029df55d9b	["主播好帅", "非常好"]	f	5	2026-01-01 04:39:09.473664	f	2026-01-01 05:31:46.493762
b229397e-41f1-446b-804c-fe2d92975361	582d742d-f2ab-460d-95e1-13a296475437	3b2ad83a-e70f-490c-b9db-47029df55d9b	["主播好帅", "非常好"]	f	150	2025-12-29 20:25:10.462593	f	2025-12-30 12:02:36.261189
e0093c2b-4f06-4a8e-867f-3e1f979b5da8	e591fa8e-c629-4a23-a910-0476736798a7	3b2ad83a-e70f-490c-b9db-47029df55d9b	\N	f	30	2025-12-31 00:33:52.581144	f	2025-12-31 00:33:52.584483
f3cb75f2-4ccf-402b-9abe-f6cda893587c	824f54cd-df88-4c00-8f84-32bdd3757c57	3b2ad83a-e70f-490c-b9db-47029df55d9b	\N	f	30	2025-12-31 20:34:43.885649	f	2025-12-31 20:34:43.888592
6146e493-804c-4245-aceb-16c3f332392c	ac2f1949-a478-4561-9651-fa6080cb9821	3b2ad83a-e70f-490c-b9db-47029df55d9b	\N	f	30	2025-12-31 23:05:17.616617	f	2025-12-31 23:05:17.619225
b6c30d78-58f7-448c-b0a1-b0de18910042	10997453-eeb3-4837-857f-7a73d6d9bff3	3b2ad83a-e70f-490c-b9db-47029df55d9b	\N	f	30	2026-01-01 00:21:29.604969	f	2026-01-01 00:22:11.104104
4af7b9a1-b904-406c-86b0-80b1b30edbeb	39ec6140-64cd-4399-ba05-9f4c64febc5b	3b2ad83a-e70f-490c-b9db-47029df55d9b	\N	f	30	2026-01-01 01:55:52.316736	f	2026-01-01 01:55:52.321173
e1fd2d59-2fdc-4e6b-8486-114658958745	39ec6140-64cd-4399-ba05-9f4c64febc5b	0b4f5424-aded-472a-ba71-1a3ceeccf27f	\N	f	30	2026-01-01 02:00:16.942475	f	2026-01-01 02:00:16.946082
9d7d9d06-2776-4bd9-8327-d7d8d732751e	b02c46d0-2e5d-4414-991d-f515f0e1632a	0b4f5424-aded-472a-ba71-1a3ceeccf27f	\N	f	30	2026-01-01 02:35:15.658336	f	2026-01-01 02:35:15.661715
29174f19-ebb0-4a5c-bfc0-ce7a234e40f3	b02c46d0-2e5d-4414-991d-f515f0e1632a	3b2ad83a-e70f-490c-b9db-47029df55d9b	\N	f	30	2026-01-01 02:35:15.690588	f	2026-01-01 02:35:15.692152
\.


--
-- Data for Name: seckill_activities; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.seckill_activities (id, name, start_time, end_time, status, sort_order, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: seckill_products; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.seckill_products (id, activity_id, product_id, sku_id, seckill_price, original_price, stock, sold, limit_per_user, sort_order, created_at) FROM stdin;
\.


--
-- Data for Name: sensitive_words; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.sensitive_words (id, word, is_global, room_id, created_at) FROM stdin;
\.


--
-- Data for Name: shop_configs; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.shop_configs (id, shop_name, shop_logo, shop_description, contact_phone, contact_email, contact_address, business_hours, payment_wechat_enabled, payment_alipay_enabled, order_auto_cancel_minutes, order_auto_receive_days, order_auto_complete_days, refund_auto_agree_days, refund_return_address, refund_return_phone, refund_return_name, shipping_free_amount, shipping_default_template_id, settings, created_at, updated_at, shop_slogan, shop_notices, wechat_app_id, wechat_app_secret, mini_app_id, mini_app_secret, share_title, share_desc, share_image, service_qr_code, jwt_operator_secret, jwt_user_secret, jwt_operator_expire_hours, jwt_user_expire_hours) FROM stdin;
default	我的店铺							f	f	0	0	0	0				0.00		{"banners": [{"link": "", "image": "https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png"}], "contact_name": "", "service_phone": "", "wechat_qrcode": ""}	2025-12-26 02:49:10.431082	2026-01-08 08:12:45.83544	精选好物 品质购物	["欢迎光临本店"]		\N		b5d0822d62bce60fb3fc2ead45a17a32	精选好物 品质购物	发现更多优质商品			\N	\N	168	168
\.


--
-- Data for Name: shop_diy_configs; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs (id, tenant_id, config_type, config, created_at, updated_at) FROM stdin;
1	default	theme	{"navStyle": "gradient", "cardRadius": 24, "navBgColor": "#e93323", "buttonStyle": "solid", "pageBgColor": "#f5f5f5", "buttonRadius": 14, "navTextColor": "white", "primaryColor": "#1890ff", "gradientColor": "#ff6b35", "tabBarActiveColor": "#e93323", "tabBarInactiveColor": "#999999"}	2025-12-28 03:01:22.838639+08	2026-01-05 04:35:02.345258+08
11	default	product_detail	{"footer": {"buyColor": "#e93323", "showCart": true, "cartColor": "#ff9500", "buttonStyle": "square", "showCollect": true, "showService": true}, "showSales": true, "showStock": true, "priceStyle": "highlight", "showCoupon": true, "showPoints": true, "bannerStyle": "fullscreen", "serviceTags": ["genuine", "return7", "fast"], "bannerHeight": 340, "showShopInfo": true, "showVipPrice": true, "showPromotion": true, "showShareEarn": true, "indicatorStyle": "dot", "showServiceTags": true, "showOriginalPrice": true}	2025-12-29 07:42:32.085941+08	2026-01-05 04:35:52.306009+08
7	default	user_center	{"menus": [{"icon": "address", "link": "/pages/users/address/list", "name": "收货地址"}, {"icon": "coupon", "link": "/pages/users/coupon/list", "name": "优惠券"}, {"icon": "collect", "link": "/pages/users/collect/list", "name": "我的收藏"}, {"icon": "service", "link": "", "name": "联系客服"}], "order": {"show": true, "items": ["pending_payment", "pending_shipment", "pending_receipt", "pending_review", "after_sale"], "style": "icon"}, "header": {"bgType": "gradient", "height": 200, "bgColor": "#e93323", "bgImage": "", "gradientEnd": "#ff6b35", "gradientStart": "#e93323"}, "member": {"showLevel": true, "showCoupon": true, "showPoints": true, "showBalance": true, "showCollect": true, "showHistory": false}}	2025-12-29 07:40:28.123125+08	2026-01-05 04:36:26.766654+08
10	default	floating_menu	{"style": "circle", "enabled": false, "mainIcon": "menu", "position": "right-bottom", "mainColor": "#e93323", "menuItems": [{"icon": "service", "name": "客服", "linkType": "service", "linkValue": ""}, {"icon": "phone", "name": "电话", "linkType": "phone", "linkValue": "400-123-4567"}, {"icon": "home", "name": "首页", "linkType": "page", "linkValue": "/pages/index/index"}]}	2025-12-29 07:42:18.447715+08	2026-01-05 05:52:09.233704+08
9	default	category	{"style": "left-right", "iconSize": 56, "showCart": true, "showIcon": true, "topCount": 5, "topStyle": "scroll", "iconShape": "rounded", "leftWidth": 100, "showSales": true, "activeStyle": "line", "gridColumns": 4, "leftBgColor": "#f5f5f5", "productLayout": "three"}	2025-12-29 07:40:57.979436+08	2026-01-05 05:52:48.615867+08
\.


--
-- Data for Name: spec_templates; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.spec_templates (id, name, spec_values, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: system_configs; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.system_configs (key, value, description, created_at, updated_at) FROM stdin;
distribution_settings	{"enabled":true,"brokerage_level":2,"one_brokerage_rate":10,"two_brokerage_rate":5,"self_brokerage":false,"binding_type":1,"binding_days":0,"frozen_days":0,"extract_min_price":0,"extract_max_price":0,"division_enabled":false,"need_audit":false,"become_condition":0,"become_condition_value":0,"poster_image":"https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/cover/2025/12/29/24f8932c-ad27-47bc-9d59-4ae7b30c7b1a.jpg","qrcode_position":{"x":275,"y":1100}}	\N	2025-12-30 16:43:57.153043	2025-12-30 21:38:51.739775
\.


--
-- Data for Name: tenant_traffic; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.tenant_traffic (id, total_traffic, used_traffic, remaining_traffic, updated_at) FROM stdin;
\.


--
-- Data for Name: watch_rewards; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.watch_rewards (id, room_id, name, type, status, start_time, end_time, watch_duration, auto_claim, auto_claim_delay, total_budget, used_budget, max_participants, participants, level_rewards, created_at, updated_at, coupon_id) FROM stdin;
\.


--
-- Data for Name: wechat_pay_config; Type: TABLE DATA; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

COPY TENANT_SCHEMA_PLACEHOLDER.wechat_pay_config (id, app_id, mch_id, api_key, api_key_v3, serial_no, private_key, certificate, notify_url, enabled, created_at, updated_at) FROM stdin;
default	wx25ec93223a45e105	1102732016	4f60151c79b1f63d186bf90a28cc71c2		3A9EE27ADA77E48D54568C7AD6DE32B634DEB8EB	-----BEGIN PRIVATE KEY-----\nMIIEvAIBADANBgkqhkiG9w0BAQEFAASCBKYwggSiAgEAAoIBAQCpbRDW61Wdmw24\nSf0AMkaUmzgUywwJBXxXUiDOBg+Cmbkoe1SzC6EbsHyyuUvgVUprVcN+/wNm/LsY\n3+FWlft7n7FcgsjNkniKkiCKvf92RzDjUK/GbQ2U8dZN0x4r11TTetBmUA2mKFvk\n/VHUL1j0XLNIWJGgd+I7NX3VDKVr5eqZ8RyFGrW4kZX4fzpoVrC5kIUIQykrjpII\nACe4VPct/ZFMV8qgm3+JGuNfHeQghjwzL4n8mxWt/vpBmnbyEl8uEmOiYZTbbtdP\n38scp4Gqtue9uH6h6gh9zt3QfocDXJNSy/L2KzPCGAJe248Qh0wAS89dhP+8QQb0\nValW7PPBAgMBAAECggEAdoIMglhQJZK8UQinyEhiaDX+T0ULoQ/OPoH64kEI/lAq\nXG+P+kELKwQS5SyJL1xZVqTBvwX/Sj1DXY3T362/H2S/ObddX7WxTTQTQRjPJNt9\nDbN1j/TdyC40uXEPrJjNA7PnK3mZYnzecljisOmBbkOdP+B71GOmwcWTw785wjMH\nglJNNa07A5DbuNfcNSfF49G2toNRx5m8/bjiPoivLdEwrU2sTH+X50PPbANl+mrH\nxBQSyxwbV2iEVP46pKKg0rhLBom+PVQwETGbEKDo4WoeU2H8oamdTbEa2OjoGU+H\nw49qKlCMqXWXU4jC4xKurgtWCjDU2WkX4zkBLU9nxQKBgQDZB0P/bWqd3iEEnOis\nPh2UfHTmw7sUlHv/i8k7oIJYp2JgHVRcOFnvRh/BvT814hQx/W1JnUpW2j3Re3ml\nGQrgzVIBJUGGOEqGOk7JGtN+65M7jM+V4HAbRDB0aaQPAWXYA0MENmxkH4/tbp9Y\nY2N9Ii+u/k0UPtMJtdAvhHTtHwKBgQDH2YifFWJ0DJycfrYkHtHRmpbh469D76a8\nxjLvYUgrXsUP5auBVnsuryHlMSiRyUcqn5M/TJAqknBTJXyAuOIdKSEIJ44OhQQ+\nHIsXpsRh5NW5r6BcUXXpXU01tK4+srdHqnpRx+OhRD25oA7JZ6pOmpfKI2/WY+oP\nEXi/G4cjHwKBgDvup7Z3zsN9vfx6ID7AgIaqv9WiI52RS5TMU2vl7VjyEFaegtdc\nsGlFIivsSPJmVlFfvLhheU/2wK+Cu5r+CWT/DjBGy4t3LA1ZOLyMbe9UurntLr4i\n1pKRCBh9u9Jw/mDitbUKGnCjzqkwrUxJVgYOVMCsdTisCLdbv/v/RhLdAoGAAbnZ\nOjZ/ES2CtL9LZ2h0u3CwWOcUfmu1bu/vRK38Z5N79DUxk/5hNfgBPO99wDSSzsVu\nCh/pJtT4717lgl8WZNYUGPPugCWZ8cdhVCT2kTnetqnTorh5YjiSECKtVpFIj+/i\n+o3VY3Epb074kbi5edBP+0jvEFTwkoy+FDhypFUCgYBsR7mQ7BDpuHfBO6SK/8eg\nQwbaP35g2u41Ph1HnVK+1q8ystd99ejKAx4EZFfuJ9mXRCy8tLkPza0MF2xDH9Ew\nIgpXut8bTwZyAMIMam8yGZYB8lhstSBJQPLHkzgEfrXfhLCazW94+f4o9v0JLE9w\n3mQLKPqi0hqx5zxRX5b+RA==\n-----END PRIVATE KEY-----\n	-----BEGIN CERTIFICATE-----\nMIIEPTCCAyWgAwIBAgIUb9c0TF/TSPM5RLEONgAY1ePUMNswDQYJKoZIhvcNAQEL\nBQAwXjELMAkGA1UEBhMCQ04xEzARBgNVBAoTClRlbnBheS5jb20xHTAbBgNVBAsT\nFFRlbnBheS5jb20gQ0EgQ2VudGVyMRswGQYDVQQDExJUZW5wYXkuY29tIFJvb3Qg\nQ0EwHhcNMjYwMTA0MTc0OTM4WhcNMzEwMTAzMTc0OTM4WjCBljETMBEGA1UEAwwK\nMTEwMjczMjAxNjEbMBkGA1UECgwS5b6u5L+h5ZWG5oi357O757ufMUIwQAYDVQQL\nDDnlhbDopb/ljr/lgrLmnb7nvZHnu5znp5HmioDlt6XkvZzlrqTvvIjkuKrkvZPl\nt6XllYbmiLfvvIkxCzAJBgNVBAYTAkNOMREwDwYDVQQHDAhTaGVuWmhlbjCCASIw\nDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEBAKltENbrVZ2bDbhJ/QAyRpSbOBTL\nDAkFfFdSIM4GD4KZuSh7VLMLoRuwfLK5S+BVSmtVw37/A2b8uxjf4VaV+3ufsVyC\nyM2SeIqSIIq9/3ZHMONQr8ZtDZTx1k3THivXVNN60GZQDaYoW+T9UdQvWPRcs0hY\nkaB34js1fdUMpWvl6pnxHIUatbiRlfh/OmhWsLmQhQhDKSuOkggAJ7hU9y39kUxX\nyqCbf4ka418d5CCGPDMvifybFa3++kGadvISXy4SY6JhlNtu10/fyxyngaq25724\nfqHqCH3O3dB+hwNck1LL8vYrM8IYAl7bjxCHTABLz12E/7xBBvRVqVbs88ECAwEA\nAaOBuTCBtjAJBgNVHRMEAjAAMAsGA1UdDwQEAwID+DCBmwYDVR0fBIGTMIGQMIGN\noIGKoIGHhoGEaHR0cDovL2V2Y2EuaXRydXMuY29tLmNuL3B1YmxpYy9pdHJ1c2Ny\nbD9DQT0xQkQ0MjIwRTUwREJDMDRCMDZBRDM5NzU0OTg0NkMwMUMzRThFQkQyJnNn\nPUhBQ0M0NzFCNjU0MjJFMTJCMjdBOUQzM0E4N0FEMUNERjU5MjZFMTQwMzcxMA0G\nCSqGSIb3DQEBCwUAA4IBAQAw/6sWqYjcrnvl+kgk/P8fmsmOV9dkaFICDyPet+vG\ntwIowebD8+7oWFHLtsIGcMVoXkKHHGVIsvKaHk/yJH/2HTWWBJv2DDAl9hK3zz24\n2vul3G3e8brC6bm2ethb8li+oY9mZ7ge9icejugB5KatzCvVIvm85j/V9MLsEnPY\nun8n7R9DiReuncq5Y06K72W+dMToT9URw4Z1eGcNmu5VkO3WH3v0FNxHA8h06wBX\nVrQVZ6sCjcstQkn7nro5GqzQ48MlOqveen+uyi3Hh/yaRKRQ3faXaAahziQ6IxYw\nr5HDhO32+9dZVj2ysql2Gqbu1bsD48J5ljZK3XRDe0Ph\n-----END CERTIFICATE-----\n	https://h5.hezechenxiu.cn/api/v1/payment/notify	t	2026-01-01 14:58:43.740333	2026-01-01 14:58:43.740333
\.


--
-- Name: room_live_push_data_id_seq; Type: SEQUENCE SET; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

SELECT pg_catalog.setval('TENANT_SCHEMA_PLACEHOLDER.room_live_push_data_id_seq', 63, true);


--
-- Name: room_traffic_detail_id_seq; Type: SEQUENCE SET; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

SELECT pg_catalog.setval('TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail_id_seq', 1, false);


--
-- Name: shop_diy_configs_id_seq; Type: SEQUENCE SET; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

SELECT pg_catalog.setval('TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs_id_seq', 24, true);


--
-- Name: site_traffic_log_id_seq; Type: SEQUENCE SET; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

SELECT pg_catalog.setval('TENANT_SCHEMA_PLACEHOLDER.site_traffic_log_id_seq', 1, false);


--
-- Name: tenant_traffic_id_seq; Type: SEQUENCE SET; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

SELECT pg_catalog.setval('TENANT_SCHEMA_PLACEHOLDER.tenant_traffic_id_seq', 1, false);


--
-- Name: addresses addresses_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.addresses
    ADD CONSTRAINT addresses_pkey PRIMARY KEY (id);


--
-- Name: after_sale_logs after_sale_logs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.after_sale_logs
    ADD CONSTRAINT after_sale_logs_pkey PRIMARY KEY (id);


--
-- Name: after_sales after_sales_after_sale_no_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.after_sales
    ADD CONSTRAINT after_sales_after_sale_no_key UNIQUE (after_sale_no);


--
-- Name: after_sales after_sales_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.after_sales
    ADD CONSTRAINT after_sales_pkey PRIMARY KEY (id);


--
-- Name: agent_level_tasks agent_level_tasks_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.agent_level_tasks
    ADD CONSTRAINT agent_level_tasks_pkey PRIMARY KEY (id);


--
-- Name: agent_levels agent_levels_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.agent_levels
    ADD CONSTRAINT agent_levels_pkey PRIMARY KEY (id);


--
-- Name: alipay_config alipay_config_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.alipay_config
    ADD CONSTRAINT alipay_config_pkey PRIMARY KEY (id);


--
-- Name: anchors anchors_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.anchors
    ADD CONSTRAINT anchors_pkey PRIMARY KEY (id);


--
-- Name: auto_tag_rules auto_tag_rules_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules
    ADD CONSTRAINT auto_tag_rules_pkey PRIMARY KEY (id);


--
-- Name: brands brands_name_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.brands
    ADD CONSTRAINT brands_name_key UNIQUE (name);


--
-- Name: brands brands_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.brands
    ADD CONSTRAINT brands_pkey PRIMARY KEY (id);


--
-- Name: brokerages brokerages_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.brokerages
    ADD CONSTRAINT brokerages_pkey PRIMARY KEY (id);


--
-- Name: capital_flows capital_flows_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.capital_flows
    ADD CONSTRAINT capital_flows_pkey PRIMARY KEY (id);


--
-- Name: cart_items cart_items_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.cart_items
    ADD CONSTRAINT cart_items_pkey PRIMARY KEY (id);


--
-- Name: carts carts_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.carts
    ADD CONSTRAINT carts_pkey PRIMARY KEY (id);


--
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- Name: collections collections_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.collections
    ADD CONSTRAINT collections_pkey PRIMARY KEY (id);


--
-- Name: commission_policies commission_policies_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.commission_policies
    ADD CONSTRAINT commission_policies_pkey PRIMARY KEY (id);


--
-- Name: commission_withdrawals commission_withdrawals_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.commission_withdrawals
    ADD CONSTRAINT commission_withdrawals_pkey PRIMARY KEY (id);


--
-- Name: commissions commissions_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.commissions
    ADD CONSTRAINT commissions_pkey PRIMARY KEY (id);


--
-- Name: complaint_media complaint_media_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_media
    ADD CONSTRAINT complaint_media_pkey PRIMARY KEY (id);


--
-- Name: complaint_notifications complaint_notifications_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_notifications
    ADD CONSTRAINT complaint_notifications_pkey PRIMARY KEY (id);


--
-- Name: complaint_operation_logs complaint_operation_logs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs
    ADD CONSTRAINT complaint_operation_logs_pkey PRIMARY KEY (id);


--
-- Name: complaint_orders complaint_orders_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_orders
    ADD CONSTRAINT complaint_orders_pkey PRIMARY KEY (id);


--
-- Name: complaint_quick_replies complaint_quick_replies_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_quick_replies
    ADD CONSTRAINT complaint_quick_replies_pkey PRIMARY KEY (id);


--
-- Name: complaints complaints_complaint_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaints
    ADD CONSTRAINT complaints_complaint_id_key UNIQUE (complaint_id);


--
-- Name: complaints complaints_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaints
    ADD CONSTRAINT complaints_pkey PRIMARY KEY (id);


--
-- Name: coupons coupons_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.coupons
    ADD CONSTRAINT coupons_pkey PRIMARY KEY (id);


--
-- Name: distribution_settings distribution_settings_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.distribution_settings
    ADD CONSTRAINT distribution_settings_pkey PRIMARY KEY (id);


--
-- Name: diy_pages diy_pages_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.diy_pages
    ADD CONSTRAINT diy_pages_pkey PRIMARY KEY (id);


--
-- Name: express_companies express_companies_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.express_companies
    ADD CONSTRAINT express_companies_pkey PRIMARY KEY (id);


--
-- Name: extracts extracts_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.extracts
    ADD CONSTRAINT extracts_pkey PRIMARY KEY (id);


--
-- Name: feature_switch_configs feature_switch_configs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.feature_switch_configs
    ADD CONSTRAINT feature_switch_configs_pkey PRIMARY KEY (id);


--
-- Name: feedbacks feedbacks_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.feedbacks
    ADD CONSTRAINT feedbacks_pkey PRIMARY KEY (id);


--
-- Name: finance_withdraws finance_withdraws_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.finance_withdraws
    ADD CONSTRAINT finance_withdraws_pkey PRIMARY KEY (id);


--
-- Name: freight_free_rules freight_free_rules_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.freight_free_rules
    ADD CONSTRAINT freight_free_rules_pkey PRIMARY KEY (id);


--
-- Name: freight_regions freight_regions_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.freight_regions
    ADD CONSTRAINT freight_regions_pkey PRIMARY KEY (id);


--
-- Name: freight_templates freight_templates_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.freight_templates
    ADD CONSTRAINT freight_templates_pkey PRIMARY KEY (id);


--
-- Name: group_activities group_activities_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.group_activities
    ADD CONSTRAINT group_activities_pkey PRIMARY KEY (id);


--
-- Name: group_members group_members_group_id_member_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.group_members
    ADD CONSTRAINT group_members_group_id_member_id_key UNIQUE (group_id, member_id);


--
-- Name: group_members group_members_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.group_members
    ADD CONSTRAINT group_members_pkey PRIMARY KEY (id);


--
-- Name: groupon_activities groupon_activities_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.groupon_activities
    ADD CONSTRAINT groupon_activities_pkey PRIMARY KEY (id);


--
-- Name: groupon_groups groupon_groups_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.groupon_groups
    ADD CONSTRAINT groupon_groups_pkey PRIMARY KEY (id);


--
-- Name: groupon_members groupon_members_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.groupon_members
    ADD CONSTRAINT groupon_members_pkey PRIMARY KEY (id);


--
-- Name: huifu_pay_config huifu_pay_config_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.huifu_pay_config
    ADD CONSTRAINT huifu_pay_config_pkey PRIMARY KEY (id);


--
-- Name: live_room_schemes live_room_schemes_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.live_room_schemes
    ADD CONSTRAINT live_room_schemes_pkey PRIMARY KEY (id);


--
-- Name: live_rooms live_rooms_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.live_rooms
    ADD CONSTRAINT live_rooms_pkey PRIMARY KEY (id);


--
-- Name: live_rtc_participants live_rtc_participants_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.live_rtc_participants
    ADD CONSTRAINT live_rtc_participants_pkey PRIMARY KEY (id);


--
-- Name: live_rtc_requests live_rtc_requests_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests
    ADD CONSTRAINT live_rtc_requests_pkey PRIMARY KEY (id);


--
-- Name: live_rtc_sessions live_rtc_sessions_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.live_rtc_sessions
    ADD CONSTRAINT live_rtc_sessions_pkey PRIMARY KEY (id);


--
-- Name: member_coupons member_coupons_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.member_coupons
    ADD CONSTRAINT member_coupons_pkey PRIMARY KEY (id);


--
-- Name: member_purchase_records member_purchase_records_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.member_purchase_records
    ADD CONSTRAINT member_purchase_records_pkey PRIMARY KEY (id);


--
-- Name: member_tags member_tags_member_id_tag_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.member_tags
    ADD CONSTRAINT member_tags_member_id_tag_id_key UNIQUE (member_id, tag_id);


--
-- Name: member_tags member_tags_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.member_tags
    ADD CONSTRAINT member_tags_pkey PRIMARY KEY (id);


--
-- Name: members members_openid_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.members
    ADD CONSTRAINT members_openid_key UNIQUE (openid);


--
-- Name: members members_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.members
    ADD CONSTRAINT members_pkey PRIMARY KEY (id);


--
-- Name: operators operators_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.operators
    ADD CONSTRAINT operators_pkey PRIMARY KEY (id);


--
-- Name: operators operators_username_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.operators
    ADD CONSTRAINT operators_username_key UNIQUE (username);


--
-- Name: order_items order_items_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.order_items
    ADD CONSTRAINT order_items_pkey PRIMARY KEY (id);


--
-- Name: order_shipment_items order_shipment_items_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.order_shipment_items
    ADD CONSTRAINT order_shipment_items_pkey PRIMARY KEY (id);


--
-- Name: order_shipments order_shipments_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.order_shipments
    ADD CONSTRAINT order_shipments_pkey PRIMARY KEY (id);


--
-- Name: order_status_logs order_status_logs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.order_status_logs
    ADD CONSTRAINT order_status_logs_pkey PRIMARY KEY (id);


--
-- Name: orders orders_order_no_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.orders
    ADD CONSTRAINT orders_order_no_key UNIQUE (order_no);


--
-- Name: orders orders_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (id);


--
-- Name: payment_records payment_records_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.payment_records
    ADD CONSTRAINT payment_records_pkey PRIMARY KEY (id);


--
-- Name: playbacks playbacks_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.playbacks
    ADD CONSTRAINT playbacks_pkey PRIMARY KEY (id);


--
-- Name: product_commission_policy product_commission_policy_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.product_commission_policy
    ADD CONSTRAINT product_commission_policy_pkey PRIMARY KEY (id);


--
-- Name: product_labels product_labels_name_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.product_labels
    ADD CONSTRAINT product_labels_name_key UNIQUE (name);


--
-- Name: product_labels product_labels_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.product_labels
    ADD CONSTRAINT product_labels_pkey PRIMARY KEY (id);


--
-- Name: product_reviews product_reviews_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.product_reviews
    ADD CONSTRAINT product_reviews_pkey PRIMARY KEY (id);


--
-- Name: product_skus product_skus_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.product_skus
    ADD CONSTRAINT product_skus_pkey PRIMARY KEY (id);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: promoter_levels promoter_levels_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.promoter_levels
    ADD CONSTRAINT promoter_levels_pkey PRIMARY KEY (id);


--
-- Name: promoters promoters_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.promoters
    ADD CONSTRAINT promoters_pkey PRIMARY KEY (id);


--
-- Name: red_packet_claims red_packet_claims_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.red_packet_claims
    ADD CONSTRAINT red_packet_claims_pkey PRIMARY KEY (id);


--
-- Name: red_packets red_packets_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.red_packets
    ADD CONSTRAINT red_packets_pkey PRIMARY KEY (id);


--
-- Name: refund_items refund_items_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.refund_items
    ADD CONSTRAINT refund_items_pkey PRIMARY KEY (id);


--
-- Name: refund_records refund_records_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.refund_records
    ADD CONSTRAINT refund_records_pkey PRIMARY KEY (id);


--
-- Name: refunds refunds_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.refunds
    ADD CONSTRAINT refunds_pkey PRIMARY KEY (id);


--
-- Name: refunds refunds_refund_no_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.refunds
    ADD CONSTRAINT refunds_refund_no_key UNIQUE (refund_no);


--
-- Name: reviews reviews_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.reviews
    ADD CONSTRAINT reviews_pkey PRIMARY KEY (id);


--
-- Name: robots robots_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.robots
    ADD CONSTRAINT robots_pkey PRIMARY KEY (id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: room_anchors room_anchors_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_anchors
    ADD CONSTRAINT room_anchors_pkey PRIMARY KEY (id);


--
-- Name: room_comments room_comments_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_comments
    ADD CONSTRAINT room_comments_pkey PRIMARY KEY (id);


--
-- Name: room_live_push_data room_live_push_data_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_live_push_data
    ADD CONSTRAINT room_live_push_data_pkey PRIMARY KEY (id);


--
-- Name: room_products room_products_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_products
    ADD CONSTRAINT room_products_pkey PRIMARY KEY (id);


--
-- Name: room_robots room_robots_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_robots
    ADD CONSTRAINT room_robots_pkey PRIMARY KEY (id);


--
-- Name: room_statistics room_statistics_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_statistics
    ADD CONSTRAINT room_statistics_pkey PRIMARY KEY (id);


--
-- Name: room_statistics room_statistics_room_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_statistics
    ADD CONSTRAINT room_statistics_room_id_key UNIQUE (room_id);


--
-- Name: room_traffic_detail room_traffic_detail_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail
    ADD CONSTRAINT room_traffic_detail_pkey PRIMARY KEY (id);


--
-- Name: room_traffic_detail room_traffic_detail_room_id_group_id_time_point_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail
    ADD CONSTRAINT room_traffic_detail_room_id_group_id_time_point_key UNIQUE (room_id, group_id, time_point);


--
-- Name: room_user_statuses room_user_statuses_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_user_statuses
    ADD CONSTRAINT room_user_statuses_pkey PRIMARY KEY (id);


--
-- Name: room_user_statuses room_user_statuses_room_id_member_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_user_statuses
    ADD CONSTRAINT room_user_statuses_room_id_member_id_key UNIQUE (room_id, member_id);


--
-- Name: room_users room_users_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_users
    ADD CONSTRAINT room_users_pkey PRIMARY KEY (id);


--
-- Name: room_users room_users_room_id_member_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.room_users
    ADD CONSTRAINT room_users_room_id_member_id_key UNIQUE (room_id, member_id);


--
-- Name: seckill_activities seckill_activities_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.seckill_activities
    ADD CONSTRAINT seckill_activities_pkey PRIMARY KEY (id);


--
-- Name: seckill_orders seckill_orders_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.seckill_orders
    ADD CONSTRAINT seckill_orders_pkey PRIMARY KEY (id);


--
-- Name: seckill_products seckill_products_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.seckill_products
    ADD CONSTRAINT seckill_products_pkey PRIMARY KEY (id);


--
-- Name: sensitive_words sensitive_words_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.sensitive_words
    ADD CONSTRAINT sensitive_words_pkey PRIMARY KEY (id);


--
-- Name: share_records share_records_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.share_records
    ADD CONSTRAINT share_records_pkey PRIMARY KEY (id);


--
-- Name: shop_configs shop_configs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.shop_configs
    ADD CONSTRAINT shop_configs_pkey PRIMARY KEY (id);


--
-- Name: shop_diy_configs shop_diy_configs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs
    ADD CONSTRAINT shop_diy_configs_pkey PRIMARY KEY (id);


--
-- Name: shop_diy_configs shop_diy_configs_tenant_id_config_type_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs
    ADD CONSTRAINT shop_diy_configs_tenant_id_config_type_key UNIQUE (tenant_id, config_type);


--
-- Name: site_traffic_log site_traffic_log_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.site_traffic_log
    ADD CONSTRAINT site_traffic_log_pkey PRIMARY KEY (id);


--
-- Name: spec_templates spec_templates_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.spec_templates
    ADD CONSTRAINT spec_templates_pkey PRIMARY KEY (id);


--
-- Name: spread_rebind_logs spread_rebind_logs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.spread_rebind_logs
    ADD CONSTRAINT spread_rebind_logs_pkey PRIMARY KEY (id);


--
-- Name: stock_locks stock_locks_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.stock_locks
    ADD CONSTRAINT stock_locks_pkey PRIMARY KEY (id);


--
-- Name: system_configs system_configs_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.system_configs
    ADD CONSTRAINT system_configs_pkey PRIMARY KEY (key);


--
-- Name: tenant_traffic tenant_traffic_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.tenant_traffic
    ADD CONSTRAINT tenant_traffic_pkey PRIMARY KEY (id);


--
-- Name: product_commission_policy uk_product_commission_product; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.product_commission_policy
    ADD CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id);


--
-- Name: user_addresses user_addresses_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_addresses
    ADD CONSTRAINT user_addresses_pkey PRIMARY KEY (id);


--
-- Name: user_brokerages user_brokerages_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_brokerages
    ADD CONSTRAINT user_brokerages_pkey PRIMARY KEY (id);


--
-- Name: user_collections user_collections_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_collections
    ADD CONSTRAINT user_collections_pkey PRIMARY KEY (id);


--
-- Name: user_collections user_collections_user_id_product_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_collections
    ADD CONSTRAINT user_collections_user_id_product_id_key UNIQUE (user_id, product_id);


--
-- Name: user_coupons user_coupons_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_coupons
    ADD CONSTRAINT user_coupons_pkey PRIMARY KEY (id);


--
-- Name: user_extracts user_extracts_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_extracts
    ADD CONSTRAINT user_extracts_pkey PRIMARY KEY (id);


--
-- Name: user_groups user_groups_name_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_groups
    ADD CONSTRAINT user_groups_name_key UNIQUE (name);


--
-- Name: user_groups user_groups_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_groups
    ADD CONSTRAINT user_groups_pkey PRIMARY KEY (id);


--
-- Name: user_red_packets user_red_packets_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_red_packets
    ADD CONSTRAINT user_red_packets_pkey PRIMARY KEY (id);


--
-- Name: user_tags user_tags_name_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_tags
    ADD CONSTRAINT user_tags_name_key UNIQUE (name);


--
-- Name: user_tags user_tags_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_tags
    ADD CONSTRAINT user_tags_pkey PRIMARY KEY (id);


--
-- Name: watch_reward_records watch_reward_records_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.watch_reward_records
    ADD CONSTRAINT watch_reward_records_pkey PRIMARY KEY (id);


--
-- Name: watch_reward_records watch_reward_records_reward_id_member_id_key; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.watch_reward_records
    ADD CONSTRAINT watch_reward_records_reward_id_member_id_key UNIQUE (reward_id, member_id);


--
-- Name: watch_rewards watch_rewards_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.watch_rewards
    ADD CONSTRAINT watch_rewards_pkey PRIMARY KEY (id);


--
-- Name: wechat_pay_config wechat_pay_config_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.wechat_pay_config
    ADD CONSTRAINT wechat_pay_config_pkey PRIMARY KEY (id);


--
-- Name: withdraws withdraws_pkey; Type: CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.withdraws
    ADD CONSTRAINT withdraws_pkey PRIMARY KEY (id);


--
-- Name: idx_auto_tag_rules_is_enabled; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_auto_tag_rules_is_enabled ON TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules USING btree (is_enabled);


--
-- Name: idx_auto_tag_rules_tag_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_auto_tag_rules_tag_id ON TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules USING btree (tag_id);


--
-- Name: idx_cart_items_product_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_cart_items_product_id ON TENANT_SCHEMA_PLACEHOLDER.cart_items USING btree (product_id);


--
-- Name: idx_cart_items_user_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_cart_items_user_id ON TENANT_SCHEMA_PLACEHOLDER.cart_items USING btree (user_id);


--
-- Name: idx_complaint_logs_complaint_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_logs_complaint_id ON TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs USING btree (complaint_id);


--
-- Name: idx_complaint_logs_created_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_logs_created_at ON TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs USING btree (created_at DESC);


--
-- Name: idx_complaint_logs_operator_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_logs_operator_id ON TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs USING btree (operator_id);


--
-- Name: idx_complaint_media_complaint_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_media_complaint_id ON TENANT_SCHEMA_PLACEHOLDER.complaint_media USING btree (complaint_id);


--
-- Name: idx_complaint_notifications_complaint_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_notifications_complaint_id ON TENANT_SCHEMA_PLACEHOLDER.complaint_notifications USING btree (complaint_id);


--
-- Name: idx_complaint_notifications_created_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_notifications_created_at ON TENANT_SCHEMA_PLACEHOLDER.complaint_notifications USING btree (created_at DESC);


--
-- Name: idx_complaint_notifications_target_operator; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_notifications_target_operator ON TENANT_SCHEMA_PLACEHOLDER.complaint_notifications USING btree (target_operator_id);


--
-- Name: idx_complaint_orders_complaint_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_orders_complaint_id ON TENANT_SCHEMA_PLACEHOLDER.complaint_orders USING btree (complaint_id);


--
-- Name: idx_complaint_orders_out_trade_no; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_orders_out_trade_no ON TENANT_SCHEMA_PLACEHOLDER.complaint_orders USING btree (out_trade_no);


--
-- Name: idx_complaint_orders_transaction_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_orders_transaction_id ON TENANT_SCHEMA_PLACEHOLDER.complaint_orders USING btree (transaction_id);


--
-- Name: idx_complaint_quick_replies_category; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_quick_replies_category ON TENANT_SCHEMA_PLACEHOLDER.complaint_quick_replies USING btree (category);


--
-- Name: idx_complaint_quick_replies_is_active; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaint_quick_replies_is_active ON TENANT_SCHEMA_PLACEHOLDER.complaint_quick_replies USING btree (is_active);


--
-- Name: idx_complaints_assigned; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaints_assigned ON TENANT_SCHEMA_PLACEHOLDER.complaints USING btree (assigned_operator_id);


--
-- Name: idx_complaints_complaint_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaints_complaint_id ON TENANT_SCHEMA_PLACEHOLDER.complaints USING btree (complaint_id);


--
-- Name: idx_complaints_created_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaints_created_at ON TENANT_SCHEMA_PLACEHOLDER.complaints USING btree (created_at DESC);


--
-- Name: idx_complaints_state; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaints_state ON TENANT_SCHEMA_PLACEHOLDER.complaints USING btree (complaint_state);


--
-- Name: idx_complaints_time; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_complaints_time ON TENANT_SCHEMA_PLACEHOLDER.complaints USING btree (complaint_time DESC);


--
-- Name: idx_diy_pages_is_home; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_diy_pages_is_home ON TENANT_SCHEMA_PLACEHOLDER.diy_pages USING btree (is_home);


--
-- Name: idx_diy_pages_is_published; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_diy_pages_is_published ON TENANT_SCHEMA_PLACEHOLDER.diy_pages USING btree (is_published);


--
-- Name: idx_diy_pages_type; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_diy_pages_type ON TENANT_SCHEMA_PLACEHOLDER.diy_pages USING btree (type);


--
-- Name: idx_feedbacks_created_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_feedbacks_created_at ON TENANT_SCHEMA_PLACEHOLDER.feedbacks USING btree (created_at DESC);


--
-- Name: idx_feedbacks_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_feedbacks_member_id ON TENANT_SCHEMA_PLACEHOLDER.feedbacks USING btree (member_id);


--
-- Name: idx_feedbacks_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_feedbacks_status ON TENANT_SCHEMA_PLACEHOLDER.feedbacks USING btree (status);


--
-- Name: idx_feedbacks_type; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_feedbacks_type ON TENANT_SCHEMA_PLACEHOLDER.feedbacks USING btree (type);


--
-- Name: idx_group_activities_group_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_group_activities_group_id ON TENANT_SCHEMA_PLACEHOLDER.group_activities USING btree (group_id);


--
-- Name: idx_group_activities_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_group_activities_status ON TENANT_SCHEMA_PLACEHOLDER.group_activities USING btree (status);


--
-- Name: idx_group_members_group_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_group_members_group_id ON TENANT_SCHEMA_PLACEHOLDER.group_members USING btree (group_id);


--
-- Name: idx_group_members_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_group_members_member_id ON TENANT_SCHEMA_PLACEHOLDER.group_members USING btree (member_id);


--
-- Name: idx_groupon_activities_product_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_activities_product_id ON TENANT_SCHEMA_PLACEHOLDER.groupon_activities USING btree (product_id);


--
-- Name: idx_groupon_activities_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_activities_status ON TENANT_SCHEMA_PLACEHOLDER.groupon_activities USING btree (status);


--
-- Name: idx_groupon_groups_activity_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_groups_activity_id ON TENANT_SCHEMA_PLACEHOLDER.groupon_groups USING btree (activity_id);


--
-- Name: idx_groupon_groups_expire; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_groups_expire ON TENANT_SCHEMA_PLACEHOLDER.groupon_groups USING btree (expire_at);


--
-- Name: idx_groupon_groups_leader_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_groups_leader_id ON TENANT_SCHEMA_PLACEHOLDER.groupon_groups USING btree (leader_id);


--
-- Name: idx_groupon_groups_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_groups_status ON TENANT_SCHEMA_PLACEHOLDER.groupon_groups USING btree (status);


--
-- Name: idx_groupon_members_group_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_members_group_id ON TENANT_SCHEMA_PLACEHOLDER.groupon_members USING btree (group_id);


--
-- Name: idx_groupon_members_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_groupon_members_member_id ON TENANT_SCHEMA_PLACEHOLDER.groupon_members USING btree (member_id);


--
-- Name: idx_member_tags_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_member_tags_member_id ON TENANT_SCHEMA_PLACEHOLDER.member_tags USING btree (member_id);


--
-- Name: idx_member_tags_tag_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_member_tags_tag_id ON TENANT_SCHEMA_PLACEHOLDER.member_tags USING btree (tag_id);


--
-- Name: idx_members_invite_code; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE UNIQUE INDEX idx_members_invite_code ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (invite_code) WHERE (invite_code IS NOT NULL);


--
-- Name: idx_members_level; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_members_level ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (level);


--
-- Name: idx_members_phone; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_members_phone ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (phone);


--
-- Name: idx_members_promoter_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_members_promoter_id ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (promoter_id);


--
-- Name: idx_members_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_members_status ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (status);


--
-- Name: idx_members_wx_openid; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_members_wx_openid ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (wx_openid);


--
-- Name: idx_members_wx_unionid; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_members_wx_unionid ON TENANT_SCHEMA_PLACEHOLDER.members USING btree (wx_unionid);


--
-- Name: idx_operators_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_operators_status ON TENANT_SCHEMA_PLACEHOLDER.operators USING btree (status);


--
-- Name: idx_operators_username; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_operators_username ON TENANT_SCHEMA_PLACEHOLDER.operators USING btree (username);


--
-- Name: idx_pcp_product_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_pcp_product_id ON TENANT_SCHEMA_PLACEHOLDER.product_commission_policy USING btree (product_id);


--
-- Name: idx_pcp_tenant_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_pcp_tenant_id ON TENANT_SCHEMA_PLACEHOLDER.product_commission_policy USING btree (tenant_id);


--
-- Name: idx_playbacks_room_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_playbacks_room_id ON TENANT_SCHEMA_PLACEHOLDER.playbacks USING btree (room_id);


--
-- Name: idx_playbacks_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_playbacks_status ON TENANT_SCHEMA_PLACEHOLDER.playbacks USING btree (status);


--
-- Name: idx_playbacks_visibility; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_playbacks_visibility ON TENANT_SCHEMA_PLACEHOLDER.playbacks USING btree (visibility);


--
-- Name: idx_product_reviews_created_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_product_reviews_created_at ON TENANT_SCHEMA_PLACEHOLDER.product_reviews USING btree (created_at DESC);


--
-- Name: idx_product_reviews_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_product_reviews_member_id ON TENANT_SCHEMA_PLACEHOLDER.product_reviews USING btree (member_id);


--
-- Name: idx_product_reviews_order_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_product_reviews_order_id ON TENANT_SCHEMA_PLACEHOLDER.product_reviews USING btree (order_id);


--
-- Name: idx_product_reviews_product_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_product_reviews_product_id ON TENANT_SCHEMA_PLACEHOLDER.product_reviews USING btree (product_id);


--
-- Name: idx_product_reviews_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_product_reviews_status ON TENANT_SCHEMA_PLACEHOLDER.product_reviews USING btree (status);


--
-- Name: idx_promoters_invite_code; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_promoters_invite_code ON TENANT_SCHEMA_PLACEHOLDER.promoters USING btree (invite_code);


--
-- Name: idx_promoters_parent_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_promoters_parent_id ON TENANT_SCHEMA_PLACEHOLDER.promoters USING btree (parent_id);


--
-- Name: idx_red_packet_claims_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_red_packet_claims_member_id ON TENANT_SCHEMA_PLACEHOLDER.red_packet_claims USING btree (member_id);


--
-- Name: idx_red_packet_claims_packet_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_red_packet_claims_packet_id ON TENANT_SCHEMA_PLACEHOLDER.red_packet_claims USING btree (red_packet_id);


--
-- Name: idx_red_packets_room_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_red_packets_room_id ON TENANT_SCHEMA_PLACEHOLDER.red_packets USING btree (room_id);


--
-- Name: idx_red_packets_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_red_packets_status ON TENANT_SCHEMA_PLACEHOLDER.red_packets USING btree (status);


--
-- Name: idx_rtc_participants_session; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_participants_session ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_participants USING btree (session_id);


--
-- Name: idx_rtc_participants_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_participants_status ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_participants USING btree (session_id, status);


--
-- Name: idx_rtc_participants_user; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_participants_user ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_participants USING btree (user_id);


--
-- Name: idx_rtc_requests_expires_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_requests_expires_at ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests USING btree (expires_at);


--
-- Name: idx_rtc_requests_room_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_requests_room_status ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests USING btree (room_id, status);


--
-- Name: idx_rtc_requests_tenant_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_requests_tenant_id ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests USING btree (tenant_id);


--
-- Name: idx_rtc_requests_user; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_requests_user ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_requests USING btree (user_id);


--
-- Name: idx_rtc_sessions_invite_code; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_sessions_invite_code ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_sessions USING btree (invite_code);


--
-- Name: idx_rtc_sessions_room_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_sessions_room_status ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_sessions USING btree (room_id, status);


--
-- Name: idx_rtc_sessions_tenant_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_rtc_sessions_tenant_id ON TENANT_SCHEMA_PLACEHOLDER.live_rtc_sessions USING btree (tenant_id);


--
-- Name: idx_seckill_activities_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_seckill_activities_status ON TENANT_SCHEMA_PLACEHOLDER.seckill_activities USING btree (status);


--
-- Name: idx_seckill_activities_time; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_seckill_activities_time ON TENANT_SCHEMA_PLACEHOLDER.seckill_activities USING btree (start_time, end_time);


--
-- Name: idx_seckill_orders_member; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_seckill_orders_member ON TENANT_SCHEMA_PLACEHOLDER.seckill_orders USING btree (activity_id, seckill_product_id, member_id);


--
-- Name: idx_seckill_products_activity_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_seckill_products_activity_id ON TENANT_SCHEMA_PLACEHOLDER.seckill_products USING btree (activity_id);


--
-- Name: idx_seckill_products_product_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_seckill_products_product_id ON TENANT_SCHEMA_PLACEHOLDER.seckill_products USING btree (product_id);


--
-- Name: idx_sensitive_words_unique; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE UNIQUE INDEX idx_sensitive_words_unique ON TENANT_SCHEMA_PLACEHOLDER.sensitive_words USING btree (word, COALESCE(room_id, ''::character varying));


--
-- Name: idx_share_records_created_at; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_share_records_created_at ON TENANT_SCHEMA_PLACEHOLDER.share_records USING btree (created_at DESC);


--
-- Name: idx_share_records_promoter_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_share_records_promoter_id ON TENANT_SCHEMA_PLACEHOLDER.share_records USING btree (promoter_id);


--
-- Name: idx_share_records_promoter_type; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_share_records_promoter_type ON TENANT_SCHEMA_PLACEHOLDER.share_records USING btree (promoter_id, share_type);


--
-- Name: idx_share_records_share_type; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_share_records_share_type ON TENANT_SCHEMA_PLACEHOLDER.share_records USING btree (share_type);


--
-- Name: idx_share_records_target_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_share_records_target_id ON TENANT_SCHEMA_PLACEHOLDER.share_records USING btree (target_id);


--
-- Name: idx_shop_diy_configs_tenant; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_shop_diy_configs_tenant ON TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs USING btree (tenant_id);


--
-- Name: idx_shop_diy_configs_type; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_shop_diy_configs_type ON TENANT_SCHEMA_PLACEHOLDER.shop_diy_configs USING btree (config_type);


--
-- Name: idx_traffic_detail_group; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_traffic_detail_group ON TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail USING btree (group_id);


--
-- Name: idx_traffic_detail_room; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_traffic_detail_room ON TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail USING btree (room_id);


--
-- Name: idx_traffic_detail_time; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_traffic_detail_time ON TENANT_SCHEMA_PLACEHOLDER.room_traffic_detail USING btree (time_point);


--
-- Name: idx_user_addresses_user_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_user_addresses_user_id ON TENANT_SCHEMA_PLACEHOLDER.user_addresses USING btree (user_id);


--
-- Name: idx_user_collections_user_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_user_collections_user_id ON TENANT_SCHEMA_PLACEHOLDER.user_collections USING btree (user_id);


--
-- Name: idx_user_coupons_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_user_coupons_status ON TENANT_SCHEMA_PLACEHOLDER.user_coupons USING btree (user_id, status);


--
-- Name: idx_user_coupons_user_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_user_coupons_user_id ON TENANT_SCHEMA_PLACEHOLDER.user_coupons USING btree (user_id);


--
-- Name: idx_user_groups_is_enabled; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_user_groups_is_enabled ON TENANT_SCHEMA_PLACEHOLDER.user_groups USING btree (is_enabled);


--
-- Name: idx_user_groups_type; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_user_groups_type ON TENANT_SCHEMA_PLACEHOLDER.user_groups USING btree (type);


--
-- Name: idx_watch_reward_records_member_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_watch_reward_records_member_id ON TENANT_SCHEMA_PLACEHOLDER.watch_reward_records USING btree (member_id);


--
-- Name: idx_watch_reward_records_reward_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_watch_reward_records_reward_id ON TENANT_SCHEMA_PLACEHOLDER.watch_reward_records USING btree (reward_id);


--
-- Name: idx_watch_reward_records_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_watch_reward_records_status ON TENANT_SCHEMA_PLACEHOLDER.watch_reward_records USING btree (status);


--
-- Name: idx_watch_rewards_room_id; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_watch_rewards_room_id ON TENANT_SCHEMA_PLACEHOLDER.watch_rewards USING btree (room_id);


--
-- Name: idx_watch_rewards_status; Type: INDEX; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

CREATE INDEX idx_watch_rewards_status ON TENANT_SCHEMA_PLACEHOLDER.watch_rewards USING btree (status);


--
-- Name: auto_tag_rules auto_tag_rules_tag_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.auto_tag_rules
    ADD CONSTRAINT auto_tag_rules_tag_id_fkey FOREIGN KEY (tag_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.user_tags(id) ON DELETE CASCADE;


--
-- Name: complaint_operation_logs fk_complaint_logs_complaint; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_operation_logs
    ADD CONSTRAINT fk_complaint_logs_complaint FOREIGN KEY (complaint_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: complaint_media fk_complaint_media_complaint; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_media
    ADD CONSTRAINT fk_complaint_media_complaint FOREIGN KEY (complaint_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: complaint_notifications fk_complaint_notifications_complaint; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_notifications
    ADD CONSTRAINT fk_complaint_notifications_complaint FOREIGN KEY (complaint_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: complaint_orders fk_complaint_orders_complaint; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.complaint_orders
    ADD CONSTRAINT fk_complaint_orders_complaint FOREIGN KEY (complaint_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: group_activities group_activities_group_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.group_activities
    ADD CONSTRAINT group_activities_group_id_fkey FOREIGN KEY (group_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.user_groups(id) ON DELETE CASCADE;


--
-- Name: group_members group_members_group_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.group_members
    ADD CONSTRAINT group_members_group_id_fkey FOREIGN KEY (group_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.user_groups(id) ON DELETE CASCADE;


--
-- Name: group_members group_members_member_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.group_members
    ADD CONSTRAINT group_members_member_id_fkey FOREIGN KEY (member_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.members(id) ON DELETE CASCADE;


--
-- Name: groupon_groups groupon_groups_activity_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.groupon_groups
    ADD CONSTRAINT groupon_groups_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.groupon_activities(id);


--
-- Name: groupon_members groupon_members_group_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.groupon_members
    ADD CONSTRAINT groupon_members_group_id_fkey FOREIGN KEY (group_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.groupon_groups(id);


--
-- Name: live_room_schemes live_room_schemes_room_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.live_room_schemes
    ADD CONSTRAINT live_room_schemes_room_id_fkey FOREIGN KEY (room_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.live_rooms(id) ON DELETE CASCADE;


--
-- Name: member_tags member_tags_member_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.member_tags
    ADD CONSTRAINT member_tags_member_id_fkey FOREIGN KEY (member_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.members(id) ON DELETE CASCADE;


--
-- Name: member_tags member_tags_tag_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.member_tags
    ADD CONSTRAINT member_tags_tag_id_fkey FOREIGN KEY (tag_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.user_tags(id) ON DELETE CASCADE;


--
-- Name: playbacks playbacks_room_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.playbacks
    ADD CONSTRAINT playbacks_room_id_fkey FOREIGN KEY (room_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.live_rooms(id) ON DELETE CASCADE;


--
-- Name: seckill_products seckill_products_activity_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.seckill_products
    ADD CONSTRAINT seckill_products_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.seckill_activities(id);


--
-- Name: watch_reward_records watch_reward_records_reward_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.watch_reward_records
    ADD CONSTRAINT watch_reward_records_reward_id_fkey FOREIGN KEY (reward_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.watch_rewards(id) ON DELETE CASCADE;


--
-- Name: watch_rewards watch_rewards_room_id_fkey; Type: FK CONSTRAINT; Schema: TENANT_SCHEMA_PLACEHOLDER; Owner: live_user
--

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.watch_rewards
    ADD CONSTRAINT watch_rewards_room_id_fkey FOREIGN KEY (room_id) REFERENCES TENANT_SCHEMA_PLACEHOLDER.live_rooms(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict 9xIzSJTqr77QNpONDbBWX5DkkmPRgL81WYml3hyOYO1iXZCMzpdhUBkgW2iwBb8

