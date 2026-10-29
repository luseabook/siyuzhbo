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
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    tenant_id character varying(64) NOT NULL,
    product_id character varying(36) NOT NULL,
    enabled boolean DEFAULT false,
    first_rate numeric(5,2) DEFAULT 0,
    second_rate numeric(5,2) DEFAULT 0,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT product_commission_policy_first_rate_check CHECK (((first_rate >= (0)::numeric) AND (first_rate <= (100)::numeric))),
    CONSTRAINT product_commission_policy_second_rate_check CHECK (((second_rate >= (0)::numeric) AND (second_rate <= (100)::numeric))),
    CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id)
);


ALTER TABLE TENANT_SCHEMA_PLACEHOLDER.product_commission_policy OWNER TO live_user;

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE TENANT_SCHEMA_PLACEHOLDER.product_commission_policy TO live_user;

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
    product_id character varying(36),
    product_type character varying(20) DEFAULT 'internal'::character varying,
    external_url character varying(1000),
    external_title character varying(255),
    external_image character varying(500),
    external_price character varying(64),
    sort integer DEFAULT 0,
    is_online boolean DEFAULT true,
    is_explaining boolean DEFAULT false,
    sales_count integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    in_cart boolean DEFAULT false,
    is_sold_out boolean DEFAULT false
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
    updated_at timestamp with time zone DEFAULT now(),
    UNIQUE (tenant_id, config_type)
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


-- ============================================
-- Missing tables from migration 046
-- ============================================

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.attachment_categories (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    parent_id character varying(36),
    sort integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now()
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.attachment_categories
    ADD CONSTRAINT attachment_categories_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.attachments (
    id character varying(36) NOT NULL,
    category_id character varying(36),
    name character varying(200) NOT NULL,
    url text NOT NULL,
    file_type character varying(20) NOT NULL,
    file_size bigint DEFAULT 0,
    mime_type character varying(100) DEFAULT ''::character varying,
    width integer DEFAULT 0,
    height integer DEFAULT 0,
    created_at timestamp with time zone DEFAULT now()
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.attachments
    ADD CONSTRAINT attachments_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.wechat_merchant_accounts (
    id character varying(36) DEFAULT gen_random_uuid()::text NOT NULL,
    name character varying(100) NOT NULL,
    app_id character varying(100) NOT NULL,
    mch_id character varying(50) NOT NULL,
    api_key text NOT NULL,
    api_key_v3 text,
    serial_no character varying(100),
    private_key text,
    certificate text,
    platform_public_key text,
    platform_serial_no character varying(100),
    notify_url character varying(500),
    weight integer DEFAULT 1,
    enabled boolean DEFAULT true,
    is_deleted boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    deleted_at timestamp without time zone
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.wechat_merchant_accounts
    ADD CONSTRAINT wechat_merchant_accounts_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.huifu_merchant_accounts (
    id character varying(36) DEFAULT gen_random_uuid()::text NOT NULL,
    name character varying(100) NOT NULL,
    sys_id character varying(50) NOT NULL,
    product_id character varying(50) NOT NULL,
    huifu_id character varying(50) NOT NULL,
    private_key text NOT NULL,
    public_key text NOT NULL,
    notify_url character varying(500),
    sub_appid character varying(100),
    weight integer DEFAULT 1,
    enabled boolean DEFAULT true,
    is_deleted boolean DEFAULT false,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    deleted_at timestamp without time zone
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.huifu_merchant_accounts
    ADD CONSTRAINT huifu_merchant_accounts_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.payment_router_config (
    id character varying(36) DEFAULT gen_random_uuid()::text NOT NULL,
    selection_strategy character varying(20) DEFAULT 'random',
    random_amount_enabled boolean DEFAULT false,
    random_amount_min integer DEFAULT 1,
    random_amount_max integer DEFAULT 50,
    random_amount_mode character varying(10) DEFAULT 'reduce',
    auto_disable_enabled boolean DEFAULT false,
    auto_disable_threshold numeric(5,2) DEFAULT 0.80,
    cooldown_enabled boolean DEFAULT false,
    cooldown_seconds integer DEFAULT 60,
    daily_limit_per_user integer DEFAULT 10,
    new_merchant_protection boolean DEFAULT true,
    new_merchant_days integer DEFAULT 7,
    new_merchant_max_amount numeric(12,2) DEFAULT 500.00,
    new_merchant_daily_limit numeric(12,2) DEFAULT 5000.00,
    night_mode_enabled boolean DEFAULT false,
    night_mode_start character varying(5) DEFAULT '01:00',
    night_mode_end character varying(5) DEFAULT '05:00',
    night_mode_max_amount numeric(12,2) DEFAULT 200.00,
    max_retry_count integer DEFAULT 3,
    round_robin_index integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.payment_router_config
    ADD CONSTRAINT payment_router_config_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.merchant_payment_stats (
    id character varying(36) DEFAULT gen_random_uuid()::text NOT NULL,
    merchant_id character varying(36) NOT NULL,
    date date NOT NULL,
    total_count integer DEFAULT 0,
    success_count integer DEFAULT 0,
    failure_count integer DEFAULT 0,
    total_amount numeric(12,2) DEFAULT 0,
    success_amount numeric(12,2) DEFAULT 0,
    success_rate numeric(5,4) DEFAULT 0,
    daily_limit_usage numeric(5,4) DEFAULT 0,
    last_fail_reason text,
    risk_score integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.merchant_payment_stats
    ADD CONSTRAINT merchant_payment_stats_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.user_payment_behavior (
    id character varying(36) DEFAULT gen_random_uuid()::text NOT NULL,
    user_id character varying(100) NOT NULL,
    date date NOT NULL,
    payment_count integer DEFAULT 0,
    total_amount numeric(12,2) DEFAULT 0,
    last_payment_at timestamp without time zone,
    last_client_ip character varying(50),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.user_payment_behavior
    ADD CONSTRAINT user_payment_behavior_pkey PRIMARY KEY (id);

CREATE TABLE IF NOT EXISTS TENANT_SCHEMA_PLACEHOLDER.merchant_audit_logs (
    id character varying(36) DEFAULT gen_random_uuid()::text NOT NULL,
    merchant_id character varying(36) NOT NULL,
    action character varying(50) NOT NULL,
    operator_id character varying(36),
    old_value jsonb,
    new_value jsonb,
    created_at timestamp without time zone DEFAULT now()
);

ALTER TABLE ONLY TENANT_SCHEMA_PLACEHOLDER.merchant_audit_logs
    ADD CONSTRAINT merchant_audit_logs_pkey PRIMARY KEY (id);

-- ============================================
-- Performance indexes
-- ============================================

-- orders
CREATE INDEX IF NOT EXISTS idx_orders_member_id ON TENANT_SCHEMA_PLACEHOLDER.orders (member_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON TENANT_SCHEMA_PLACEHOLDER.orders (status);
CREATE INDEX IF NOT EXISTS idx_orders_room_id ON TENANT_SCHEMA_PLACEHOLDER.orders (room_id);
CREATE INDEX IF NOT EXISTS idx_orders_promoter_id ON TENANT_SCHEMA_PLACEHOLDER.orders (promoter_id);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON TENANT_SCHEMA_PLACEHOLDER.orders (created_at);

-- order_items
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON TENANT_SCHEMA_PLACEHOLDER.order_items (order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON TENANT_SCHEMA_PLACEHOLDER.order_items (product_id);

-- products
CREATE INDEX IF NOT EXISTS idx_products_category_id ON TENANT_SCHEMA_PLACEHOLDER.products (category_id);
CREATE INDEX IF NOT EXISTS idx_products_status ON TENANT_SCHEMA_PLACEHOLDER.products (status);
CREATE INDEX IF NOT EXISTS idx_pcp_tenant_id ON TENANT_SCHEMA_PLACEHOLDER.product_commission_policy (tenant_id);
CREATE INDEX IF NOT EXISTS idx_pcp_product_id ON TENANT_SCHEMA_PLACEHOLDER.product_commission_policy (product_id);

-- live_rooms
CREATE INDEX IF NOT EXISTS idx_live_rooms_status ON TENANT_SCHEMA_PLACEHOLDER.live_rooms (status);

-- members
CREATE INDEX IF NOT EXISTS idx_members_phone ON TENANT_SCHEMA_PLACEHOLDER.members (phone);
CREATE INDEX IF NOT EXISTS idx_members_spread_uid ON TENANT_SCHEMA_PLACEHOLDER.members (spread_uid);
CREATE INDEX IF NOT EXISTS idx_members_wx_mp_openid ON TENANT_SCHEMA_PLACEHOLDER.members (wx_mp_openid);

-- commissions
CREATE INDEX IF NOT EXISTS idx_commissions_order_id ON TENANT_SCHEMA_PLACEHOLDER.commissions (order_id);
CREATE INDEX IF NOT EXISTS idx_commissions_promoter_id ON TENANT_SCHEMA_PLACEHOLDER.commissions (promoter_id);
CREATE INDEX IF NOT EXISTS idx_commissions_user_id ON TENANT_SCHEMA_PLACEHOLDER.commissions (user_id);
CREATE INDEX IF NOT EXISTS idx_commissions_status ON TENANT_SCHEMA_PLACEHOLDER.commissions (status);

-- brokerages
CREATE INDEX IF NOT EXISTS idx_brokerages_promoter_id ON TENANT_SCHEMA_PLACEHOLDER.brokerages (promoter_id);
CREATE INDEX IF NOT EXISTS idx_brokerages_user_id ON TENANT_SCHEMA_PLACEHOLDER.brokerages (user_id);

-- room_products
CREATE INDEX IF NOT EXISTS idx_room_products_room_id ON TENANT_SCHEMA_PLACEHOLDER.room_products (room_id);
CREATE INDEX IF NOT EXISTS idx_room_products_product_id ON TENANT_SCHEMA_PLACEHOLDER.room_products (product_id);

-- room_comments
CREATE INDEX IF NOT EXISTS idx_room_comments_room_id ON TENANT_SCHEMA_PLACEHOLDER.room_comments (room_id);
CREATE INDEX IF NOT EXISTS idx_room_comments_member_id ON TENANT_SCHEMA_PLACEHOLDER.room_comments (member_id);

-- room_users
CREATE INDEX IF NOT EXISTS idx_room_users_room_id ON TENANT_SCHEMA_PLACEHOLDER.room_users (room_id);

-- cart_items
CREATE INDEX IF NOT EXISTS idx_cart_items_user_id ON TENANT_SCHEMA_PLACEHOLDER.cart_items (user_id);

-- carts
CREATE INDEX IF NOT EXISTS idx_carts_member_id ON TENANT_SCHEMA_PLACEHOLDER.carts (member_id);

-- refunds
CREATE INDEX IF NOT EXISTS idx_refunds_order_id ON TENANT_SCHEMA_PLACEHOLDER.refunds (order_id);
CREATE INDEX IF NOT EXISTS idx_refunds_member_id ON TENANT_SCHEMA_PLACEHOLDER.refunds (member_id);

-- after_sales
CREATE INDEX IF NOT EXISTS idx_after_sales_order_id ON TENANT_SCHEMA_PLACEHOLDER.after_sales (order_id);
CREATE INDEX IF NOT EXISTS idx_after_sales_member_id ON TENANT_SCHEMA_PLACEHOLDER.after_sales (member_id);
CREATE INDEX IF NOT EXISTS idx_after_sales_status ON TENANT_SCHEMA_PLACEHOLDER.after_sales (status);

-- payment_records
CREATE INDEX IF NOT EXISTS idx_payment_records_order_id ON TENANT_SCHEMA_PLACEHOLDER.payment_records (order_id);
CREATE INDEX IF NOT EXISTS idx_payment_records_status ON TENANT_SCHEMA_PLACEHOLDER.payment_records (status);

-- red_packets
CREATE INDEX IF NOT EXISTS idx_red_packets_room_id ON TENANT_SCHEMA_PLACEHOLDER.red_packets (room_id);
CREATE INDEX IF NOT EXISTS idx_red_packets_status ON TENANT_SCHEMA_PLACEHOLDER.red_packets (status);

-- stock_locks
CREATE INDEX IF NOT EXISTS idx_stock_locks_order_id ON TENANT_SCHEMA_PLACEHOLDER.stock_locks (order_id);
CREATE INDEX IF NOT EXISTS idx_stock_locks_product_id ON TENANT_SCHEMA_PLACEHOLDER.stock_locks (product_id);
CREATE INDEX IF NOT EXISTS idx_stock_locks_status_expire ON TENANT_SCHEMA_PLACEHOLDER.stock_locks (status, expire_at);

-- collections
CREATE INDEX IF NOT EXISTS idx_collections_member_product ON TENANT_SCHEMA_PLACEHOLDER.collections (member_id, product_id);

-- member_coupons / user_coupons
CREATE INDEX IF NOT EXISTS idx_user_coupons_member_id ON TENANT_SCHEMA_PLACEHOLDER.user_coupons (user_id);
CREATE INDEX IF NOT EXISTS idx_user_coupons_coupon_id ON TENANT_SCHEMA_PLACEHOLDER.user_coupons (coupon_id);

-- playbacks
CREATE INDEX IF NOT EXISTS idx_playbacks_room_id ON TENANT_SCHEMA_PLACEHOLDER.playbacks (room_id);

-- extracts
CREATE INDEX IF NOT EXISTS idx_extracts_promoter_id ON TENANT_SCHEMA_PLACEHOLDER.extracts (promoter_id);

-- watch_reward_records
CREATE INDEX IF NOT EXISTS idx_watch_reward_records_room_member ON TENANT_SCHEMA_PLACEHOLDER.watch_reward_records (room_id, member_id);

-- seckill_products
CREATE INDEX IF NOT EXISTS idx_seckill_products_activity_id ON TENANT_SCHEMA_PLACEHOLDER.seckill_products (activity_id);

-- groupon_groups
CREATE INDEX IF NOT EXISTS idx_groupon_groups_activity_id ON TENANT_SCHEMA_PLACEHOLDER.groupon_groups (activity_id);

-- wechat_merchant_accounts
CREATE UNIQUE INDEX IF NOT EXISTS idx_wechat_merchant_mch_id_unique ON TENANT_SCHEMA_PLACEHOLDER.wechat_merchant_accounts (mch_id) WHERE is_deleted = false;
CREATE INDEX IF NOT EXISTS idx_wechat_merchant_enabled ON TENANT_SCHEMA_PLACEHOLDER.wechat_merchant_accounts (enabled) WHERE is_deleted = false;
CREATE INDEX IF NOT EXISTS idx_attachments_category ON TENANT_SCHEMA_PLACEHOLDER.attachments (category_id);
CREATE INDEX IF NOT EXISTS idx_attachments_type ON TENANT_SCHEMA_PLACEHOLDER.attachments (file_type);
CREATE INDEX IF NOT EXISTS idx_attachments_created ON TENANT_SCHEMA_PLACEHOLDER.attachments (created_at DESC);

-- merchant_payment_stats
CREATE UNIQUE INDEX IF NOT EXISTS idx_merchant_stats_merchant_date ON TENANT_SCHEMA_PLACEHOLDER.merchant_payment_stats (merchant_id, date);
CREATE INDEX IF NOT EXISTS idx_merchant_stats_date ON TENANT_SCHEMA_PLACEHOLDER.merchant_payment_stats (date);

-- user_payment_behavior
CREATE UNIQUE INDEX IF NOT EXISTS idx_user_behavior_user_date ON TENANT_SCHEMA_PLACEHOLDER.user_payment_behavior (user_id, date);
CREATE INDEX IF NOT EXISTS idx_user_behavior_user ON TENANT_SCHEMA_PLACEHOLDER.user_payment_behavior (user_id);

-- merchant_audit_logs
CREATE INDEX IF NOT EXISTS idx_audit_logs_merchant ON TENANT_SCHEMA_PLACEHOLDER.merchant_audit_logs (merchant_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON TENANT_SCHEMA_PLACEHOLDER.merchant_audit_logs (created_at);

-- complaints
CREATE INDEX IF NOT EXISTS idx_complaints_state ON TENANT_SCHEMA_PLACEHOLDER.complaints (complaint_state);
CREATE INDEX IF NOT EXISTS idx_complaints_operator ON TENANT_SCHEMA_PLACEHOLDER.complaints (assigned_operator_id);
