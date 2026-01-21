--
-- PostgreSQL database dump
--

\restrict vT60n2IoHO4rvghL4eXmOcc9uxWkssgzJd4kqnk1kfayGKqwyDHqgb4wLeVHfx1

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
-- Name: tenant_69947e17bf10cf53de12a6082a1fe610; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA tenant_69947e17bf10cf53de12a6082a1fe610;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: addresses; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.addresses (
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


--
-- Name: after_sale_logs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.after_sale_logs (
    id character varying(36) NOT NULL,
    after_sale_id character varying(36) NOT NULL,
    action character varying(50) NOT NULL,
    operator character varying(100),
    remark text,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: after_sales; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.after_sales (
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


--
-- Name: agent_level_tasks; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.agent_level_tasks (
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


--
-- Name: agent_levels; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.agent_levels (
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


--
-- Name: alipay_config; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.alipay_config (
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


--
-- Name: anchors; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.anchors (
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


--
-- Name: auto_tag_rules; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules (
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


--
-- Name: brands; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.brands (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    logo character varying(500),
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: brokerages; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.brokerages (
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


--
-- Name: capital_flows; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.capital_flows (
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


--
-- Name: cart_items; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.cart_items (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    quantity integer DEFAULT 1,
    selected boolean DEFAULT true,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: carts; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.carts (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    quantity integer DEFAULT 1 NOT NULL,
    selected boolean DEFAULT true,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: categories; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.categories (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    icon character varying(500),
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: collections; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.collections (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: commission_policies; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.commission_policies (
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


--
-- Name: commission_withdrawals; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.commission_withdrawals (
    id character varying(36) NOT NULL,
    commission_id character varying(36) NOT NULL,
    promoter_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    withdrawn_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: commissions; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.commissions (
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


--
-- Name: complaint_media; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.complaint_media (
    id character varying(36) NOT NULL,
    complaint_id character varying(64) NOT NULL,
    media_url text NOT NULL,
    media_type character varying(20) DEFAULT 'image'::character varying,
    local_path text,
    downloaded_at timestamp without time zone,
    download_error text,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: complaint_notifications; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications (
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


--
-- Name: complaint_operation_logs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs (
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


--
-- Name: complaint_orders; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders (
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


--
-- Name: complaint_quick_replies; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.complaint_quick_replies (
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


--
-- Name: complaints; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.complaints (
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


--
-- Name: coupons; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.coupons (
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


--
-- Name: distribution_settings; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.distribution_settings (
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


--
-- Name: diy_pages; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages (
    id character varying(64) NOT NULL,
    name character varying(100) NOT NULL,
    type character varying(20) DEFAULT 'custom'::character varying NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_published boolean DEFAULT false NOT NULL,
    is_home boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);


--
-- Name: express_companies; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.express_companies (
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


--
-- Name: extracts; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.extracts (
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


--
-- Name: feature_switch_configs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.feature_switch_configs (
    id character varying(50) DEFAULT 'default'::character varying NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);


--
-- Name: feedbacks; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks (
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


--
-- Name: finance_withdraws; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.finance_withdraws (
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


--
-- Name: freight_free_rules; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.freight_free_rules (
    id character varying(36) NOT NULL,
    template_id character varying(36) NOT NULL,
    regions jsonb NOT NULL,
    free_type character varying(20) NOT NULL,
    free_value numeric(10,2) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: freight_regions; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.freight_regions (
    id character varying(36) NOT NULL,
    template_id character varying(36) NOT NULL,
    regions jsonb NOT NULL,
    first_unit numeric(10,2) DEFAULT 1,
    first_price numeric(10,2) DEFAULT 0,
    continue_unit numeric(10,2) DEFAULT 1,
    continue_price numeric(10,2) DEFAULT 0,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: freight_templates; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.freight_templates (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    charge_type character varying(20) DEFAULT 'piece'::character varying NOT NULL,
    is_default boolean DEFAULT false,
    sort integer DEFAULT 0,
    no_delivery jsonb,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: group_activities; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.group_activities (
    id character varying(36) NOT NULL,
    group_id character varying(36) NOT NULL,
    activity_id character varying(36) NOT NULL,
    start_time timestamp without time zone NOT NULL,
    end_time timestamp without time zone NOT NULL,
    description character varying(500),
    status character varying(20) DEFAULT 'pending'::character varying,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: group_members; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.group_members (
    id character varying(36) NOT NULL,
    group_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    added_type character varying(20) DEFAULT 'manual'::character varying NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: groupon_activities; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.groupon_activities (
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


--
-- Name: groupon_groups; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups (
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


--
-- Name: groupon_members; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.groupon_members (
    id character varying(36) NOT NULL,
    group_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    is_leader boolean DEFAULT false,
    joined_at timestamp without time zone DEFAULT now()
);


--
-- Name: huifu_pay_config; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.huifu_pay_config (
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


--
-- Name: live_room_schemes; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.live_room_schemes (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    scheme character varying(500) NOT NULL,
    short_code character varying(50) NOT NULL,
    short_link character varying(200) NOT NULL,
    expire_time timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: live_rooms; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.live_rooms (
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


--
-- Name: live_rtc_participants; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_participants (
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


--
-- Name: live_rtc_requests; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests (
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


--
-- Name: live_rtc_sessions; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_sessions (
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


--
-- Name: member_coupons; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.member_coupons (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    coupon_id character varying(36) NOT NULL,
    status character varying(20) DEFAULT 'unused'::character varying,
    used_at timestamp without time zone,
    order_id character varying(36),
    expire_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: member_purchase_records; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.member_purchase_records (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    quantity integer NOT NULL,
    order_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: member_tags; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.member_tags (
    id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    tag_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: members; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.members (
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


--
-- Name: operators; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.operators (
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


--
-- Name: order_items; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.order_items (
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


--
-- Name: order_shipment_items; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.order_shipment_items (
    id character varying(36) NOT NULL,
    shipment_id character varying(36) NOT NULL,
    order_item_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: order_shipments; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.order_shipments (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    express_company character varying(100),
    express_no character varying(100),
    shipped_at timestamp without time zone DEFAULT now(),
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: order_status_logs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.order_status_logs (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    from_status character varying(20),
    to_status character varying(20) NOT NULL,
    operator character varying(100),
    remark text,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: orders; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.orders (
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


--
-- Name: payment_records; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.payment_records (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    order_no character varying(50) NOT NULL,
    amount numeric(10,2) NOT NULL,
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


--
-- Name: playbacks; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.playbacks (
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


--
-- Name: product_commission_policy; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.product_commission_policy (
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


--
-- Name: product_labels; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.product_labels (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    color character varying(20),
    sort integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: product_reviews; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews (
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


--
-- Name: product_skus; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.product_skus (
    id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_code character varying(100),
    spec_values jsonb,
    price numeric(10,2) NOT NULL,
    stock integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: products; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.products (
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


--
-- Name: promoter_levels; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.promoter_levels (
    id character varying(36) NOT NULL,
    name character varying(50) NOT NULL,
    commission_rate numeric(5,2) DEFAULT 10,
    level2_rate numeric(5,2) DEFAULT 5,
    sort_order integer DEFAULT 1,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: promoters; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.promoters (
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


--
-- Name: red_packet_claims; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.red_packet_claims (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    red_packet_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    claimed_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);


--
-- Name: red_packets; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.red_packets (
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


--
-- Name: refund_items; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.refund_items (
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


--
-- Name: refund_records; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.refund_records (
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


--
-- Name: refunds; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.refunds (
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


--
-- Name: reviews; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.reviews (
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


--
-- Name: robots; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.robots (
    id character varying(36) NOT NULL,
    nickname character varying(100) NOT NULL,
    avatar character varying(500),
    gender integer DEFAULT 1,
    content jsonb,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: roles; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.roles (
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


--
-- Name: room_anchors; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_anchors (
    id character varying(36) NOT NULL,
    room_id character varying(36) NOT NULL,
    anchor_id character varying(36) NOT NULL,
    is_online boolean DEFAULT false,
    joined_at timestamp without time zone DEFAULT now(),
    left_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: room_comments; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_comments (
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


--
-- Name: room_live_push_data; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data (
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


--
-- Name: COLUMN room_live_push_data.estimated_traffic_bytes; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.estimated_traffic_bytes IS '预估流量(字节) - 基于码率×时长计算';


--
-- Name: COLUMN room_live_push_data.actual_traffic_bytes; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.actual_traffic_bytes IS '实际流量(字节) - 从阿里云日志/账单获取';


--
-- Name: COLUMN room_live_push_data.avg_bitrate_kbps; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.avg_bitrate_kbps IS '平均码率(Kbps)';


--
-- Name: COLUMN room_live_push_data.width; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.width IS '视频宽度';


--
-- Name: COLUMN room_live_push_data.height; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.height IS '视频高度';


--
-- Name: COLUMN room_live_push_data.actual_sync_status; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.actual_sync_status IS '实际流量同步状态:0=未同步,1=同步中,2=已同步,3=同步失败';


--
-- Name: COLUMN room_live_push_data.actual_synced_at; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.actual_synced_at IS '实际流量同步时间';


--
-- Name: COLUMN room_live_push_data.billing_status; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.billing_status IS '扣费状态:0=未扣费,1=已扣费(预估),2=已扣费(实际)';


--
-- Name: COLUMN room_live_push_data.billed_at; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.billed_at IS '扣费时间';


--
-- Name: COLUMN room_live_push_data.billed_traffic_bytes; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.billed_traffic_bytes IS '已扣费流量(字节)';


--
-- Name: room_live_push_data_id_seq; Type: SEQUENCE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: room_live_push_data_id_seq; Type: SEQUENCE OWNED BY; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data_id_seq OWNED BY tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data.id;


--
-- Name: room_products; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_products (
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


--
-- Name: room_robots; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_robots (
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


--
-- Name: room_statistics; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_statistics (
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


--
-- Name: room_traffic_detail; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail (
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


--
-- Name: room_traffic_detail_id_seq; Type: SEQUENCE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: room_traffic_detail_id_seq; Type: SEQUENCE OWNED BY; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail_id_seq OWNED BY tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail.id;


--
-- Name: room_user_statuses; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_user_statuses (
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


--
-- Name: room_users; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.room_users (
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


--
-- Name: seckill_activities; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.seckill_activities (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    start_time timestamp without time zone NOT NULL,
    end_time timestamp without time zone NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying,
    sort_order integer DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: seckill_orders; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.seckill_orders (
    id character varying(36) NOT NULL,
    activity_id character varying(36) NOT NULL,
    seckill_product_id character varying(36) NOT NULL,
    member_id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    quantity integer NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: seckill_products; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.seckill_products (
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


--
-- Name: sensitive_words; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.sensitive_words (
    id character varying(36) NOT NULL,
    word character varying(100) NOT NULL,
    is_global boolean DEFAULT false,
    room_id character varying(36),
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: share_records; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.share_records (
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


--
-- Name: shop_configs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs (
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


--
-- Name: COLUMN shop_configs.jwt_operator_secret; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs.jwt_operator_secret IS '租户运营端JWT密钥';


--
-- Name: COLUMN shop_configs.jwt_user_secret; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs.jwt_user_secret IS '租户用户端JWT密钥';


--
-- Name: COLUMN shop_configs.jwt_operator_expire_hours; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs.jwt_operator_expire_hours IS '运营端JWT过期时间(小时)';


--
-- Name: COLUMN shop_configs.jwt_user_expire_hours; Type: COMMENT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COMMENT ON COLUMN tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs.jwt_user_expire_hours IS '用户端JWT过期时间(小时)';


--
-- Name: shop_diy_configs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs (
    id integer NOT NULL,
    tenant_id character varying(64) DEFAULT 'default'::character varying NOT NULL,
    config_type character varying(50) NOT NULL,
    config jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);


--
-- Name: shop_diy_configs_id_seq; Type: SEQUENCE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: shop_diy_configs_id_seq; Type: SEQUENCE OWNED BY; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs_id_seq OWNED BY tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs.id;


--
-- Name: site_traffic_log; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log (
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


--
-- Name: site_traffic_log_id_seq; Type: SEQUENCE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: site_traffic_log_id_seq; Type: SEQUENCE OWNED BY; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log_id_seq OWNED BY tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log.id;


--
-- Name: spec_templates; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.spec_templates (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    spec_values jsonb NOT NULL,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: spread_rebind_logs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.spread_rebind_logs (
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


--
-- Name: stock_locks; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.stock_locks (
    id character varying(36) NOT NULL,
    order_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    sku_id character varying(36),
    quantity integer NOT NULL,
    status character varying(20) DEFAULT 'locked'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    expire_at timestamp without time zone NOT NULL
);


--
-- Name: system_configs; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.system_configs (
    key character varying(100) NOT NULL,
    value text NOT NULL,
    description character varying(255),
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: tenant_traffic; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic (
    id integer NOT NULL,
    total_traffic bigint DEFAULT 0,
    used_traffic bigint DEFAULT 0,
    remaining_traffic bigint DEFAULT 0,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);


--
-- Name: tenant_traffic_id_seq; Type: SEQUENCE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: tenant_traffic_id_seq; Type: SEQUENCE OWNED BY; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER SEQUENCE tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic_id_seq OWNED BY tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic.id;


--
-- Name: user_addresses; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_addresses (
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


--
-- Name: user_brokerages; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_brokerages (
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


--
-- Name: user_collections; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_collections (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    product_id character varying(36) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: user_coupons; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_coupons (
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


--
-- Name: user_extracts; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_extracts (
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


--
-- Name: user_groups; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_groups (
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


--
-- Name: user_red_packets; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_red_packets (
    id character varying(36) NOT NULL,
    user_id character varying(36) NOT NULL,
    red_packet_id character varying(36) NOT NULL,
    amount numeric(10,2) NOT NULL,
    status character varying(20) DEFAULT 'received'::character varying,
    created_at timestamp without time zone DEFAULT now()
);


--
-- Name: user_tags; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.user_tags (
    id character varying(36) NOT NULL,
    name character varying(100) NOT NULL,
    color character varying(20),
    description character varying(500),
    user_count bigint DEFAULT 0,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


--
-- Name: watch_reward_records; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records (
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


--
-- Name: watch_rewards; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards (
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


--
-- Name: wechat_pay_config; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.wechat_pay_config (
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


--
-- Name: withdraws; Type: TABLE; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE TABLE tenant_69947e17bf10cf53de12a6082a1fe610.withdraws (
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


--
-- Name: room_live_push_data id; Type: DEFAULT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data ALTER COLUMN id SET DEFAULT nextval('tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data_id_seq'::regclass);


--
-- Name: room_traffic_detail id; Type: DEFAULT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail ALTER COLUMN id SET DEFAULT nextval('tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail_id_seq'::regclass);


--
-- Name: shop_diy_configs id; Type: DEFAULT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs ALTER COLUMN id SET DEFAULT nextval('tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs_id_seq'::regclass);


--
-- Name: site_traffic_log id; Type: DEFAULT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log ALTER COLUMN id SET DEFAULT nextval('tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log_id_seq'::regclass);


--
-- Name: tenant_traffic id; Type: DEFAULT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic ALTER COLUMN id SET DEFAULT nextval('tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic_id_seq'::regclass);


--
-- Data for Name: addresses; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.addresses (id, member_id, name, phone, province, city, district, detail, is_default, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: after_sale_logs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.after_sale_logs (id, after_sale_id, action, operator, remark, created_at) FROM stdin;
\.


--
-- Data for Name: after_sales; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.after_sales (id, after_sale_no, order_id, order_item_id, member_id, type, status, reason, description, images, refund_amount, product_id, product_name, product_img, sku_spec, price, quantity, processed_by, processed_at, process_remark, reject_reason, return_address, return_contact, return_phone, return_express_company, return_express_no, return_shipped_at, return_received_at, exchange_product_id, exchange_sku_id, exchange_express_company, exchange_express_no, exchange_shipped_at, refund_id, refunded_at, timeout_at, auto_approved, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: agent_level_tasks; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.agent_level_tasks (id, level_id, name, type, number, description, status, is_del, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: agent_levels; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.agent_levels (id, name, grade, icon, image, one_brokerage, two_brokerage, status, is_del, created_at, updated_at, upgrade_type, upgrade_sales, upgrade_orders, upgrade_sub_count) FROM stdin;
level_default	普通分销员	0	\N	\N	0.00	0.00	1	1	2025-12-30 17:15:08.477941	2025-12-30 18:00:36.731478	manual	0.00	0	0
level_silver	银牌分销员	1			1.00	0.50	1	1	2025-12-30 17:15:08.477941	2025-12-30 20:21:42.851509	manual	0.00	0	0
e2a85a75-7291-4b5e-96f7-a0f74db6e0f2	总监	1			2.00	3.00	0	1	2025-12-30 17:16:36.326342	2025-12-30 21:41:21.367837	manual	400.00	0	0
level_gold	金牌分销员	2	\N	\N	10.00	10.00	1	1	2025-12-30 17:15:08.477941	2025-12-30 21:41:23.167601	manual	0.00	0	0
913dfd69-5b88-40e2-ac26-02ddd147766c	总监	0			10.00	5.00	1	1	2026-01-04 16:01:35.000702	2026-01-04 16:11:48.446351	manual	0.00	0	0
002a17fc-de84-45b0-bd53-7a46b808f434	推广员	0			10.00	5.00	1	1	2026-01-04 16:02:01.540587	2026-01-04 16:11:51.312242	manual	0.00	0	0
\.


--
-- Data for Name: alipay_config; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.alipay_config (id, app_id, private_key, public_key, alipay_public_key, notify_url, return_url, sign_type, enabled, created_at, updated_at) FROM stdin;
default							RSA2	f	2026-01-01 14:58:43.740333	2026-01-01 14:58:43.740333
\.


--
-- Data for Name: anchors; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.anchors (id, name, avatar, phone, description, status, live_count, total_sales, total_viewers, created_at, updated_at) FROM stdin;
098fc79c-8f45-4625-ac07-aaca51b56c8d	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png			active	0	0.00	0	2025-12-27 04:49:27.317526	2025-12-28 02:00:37.084604
\.


--
-- Data for Name: auto_tag_rules; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules (id, name, tag_id, conditions, is_enabled, last_run_at, affected_count, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: brands; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.brands (id, name, logo, sort, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: brokerages; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.brokerages (id, promoter_id, order_id, order_no, amount, type, status, level, created_at, title, user_id, link_id, mark, frozen_time, thaw_time) FROM stdin;
\.


--
-- Data for Name: capital_flows; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.capital_flows (id, type, trading_type, amount, before_balance, after_balance, order_id, order_no, user_id, user_name, related_id, mark, created_at) FROM stdin;
\.


--
-- Data for Name: cart_items; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.cart_items (id, user_id, product_id, sku_id, quantity, selected, created_at, updated_at) FROM stdin;
001c21c8-b2ec-4f50-9aa2-37f49e9688cc	3a60a253f3c940ea8506959e437f2e84		\N	2	t	2026-01-07 00:43:48.720196	2026-01-07 00:44:09.61413
22d149b7-53e2-48b1-855d-8f2e0ac1120d	dfe2fdbf243ba22e4f966d44340fae59		\N	4	t	2026-01-07 11:17:34.573476	2026-01-07 11:34:19.484131
7d1133d7-1805-4f62-bb5c-055c8b848708	dfe2fdbf243ba22e4f966d44340fae59	8145ef73-4009-45ed-81f1-eff0b394b61c	\N	1	t	2026-01-07 11:40:42.300879	2026-01-07 11:40:42.300879
\.


--
-- Data for Name: carts; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.carts (id, member_id, product_id, sku_id, quantity, selected, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: categories; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.categories (id, name, icon, sort, created_at, updated_at) FROM stdin;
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
-- Data for Name: collections; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.collections (id, member_id, product_id, created_at) FROM stdin;
\.


--
-- Data for Name: commission_policies; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.commission_policies (id, name, description, level1_rate, level2_rate, team_rate, director_rate, is_default, status, created_at, updated_at) FROM stdin;
5db278e9-0551-4c3b-9d5e-e58820f9e097	测试		10.00	5.00	0.00	0.00	f	1	2025-12-29 11:17:14.141274	2025-12-29 11:17:14.141274
\.


--
-- Data for Name: commission_withdrawals; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.commission_withdrawals (id, commission_id, promoter_id, amount, status, withdrawn_at, created_at) FROM stdin;
\.


--
-- Data for Name: commissions; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.commissions (id, order_id, promoter_id, amount, rate, status, settled_at, created_at, order_no, promoter_name, order_amount, commission_rate, level, user_id, user_name, user_avatar, from_user_id, from_user_name, title, pm) FROM stdin;
\.


--
-- Data for Name: complaint_media; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_media (id, complaint_id, media_url, media_type, local_path, downloaded_at, download_error, created_at) FROM stdin;
\.


--
-- Data for Name: complaint_notifications; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications (id, complaint_id, notification_type, target_operator_id, title, content, is_read, read_at, created_at) FROM stdin;
\.


--
-- Data for Name: complaint_operation_logs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs (id, complaint_id, operator_id, operator_name, operation_type, operation_content, operation_result, error_message, request_data, response_data, ip_address, user_agent, created_at) FROM stdin;
\.


--
-- Data for Name: complaint_orders; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders (id, complaint_id, transaction_id, out_trade_no, order_id, order_amount, order_status, refund_status, refund_id, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: complaint_quick_replies; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_quick_replies (id, title, content, category, sort_order, is_active, use_count, created_by, created_at, updated_at) FROM stdin;
qr_001	退款处理中	您好，您的退款申请我们已收到，正在为您处理中，请耐心等待。如有疑问请随时联系我们。	refund	1	t	0	\N	2026-01-08 04:58:26.466562	2026-01-08 04:58:26.466562
qr_002	退款已完成	您好，您的退款已处理完成，款项将在1-3个工作日内退回您的支付账户，请注意查收。	refund	2	t	0	\N	2026-01-08 04:58:26.466562	2026-01-08 04:58:26.466562
qr_003	商品质量问题	非常抱歉给您带来不好的购物体验，我们已记录您反馈的问题，会尽快为您处理。	quality	3	t	0	\N	2026-01-08 04:58:26.466562	2026-01-08 04:58:26.466562
qr_004	服务态度问题	非常抱歉给您带来不愉快的体验，我们会加强员工培训，感谢您的反馈。	service	4	t	0	\N	2026-01-08 04:58:26.466562	2026-01-08 04:58:26.466562
qr_005	通用回复	您好，感谢您的反馈，我们已收到您的投诉，会尽快为您处理，请耐心等待。	other	5	t	0	\N	2026-01-08 04:58:26.466562	2026-01-08 04:58:26.466562
\.


--
-- Data for Name: complaints; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.complaints (id, complaint_id, complaint_time, complaint_detail, complaint_state, payer_phone, payer_openid, problem_description, complainted_mchid, assigned_operator_id, assigned_operator_name, assigned_at, first_response_at, sla_deadline, sla_breached, sla_warning_sent, completed_at, completed_by, completed_by_name, last_synced_at, is_read, read_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: coupons; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.coupons (id, name, type, value, min_amount, total_count, used_count, per_limit, start_time, end_time, status, created_at, updated_at, min_price, receive_count, is_permanent, use_start_time, use_end_time, coupon_type, sort, total, remain, scope, scope_ids, description, receive_type, use_count, amount) FROM stdin;
\.


--
-- Data for Name: distribution_settings; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.distribution_settings (id, is_enabled, auto_become_promoter, become_promoter_condition, become_promoter_amount, commission_type, level1_rate, level2_rate, settlement_days, extract_min_price, extract_max_price, extract_fee_rate, extract_methods, created_at, updated_at) FROM stdin;
default	t	f	apply	0.00	percent	10.00	5.00	7	10.00	5000.00	0.00	["wechat"]	2025-12-26 03:37:32.036298	2025-12-26 03:37:32.036298
\.


--
-- Data for Name: diy_pages; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages (id, name, type, config, is_published, is_home, created_at, updated_at) FROM stdin;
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
-- Data for Name: express_companies; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.express_companies (id, name, code, logo, is_enabled, is_default, sort, created_at, updated_at) FROM stdin;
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
-- Data for Name: extracts; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.extracts (id, promoter_id, amount, status, remark, reject_reason, reviewed_by, reviewed_at, paid_at, created_at, updated_at, extract_type, bank_name, bank_code, alipay_code, wechat_no, real_name, fail_msg, fail_time, balance, user_id, user_name, user_phone, user_avatar, account_info, bank_address, wechat_code, qrcode_url) FROM stdin;
\.


--
-- Data for Name: feature_switch_configs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.feature_switch_configs (id, config, created_at, updated_at) FROM stdin;
default	{"enable_live": true, "review_mode": true, "enable_coupon": true, "enable_bargain": false, "enable_lottery": false, "enable_seckill": false, "enable_feedback": true, "enable_integral": false, "enable_newcomer": false, "enable_promotion": false, "enable_red_packet": true, "enable_combination": false, "enable_distribution": true, "enable_customer_service": false}	2025-12-29 07:22:57.757895+08	2026-01-08 21:56:01.193964+08
\.


--
-- Data for Name: feedbacks; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks (id, member_id, nickname, avatar, phone, type, content, images, contact, status, reply_content, replied_by, replied_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: finance_withdraws; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.finance_withdraws (id, promoter_id, amount, status, remark, reject_reason, payment_proof, reviewed_by, reviewed_at, paid_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: freight_free_rules; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.freight_free_rules (id, template_id, regions, free_type, free_value, created_at) FROM stdin;
29c3e6bc-418c-4eb2-a958-37f77159a37d	8da4fb8b-a733-4c39-beaa-37fdf475d57e	["全国"]	amount	99.00	2026-01-04 06:47:01.948238
\.


--
-- Data for Name: freight_regions; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.freight_regions (id, template_id, regions, first_unit, first_price, continue_unit, continue_price, created_at) FROM stdin;
be31b02b-d89a-4dc1-b49e-a6ed69b4181f	8da4fb8b-a733-4c39-beaa-37fdf475d57e	["全国"]	1.00	0.00	1.00	0.00	2026-01-04 06:47:01.944017
\.


--
-- Data for Name: freight_templates; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.freight_templates (id, name, charge_type, is_default, sort, no_delivery, created_at, updated_at) FROM stdin;
8da4fb8b-a733-4c39-beaa-37fdf475d57e	测试	piece	f	0	["山东省"]	2026-01-04 06:47:01.940044	2026-01-04 06:47:01.940044
\.


--
-- Data for Name: group_activities; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.group_activities (id, group_id, activity_id, start_time, end_time, description, status, created_at) FROM stdin;
\.


--
-- Data for Name: group_members; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.group_members (id, group_id, member_id, added_type, created_at) FROM stdin;
\.


--
-- Data for Name: groupon_activities; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_activities (id, name, product_id, sku_id, groupon_price, original_price, group_size, time_limit, stock, sold, limit_per_user, start_time, end_time, status, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: groupon_groups; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups (id, activity_id, leader_id, order_id, current_count, target_count, status, expire_at, success_at, created_at) FROM stdin;
\.


--
-- Data for Name: groupon_members; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_members (id, group_id, member_id, order_id, is_leader, joined_at) FROM stdin;
\.


--
-- Data for Name: huifu_pay_config; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.huifu_pay_config (id, sys_id, product_id, huifu_id, private_key, public_key, notify_url, sub_appid, enabled, created_at, updated_at) FROM stdin;
d1a2536f-a088-4a59-b087-0b1bb0258f8a	6666000186813834	PAYUN	6666000187372784	MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQCl6sdio1Hg20fNlI4+23Zi1AR6yNdO6K3PJL61FkBWtJtGIH6h0t8tWfzP+IsK1ItNqx8AIpnjbIsT+/G/xXU1TnMkAKOTT7kPmBXfMO9od7gNijKnHL2XvvHE+ZiiAMDSzHHXGt7abPeqeep5v6BW20M8VNnQvxqZzR6nNywgsGoZ3RxUNaolDc07d5Pm3OMqWZ25b9TJ8ucC7ro8vri4ScIEryjFGa4RFEZCh1h6jwcSfTiOR31tzPYEk/S6yhbNGvwpoyYRfWgNb/LqDHFdbph/iKiJhhWWUpRt/VnPvdcHYTOZIqatAiXEhOeriGTB5qxxtAjn//Vjlv+b49jLAgMBAAECggEAf7Om5wqhWJouN9MhcMvl4Mci84ZmAbwhGxBDIIoR1yqHYIBeNxtg3z0l0sSP8DQLTCprX+VB4MOIgEcomNvYDMFm6cz8GcQAwjnii7jUa+nJZdJ6jhkW7BbxaxRZIEfIIfdtn4x0/lVkgnf3uuF8/Z0hsOv2Ai80wDAaacWTV0xzMvBUVsopz9LfhZZxzpnro7/IfOYwCo+l2pmx+KAtnA+wfMd+uejo/D+++hoSP2sZ76uEMiXe5DA5YkLvd8jzIEj21fcbihngvqMBUGe1UCi0dvAX3M3ztgqcHj2okoZpjdoutme5bcx0EHxS6VkbFoDM5jXCY2gAHp7VpjKXYQKBgQDdIZvewFQ2wH+luRomjt2wU187oejgsWJEu0unqgd7gdRIHjFMLlgXW8e4nqGRiTDel6XfkwSguOQIbk5UZgVe0MC7qXq2laH0kvflabQHzgn3LBC0OInT3wHpddUU7hIo0uYrJxorUPWd0kARu13r7HkCulhjFkfIqSKYtTOVYwKBgQDAFFfRgx65kmPz7FgXVc5IgIqRCykj0ZiJ8shz/mjOiG+geBEibP/1I/QeLk0lTWdTvIQoGXfSK58tqcd4ThEvq+aqRZnwNq0KLUcEW+P64dqSu1VeSnB8HurUUTeH7FLLTfLvbqQGha+bIsE4XfN+9NBGn8klVMcbsWqGPWvfeQKBgQDdDAOsH8YPFU6EcwxZDuc8o5rHGYqZUbhRzIhMCgOAyr9ReBz/cjRM5Uo4mxoXSXS4jg8Z9vThVPFeHCXg6DrmFPcUoM4yRlGnEmMLySZVxvjfRAVOolXknUBkB44BZhpxBKFg8a2PL1bXdJznHM0+URyGRZClPFh1ld0nmbr+0QKBgEsP6B21Gu20OqFZLDe6TYnhycTS0rnvr6fBG/rQYg7MHKteIHwOkpwu97hPqdA5BncfxZmSElQsveDvZ0cpYuf5SoQh/P11sHu4o/cdHeOuHWeYE81sU7b9shFUx9mzTcurY5OT7j+qQKzkkRPBC2YCr93ZlZakIcc9tv5MxHopAoGAdtPb7/lBUEtWwPoY4GYFRk/nUvchbIfRWjW0t+fuaNZeYDPtvSm6/wFZLPr75/B7auiPDIsjJAbmZQnIDgVXKL3HipqVwtBcLVdS9VM1nMS/TwajVpnpmW/XAUS7ypC3U301hZ4vjXFS2nOVD21F+AkFs74NC8SlsIHyQ1WqlWg=	MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqrFKqagPffFDBrZZ5G3HRR3WfTGwm7/JdrkC8JukV1WKLL+MF+TrWQvigTuYW+KVK1ukKXfktCiOBIKy/am4k4SpmcEStPLFniNufV8xSPSho5BwH2dsOrFnBDDqWkGVjVp+BsBu8iF1MyuFpTt+kDuQe7qaE7IAVlT7YeCsup0cJMacDvQqeJjDrxUulf/N11Ez3lNHN9bk/PSxDg86vnUWeVKyfZaGQb80KRB6aGfQFKTW4G2USz9VCsMhcXEXPgLtsYLu43fR/fBM9WBfMQVXNW2W4JvDOaqOR/TKeATsbMZsZzBn101wIVjTTpfmy4kyNX3tOfwgXacQOGPISwIDAQAB	https://h5.hezechenxiu.cn/api/v1/payment/huifu/notify	wxdf483ef8b08a46d9	t	2026-01-08 05:20:29.947347	2026-01-08 06:07:33.358956
\.


--
-- Data for Name: live_room_schemes; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.live_room_schemes (id, room_id, scheme, short_code, short_link, expire_time, created_at) FROM stdin;
\.


--
-- Data for Name: live_rooms; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.live_rooms (id, name, cover, background, icon, description, type, display_mode, view_mode, password, status, scheduled_at, started_at, ended_at, view_count, like_count, sales_amount, order_count, enable_playback, is_visible, features, marquee, sign_in, sensitive_words, url_scheme, short_link, created_at, updated_at, anchor_id, use_rts) FROM stdin;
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
-- Data for Name: live_rtc_participants; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_participants (id, session_id, user_id, role, stream_id, status, video_enabled, audio_enabled, joined_at, left_at, created_at, updated_at) FROM stdin;
7b0a50d1-2d84-4758-a2a9-5ede32192ad6	bcc990fb-b9a7-422b-9be8-f47b5db981d4	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		disconnected	t	t	2025-12-27 23:51:35.565089	2025-12-27 23:52:25.185383	2025-12-27 23:51:35.565093	2025-12-27 23:52:25.185383
58e3411c-22c4-42a9-87f9-a81a3d3163fa	b4e7e7da-f747-4c81-ae48-41c6931306a0	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		disconnected	t	t	2025-12-27 23:52:25.958223	2025-12-27 23:52:28.664237	2025-12-27 23:52:25.958227	2025-12-27 23:52:28.664237
c9dd0961-6cd0-4cd4-8bbe-9e1fb14a4cf6	fa8271c9-2336-47af-aefb-c090238ce018	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		disconnected	t	t	2025-12-29 19:29:30.006525	2025-12-29 19:29:30.869187	2025-12-29 19:29:30.00653	2025-12-29 19:29:30.869187
ceeb523d-b7d0-4978-92b6-3ab5137ce7af	ff6fcb5f-3515-48c8-8735-013028710a98	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		disconnected	t	t	2025-12-29 19:39:37.175958	2025-12-29 19:39:56.894471	2025-12-29 19:39:37.175963	2025-12-29 19:39:56.894471
4c304f97-4381-43db-b7b2-887652939021	fa10b153-f6cd-4925-a593-133aefc6370b	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		connected	t	t	2025-12-31 15:44:46.055814	\N	2025-12-31 15:44:46.055817	2025-12-31 15:44:46.055817
74e30b20-3cca-4516-8ded-d108cd4a5e94	8deab83c-d8c2-4e0d-8226-e95ee012cea2	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		disconnected	t	t	2026-01-01 02:51:26.983514	2026-01-01 02:51:29.884092	2026-01-01 02:51:26.983518	2026-01-01 02:51:29.884092
e0d11110-29ac-4c51-bc91-7cb8311d3a7a	3e2b208b-d28b-4185-a12d-1efb6fce0793	cd423ff1-021f-4edb-b79a-916d797a1116	anchor		disconnected	t	t	2026-01-01 02:51:31.534928	2026-01-01 02:51:42.586903	2026-01-01 02:51:31.534932	2026-01-01 02:51:42.586903
\.


--
-- Data for Name: live_rtc_requests; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests (id, tenant_id, room_id, user_id, request_type, invite_code, status, processed_by, processed_at, reject_reason, expires_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: live_rtc_sessions; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_sessions (id, tenant_id, room_id, session_type, max_participants, status, anchor_user_id, anchor_stream_id, invite_code, invite_code_expires_at, started_at, ended_at, created_at, updated_at) FROM stdin;
bcc990fb-b9a7-422b-9be8-f47b5db981d4	69947e17bf10cf53de12a6082a1fe610	3b428f5e-8fba-4f11-9e4d-df24ffc1d7f6	one_to_one	2	ended	cd423ff1-021f-4edb-b79a-916d797a1116		VO5H1G	2025-12-28 00:02:11.56928	\N	2025-12-27 23:52:25.192557	2025-12-27 23:51:35.561123	2025-12-27 23:52:25.192557
b4e7e7da-f747-4c81-ae48-41c6931306a0	69947e17bf10cf53de12a6082a1fe610	3b428f5e-8fba-4f11-9e4d-df24ffc1d7f6	one_to_one	2	ended	cd423ff1-021f-4edb-b79a-916d797a1116			\N	\N	2025-12-27 23:52:28.667874	2025-12-27 23:52:25.954589	2025-12-27 23:52:28.667874
fa8271c9-2336-47af-aefb-c090238ce018	69947e17bf10cf53de12a6082a1fe610	cd0b0954-aee3-4bca-b238-48b38f0740f9	one_to_one	2	ended	cd423ff1-021f-4edb-b79a-916d797a1116			\N	\N	2025-12-29 19:29:30.876719	2025-12-29 19:29:30.002634	2025-12-29 19:29:30.876719
ff6fcb5f-3515-48c8-8735-013028710a98	69947e17bf10cf53de12a6082a1fe610	cd0b0954-aee3-4bca-b238-48b38f0740f9	one_to_one	2	ended	cd423ff1-021f-4edb-b79a-916d797a1116		LEFW8L	2025-12-29 19:49:50.797772	\N	2025-12-29 19:39:56.902505	2025-12-29 19:39:37.17228	2025-12-29 19:39:56.902505
fa10b153-f6cd-4925-a593-133aefc6370b	69947e17bf10cf53de12a6082a1fe610	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	one_to_one	2	waiting	cd423ff1-021f-4edb-b79a-916d797a1116			\N	\N	\N	2025-12-31 15:44:46.05214	2025-12-31 15:44:46.05214
8deab83c-d8c2-4e0d-8226-e95ee012cea2	69947e17bf10cf53de12a6082a1fe610	b02c46d0-2e5d-4414-991d-f515f0e1632a	one_to_one	2	ended	cd423ff1-021f-4edb-b79a-916d797a1116			\N	\N	2026-01-01 02:51:29.891445	2026-01-01 02:51:26.97971	2026-01-01 02:51:29.891445
3e2b208b-d28b-4185-a12d-1efb6fce0793	69947e17bf10cf53de12a6082a1fe610	b02c46d0-2e5d-4414-991d-f515f0e1632a	one_to_one	2	ended	cd423ff1-021f-4edb-b79a-916d797a1116		2UDFN8	2026-01-01 03:01:39.372419	\N	2026-01-01 02:51:42.590607	2026-01-01 02:51:31.533023	2026-01-01 02:51:42.590607
\.


--
-- Data for Name: member_coupons; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.member_coupons (id, member_id, coupon_id, status, used_at, order_id, expire_at, created_at) FROM stdin;
\.


--
-- Data for Name: member_purchase_records; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.member_purchase_records (id, member_id, product_id, quantity, order_id, created_at) FROM stdin;
\.


--
-- Data for Name: member_tags; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.member_tags (id, member_id, tag_id, created_at) FROM stdin;
\.


--
-- Data for Name: members; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.members (id, openid, unionid, nickname, avatar, phone, real_name, gender, birthday, level, total_spent, order_count, promoter_id, first_room_id, first_room_time, last_login_at, status, remark, created_at, updated_at, policy_id, brokerage_price, total_brokerage, agent_level, spread_uid, spread_time, spread_count, promoter_time, frozen_brokerage, withdraw_brokerage, is_promoter, wx_openid, wx_mp_openid, wx_unionid, wx_session_key, register_source, deleted_at, balance, invite_code) FROM stdin;
c59c4375-4da0-449e-a619-b85e2ed78b5d	\N	\N	张三	\N	\N	\N	1	\N	normal	0.00	0	\N	\N	\N	\N	active	\N	2025-12-30 22:33:04.621303	2025-12-30 22:33:04.621304	\N	0.00	0.00	\N	\N	\N	0	\N	0.00	0.00	0	\N	\N	\N	\N	\N	\N	0.00	\N
48f16341-182f-40a2-907f-569eb53f7ddc	\N	\N	111111	\N	\N	\N	0	\N	normal	0.00	0	\N	\N	\N	\N	active	\N	2025-12-30 22:33:33.589919	2025-12-30 22:33:33.589919	\N	0.00	0.00	\N	\N	\N	0	\N	0.00	0.00	0	\N	\N	\N	\N	\N	\N	0.00	\N
8bb37cc1-4a69-4817-a498-a19c6bc0074b	\N	\N	张三风	\N	\N	\N	1	\N	normal	0.00	0	\N	\N	\N	\N	active	\N	2025-12-30 22:33:11.077095	2025-12-30 22:36:37.621313	\N	0.00	0.00	\N	\N	\N	0	\N	0.00	0.00	0	\N	\N	\N	\N	\N	\N	0.00	\N
f3205410f9ff6545e2dd4bf42c6c1949	\N	\N	美女	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/0fd2d5d0-8a65-4f81-9058-174eb94a97d4.jpg	\N	\N	0	\N	normal	0.00	0	\N	\N	\N	\N	active	\N	2026-01-01 13:01:59.325235	2026-01-01 13:03:00.510442	\N	0.00	0.00	\N	\N	\N	0	\N	0.00	0.00	0	oO_eK7eeup8KMKgXQAYlZOE4oPMg	\N	o5JOf6JCGCCmyAQ2xDr8oOEhZ0cw	HW3dv2hp1YEPTCi+Xe9GhQ==	miniprogram	\N	0.00	\N
dc028e9f689445f36ad546585a5a1b96	\N	\N	WechatUser	\N	\N	\N	0	\N	silver	0.00	0	\N	\N	\N	\N	active	\N	2025-12-29 05:18:40.528369	2025-12-30 22:36:46.103473	\N	0.00	0.00	\N	\N	\N	0	\N	0.00	0.00	0	oHdWD1w0NspnO5z4QDIVs7xXlP0Q	\N		pG8UmA0z7TtwwQqcNvYE/w==	miniprogram	\N	0.00	\N
dfe2fdbf243ba22e4f966d44340fae59	oO_eK7ei3vx71DcpsE4thSyvqcLI	o5JOf6PszrA2smKXAJXO5KBjeqgE	罗伯特	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/19561a53-8bc2-45b7-ad2d-9454bb1d205f.jpg	18053376318	\N	1	\N	gold	0.00	0	\N	\N	\N	\N	active	\N	2025-12-30 23:59:18.464482	2026-01-07 23:22:13.490679	5db278e9-0551-4c3b-9d5e-e58820f9e097	0.00	0.00	\N	\N	\N	0	2026-01-07 23:21:11.682103	0.00	0.00	1	oO_eK7ei3vx71DcpsE4thSyvqcLI	\N	o5JOf6PszrA2smKXAJXO5KBjeqgE	lArBPGZKsTkVFgqwlgmLLA==	miniprogram	\N	4.26	\N
\.


--
-- Data for Name: operators; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.operators (id, username, password, name, phone, email, avatar, role, status, last_login_at, last_login_ip, created_at, updated_at, role_id, permissions, tenant_id) FROM stdin;
cd423ff1-021f-4edb-b79a-916d797a1116	18053376318	$2a$10$pV8WqvwQZV4j/7YrbHKbKuvtW7ewx3Sm/g9ySbLABKJoXiEbY92Nu	李四	18053376318		\N	admin	active	2026-01-08 21:55:55.547631	182.34.183.15	2025-12-26 01:37:25.695433	2026-01-08 21:55:55.547631	\N	\N	\N
\.


--
-- Data for Name: order_items; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.order_items (id, order_id, product_id, sku_id, product_name, product_img, sku_spec, price, quantity, is_virtual, created_at, total_amount) FROM stdin;
f855e484-c6f9-4877-9c21-9388c80b7e6d	d9ed247d-865d-42ee-902d-c8c0b1e18483	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-07 02:39:56.223216	0.00
5a001db3-8d9a-4b7b-8772-206379f53cac	38931ed4-19aa-45fe-a062-809d865880af	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-07 11:02:49.037775	0.00
09ae0886-95ed-4803-8087-0f45c1b297a3	a454f9a0-2b40-4964-bc73-0a7109fad322	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-07 11:17:47.021746	0.00
1864f659-cdfe-49c7-9ec4-96850dc28307	86e9dee9-36cf-4cd8-a93b-292303d022db	b7a0f7b0-6fac-4034-b91a-2517e191bed7		测试链接	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		99.00	1	f	2026-01-07 11:18:06.517208	0.00
11db07dd-2437-4f72-ad68-bc5c49f98916	b08574c7-3f4d-4bc7-a789-193fbf963e1d	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:22:37.220126	0.00
7d7e1a74-e223-48d4-a10c-231c1662d915	cd350404-3ec8-46f7-ae89-ea62c8a0c432	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:23:25.176363	0.00
a9eeba5f-8ba1-41cc-aa10-3bd580d09ff5	4f6ab170-aec9-4ecb-8dfa-816e02ac8120	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:27:11.866146	0.00
64f997cf-a133-4699-ae2a-c42249e78460	b6649445-429b-4cf1-841a-c61a261fa7d0	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:31:09.334415	0.00
7ec62f3d-d178-4696-b14e-778c3c865b3f	69acf8b1-7bc4-4b5f-afcf-9290bc570eb3	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:31:28.242543	0.00
58f0a636-0c1b-41ff-a690-6c6269adf2c2	15df9483-7d87-47be-a17b-87d294b59c31	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:40:49.714564	0.00
9dc352e8-fa62-4f04-9421-b4efbb407d39	59efd2c8-2536-4360-b8b3-963b102f2bad	8145ef73-4009-45ed-81f1-eff0b394b61c		测试链接(副本)(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		0.01	1	f	2026-01-08 05:47:21.678587	0.00
9f641af3-be7a-4de6-9b4b-66cb8897b9e3	7367539c-1e83-438a-aeae-7d9550d8ab1e	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		测试链接(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		1.01	1	f	2026-01-08 06:00:18.735179	0.00
91b70fa5-942c-436a-b234-d0e6f49c8b2d	ae029df9-7028-4a53-a422-be94dc822f3d	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		测试链接(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		1.01	1	f	2026-01-08 07:24:33.667911	0.00
119394d5-d982-4e07-a6ab-54087f429868	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		测试链接(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		1.01	1	f	2026-01-08 07:37:04.046359	0.00
27ecc9b0-ec70-4e92-a379-9c8125142159	7627c543-d47e-4419-a9fc-b7f72aab24f2	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		测试链接(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		1.01	1	f	2026-01-08 15:46:47.957114	0.00
5ccdcc98-e03d-4e44-8f59-2978820c9b00	41862f79-51a0-4ef1-aba5-2a89738bf8b2	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		测试链接(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		1.01	1	f	2026-01-08 15:47:15.090908	0.00
85e605d6-2af8-49e7-bc3d-fa71e8016fdc	21f8911f-6300-43af-a784-471094c3682d	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		测试链接(副本)	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/30/b54a1c88-d8fc-4fac-9cbc-1f0d26e3a358.jpg		1.01	1	f	2026-01-08 16:08:05.669198	0.00
\.


--
-- Data for Name: order_shipment_items; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.order_shipment_items (id, shipment_id, order_item_id, created_at) FROM stdin;
\.


--
-- Data for Name: order_shipments; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.order_shipments (id, order_id, express_company, express_no, shipped_at, created_at) FROM stdin;
\.


--
-- Data for Name: order_status_logs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.order_status_logs (id, order_id, from_status, to_status, operator, remark, created_at) FROM stdin;
fe19afaf-4cf0-4102-b537-5c82b1848324	b45c8093-e1de-4349-bc9a-deb227d9450f	pending	cancelled	user		2026-01-05 01:32:46.188176
2d38fe4d-ac87-4d0c-b4cb-5c9f6bc20bab	0f303b93-bc14-493c-aa0b-b6e5e6a2486c	pending	cancelled	user		2026-01-05 01:32:48.450279
249ded9d-7fcd-42d9-919d-1f3e322867b7	59b110af-9977-4b91-a631-66de94ec6888	pending	cancelled	user		2026-01-05 01:32:51.225451
b121a138-2bf9-404e-8961-bf865917b263	bcaadaec-6ffa-40e1-aa20-05a4d258c360	pending	cancelled	user		2026-01-05 01:33:06.663026
eb732338-83c4-4cc2-966b-6415ef7cead9	ba87e176-1c36-4e81-ac87-67b9ca092795	pending	cancelled	user		2026-01-05 01:33:09.559133
645565c1-0eab-4367-bb1b-cc8578f39987	bfc63d16-f59a-46f6-b054-1465f6c09891	pending	cancelled	user		2026-01-05 01:33:12.078527
936426c0-b61c-4a64-b6c7-b8cb3dce0405	bd8979e8-2e0b-4d0f-923f-06a4253d7f8d	pending	cancelled	user		2026-01-05 01:33:20.017714
cf6b8453-372a-4828-8429-d159b8ebc029	0f309fa7-94e0-4b28-9e1c-20605ad19f41	pending	cancelled	user		2026-01-05 01:33:30.696054
da2c87db-c19e-44e9-9a7b-b95d5980e560	d9ed247d-865d-42ee-902d-c8c0b1e18483		pending		Order created	2026-01-07 02:39:56.234164
1210cda3-9046-4979-a4c9-3fb42f327775	38931ed4-19aa-45fe-a062-809d865880af		pending		Order created	2026-01-07 11:02:49.049056
aca3d773-f1ea-4b44-8362-14777856f83d	a454f9a0-2b40-4964-bc73-0a7109fad322		pending		Order created	2026-01-07 11:17:47.03265
ab1c110f-8bce-4ef6-8080-bbf58ea5438c	a454f9a0-2b40-4964-bc73-0a7109fad322	pending	cancelled	user		2026-01-07 11:17:53.74553
7051ec5f-ecbd-428f-aae2-42a35249cbbe	86e9dee9-36cf-4cd8-a93b-292303d022db		pending		Order created	2026-01-07 11:18:06.522571
4773817f-c9b5-4cf0-affe-114955ec4863	86e9dee9-36cf-4cd8-a93b-292303d022db	pending	cancelled	user		2026-01-08 05:22:18.337091
1a85ed2b-30d4-457c-bd3c-0ce6348df89a	b08574c7-3f4d-4bc7-a789-193fbf963e1d		pending		Order created	2026-01-08 05:22:37.232095
2da7581c-02da-4241-b4e7-89431d13914d	cd350404-3ec8-46f7-ae89-ea62c8a0c432		pending		Order created	2026-01-08 05:23:25.185671
f248877a-20de-4922-a377-5d9f92587750	4f6ab170-aec9-4ecb-8dfa-816e02ac8120		pending		Order created	2026-01-08 05:27:11.877436
4937e969-609f-4f08-81d1-58e28338dc17	b6649445-429b-4cf1-841a-c61a261fa7d0		pending		Order created	2026-01-08 05:31:09.346376
c4686059-6cdd-455f-b547-e416f01abdff	69acf8b1-7bc4-4b5f-afcf-9290bc570eb3		pending		Order created	2026-01-08 05:31:28.253407
6bd17580-1f25-4c1d-b49e-6493d1a49f4f	15df9483-7d87-47be-a17b-87d294b59c31		pending		Order created	2026-01-08 05:40:49.725775
e1c10132-e416-41cc-8510-5efac87795f4	59efd2c8-2536-4360-b8b3-963b102f2bad		pending		Order created	2026-01-08 05:47:21.689591
42c5efc0-001c-46c5-9687-d0955e2145a9	7367539c-1e83-438a-aeae-7d9550d8ab1e		pending		Order created	2026-01-08 06:00:18.746208
d959c82c-2f1d-444c-8d49-6b602f005e67	7367539c-1e83-438a-aeae-7d9550d8ab1e	paid	refunding		Refund requested: 不想要了	2026-01-08 06:51:28.045795
4e4653ae-8623-4eb0-84a7-9acff73e4abc	7367539c-1e83-438a-aeae-7d9550d8ab1e	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 07:17:08.31154
0317c8f3-4944-4a1e-acc1-569a51ad9c95	7367539c-1e83-438a-aeae-7d9550d8ab1e	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 07:17:10.591752
1e2723aa-642e-4a28-9fda-c763b9a8e249	59efd2c8-2536-4360-b8b3-963b102f2bad	pending	cancelled	user		2026-01-08 07:24:08.180838
7fabcd78-f5c2-4f5a-aedc-85dbd7772b2b	69acf8b1-7bc4-4b5f-afcf-9290bc570eb3	pending	cancelled	user		2026-01-08 07:24:10.484684
86107569-499a-4d52-98eb-243b329732ff	15df9483-7d87-47be-a17b-87d294b59c31	pending	cancelled	user		2026-01-08 07:24:12.436722
5a89f0d5-5e9e-4291-9e0e-61554ec05fcc	b6649445-429b-4cf1-841a-c61a261fa7d0	pending	cancelled	user		2026-01-08 07:24:13.676302
a603871a-84c6-43aa-8069-85f404926da1	4f6ab170-aec9-4ecb-8dfa-816e02ac8120	pending	cancelled	user		2026-01-08 07:24:14.833707
1c323d85-960a-44fe-93bf-abee74d9412b	cd350404-3ec8-46f7-ae89-ea62c8a0c432	pending	cancelled	user		2026-01-08 07:24:16.005462
02544d97-7b92-4098-934a-849239b9febc	b08574c7-3f4d-4bc7-a789-193fbf963e1d	pending	cancelled	user		2026-01-08 07:24:18.087265
2473acbd-718e-49b7-be60-0e0cbb624d4e	38931ed4-19aa-45fe-a062-809d865880af	pending	cancelled	user		2026-01-08 07:24:21.261745
397513f8-940f-4528-8b8f-794324931e44	d9ed247d-865d-42ee-902d-c8c0b1e18483	pending	cancelled	user		2026-01-08 07:24:22.652735
3c5f9d1d-1ddb-4475-a62c-47e02a11eb0f	ae029df9-7028-4a53-a422-be94dc822f3d		pending		Order created	2026-01-08 07:24:33.67862
a300caac-e9bb-497d-8b25-49bfdc113be6	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa		pending		Order created	2026-01-08 07:37:04.057844
9425f448-e662-4f46-875d-7e92c150625e	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	paid	refunding		Refund requested: 不想要了	2026-01-08 07:44:49.382744
9f70cf56-3d6a-4566-a0c1-6753afd8b641	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 07:45:15.115675
c8e591fb-f452-47fb-abd7-cd4fb8d6d511	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	paid	refunding		Refund requested: 不想要了	2026-01-08 08:02:45.146498
4546ddfa-a1d1-4274-9b6e-7ac3bfd66093	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 08:03:18.581348
73dee06e-7412-4001-abad-85ebef8b802e	ae029df9-7028-4a53-a422-be94dc822f3d	paid	refunding		Refund requested: 不想要了	2026-01-08 08:13:25.192266
c69ae479-9762-4a60-ace3-d4c43b1fdc97	ae029df9-7028-4a53-a422-be94dc822f3d	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 08:13:36.21744
b11029b6-4234-425e-a557-62eabcc10ff6	7367539c-1e83-438a-aeae-7d9550d8ab1e	paid	refunding		Refund requested: 不想要了	2026-01-08 15:09:36.531907
1fdc6d3b-dfcc-48ab-a669-997bd802e196	7367539c-1e83-438a-aeae-7d9550d8ab1e	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 15:09:54.270172
364429b3-964b-464e-8190-cd10134f96f6	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	paid	refunding		Refund requested: 不想要了	2026-01-08 15:21:06.31496
3f2d723d-6e67-413e-acad-8cd82ab7580d	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 15:21:23.066282
b8a2f606-0667-4328-936d-0dfb2fd0e925	ae029df9-7028-4a53-a422-be94dc822f3d	paid	refunding		Refund requested: 买错了/买多了	2026-01-08 15:24:48.601845
1d45f845-1da5-4ee6-80ef-5db0f5fda81d	7367539c-1e83-438a-aeae-7d9550d8ab1e	paid	refunding		Refund requested: 买错了/买多了	2026-01-08 15:24:54.743587
1089949f-9c8e-4ea1-b79a-c0deeac782f1	7367539c-1e83-438a-aeae-7d9550d8ab1e	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 15:26:40.853545
5a52b5e8-1fe4-4689-83bb-afae8bf7f218	ae029df9-7028-4a53-a422-be94dc822f3d	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 15:26:44.032376
3ad533d1-009a-4b06-abc9-86ed728f59fe	7627c543-d47e-4419-a9fc-b7f72aab24f2		pending		Order created	2026-01-08 15:46:47.969137
af6f5035-5c09-4122-8f2c-569702b7b43a	41862f79-51a0-4ef1-aba5-2a89738bf8b2		pending		Order created	2026-01-08 15:47:15.10286
9eb8c130-8e81-4cdd-af5f-dd29a7ae82b3	21f8911f-6300-43af-a784-471094c3682d		pending		Order created	2026-01-08 16:08:05.680614
17c41fde-205c-4b1d-a66c-60fd0969ce73	21f8911f-6300-43af-a784-471094c3682d	pending	paid		Huifu payment received, transaction: 002900TOP2A260108160806P217ac139d5200000	2026-01-08 16:08:13.17532
c2ddb782-19aa-4228-88ad-e4ed22804e2a	21f8911f-6300-43af-a784-471094c3682d	paid	refunding		Refund requested: 买错了/买多了	2026-01-08 16:08:27.865837
27c16239-1d1d-40c2-b489-fdf9d7c18b0b	21f8911f-6300-43af-a784-471094c3682d	refunding	refunded	李四	Refund completed: 1.01	2026-01-08 16:09:14.070777
\.


--
-- Data for Name: orders; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.orders (id, order_no, member_id, total_amount, paid_amount, freight_amount, discount_amount, status, pay_method, pay_transaction_id, paid_at, shipped_at, completed_at, express_company, express_no, receiver_name, receiver_phone, receiver_address, remark, seller_remark, source, promoter_id, room_id, created_at, updated_at, spread_uid, pay_amount, spread_two_uid, one_brokerage, two_brokerage, commission_amount, is_commission, is_deleted, deleted_at) FROM stdin;
59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:47:21.674792	2026-01-08 07:24:08.173644	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
b45c8093-e1de-4349-bc9a-deb227d9450f	202601011435043723	dfe2fdbf243ba22e4f966d44340fae59	89.00	89.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		81159507-4348-42eb-92a6-8b2174885c4a	2026-01-01 14:35:04.508937	2026-01-05 01:32:46.175375	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 02:50:13.177781
69acf8b1-7bc4-4b5f-afcf-9290bc570eb3	202601080531284176	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:31:28.238718	2026-01-08 07:24:10.477523	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
4f6ab170-aec9-4ecb-8dfa-816e02ac8120	202601080527115514	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:27:11.862379	2026-01-08 07:24:14.826633	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
bfc63d16-f59a-46f6-b054-1465f6c09891	202601011310042731	dfe2fdbf243ba22e4f966d44340fae59	99.00	99.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N					\N	live_room		ad8ef659-8d34-43d3-aff4-cc9461348cde	2026-01-01 13:10:04.654028	2026-01-05 01:33:12.072912	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 02:50:01.474126
a454f9a0-2b40-4964-bc73-0a7109fad322	202601071117472380	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-07 11:17:47.017876	2026-01-07 11:17:53.732528	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:03:58.484994
0f303b93-bc14-493c-aa0b-b6e5e6a2486c	202601011434451055	dfe2fdbf243ba22e4f966d44340fae59	89.00	89.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		81159507-4348-42eb-92a6-8b2174885c4a	2026-01-01 14:34:45.637945	2026-01-05 01:32:48.444636	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:04:02.408762
59b110af-9977-4b91-a631-66de94ec6888	202601011434391469	dfe2fdbf243ba22e4f966d44340fae59	89.00	89.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		81159507-4348-42eb-92a6-8b2174885c4a	2026-01-01 14:34:39.768227	2026-01-05 01:32:51.217455	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:04:05.913253
bcaadaec-6ffa-40e1-aa20-05a4d258c360	202601011347279668	dfe2fdbf243ba22e4f966d44340fae59	99.00	99.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		ad8ef659-8d34-43d3-aff4-cc9461348cde	2026-01-01 13:47:27.656985	2026-01-05 01:33:06.657423	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:04:09.466502
ba87e176-1c36-4e81-ac87-67b9ca092795	202601011346241592	dfe2fdbf243ba22e4f966d44340fae59	99.00	99.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		ad8ef659-8d34-43d3-aff4-cc9461348cde	2026-01-01 13:46:24.575947	2026-01-05 01:33:09.553557	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:04:12.944317
0f309fa7-94e0-4b28-9e1c-20605ad19f41	202601011316063940	dfe2fdbf243ba22e4f966d44340fae59	99.00	99.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N					\N	live_room		ad8ef659-8d34-43d3-aff4-cc9461348cde	2026-01-01 13:16:06.792368	2026-01-05 01:33:30.690334	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:04:18.750593
bd8979e8-2e0b-4d0f-923f-06a4253d7f8d	202601011311038142	dfe2fdbf243ba22e4f966d44340fae59	99.00	99.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N					\N	live_room		ad8ef659-8d34-43d3-aff4-cc9461348cde	2026-01-01 13:11:03.260623	2026-01-05 01:33:20.006035	\N	0.00	\N	0.00	0.00	0.00	f	t	2026-01-07 12:04:24.057266
86e9dee9-36cf-4cd8-a93b-292303d022db	202601071118066474	dfe2fdbf243ba22e4f966d44340fae59	99.00	99.00	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-07 11:18:06.515362	2026-01-08 05:22:18.322092	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
7627c543-d47e-4419-a9fc-b7f72aab24f2	202601081546478953	dfe2fdbf243ba22e4f966d44340fae59	1.01	1.01	0.00	0.00	pending	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		6d87a976-638b-4550-9528-c10006e91ebd	2026-01-08 15:46:47.952794	2026-01-08 15:46:47.952795	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
15df9483-7d87-47be-a17b-87d294b59c31	202601080540498015	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:40:49.710801	2026-01-08 07:24:12.429606	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
b6649445-429b-4cf1-841a-c61a261fa7d0	202601080531094427	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:31:09.330179	2026-01-08 07:24:13.669243	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
cd350404-3ec8-46f7-ae89-ea62c8a0c432	202601080523252660	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:23:25.172458	2026-01-08 07:24:15.998179	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
b08574c7-3f4d-4bc7-a789-193fbf963e1d	20260108052237236	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 05:22:37.216116	2026-01-08 07:24:18.080273	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
38931ed4-19aa-45fe-a062-809d865880af	20260107110249562	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-07 11:02:49.033726	2026-01-08 07:24:21.254766	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
d9ed247d-865d-42ee-902d-c8c0b1e18483	202601070239569127	dfe2fdbf243ba22e4f966d44340fae59	0.01	0.01	0.00	0.00	cancelled	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-07 02:39:56.219374	2026-01-08 07:24:22.645739	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	20260108073704164	dfe2fdbf243ba22e4f966d44340fae59	1.01	1.01	0.00	0.00	refunded	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 07:37:04.042504	2026-01-08 15:21:23.06444	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
7367539c-1e83-438a-aeae-7d9550d8ab1e	202601080600189838	dfe2fdbf243ba22e4f966d44340fae59	1.01	1.01	0.00	0.00	refunded	\N	\N	2026-01-08 06:11:48.890629	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 06:00:18.731555	2026-01-08 15:26:40.850009	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
ae029df9-7028-4a53-a422-be94dc822f3d	202601080724332050	dfe2fdbf243ba22e4f966d44340fae59	1.01	1.01	0.00	0.00	refunded	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	buy_now			2026-01-08 07:24:33.664177	2026-01-08 15:26:44.030389	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
41862f79-51a0-4ef1-aba5-2a89738bf8b2	202601081547152446	dfe2fdbf243ba22e4f966d44340fae59	1.01	1.01	0.00	0.00	pending	\N	\N	\N	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		6d87a976-638b-4550-9528-c10006e91ebd	2026-01-08 15:47:15.086767	2026-01-08 15:47:15.086768	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
21f8911f-6300-43af-a784-471094c3682d	20260108160805340	dfe2fdbf243ba22e4f966d44340fae59	1.01	1.01	0.00	0.00	refunded	wechat	002900TOP2A260108160806P217ac139d5200000	2026-01-08 16:08:13.167882	\N	\N	\N	\N	罗伯特	18053376318	山东省淄博市张店区四宝山街道中润·华侨城四组团		\N	live_room		6d87a976-638b-4550-9528-c10006e91ebd	2026-01-08 16:08:05.665205	2026-01-08 16:09:14.066948	\N	0.00	\N	0.00	0.00	0.00	f	f	\N
\.


--
-- Data for Name: payment_records; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.payment_records (id, order_id, order_no, amount, payment_method, status, transaction_id, open_id, prepay_id, error_msg, paid_at, created_at, updated_at) FROM stdin;
07454c35-e98d-47c8-82c2-a37d70f1498b	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:13.209164	2026-01-08 05:57:13.209164
af2e7ee6-f585-4bee-9ce7-ae436d6488c1	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:14.448012	2026-01-08 05:57:14.448012
bcfc6021-b72f-498e-813b-4a0fde4b0703	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:14.574377	2026-01-08 05:57:14.574377
ee6cb8bb-0ef2-43ff-9e8b-d68bdfe66b56	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:14.744886	2026-01-08 05:57:14.744886
10829c7d-deaf-4ea4-abf1-3dc7dd5c9f6d	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:14.893272	2026-01-08 05:57:14.893272
d0c675b6-c26c-4617-81f4-967e92f03d35	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:15.032856	2026-01-08 05:57:15.032856
4ca2349e-08d8-4b61-855a-d1d3fbee4d7a	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:15.164214	2026-01-08 05:57:15.164214
fedad737-d542-4c87-8b49-8339fe2e816a	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:57:50.387351	2026-01-08 05:57:50.387351
3d19b3ac-f2ea-4783-9a7e-822115781e01	59efd2c8-2536-4360-b8b3-963b102f2bad	202601080547217146	0.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI		\N	\N	2026-01-08 05:58:24.393513	2026-01-08 05:58:24.393513
bc83fe45-8521-4737-ba33-69f297923dc5	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	20260108073704164	1.01	wechat	success	002900TOP1B260108073704P225ac139c4200000	oO_eK7ei3vx71DcpsE4thSyvqcLI	002900TOP1B260108073704P225ac139c4200000	\N	2026-01-08 07:44:10.696103	2026-01-08 07:37:04.118736	2026-01-08 08:02:24.1429
5bcf0d61-c3d4-4e86-afeb-996e9f8a8fa0	ae029df9-7028-4a53-a422-be94dc822f3d	202601080724332050	1.01	wechat	success	002900TOP1B260108072433P225ac139c4200000	oO_eK7ei3vx71DcpsE4thSyvqcLI	002900TOP4B260108072434P263ac136adc00000	\N	2026-01-08 07:44:10.696103	2026-01-08 07:24:33.817543	2026-01-08 08:02:24.1429
3a074672-ad64-41b3-bb05-1c1f7929a8a1	7367539c-1e83-438a-aeae-7d9550d8ab1e	202601080600189838	1.01	wechat	success	002900TOP1B260108060018P225ac139c4200000	oO_eK7ei3vx71DcpsE4thSyvqcLI	002900TOP1B260108060018P881ac139d3a00000	\N	2026-01-08 06:11:48.890629	2026-01-08 06:00:18.806654	2026-01-08 08:02:24.1429
9a2fd7c1-55ab-4801-94ed-657eee12f232	7627c543-d47e-4419-a9fc-b7f72aab24f2	202601081546478953	1.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI	002900TOP1A260108154648P545ac139ce000000	\N	\N	2026-01-08 15:46:48.446907	2026-01-08 15:46:49.152781
be35d81e-10a0-4727-931b-54b638d01be7	41862f79-51a0-4ef1-aba5-2a89738bf8b2	202601081547152446	1.01	wechat	pending	\N	oO_eK7ei3vx71DcpsE4thSyvqcLI	002900TOP3A260108154715P648ac13653500000	\N	\N	2026-01-08 15:47:15.546649	2026-01-08 15:47:16.256281
106ec7a0-fafd-4de4-b20c-5c651fddc25f	21f8911f-6300-43af-a784-471094c3682d	20260108160805340	1.01	wechat	success	002900TOP2A260108160806P217ac139d5200000	oO_eK7ei3vx71DcpsE4thSyvqcLI	002900TOP2A260108160806P217ac139d5200000	\N	2026-01-08 16:08:13.164215	2026-01-08 16:08:06.136963	2026-01-08 16:08:13.164215
\.


--
-- Data for Name: playbacks; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.playbacks (id, room_id, title, cover, description, video_url, duration, file_size, status, visibility, view_count, live_start_at, live_end_at, error_message, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: product_commission_policy; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.product_commission_policy (id, tenant_id, product_id, enabled, first_rate, second_rate, created_at, updated_at) FROM stdin;
1c7149c0-4311-474f-9c8f-af23bd6cc6eb	69947e17-bf10-cf53-de12-a6082a1fe610	7a92c773-50aa-42f1-8ee9-b76a61eae507	t	11.00	5.00	2026-01-04 20:12:39.020087+08	2026-01-04 20:12:39.020087+08
d261ec0d-77ca-4700-990e-2c208d27ae3e	69947e17-bf10-cf53-de12-a6082a1fe610	8145ef73-4009-45ed-81f1-eff0b394b61c	t	6.20	3.10	2026-01-05 17:58:37.117425+08	2026-01-06 19:36:12.694804+08
ef54e90b-d02e-44fd-86c3-0418113ef076	69947e17-bf10-cf53-de12-a6082a1fe610	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0	t	6.00	1.00	2026-01-05 05:46:42.348305+08	2026-01-08 06:00:01.275476+08
\.


--
-- Data for Name: product_labels; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.product_labels (id, name, color, sort, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: product_reviews; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews (id, product_id, order_id, order_item_id, member_id, member_nickname, member_avatar, rating, content, images, spec_text, is_anonymous, reply_content, reply_at, status, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: product_skus; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.product_skus (id, product_id, sku_code, spec_values, price, stock, created_at) FROM stdin;
\.


--
-- Data for Name: products; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.products (id, name, description, main_image, images, video, price, original_price, stock, sales, virtual_sales, status, category_id, brand_id, is_virtual, virtual_fields, limit_buy, min_buy, sort, is_hot, is_new, is_best, is_recommend, show_stock, freight_tpl_id, labels, created_at, updated_at, commission_rate, is_commission, freight_type, unified_freight) FROM stdin;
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
-- Data for Name: promoter_levels; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.promoter_levels (id, name, commission_rate, level2_rate, sort_order, created_at, updated_at) FROM stdin;
64bac41b-32de-4496-aa0e-86fa1080724d	普通推广员	10.00	5.00	1	2026-01-07 20:41:15.075952	2026-01-07 20:41:15.075952
\.


--
-- Data for Name: promoters; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.promoters (id, member_id, name, phone, level, parent_id, total_commission, withdrawn_commission, status, created_at, updated_at, invite_code, level_id, total_sales, withdrawn_amount, pending_amount, customer_count, sub_promoter_count) FROM stdin;
f821d874-bb5f-471d-bdf7-8c6a19270822	dfe2fdbf243ba22e4f966d44340fae59	张三	18053376318	normal	\N	0.00	0.00	pending	2026-01-07 20:41:47.128114	2026-01-07 20:41:47.128114	\N	\N	0.00	0.00	0.00	0	0
\.


--
-- Data for Name: red_packet_claims; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.red_packet_claims (id, red_packet_id, member_id, amount, claimed_at) FROM stdin;
f5731846-37aa-491a-8787-c5dd7ce10d1d	9525f3a8-f2c0-4134-ac48-d2be3d857b17	f3205410f9ff6545e2dd4bf42c6c1949	18.48	2026-01-01 13:06:42.023141
b21a4de4-bac1-4653-9ae1-420bceaa71a9	9525f3a8-f2c0-4134-ac48-d2be3d857b17	dfe2fdbf243ba22e4f966d44340fae59	9.06	2026-01-01 13:06:46.168991
8d08de42-a90b-4745-917f-afbe05cfa216	8001a36d-6c09-4f4a-b81d-3fe33c6a358a	dfe2fdbf243ba22e4f966d44340fae59	4.26	2026-01-01 14:31:12.935496
\.


--
-- Data for Name: red_packets; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.red_packets (id, name, type, total_amount, total_count, claimed_count, claimed_amount, min_amount, max_amount, start_time, end_time, status, created_at, updated_at, remain_amount, cashout_type, total_num, receive_num, receive_amount, remain_num, room_id, scheduled_at, sent_at, countdown) FROM stdin;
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
-- Data for Name: refund_items; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.refund_items (id, refund_id, order_item_id, product_id, product_name, sku_spec, price, quantity, refund_amount, created_at) FROM stdin;
\.


--
-- Data for Name: refund_records; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.refund_records (id, order_id, payment_id, amount, reason, status, refund_id, error_msg, operator, refunded_at, created_at) FROM stdin;
\.


--
-- Data for Name: refunds; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.refunds (id, refund_no, order_id, member_id, type, status, amount, reason, description, images, reviewed_by, reviewed_at, reject_reason, return_address, return_express_no, return_received_at, refund_transaction_id, refunded_at, commission_rolled_back, created_at, updated_at) FROM stdin;
74491d67-296a-49cd-9452-7e01b9ee00b5	RF202601081524546225	7367539c-1e83-438a-aeae-7d9550d8ab1e	dfe2fdbf243ba22e4f966d44340fae59	refund_only	completed	1.01	买错了/买多了		[]	李四	2026-01-08 15:26:40.730595			\N	\N	50000000382019052709732678859626	2026-01-08 15:26:40.846576	t	2026-01-08 15:24:54.735841	2026-01-08 15:26:40.846576
cc520a66-9f2e-4209-994f-a45c26f6fcfc	RF202601081524483070	ae029df9-7028-4a53-a422-be94dc822f3d	dfe2fdbf243ba22e4f966d44340fae59	refund_only	completed	1.01	买错了/买多了		[]	李四	2026-01-08 15:26:43.920288			\N	\N	5000000038201905270973267885990	2026-01-08 15:26:44.028448	t	2026-01-08 15:24:48.598127	2026-01-08 15:26:44.028448
609a5aa8-dda9-40d3-9f9b-4a8f54852507	RF202601081608275014	21f8911f-6300-43af-a784-471094c3682d	dfe2fdbf243ba22e4f966d44340fae59	refund_only	completed	1.01	买错了/买多了		[]	李四	2026-01-08 16:09:12.589021			\N	\N	003100TOP2A260108160912P749ac139c8000000	2026-01-08 16:09:14.063311	t	2026-01-08 16:08:27.857831	2026-01-08 16:09:14.063311
099f7f20-c5a1-4fcd-b455-6b16e449b70e	RF202601081521061359	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	dfe2fdbf243ba22e4f966d44340fae59	refund_only	completed	1.01	不想要了		[]	李四	2026-01-08 15:21:21.571855			\N	\N	003100TOP2A260108152121P759ac139c4c00000	2026-01-08 15:21:23.060834	t	2026-01-08 15:21:06.307207	2026-01-08 15:21:23.060834
\.


--
-- Data for Name: reviews; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.reviews (id, order_id, order_item_id, product_id, member_id, rating, content, images, is_anonymous, reply, replied_at, status, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: robots; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.robots (id, nickname, avatar, gender, content, created_at) FROM stdin;
3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	2	["主播好帅", "非常好"]	2025-12-29 20:24:31.995814
0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	2	["我爱你"]	2026-01-01 02:00:10.639471
\.


--
-- Data for Name: roles; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.roles (id, name, description, permissions, is_system, status, created_at, updated_at, tenant_id) FROM stdin;
role-admin	超级管理员	拥有所有权限	{*}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
role-operator	运营人员	运营相关权限	{product:view,product:edit,order:view,order:edit,live:view,live:edit}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
role-customer-service	客服人员	客服相关权限	{order:view,refund:view,refund:edit,member:view}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
role-finance	财务人员	财务相关权限	{finance:view,finance:edit,withdraw:view,withdraw:edit}	t	active	2025-12-26 02:49:10.403588	2025-12-26 02:49:10.403588	\N
\.


--
-- Data for Name: room_anchors; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_anchors (id, room_id, anchor_id, is_online, joined_at, left_at, created_at) FROM stdin;
\.


--
-- Data for Name: room_comments; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_comments (id, room_id, member_id, nickname, avatar, content, status, is_pinned, is_official, parent_id, reply_to, reply_to_name, created_at, updated_at) FROM stdin;
b65adc0c-b31c-4c5d-9ff6-20dbdc93008b	582d742d-f2ab-460d-95e1-13a296475437	system	官方	\N	主播好帅	normal	f	t	\N	\N	\N	2025-12-29 20:27:15.872207	2025-12-29 20:27:15.874901
e36d5196-111c-4947-aaf5-6385d28c73bf	582d742d-f2ab-460d-95e1-13a296475437	system	官方	\N	非常好	normal	f	t	\N	\N	\N	2025-12-29 20:27:17.650571	2025-12-29 20:27:17.651457
0bc97e75-cd9b-4304-a100-f54ea5413dc2	582d742d-f2ab-460d-95e1-13a296475437	system	官方	\N	主播好帅	normal	f	t	\N	\N	\N	2025-12-29 20:55:32.805172	2025-12-29 20:55:32.807464
177116f0-d83a-466a-aff6-ddc0700ffbfb	582d742d-f2ab-460d-95e1-13a296475437	system	官方	\N	主播好帅	normal	f	t	\N	\N	\N	2025-12-29 22:26:08.178485	2025-12-29 22:26:08.181406
c0d2d2a0-8871-4886-b527-fdc6525d8c08	582d742d-f2ab-460d-95e1-13a296475437	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2025-12-30 09:37:47.404147	2025-12-30 09:37:47.406397
3ee52589-0340-4c61-a219-b55386bb6075	582d742d-f2ab-460d-95e1-13a296475437	system	官方		测试消息	normal	f	t	\N	\N	\N	2025-12-30 12:06:55.959626	2025-12-30 12:06:55.96221
1f611176-59dc-4387-b810-2b6322cbb1f6	582d742d-f2ab-460d-95e1-13a296475437	operator	运营		66	normal	f	t	\N	\N	\N	2025-12-30 15:29:55.273158	2025-12-30 15:29:55.275893
16ecbfd4-e2aa-4d9e-87ca-ceb818b0715d	582d742d-f2ab-460d-95e1-13a296475437	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2025-12-30 16:05:29.732944	2025-12-30 16:05:29.73541
54c10b65-0867-433b-a875-3df9c414ab0b	e591fa8e-c629-4a23-a910-0476736798a7	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2025-12-31 00:33:55.651512	2025-12-31 00:33:55.658393
a82578e9-6691-415b-9d04-bc2848a12333	824f54cd-df88-4c00-8f84-32bdd3757c57	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2025-12-31 20:34:45.299627	2025-12-31 20:34:45.305986
4a6e523d-6cc8-4a44-a2c5-933bc4f5bc63	824f54cd-df88-4c00-8f84-32bdd3757c57	operator	运营		666	normal	f	t	\N	\N	\N	2025-12-31 20:34:56.901789	2025-12-31 20:34:56.902969
d8ff6bca-0e37-419a-9187-baddaf7acffe	ac2f1949-a478-4561-9651-fa6080cb9821	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2025-12-31 23:05:18.944051	2025-12-31 23:05:18.95027
547c8336-05eb-4bc7-917a-1ad780e85e5d	ac2f1949-a478-4561-9651-fa6080cb9821	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2025-12-31 23:06:48.003927	2025-12-31 23:06:48.010188
104e74fd-79e3-45af-89ea-4ba1e12a4450	ac2f1949-a478-4561-9651-fa6080cb9821	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2025-12-31 23:07:09.558377	2025-12-31 23:07:09.56097
2b2fc05d-1a36-4c18-90c7-e3a54bed3f4d	10997453-eeb3-4837-857f-7a73d6d9bff3	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 00:21:30.941717	2026-01-01 00:21:30.950826
17a19fef-95e6-4a07-9b50-86735aa200ee	10997453-eeb3-4837-857f-7a73d6d9bff3	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 00:22:06.500231	2026-01-01 00:22:06.506362
7a29e234-9137-43dd-b9c3-d0eb6f8f6726	10997453-eeb3-4837-857f-7a73d6d9bff3	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 00:25:26.085815	2026-01-01 00:25:26.08808
074682e0-7410-4612-9b31-f216fd8c3b1e	10997453-eeb3-4837-857f-7a73d6d9bff3	operator	运营		66	normal	f	t	\N	\N	\N	2026-01-01 00:25:30.77782	2026-01-01 00:25:30.778316
2efe6c68-c01a-49eb-8dc3-43830f1146dc	10997453-eeb3-4837-857f-7a73d6d9bff3	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 00:58:42.432934	2026-01-01 00:58:42.438722
1cd92a67-38e2-453f-9ba6-bcb651284c72	39ec6140-64cd-4399-ba05-9f4c64febc5b	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2026-01-01 01:55:54.019274	2026-01-01 01:55:54.026764
0eb8dd7f-2708-4743-a985-d8770be3ddce	39ec6140-64cd-4399-ba05-9f4c64febc5b	operator	运营		444	normal	f	t	\N	\N	\N	2026-01-01 01:56:04.293252	2026-01-01 01:56:04.295049
fcc9f280-3589-4460-84b7-afd23be8fae6	39ec6140-64cd-4399-ba05-9f4c64febc5b	operator	运营		888	normal	f	t	\N	\N	\N	2026-01-01 01:56:13.177514	2026-01-01 01:56:13.181201
0c757ac4-8dc6-4eee-93a7-fddfe7153bcd	39ec6140-64cd-4399-ba05-9f4c64febc5b	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 02:00:18.572744	2026-01-01 02:00:18.578282
3dc860cd-dfc7-4335-b163-618df7a9d6e6	39ec6140-64cd-4399-ba05-9f4c64febc5b	operator	运营		888	normal	f	t	\N	\N	\N	2026-01-01 02:01:08.635394	2026-01-01 02:01:08.637251
6d806781-8e83-4a39-bac8-d70f7c346e08	b02c46d0-2e5d-4414-991d-f515f0e1632a	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 02:35:17.027242	2026-01-01 02:35:17.034371
b324cb15-6bc4-4db4-8feb-dea5bcf65006	b02c46d0-2e5d-4414-991d-f515f0e1632a	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 02:35:22.117328	2026-01-01 02:35:22.120772
5fb980fa-48c1-43eb-9369-884742c7b892	b02c46d0-2e5d-4414-991d-f515f0e1632a	operator	运营		77	normal	f	t	\N	\N	\N	2026-01-01 02:35:40.393022	2026-01-01 02:35:40.394622
e2c368ce-ea8a-4165-8635-a868a1234527	b02c46d0-2e5d-4414-991d-f515f0e1632a	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 03:16:40.182406	2026-01-01 03:16:40.188689
374e6db7-d9bc-4cd0-b0b8-fc5e1808cd1e	b02c46d0-2e5d-4414-991d-f515f0e1632a	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 03:16:42.330087	2026-01-01 03:16:42.333036
b415aa57-122c-4546-aa92-3d2db3359b25	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 04:39:47.449721	2026-01-01 04:39:47.456242
d073a861-5907-4fd4-9c71-695bf0aef131	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	主播好帅	normal	f	f	\N	\N	\N	2026-01-01 04:39:49.581409	2026-01-01 04:39:49.5841
49dafebc-2376-48ec-9f9a-dfd509ac5745	ad8ef659-8d34-43d3-aff4-cc9461348cde	operator	运营		主播好帅	normal	f	t	\N	\N	\N	2026-01-01 04:40:09.493975	2026-01-01 04:40:09.496854
999219d2-ec2b-402b-93df-38b1c7f7259f	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 05:14:08.497229	2026-01-01 05:14:08.503416
abc43b2f-622a-4062-812d-4df6fb71d245	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 05:42:48.040512	2026-01-01 05:42:48.04683
a8f15186-7c4d-455b-8fcd-4d79ab17e7bf	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 05:42:49.922795	2026-01-01 05:42:49.925414
a9f4a12f-4290-4d3b-9dc8-f8de3d1fb808	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 05:42:50.122727	2026-01-01 05:42:50.125321
7a39a875-be8d-4302-81f2-4cc065ff38dc	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_3b2ad83a-e70f-490c-b9db-47029df55d9b	赵丽颖	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2025/12/29/3f6c72e8-dad3-44ea-ab0d-bfaa057c2628.png	非常好	normal	f	f	\N	\N	\N	2026-01-01 13:03:49.245755	2026-01-01 13:03:49.252417
220d46e3-8ad9-402b-8bd6-2f948a75bf9b	ad8ef659-8d34-43d3-aff4-cc9461348cde	robot_0b4f5424-aded-472a-ba71-1a3ceeccf27f	迪丽热巴	https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/common/2026/01/01/18a06aaa-174a-492b-a63b-ac343f2bfdd4.png	我爱你	normal	f	f	\N	\N	\N	2026-01-01 13:04:09.063418	2026-01-01 13:04:09.069624
\.


--
-- Data for Name: room_live_push_data; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data (id, room_id, group_id, start_time, end_time, duration, peak_viewers, total_viewers, traffic_used, is_synced, created_at, updated_at, aliyun_traffic_bytes, aliyun_bandwidth_peak, sync_status, synced_at, sync_error, estimated_traffic_bytes, actual_traffic_bytes, avg_bitrate_kbps, width, height, actual_sync_status, actual_synced_at, billing_status, billed_at, billed_traffic_bytes) FROM stdin;
28	464cc21f-d619-45fe-af92-f969ee60f0a3	G1766959475	1766959475	1766959520	45	0	0	0	0	2025-12-29 06:04:35.09443	2025-12-29 06:04:35.09443	0	0	2	2025-12-29 06:20:23.778841	\N	11250000	0	2000	480	864	0	\N	0	\N	0
2	61d070a7-9851-4e98-9ce1-3cbbb903a89f	411ad181-a4b6-481d-918e-9eec4b105445	1766758998	1766733798	3600	0	0	0	0	2025-12-26 14:03:46.633205	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
3	61d070a7-9851-4e98-9ce1-3cbbb903a89f	e95fd03e-8863-4a3c-ad1e-92e188e71edb	1766760214	1766735014	3600	0	0	0	0	2025-12-26 14:43:03.746158	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
4	61d070a7-9851-4e98-9ce1-3cbbb903a89f	0b14ee6c-caf1-445a-af8d-202a3547047b	1766760214	1766735014	3600	0	0	0	0	2025-12-26 14:43:06.406859	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
5	2b5e750e-632f-4d4f-8c72-86a0fbbe4ad1	26c579b5-fc77-466c-a0ef-ad3e4a5ad3a5	1766761623	1766736423	3600	0	0	0	0	2025-12-26 14:57:23.35517	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
6	61d070a7-9851-4e98-9ce1-3cbbb903a89f	7fd23084-ed1b-4587-b2ee-3531b61a2a14	1766760214	1766735014	3600	0	0	0	0	2025-12-26 14:43:07.438264	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
7	61d070a7-9851-4e98-9ce1-3cbbb903a89f	ad8db32a-b9fe-40ac-a434-e8f9ed7c02db	1766760611	1766735411	3600	0	0	0	0	2025-12-26 14:49:46.149722	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
8	e0cec32e-996a-4c87-9d91-9fed8f6f0a05	c39afd7d-ed4f-4603-b169-53293ab205ea	1766769391	1766744191	3600	0	0	0	0	2025-12-26 17:16:02.665135	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
9	0bbe7e96-e839-419f-80e5-c1e483e0b065	fd725a85-5e42-4dd9-b66e-4e1e8e9b9253	1766791168	1766765968	3600	0	0	0	0	2025-12-26 23:16:50.649601	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
10	c299e9a6-7a67-4e0a-8b3c-bde1b09e840f	47a77bc0-a308-4b5b-912a-f3660a57defc	1766792550	1766767350	3600	0	0	0	0	2025-12-26 23:41:34.968235	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
11	91a628d9-472e-4496-bdd4-7f5a3e7f2712	341d2679-2116-4a99-bfb3-349593f5fc67	1766794580	1766769380	3600	0	0	0	0	2025-12-27 00:15:39.995375	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
12	91a628d9-472e-4496-bdd4-7f5a3e7f2712	2839ba68-3e34-4b4f-845e-2cc640434eb3	1766795083	1766769883	3600	0	0	0	0	2025-12-27 00:24:09.063867	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
13	a695eefa-33f4-4663-8470-d127a35bcccb	e4e620b1-3753-44f5-8f68-e350ba1a7cab	1766797330	1766772130	3600	0	0	0	0	2025-12-27 01:00:08.443605	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
14	ae0286aa-616a-44da-9590-b35ef0db4cb2	d59cccc6-975f-4c9d-8dd6-5994452f5797	1766798721	1766773521	3600	0	0	0	0	2025-12-27 01:24:52.954117	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
15	a2009a0d-b13d-4ff1-8d41-8fe8217ad744	89f18c5d-b603-4605-af5f-1613cdb0fbeb	1766802946	1766777746	3600	0	0	0	0	2025-12-27 02:31:51.881271	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
16	a2009a0d-b13d-4ff1-8d41-8fe8217ad744	259fe276-741a-478e-a66d-6248e18c08d0	1766802946	1766777746	3600	0	0	0	0	2025-12-27 02:35:21.953916	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
17	9380deda-cc03-41b7-b243-ec634ffc8c35	cd9f481e-dff4-4910-91a7-ddfdc498d698	1766803252	1766778052	3600	0	0	0	0	2025-12-27 02:40:26.002904	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
18	596a1f43-c1b9-440e-a71e-9828fe801e70	69a53e2d-8d2d-460c-a6ec-b9e8db400334	1766804417	1766779217	3600	0	0	0	0	2025-12-27 02:59:53.021083	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
19	f3ab2f57-05e2-4c38-b4e0-da6d1f8a094f	189cb57a-6e9b-4e2b-a0ee-b42d20b81c7b	1766806373	1766781173	3600	0	0	0	0	2025-12-27 03:32:28.597361	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
20	21d50f3d-715b-41b0-94b9-d3cff1d15cbe	557709b6-be65-4e89-9a94-ea7b38fe3b87	1766806635	1766781435	3600	0	0	0	0	2025-12-27 03:36:52.797131	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
21	57be0038-707a-491f-b5b1-f77ed9b8447a	54742b4e-97c7-44fe-87b8-09e72572fb42	1766807967	1766782767	3600	0	0	0	0	2025-12-27 03:58:36.502199	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
22	57be0038-707a-491f-b5b1-f77ed9b8447a	7c654fec-c5c3-4234-b5f0-247027db714f	1766807967	1766782767	3600	0	0	0	0	2025-12-27 03:59:08.534648	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
23	2a0fc38d-7a65-47e9-8c50-900c281dae85	8eb257ab-f8e9-4457-ba8a-f617b9571451	1766810463	1766785263	3600	0	0	0	0	2025-12-27 04:40:32.680838	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
24	31085cb2-a6e5-4b35-b8da-376fc726e272	de1f5f53-499f-4355-a561-3c64e7027093	1766813816	1766788616	3600	0	0	0	0	2025-12-27 05:36:28.637016	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
25	700e08cc-800d-4633-a6b5-e06bb0bbbf43	b8058b6a-256d-4950-9c20-0e902d184627	1766842001	1766816801	3600	0	0	0	0	2025-12-27 13:26:13.677675	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
26	70e1ef21-5b88-42f8-a748-60fc40fe3e02	fed38f41-76b4-49fd-8da1-bd4c55a9d62a	1766878165	1766852965	3600	0	0	0	0	2025-12-27 23:26:55.867126	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
27	3b428f5e-8fba-4f11-9e4d-df24ffc1d7f6	d97b0670-dff9-4b02-ac99-aea7a5139726	1766879420	1766854220	3600	0	0	0	0	2025-12-27 23:50:01.333401	2025-12-28 00:23:55.334212	0	0	1	\N	\N	900000000	0	2000	0	0	0	\N	0	\N	0
29	cd0b0954-aee3-4bca-b238-48b38f0740f9	G1767007737	1767007737	1767009215	1478	0	0	0	0	2025-12-29 19:28:57.914374	2025-12-29 19:28:57.914374	625894250	2911253750	2	2025-12-29 20:09:03.028504	\N	739000000	625894250	4000	720	1280	0	\N	0	\N	0
32	b1733f58-82a7-4a9e-834b-a8d6ab9d40b3	G1767160756	1767160756	1767161469	713	0	0	0	0	2025-12-31 13:59:16.645685	2025-12-31 13:59:16.645685	50820777	780272687	2	2025-12-31 14:27:02.739395	\N	178250000	50820777	2000	480	864	0	\N	0	\N	0
33	b1733f58-82a7-4a9e-834b-a8d6ab9d40b3	G1767161667	1767161667	1767161798	131	0	0	0	0	2025-12-31 14:14:27.101078	2025-12-31 14:14:27.101078	14466136	368293062	2	2025-12-31 14:32:02.658214	\N	32750000	14466136	2000	480	864	0	\N	0	\N	0
30	e591fa8e-c629-4a23-a910-0476736798a7	G1767112410	1767112410	1767112811	401	0	0	0	0	2025-12-31 00:33:30.058012	2025-12-31 00:33:30.058012	122025741	1799726500	2	2025-12-31 00:56:02.883003	\N	100250000	122025741	2000	480	864	0	\N	0	\N	0
31	582d742d-f2ab-460d-95e1-13a296475437	G1767113346	1767113346	1767113391	45	0	0	0	0	2025-12-31 00:49:06.773989	2025-12-31 00:49:06.773989	13827394	856543312	2	2025-12-31 01:05:02.498572	\N	11250000	13827394	2000	480	864	0	\N	0	\N	0
35	b1733f58-82a7-4a9e-834b-a8d6ab9d40b3	G1767164119	1767164119	1767164625	506	0	0	0	0	2025-12-31 14:55:19.863876	2025-12-31 14:55:19.863876	35038235	511411062	2	2025-12-31 15:19:02.483913	\N	126500000	35038235	2000	480	864	0	\N	0	\N	0
37	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	G1767166331	1767166331	1767170388	4057	0	0	0	0	2025-12-31 15:32:11.775473	2025-12-31 15:32:11.775473	972034351	1813484375	2	2025-12-31 16:55:02.689407	\N	1014250000	972034351	2000	480	864	0	\N	0	\N	0
36	b1733f58-82a7-4a9e-834b-a8d6ab9d40b3	G1767164901	1767164901	1767166270	1369	0	0	0	0	2025-12-31 15:08:21.820719	2025-12-31 15:08:21.820719	92307734	940746375	2	2025-12-31 15:47:02.93634	\N	342250000	92307734	2000	480	864	0	\N	0	\N	0
38	51d8c1ec-5880-4e99-9fad-78ddf2dae2dc	G1767170959	1767170959	1767171593	634	0	0	0	0	2025-12-31 16:49:19.148992	2025-12-31 16:49:19.148992	137472234	1798768875	2	2025-12-31 17:15:02.652897	\N	158500000	137472234	2000	480	864	0	\N	0	\N	0
34	b1733f58-82a7-4a9e-834b-a8d6ab9d40b3	G1767161958	1767161958	1767163983	2025	0	0	0	0	2025-12-31 14:19:18.106113	2025-12-31 14:19:18.106113	211474444	1620380125	2	2025-12-31 15:09:02.65846	\N	506250000	211474444	2000	480	864	0	\N	0	\N	0
39	824f54cd-df88-4c00-8f84-32bdd3757c57	G1767184010	1767184010	1767186273	2263	0	0	0	0	2025-12-31 20:26:50.23234	2025-12-31 20:26:50.23234	557357811	1811058625	2	2025-12-31 21:20:02.868505	\N	565750000	557357811	2000	480	864	0	\N	0	\N	0
41	824f54cd-df88-4c00-8f84-32bdd3757c57	G1767187463	1767187463	1767187774	311	0	0	0	0	2025-12-31 21:24:23.538613	2025-12-31 21:24:23.538613	169690144	1813906375	2	2025-12-31 21:45:02.699706	\N	77750000	169690144	2000	480	864	0	\N	0	\N	0
42	824f54cd-df88-4c00-8f84-32bdd3757c57	G1767187798	1767187798	1767188104	306	0	0	0	0	2025-12-31 21:29:58.033385	2025-12-31 21:29:58.033385	116586087	1813906375	2	2025-12-31 21:51:02.73248	\N	76500000	116586087	2000	480	864	0	\N	0	\N	0
40	824f54cd-df88-4c00-8f84-32bdd3757c57	G1767187263	1767187263	1767187423	160	0	0	0	0	2025-12-31 21:21:03.345982	2025-12-31 21:21:03.345982	143605388	1813906375	2	2025-12-31 21:39:02.966488	\N	40000000	143605388	2000	480	864	0	\N	0	\N	0
43	ac2f1949-a478-4561-9651-fa6080cb9821	G1767193303	1767193303	1767193588	285	0	0	0	0	2025-12-31 23:01:43.878189	2025-12-31 23:01:43.878189	189104295	1800836	2	2025-12-31 23:22:02.617907	\N	71250000	189104295	2000	480	864	0	\N	0	\N	0
44	ac2f1949-a478-4561-9651-fa6080cb9821	G1767193597	1767193597	1767194536	939	0	0	0	0	2025-12-31 23:06:37.920518	2025-12-31 23:06:37.920518	263113824	1800836	2	2025-12-31 23:38:02.523073	\N	234750000	263113824	2000	480	864	0	\N	0	\N	0
45	ac2f1949-a478-4561-9651-fa6080cb9821	G1767194538	1767194538	1767194542	4	0	0	0	0	2025-12-31 23:22:18.949912	2025-12-31 23:22:18.949912	58161431	1799219	2	2025-12-31 23:38:02.700392	\N	1000000	58161431	2000	480	864	0	\N	0	\N	0
48	b02c46d0-2e5d-4414-991d-f515f0e1632a	G1767205798	1767205798	1767206195	397	0	0	0	0	2026-01-01 02:29:58.108689	2026-01-01 02:29:58.108689	161661899	1799318	2	2026-01-01 02:52:02.601957	\N	99250000	161661899	2000	480	864	0	\N	0	\N	0
46	10997453-eeb3-4837-857f-7a73d6d9bff3	G1767198019	1767198019	1767201293	3274	0	0	0	0	2026-01-01 00:20:19.800872	2026-01-01 00:20:19.800872	801430913	1802335	2	2026-01-01 01:30:02.642994	\N	818500000	801430913	2000	480	864	0	\N	0	\N	0
49	b02c46d0-2e5d-4414-991d-f515f0e1632a	G1767206237	1767206237	1767206245	8	0	0	0	0	2026-01-01 02:37:17.928244	2026-01-01 02:37:17.928244	81142154	1799318	2	2026-01-01 02:53:02.399982	\N	2000000	81142154	2000	480	864	0	\N	0	\N	0
47	39ec6140-64cd-4399-ba05-9f4c64febc5b	G1767203691	1767203691	1767204475	784	0	0	0	0	2026-01-01 01:54:51.99003	2026-01-01 01:54:51.99003	230961222	1797443	2	2026-01-01 02:23:02.593228	\N	196000000	230961222	2000	480	864	0	\N	0	\N	0
53	b02c46d0-2e5d-4414-991d-f515f0e1632a	G1767210573	1767210574	1767211504	930	0	0	0	0	2026-01-01 03:49:34.008239	2026-01-01 03:49:34.008239	246470067	1798795	2	2026-01-01 04:21:02.688827	\N	232500000	246470067	2000	480	864	0	\N	0	\N	0
50	b02c46d0-2e5d-4414-991d-f515f0e1632a	G1767206256	1767206256	1767206336	80	0	0	0	0	2026-01-01 02:37:36.051874	2026-01-01 02:37:36.051874	82550974	1799318	2	2026-01-01 02:54:02.270084	\N	20000000	82550974	2000	480	864	0	\N	0	\N	0
55	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767216531	1767216531	1767217556	1025	0	0	0	0	2026-01-01 05:28:51.076342	2026-01-01 05:28:51.076342	238975136	1817906	2	2026-01-01 06:01:02.440031	\N	256250000	238975136	2000	480	864	0	\N	0	\N	0
51	b02c46d0-2e5d-4414-991d-f515f0e1632a	G1767206621	1767206621	1767207386	765	0	0	0	0	2026-01-01 02:43:41.952211	2026-01-01 02:43:41.952211	181092986	1815812	2	2026-01-01 03:12:02.352446	\N	191250000	181092986	2000	480	864	0	\N	0	\N	0
52	b02c46d0-2e5d-4414-991d-f515f0e1632a	G1767208400	1767208400	1767209550	1150	0	0	0	0	2026-01-01 03:13:20.065196	2026-01-01 03:13:20.065196	307142222	1803185	2	2026-01-01 03:48:02.606252	\N	287500000	307142222	2000	480	864	0	\N	0	\N	0
54	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767213084	1767213084	1767215868	2784	0	0	0	0	2026-01-01 04:31:24.184211	2026-01-01 04:31:24.184211	687701284	1811750	2	2026-01-01 05:33:02.678782	\N	696000000	687701284	2000	480	864	0	\N	0	\N	0
57	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767240843	1767240843	1767241239	396	0	0	0	0	2026-01-01 12:14:03.728673	2026-01-01 12:14:03.728673	114495772	1771141	2	2026-01-01 12:36:02.571797	\N	99000000	114495772	2000	480	864	0	\N	0	\N	0
56	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767217916	1767217916	1767218241	325	0	0	0	0	2026-01-01 05:51:56.891278	2026-01-01 05:51:56.891278	60059415	1797584	2	2026-01-01 06:13:02.602214	\N	81250000	60059415	2000	480	864	0	\N	0	\N	0
58	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767241497	1767241497	1767242385	888	0	0	0	0	2026-01-01 12:24:57.839568	2026-01-01 12:24:57.839568	196530074	1802945	2	2026-01-01 12:55:02.566308	\N	222000000	196530074	2000	480	864	0	\N	0	\N	0
59	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767243286	1767243286	1767244770	1484	0	0	0	0	2026-01-01 12:54:46.454292	2026-01-01 12:54:46.454292	381887528	1801751	2	2026-01-01 13:35:02.443645	\N	371000000	381887528	2000	480	864	0	\N	0	\N	0
60	ad8ef659-8d34-43d3-aff4-cc9461348cde	G1767246122	1767246122	1767246575	453	0	0	0	0	2026-01-01 13:42:02.869235	2026-01-01 13:42:02.869235	147325626	1797019	2	2026-01-01 14:05:02.621303	\N	113250000	147325626	2000	480	864	0	\N	0	\N	0
61	81159507-4348-42eb-92a6-8b2174885c4a	G1767248985	1767248985	1767249659	674	0	0	0	0	2026-01-01 14:29:45.664732	2026-01-01 14:29:45.664732	184501210	1808983	2	2026-01-01 14:56:02.599318	\N	168500000	184501210	2000	480	864	0	\N	0	\N	0
62	6d87a976-638b-4550-9528-c10006e91ebd	G1767858035	1767858035	1767858169	134	0	0	0	0	2026-01-08 15:40:35.66651	2026-01-08 15:40:35.66651	70517701	2167632	2	2026-01-08 15:58:12.72728	\N	33500000	70517701	2000	480	864	0	\N	0	\N	0
63	6d87a976-638b-4550-9528-c10006e91ebd	G1767858344	1767858344	1767858884	540	0	0	0	0	2026-01-08 15:45:44.613152	2026-01-08 15:45:44.613152	141838104	2167632	2	2026-01-08 16:10:12.617622	\N	135000000	141838104	2000	480	864	0	\N	0	\N	0
\.


--
-- Data for Name: room_products; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_products (id, room_id, product_id, sort, is_online, is_explaining, sales_count, created_at, in_cart) FROM stdin;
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
-- Data for Name: room_robots; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_robots (id, room_id, robot_id, content, auto_send, send_interval, created_at, is_active, updated_at) FROM stdin;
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
-- Data for Name: room_statistics; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_statistics (id, room_id, online_count, peak_online, total_views, like_count, share_count, danmaku_count, sales_amount, order_count, updated_at) FROM stdin;
\.


--
-- Data for Name: room_traffic_detail; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail (id, room_id, group_id, stream_name, time_point, traffic_bytes, bandwidth_bps, source, created_at) FROM stdin;
\.


--
-- Data for Name: room_user_statuses; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_user_statuses (id, room_id, member_id, nickname, avatar, status, reason, expire_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: room_users; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.room_users (id, room_id, member_id, is_online, province, city, device_type, joined_at, left_at, created_at) FROM stdin;
\.


--
-- Data for Name: seckill_activities; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_activities (id, name, start_time, end_time, status, sort_order, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: seckill_orders; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_orders (id, activity_id, seckill_product_id, member_id, order_id, quantity, created_at) FROM stdin;
\.


--
-- Data for Name: seckill_products; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_products (id, activity_id, product_id, sku_id, seckill_price, original_price, stock, sold, limit_per_user, sort_order, created_at) FROM stdin;
\.


--
-- Data for Name: sensitive_words; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.sensitive_words (id, word, is_global, room_id, created_at) FROM stdin;
\.


--
-- Data for Name: share_records; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.share_records (id, promoter_id, share_type, target_id, share_channel, click_count, order_count, order_amount, commission_amount, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: shop_configs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs (id, shop_name, shop_logo, shop_description, contact_phone, contact_email, contact_address, business_hours, payment_wechat_enabled, payment_alipay_enabled, order_auto_cancel_minutes, order_auto_receive_days, order_auto_complete_days, refund_auto_agree_days, refund_return_address, refund_return_phone, refund_return_name, shipping_free_amount, shipping_default_template_id, settings, created_at, updated_at, shop_slogan, shop_notices, wechat_app_id, wechat_app_secret, mini_app_id, mini_app_secret, share_title, share_desc, share_image, service_qr_code, jwt_operator_secret, jwt_user_secret, jwt_operator_expire_hours, jwt_user_expire_hours) FROM stdin;
default	我的店铺							f	f	0	0	0	0				0.00		{"banners": [{"link": "", "image": "https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/avatar/2025/12/27/4017822a-3854-4dc2-b2e5-b23b73eaf442.png"}], "contact_name": "", "service_phone": "", "wechat_qrcode": ""}	2025-12-26 02:49:10.431082	2026-01-08 08:12:45.83544	精选好物 品质购物	["欢迎光临本店"]		\N		b5d0822d62bce60fb3fc2ead45a17a32	精选好物 品质购物	发现更多优质商品			\N	\N	168	168
\.


--
-- Data for Name: shop_diy_configs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs (id, tenant_id, config_type, config, created_at, updated_at) FROM stdin;
1	default	theme	{"navStyle": "gradient", "cardRadius": 24, "navBgColor": "#e93323", "buttonStyle": "solid", "pageBgColor": "#f5f5f5", "buttonRadius": 14, "navTextColor": "white", "primaryColor": "#1890ff", "gradientColor": "#ff6b35", "tabBarActiveColor": "#e93323", "tabBarInactiveColor": "#999999"}	2025-12-28 03:01:22.838639+08	2026-01-05 04:35:02.345258+08
11	default	product_detail	{"footer": {"buyColor": "#e93323", "showCart": true, "cartColor": "#ff9500", "buttonStyle": "square", "showCollect": true, "showService": true}, "showSales": true, "showStock": true, "priceStyle": "highlight", "showCoupon": true, "showPoints": true, "bannerStyle": "fullscreen", "serviceTags": ["genuine", "return7", "fast"], "bannerHeight": 340, "showShopInfo": true, "showVipPrice": true, "showPromotion": true, "showShareEarn": true, "indicatorStyle": "dot", "showServiceTags": true, "showOriginalPrice": true}	2025-12-29 07:42:32.085941+08	2026-01-05 04:35:52.306009+08
7	default	user_center	{"menus": [{"icon": "address", "link": "/pages/users/address/list", "name": "收货地址"}, {"icon": "coupon", "link": "/pages/users/coupon/list", "name": "优惠券"}, {"icon": "collect", "link": "/pages/users/collect/list", "name": "我的收藏"}, {"icon": "service", "link": "", "name": "联系客服"}], "order": {"show": true, "items": ["pending_payment", "pending_shipment", "pending_receipt", "pending_review", "after_sale"], "style": "icon"}, "header": {"bgType": "gradient", "height": 200, "bgColor": "#e93323", "bgImage": "", "gradientEnd": "#ff6b35", "gradientStart": "#e93323"}, "member": {"showLevel": true, "showCoupon": true, "showPoints": true, "showBalance": true, "showCollect": true, "showHistory": false}}	2025-12-29 07:40:28.123125+08	2026-01-05 04:36:26.766654+08
10	default	floating_menu	{"style": "circle", "enabled": false, "mainIcon": "menu", "position": "right-bottom", "mainColor": "#e93323", "menuItems": [{"icon": "service", "name": "客服", "linkType": "service", "linkValue": ""}, {"icon": "phone", "name": "电话", "linkType": "phone", "linkValue": "400-123-4567"}, {"icon": "home", "name": "首页", "linkType": "page", "linkValue": "/pages/index/index"}]}	2025-12-29 07:42:18.447715+08	2026-01-05 05:52:09.233704+08
9	default	category	{"style": "left-right", "iconSize": 56, "showCart": true, "showIcon": true, "topCount": 5, "topStyle": "scroll", "iconShape": "rounded", "leftWidth": 100, "showSales": true, "activeStyle": "line", "gridColumns": 4, "leftBgColor": "#f5f5f5", "productLayout": "three"}	2025-12-29 07:40:57.979436+08	2026-01-05 05:52:48.615867+08
\.


--
-- Data for Name: site_traffic_log; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log (id, type, traffic, before_traffic, after_traffic, memo, remark, room_id, group_id, created_at) FROM stdin;
\.


--
-- Data for Name: spec_templates; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.spec_templates (id, name, spec_values, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: spread_rebind_logs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.spread_rebind_logs (id, operation_type, operator_id, operator_name, target_ids, old_value, new_value, affected_count, remark, created_at) FROM stdin;
\.


--
-- Data for Name: stock_locks; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.stock_locks (id, order_id, product_id, sku_id, quantity, status, created_at, expire_at) FROM stdin;
011c7db5-13ed-4a46-8b4d-02d6a1a2eb41	a454f9a0-2b40-4964-bc73-0a7109fad322	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-07 11:17:47.025374	2026-01-07 11:47:47.014046
89d47fca-77e3-496a-bf43-96383237bd2a	86e9dee9-36cf-4cd8-a93b-292303d022db	b7a0f7b0-6fac-4034-b91a-2517e191bed7		1	released	2026-01-07 11:18:06.51902	2026-01-07 11:48:06.511627
bcbf043d-aae6-44e9-85cb-63e0f4d260b3	7367539c-1e83-438a-aeae-7d9550d8ab1e	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		1	released	2026-01-08 06:00:18.738908	2026-01-08 06:30:18.727392
30084d6c-1b1e-4ae3-a5fb-ae1ad2eb98e7	59efd2c8-2536-4360-b8b3-963b102f2bad	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:47:21.682258	2026-01-08 06:17:21.671051
bb20a51a-2f5d-4b0b-a18d-6b763fc095c6	69acf8b1-7bc4-4b5f-afcf-9290bc570eb3	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:31:28.246141	2026-01-08 06:01:28.235
00c7815e-2246-4f16-abeb-39744fcb1b72	15df9483-7d87-47be-a17b-87d294b59c31	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:40:49.718193	2026-01-08 06:10:49.707041
7e5cf639-0626-425a-99bd-ca161126bd95	b6649445-429b-4cf1-841a-c61a261fa7d0	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:31:09.338525	2026-01-08 06:01:09.326037
d1ef1ccc-f331-4c1c-9d9b-36d4161798a0	4f6ab170-aec9-4ecb-8dfa-816e02ac8120	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:27:11.869855	2026-01-08 05:57:11.858578
ffda5673-a452-4af0-96d2-f8b1a1ce245b	cd350404-3ec8-46f7-ae89-ea62c8a0c432	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:23:25.180075	2026-01-08 05:53:25.165758
82bbe300-fc3d-44ab-8131-0c308bff9480	b08574c7-3f4d-4bc7-a789-193fbf963e1d	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-08 05:22:37.224159	2026-01-08 05:52:37.212142
f47f2e9c-581f-461d-aee8-2c26ffa0a694	38931ed4-19aa-45fe-a062-809d865880af	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-07 11:02:49.041442	2026-01-07 11:32:49.029995
a27a9227-0cee-4ef2-94f6-3202dd504e3e	d9ed247d-865d-42ee-902d-c8c0b1e18483	8145ef73-4009-45ed-81f1-eff0b394b61c		1	released	2026-01-07 02:39:56.226862	2026-01-07 03:09:56.215652
d4be4b3e-7c3c-48e0-825b-cb0e13169891	82079e9e-4b4b-4f95-8df5-ca0dadad2cfa	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		1	released	2026-01-08 07:37:04.050032	2026-01-08 08:07:04.038655
a870199d-c7f0-42e0-9196-db95f5f6e84f	ae029df9-7028-4a53-a422-be94dc822f3d	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		1	released	2026-01-08 07:24:33.671447	2026-01-08 07:54:33.660569
a9a0bca2-3591-45d0-8425-123e6afe61d2	7627c543-d47e-4419-a9fc-b7f72aab24f2	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		1	locked	2026-01-08 15:46:47.961344	2026-01-08 16:16:47.948955
6cd22b67-240f-41be-9f37-f41aae1a480c	41862f79-51a0-4ef1-aba5-2a89738bf8b2	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		1	locked	2026-01-08 15:47:15.094962	2026-01-08 16:17:15.082844
448d455b-1b57-40be-9af1-271507ab19df	21f8911f-6300-43af-a784-471094c3682d	ab9785f0-b7f9-43aa-a9a0-04eaf97027e0		1	consumed	2026-01-08 16:08:05.672954	2026-01-08 16:38:05.661122
\.


--
-- Data for Name: system_configs; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.system_configs (key, value, description, created_at, updated_at) FROM stdin;
distribution_settings	{"enabled":true,"brokerage_level":2,"one_brokerage_rate":10,"two_brokerage_rate":5,"self_brokerage":false,"binding_type":1,"binding_days":0,"frozen_days":0,"extract_min_price":0,"extract_max_price":0,"division_enabled":false,"need_audit":false,"become_condition":0,"become_condition_value":0,"poster_image":"https://live-commerce-xxx.oss-cn-hangzhou.aliyuncs.com/images/cover/2025/12/29/24f8932c-ad27-47bc-9d59-4ae7b30c7b1a.jpg","qrcode_position":{"x":275,"y":1100}}	\N	2025-12-30 16:43:57.153043	2025-12-30 21:38:51.739775
\.


--
-- Data for Name: tenant_traffic; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic (id, total_traffic, used_traffic, remaining_traffic, updated_at) FROM stdin;
\.


--
-- Data for Name: user_addresses; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_addresses (id, user_id, name, phone, province, city, district, detail, is_default, created_at, updated_at) FROM stdin;
1fac3baa-67e9-49d8-afa1-898237a22f7b	dfe2fdbf243ba22e4f966d44340fae59	罗伯特	18053376318	山东省	淄博市	张店区	四宝山街道中润·华侨城四组团	f	2026-01-01 04:36:28.110644	2026-01-01 14:36:36.727576
96ce3a78-8895-4864-82c3-81bbe34441b2	dfe2fdbf243ba22e4f966d44340fae59	罗伯特	18053376318	山东省	淄博市	张店区	四宝山街道中润·华侨城四组团	f	2026-01-07 00:43:17.588673	2026-01-07 00:43:17.588673
\.


--
-- Data for Name: user_brokerages; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_brokerages (id, uid, link_id, order_uid, order_price, type, title, number, balance, mark, status, frozen_time, pm, created_at) FROM stdin;
\.


--
-- Data for Name: user_collections; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_collections (id, user_id, product_id, created_at) FROM stdin;
b19594ce-2a4c-42ee-918e-9b43782c8f77	dfe2fdbf243ba22e4f966d44340fae59		2026-01-07 00:43:50.759989
\.


--
-- Data for Name: user_coupons; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_coupons (id, user_id, coupon_id, status, used_at, order_id, expire_time, created_at, used_order_id) FROM stdin;
\.


--
-- Data for Name: user_extracts; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_extracts (id, uid, real_name, extract_type, bank_code, bank_name, bank_address, alipay_code, wechat, qrcode_url, extract_price, balance, mark, status, fail_msg, fail_time, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: user_groups; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_groups (id, name, description, type, conditions, member_count, is_enabled, last_sync_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: user_red_packets; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_red_packets (id, user_id, red_packet_id, amount, status, created_at) FROM stdin;
\.


--
-- Data for Name: user_tags; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.user_tags (id, name, color, description, user_count, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: watch_reward_records; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records (id, reward_id, room_id, member_id, watch_duration, amount, status, joined_at, eligible_at, claimed_at, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: watch_rewards; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards (id, room_id, name, type, status, start_time, end_time, watch_duration, auto_claim, auto_claim_delay, total_budget, used_budget, max_participants, participants, level_rewards, created_at, updated_at, coupon_id) FROM stdin;
\.


--
-- Data for Name: wechat_pay_config; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.wechat_pay_config (id, app_id, mch_id, api_key, api_key_v3, serial_no, private_key, certificate, notify_url, enabled, created_at, updated_at) FROM stdin;
default	wx25ec93223a45e105	1102732016	4f60151c79b1f63d186bf90a28cc71c2		3A9EE27ADA77E48D54568C7AD6DE32B634DEB8EB	-----BEGIN PRIVATE KEY-----\nMIIEvAIBADANBgkqhkiG9w0BAQEFAASCBKYwggSiAgEAAoIBAQCpbRDW61Wdmw24\nSf0AMkaUmzgUywwJBXxXUiDOBg+Cmbkoe1SzC6EbsHyyuUvgVUprVcN+/wNm/LsY\n3+FWlft7n7FcgsjNkniKkiCKvf92RzDjUK/GbQ2U8dZN0x4r11TTetBmUA2mKFvk\n/VHUL1j0XLNIWJGgd+I7NX3VDKVr5eqZ8RyFGrW4kZX4fzpoVrC5kIUIQykrjpII\nACe4VPct/ZFMV8qgm3+JGuNfHeQghjwzL4n8mxWt/vpBmnbyEl8uEmOiYZTbbtdP\n38scp4Gqtue9uH6h6gh9zt3QfocDXJNSy/L2KzPCGAJe248Qh0wAS89dhP+8QQb0\nValW7PPBAgMBAAECggEAdoIMglhQJZK8UQinyEhiaDX+T0ULoQ/OPoH64kEI/lAq\nXG+P+kELKwQS5SyJL1xZVqTBvwX/Sj1DXY3T362/H2S/ObddX7WxTTQTQRjPJNt9\nDbN1j/TdyC40uXEPrJjNA7PnK3mZYnzecljisOmBbkOdP+B71GOmwcWTw785wjMH\nglJNNa07A5DbuNfcNSfF49G2toNRx5m8/bjiPoivLdEwrU2sTH+X50PPbANl+mrH\nxBQSyxwbV2iEVP46pKKg0rhLBom+PVQwETGbEKDo4WoeU2H8oamdTbEa2OjoGU+H\nw49qKlCMqXWXU4jC4xKurgtWCjDU2WkX4zkBLU9nxQKBgQDZB0P/bWqd3iEEnOis\nPh2UfHTmw7sUlHv/i8k7oIJYp2JgHVRcOFnvRh/BvT814hQx/W1JnUpW2j3Re3ml\nGQrgzVIBJUGGOEqGOk7JGtN+65M7jM+V4HAbRDB0aaQPAWXYA0MENmxkH4/tbp9Y\nY2N9Ii+u/k0UPtMJtdAvhHTtHwKBgQDH2YifFWJ0DJycfrYkHtHRmpbh469D76a8\nxjLvYUgrXsUP5auBVnsuryHlMSiRyUcqn5M/TJAqknBTJXyAuOIdKSEIJ44OhQQ+\nHIsXpsRh5NW5r6BcUXXpXU01tK4+srdHqnpRx+OhRD25oA7JZ6pOmpfKI2/WY+oP\nEXi/G4cjHwKBgDvup7Z3zsN9vfx6ID7AgIaqv9WiI52RS5TMU2vl7VjyEFaegtdc\nsGlFIivsSPJmVlFfvLhheU/2wK+Cu5r+CWT/DjBGy4t3LA1ZOLyMbe9UurntLr4i\n1pKRCBh9u9Jw/mDitbUKGnCjzqkwrUxJVgYOVMCsdTisCLdbv/v/RhLdAoGAAbnZ\nOjZ/ES2CtL9LZ2h0u3CwWOcUfmu1bu/vRK38Z5N79DUxk/5hNfgBPO99wDSSzsVu\nCh/pJtT4717lgl8WZNYUGPPugCWZ8cdhVCT2kTnetqnTorh5YjiSECKtVpFIj+/i\n+o3VY3Epb074kbi5edBP+0jvEFTwkoy+FDhypFUCgYBsR7mQ7BDpuHfBO6SK/8eg\nQwbaP35g2u41Ph1HnVK+1q8ystd99ejKAx4EZFfuJ9mXRCy8tLkPza0MF2xDH9Ew\nIgpXut8bTwZyAMIMam8yGZYB8lhstSBJQPLHkzgEfrXfhLCazW94+f4o9v0JLE9w\n3mQLKPqi0hqx5zxRX5b+RA==\n-----END PRIVATE KEY-----\n	-----BEGIN CERTIFICATE-----\nMIIEPTCCAyWgAwIBAgIUb9c0TF/TSPM5RLEONgAY1ePUMNswDQYJKoZIhvcNAQEL\nBQAwXjELMAkGA1UEBhMCQ04xEzARBgNVBAoTClRlbnBheS5jb20xHTAbBgNVBAsT\nFFRlbnBheS5jb20gQ0EgQ2VudGVyMRswGQYDVQQDExJUZW5wYXkuY29tIFJvb3Qg\nQ0EwHhcNMjYwMTA0MTc0OTM4WhcNMzEwMTAzMTc0OTM4WjCBljETMBEGA1UEAwwK\nMTEwMjczMjAxNjEbMBkGA1UECgwS5b6u5L+h5ZWG5oi357O757ufMUIwQAYDVQQL\nDDnlhbDopb/ljr/lgrLmnb7nvZHnu5znp5HmioDlt6XkvZzlrqTvvIjkuKrkvZPl\nt6XllYbmiLfvvIkxCzAJBgNVBAYTAkNOMREwDwYDVQQHDAhTaGVuWmhlbjCCASIw\nDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEBAKltENbrVZ2bDbhJ/QAyRpSbOBTL\nDAkFfFdSIM4GD4KZuSh7VLMLoRuwfLK5S+BVSmtVw37/A2b8uxjf4VaV+3ufsVyC\nyM2SeIqSIIq9/3ZHMONQr8ZtDZTx1k3THivXVNN60GZQDaYoW+T9UdQvWPRcs0hY\nkaB34js1fdUMpWvl6pnxHIUatbiRlfh/OmhWsLmQhQhDKSuOkggAJ7hU9y39kUxX\nyqCbf4ka418d5CCGPDMvifybFa3++kGadvISXy4SY6JhlNtu10/fyxyngaq25724\nfqHqCH3O3dB+hwNck1LL8vYrM8IYAl7bjxCHTABLz12E/7xBBvRVqVbs88ECAwEA\nAaOBuTCBtjAJBgNVHRMEAjAAMAsGA1UdDwQEAwID+DCBmwYDVR0fBIGTMIGQMIGN\noIGKoIGHhoGEaHR0cDovL2V2Y2EuaXRydXMuY29tLmNuL3B1YmxpYy9pdHJ1c2Ny\nbD9DQT0xQkQ0MjIwRTUwREJDMDRCMDZBRDM5NzU0OTg0NkMwMUMzRThFQkQyJnNn\nPUhBQ0M0NzFCNjU0MjJFMTJCMjdBOUQzM0E4N0FEMUNERjU5MjZFMTQwMzcxMA0G\nCSqGSIb3DQEBCwUAA4IBAQAw/6sWqYjcrnvl+kgk/P8fmsmOV9dkaFICDyPet+vG\ntwIowebD8+7oWFHLtsIGcMVoXkKHHGVIsvKaHk/yJH/2HTWWBJv2DDAl9hK3zz24\n2vul3G3e8brC6bm2ethb8li+oY9mZ7ge9icejugB5KatzCvVIvm85j/V9MLsEnPY\nun8n7R9DiReuncq5Y06K72W+dMToT9URw4Z1eGcNmu5VkO3WH3v0FNxHA8h06wBX\nVrQVZ6sCjcstQkn7nro5GqzQ48MlOqveen+uyi3Hh/yaRKRQ3faXaAahziQ6IxYw\nr5HDhO32+9dZVj2ysql2Gqbu1bsD48J5ljZK3XRDe0Ph\n-----END CERTIFICATE-----\n	https://h5.hezechenxiu.cn/api/v1/payment/notify	t	2026-01-01 14:58:43.740333	2026-01-01 14:58:43.740333
\.


--
-- Data for Name: withdraws; Type: TABLE DATA; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

COPY tenant_69947e17bf10cf53de12a6082a1fe610.withdraws (id, promoter_id, promoter_name, promoter_phone, promoter_avatar, amount, balance, status, remark, reject_reason, payment_proof, reviewed_by, reviewed_at, paid_at, created_at, updated_at) FROM stdin;
\.


--
-- Name: room_live_push_data_id_seq; Type: SEQUENCE SET; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

SELECT pg_catalog.setval('tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data_id_seq', 63, true);


--
-- Name: room_traffic_detail_id_seq; Type: SEQUENCE SET; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

SELECT pg_catalog.setval('tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail_id_seq', 1, false);


--
-- Name: shop_diy_configs_id_seq; Type: SEQUENCE SET; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

SELECT pg_catalog.setval('tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs_id_seq', 24, true);


--
-- Name: site_traffic_log_id_seq; Type: SEQUENCE SET; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

SELECT pg_catalog.setval('tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log_id_seq', 1, false);


--
-- Name: tenant_traffic_id_seq; Type: SEQUENCE SET; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

SELECT pg_catalog.setval('tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic_id_seq', 1, false);


--
-- Name: addresses addresses_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.addresses
    ADD CONSTRAINT addresses_pkey PRIMARY KEY (id);


--
-- Name: after_sale_logs after_sale_logs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.after_sale_logs
    ADD CONSTRAINT after_sale_logs_pkey PRIMARY KEY (id);


--
-- Name: after_sales after_sales_after_sale_no_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.after_sales
    ADD CONSTRAINT after_sales_after_sale_no_key UNIQUE (after_sale_no);


--
-- Name: after_sales after_sales_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.after_sales
    ADD CONSTRAINT after_sales_pkey PRIMARY KEY (id);


--
-- Name: agent_level_tasks agent_level_tasks_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.agent_level_tasks
    ADD CONSTRAINT agent_level_tasks_pkey PRIMARY KEY (id);


--
-- Name: agent_levels agent_levels_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.agent_levels
    ADD CONSTRAINT agent_levels_pkey PRIMARY KEY (id);


--
-- Name: alipay_config alipay_config_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.alipay_config
    ADD CONSTRAINT alipay_config_pkey PRIMARY KEY (id);


--
-- Name: anchors anchors_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.anchors
    ADD CONSTRAINT anchors_pkey PRIMARY KEY (id);


--
-- Name: auto_tag_rules auto_tag_rules_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules
    ADD CONSTRAINT auto_tag_rules_pkey PRIMARY KEY (id);


--
-- Name: brands brands_name_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.brands
    ADD CONSTRAINT brands_name_key UNIQUE (name);


--
-- Name: brands brands_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.brands
    ADD CONSTRAINT brands_pkey PRIMARY KEY (id);


--
-- Name: brokerages brokerages_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.brokerages
    ADD CONSTRAINT brokerages_pkey PRIMARY KEY (id);


--
-- Name: capital_flows capital_flows_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.capital_flows
    ADD CONSTRAINT capital_flows_pkey PRIMARY KEY (id);


--
-- Name: cart_items cart_items_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.cart_items
    ADD CONSTRAINT cart_items_pkey PRIMARY KEY (id);


--
-- Name: carts carts_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.carts
    ADD CONSTRAINT carts_pkey PRIMARY KEY (id);


--
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- Name: collections collections_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.collections
    ADD CONSTRAINT collections_pkey PRIMARY KEY (id);


--
-- Name: commission_policies commission_policies_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.commission_policies
    ADD CONSTRAINT commission_policies_pkey PRIMARY KEY (id);


--
-- Name: commission_withdrawals commission_withdrawals_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.commission_withdrawals
    ADD CONSTRAINT commission_withdrawals_pkey PRIMARY KEY (id);


--
-- Name: commissions commissions_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.commissions
    ADD CONSTRAINT commissions_pkey PRIMARY KEY (id);


--
-- Name: complaint_media complaint_media_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_media
    ADD CONSTRAINT complaint_media_pkey PRIMARY KEY (id);


--
-- Name: complaint_notifications complaint_notifications_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications
    ADD CONSTRAINT complaint_notifications_pkey PRIMARY KEY (id);


--
-- Name: complaint_operation_logs complaint_operation_logs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs
    ADD CONSTRAINT complaint_operation_logs_pkey PRIMARY KEY (id);


--
-- Name: complaint_orders complaint_orders_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders
    ADD CONSTRAINT complaint_orders_pkey PRIMARY KEY (id);


--
-- Name: complaint_quick_replies complaint_quick_replies_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_quick_replies
    ADD CONSTRAINT complaint_quick_replies_pkey PRIMARY KEY (id);


--
-- Name: complaints complaints_complaint_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaints
    ADD CONSTRAINT complaints_complaint_id_key UNIQUE (complaint_id);


--
-- Name: complaints complaints_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaints
    ADD CONSTRAINT complaints_pkey PRIMARY KEY (id);


--
-- Name: coupons coupons_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.coupons
    ADD CONSTRAINT coupons_pkey PRIMARY KEY (id);


--
-- Name: distribution_settings distribution_settings_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.distribution_settings
    ADD CONSTRAINT distribution_settings_pkey PRIMARY KEY (id);


--
-- Name: diy_pages diy_pages_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages
    ADD CONSTRAINT diy_pages_pkey PRIMARY KEY (id);


--
-- Name: express_companies express_companies_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.express_companies
    ADD CONSTRAINT express_companies_pkey PRIMARY KEY (id);


--
-- Name: extracts extracts_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.extracts
    ADD CONSTRAINT extracts_pkey PRIMARY KEY (id);


--
-- Name: feature_switch_configs feature_switch_configs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.feature_switch_configs
    ADD CONSTRAINT feature_switch_configs_pkey PRIMARY KEY (id);


--
-- Name: feedbacks feedbacks_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks
    ADD CONSTRAINT feedbacks_pkey PRIMARY KEY (id);


--
-- Name: finance_withdraws finance_withdraws_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.finance_withdraws
    ADD CONSTRAINT finance_withdraws_pkey PRIMARY KEY (id);


--
-- Name: freight_free_rules freight_free_rules_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.freight_free_rules
    ADD CONSTRAINT freight_free_rules_pkey PRIMARY KEY (id);


--
-- Name: freight_regions freight_regions_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.freight_regions
    ADD CONSTRAINT freight_regions_pkey PRIMARY KEY (id);


--
-- Name: freight_templates freight_templates_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.freight_templates
    ADD CONSTRAINT freight_templates_pkey PRIMARY KEY (id);


--
-- Name: group_activities group_activities_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.group_activities
    ADD CONSTRAINT group_activities_pkey PRIMARY KEY (id);


--
-- Name: group_members group_members_group_id_member_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.group_members
    ADD CONSTRAINT group_members_group_id_member_id_key UNIQUE (group_id, member_id);


--
-- Name: group_members group_members_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.group_members
    ADD CONSTRAINT group_members_pkey PRIMARY KEY (id);


--
-- Name: groupon_activities groupon_activities_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_activities
    ADD CONSTRAINT groupon_activities_pkey PRIMARY KEY (id);


--
-- Name: groupon_groups groupon_groups_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups
    ADD CONSTRAINT groupon_groups_pkey PRIMARY KEY (id);


--
-- Name: groupon_members groupon_members_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_members
    ADD CONSTRAINT groupon_members_pkey PRIMARY KEY (id);


--
-- Name: huifu_pay_config huifu_pay_config_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.huifu_pay_config
    ADD CONSTRAINT huifu_pay_config_pkey PRIMARY KEY (id);


--
-- Name: live_room_schemes live_room_schemes_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.live_room_schemes
    ADD CONSTRAINT live_room_schemes_pkey PRIMARY KEY (id);


--
-- Name: live_rooms live_rooms_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.live_rooms
    ADD CONSTRAINT live_rooms_pkey PRIMARY KEY (id);


--
-- Name: live_rtc_participants live_rtc_participants_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_participants
    ADD CONSTRAINT live_rtc_participants_pkey PRIMARY KEY (id);


--
-- Name: live_rtc_requests live_rtc_requests_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests
    ADD CONSTRAINT live_rtc_requests_pkey PRIMARY KEY (id);


--
-- Name: live_rtc_sessions live_rtc_sessions_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_sessions
    ADD CONSTRAINT live_rtc_sessions_pkey PRIMARY KEY (id);


--
-- Name: member_coupons member_coupons_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.member_coupons
    ADD CONSTRAINT member_coupons_pkey PRIMARY KEY (id);


--
-- Name: member_purchase_records member_purchase_records_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.member_purchase_records
    ADD CONSTRAINT member_purchase_records_pkey PRIMARY KEY (id);


--
-- Name: member_tags member_tags_member_id_tag_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.member_tags
    ADD CONSTRAINT member_tags_member_id_tag_id_key UNIQUE (member_id, tag_id);


--
-- Name: member_tags member_tags_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.member_tags
    ADD CONSTRAINT member_tags_pkey PRIMARY KEY (id);


--
-- Name: members members_openid_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.members
    ADD CONSTRAINT members_openid_key UNIQUE (openid);


--
-- Name: members members_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.members
    ADD CONSTRAINT members_pkey PRIMARY KEY (id);


--
-- Name: operators operators_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.operators
    ADD CONSTRAINT operators_pkey PRIMARY KEY (id);


--
-- Name: operators operators_username_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.operators
    ADD CONSTRAINT operators_username_key UNIQUE (username);


--
-- Name: order_items order_items_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.order_items
    ADD CONSTRAINT order_items_pkey PRIMARY KEY (id);


--
-- Name: order_shipment_items order_shipment_items_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.order_shipment_items
    ADD CONSTRAINT order_shipment_items_pkey PRIMARY KEY (id);


--
-- Name: order_shipments order_shipments_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.order_shipments
    ADD CONSTRAINT order_shipments_pkey PRIMARY KEY (id);


--
-- Name: order_status_logs order_status_logs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.order_status_logs
    ADD CONSTRAINT order_status_logs_pkey PRIMARY KEY (id);


--
-- Name: orders orders_order_no_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.orders
    ADD CONSTRAINT orders_order_no_key UNIQUE (order_no);


--
-- Name: orders orders_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.orders
    ADD CONSTRAINT orders_pkey PRIMARY KEY (id);


--
-- Name: payment_records payment_records_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.payment_records
    ADD CONSTRAINT payment_records_pkey PRIMARY KEY (id);


--
-- Name: playbacks playbacks_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.playbacks
    ADD CONSTRAINT playbacks_pkey PRIMARY KEY (id);


--
-- Name: product_commission_policy product_commission_policy_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.product_commission_policy
    ADD CONSTRAINT product_commission_policy_pkey PRIMARY KEY (id);


--
-- Name: product_labels product_labels_name_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.product_labels
    ADD CONSTRAINT product_labels_name_key UNIQUE (name);


--
-- Name: product_labels product_labels_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.product_labels
    ADD CONSTRAINT product_labels_pkey PRIMARY KEY (id);


--
-- Name: product_reviews product_reviews_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews
    ADD CONSTRAINT product_reviews_pkey PRIMARY KEY (id);


--
-- Name: product_skus product_skus_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.product_skus
    ADD CONSTRAINT product_skus_pkey PRIMARY KEY (id);


--
-- Name: products products_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.products
    ADD CONSTRAINT products_pkey PRIMARY KEY (id);


--
-- Name: promoter_levels promoter_levels_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.promoter_levels
    ADD CONSTRAINT promoter_levels_pkey PRIMARY KEY (id);


--
-- Name: promoters promoters_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.promoters
    ADD CONSTRAINT promoters_pkey PRIMARY KEY (id);


--
-- Name: red_packet_claims red_packet_claims_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.red_packet_claims
    ADD CONSTRAINT red_packet_claims_pkey PRIMARY KEY (id);


--
-- Name: red_packets red_packets_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.red_packets
    ADD CONSTRAINT red_packets_pkey PRIMARY KEY (id);


--
-- Name: refund_items refund_items_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.refund_items
    ADD CONSTRAINT refund_items_pkey PRIMARY KEY (id);


--
-- Name: refund_records refund_records_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.refund_records
    ADD CONSTRAINT refund_records_pkey PRIMARY KEY (id);


--
-- Name: refunds refunds_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.refunds
    ADD CONSTRAINT refunds_pkey PRIMARY KEY (id);


--
-- Name: refunds refunds_refund_no_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.refunds
    ADD CONSTRAINT refunds_refund_no_key UNIQUE (refund_no);


--
-- Name: reviews reviews_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.reviews
    ADD CONSTRAINT reviews_pkey PRIMARY KEY (id);


--
-- Name: robots robots_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.robots
    ADD CONSTRAINT robots_pkey PRIMARY KEY (id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: room_anchors room_anchors_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_anchors
    ADD CONSTRAINT room_anchors_pkey PRIMARY KEY (id);


--
-- Name: room_comments room_comments_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_comments
    ADD CONSTRAINT room_comments_pkey PRIMARY KEY (id);


--
-- Name: room_live_push_data room_live_push_data_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_live_push_data
    ADD CONSTRAINT room_live_push_data_pkey PRIMARY KEY (id);


--
-- Name: room_products room_products_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_products
    ADD CONSTRAINT room_products_pkey PRIMARY KEY (id);


--
-- Name: room_robots room_robots_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_robots
    ADD CONSTRAINT room_robots_pkey PRIMARY KEY (id);


--
-- Name: room_statistics room_statistics_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_statistics
    ADD CONSTRAINT room_statistics_pkey PRIMARY KEY (id);


--
-- Name: room_statistics room_statistics_room_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_statistics
    ADD CONSTRAINT room_statistics_room_id_key UNIQUE (room_id);


--
-- Name: room_traffic_detail room_traffic_detail_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail
    ADD CONSTRAINT room_traffic_detail_pkey PRIMARY KEY (id);


--
-- Name: room_traffic_detail room_traffic_detail_room_id_group_id_time_point_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail
    ADD CONSTRAINT room_traffic_detail_room_id_group_id_time_point_key UNIQUE (room_id, group_id, time_point);


--
-- Name: room_user_statuses room_user_statuses_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_user_statuses
    ADD CONSTRAINT room_user_statuses_pkey PRIMARY KEY (id);


--
-- Name: room_user_statuses room_user_statuses_room_id_member_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_user_statuses
    ADD CONSTRAINT room_user_statuses_room_id_member_id_key UNIQUE (room_id, member_id);


--
-- Name: room_users room_users_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_users
    ADD CONSTRAINT room_users_pkey PRIMARY KEY (id);


--
-- Name: room_users room_users_room_id_member_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.room_users
    ADD CONSTRAINT room_users_room_id_member_id_key UNIQUE (room_id, member_id);


--
-- Name: seckill_activities seckill_activities_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_activities
    ADD CONSTRAINT seckill_activities_pkey PRIMARY KEY (id);


--
-- Name: seckill_orders seckill_orders_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_orders
    ADD CONSTRAINT seckill_orders_pkey PRIMARY KEY (id);


--
-- Name: seckill_products seckill_products_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_products
    ADD CONSTRAINT seckill_products_pkey PRIMARY KEY (id);


--
-- Name: sensitive_words sensitive_words_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.sensitive_words
    ADD CONSTRAINT sensitive_words_pkey PRIMARY KEY (id);


--
-- Name: share_records share_records_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.share_records
    ADD CONSTRAINT share_records_pkey PRIMARY KEY (id);


--
-- Name: shop_configs shop_configs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.shop_configs
    ADD CONSTRAINT shop_configs_pkey PRIMARY KEY (id);


--
-- Name: shop_diy_configs shop_diy_configs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs
    ADD CONSTRAINT shop_diy_configs_pkey PRIMARY KEY (id);


--
-- Name: shop_diy_configs shop_diy_configs_tenant_id_config_type_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs
    ADD CONSTRAINT shop_diy_configs_tenant_id_config_type_key UNIQUE (tenant_id, config_type);


--
-- Name: site_traffic_log site_traffic_log_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.site_traffic_log
    ADD CONSTRAINT site_traffic_log_pkey PRIMARY KEY (id);


--
-- Name: spec_templates spec_templates_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.spec_templates
    ADD CONSTRAINT spec_templates_pkey PRIMARY KEY (id);


--
-- Name: spread_rebind_logs spread_rebind_logs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.spread_rebind_logs
    ADD CONSTRAINT spread_rebind_logs_pkey PRIMARY KEY (id);


--
-- Name: stock_locks stock_locks_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.stock_locks
    ADD CONSTRAINT stock_locks_pkey PRIMARY KEY (id);


--
-- Name: system_configs system_configs_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.system_configs
    ADD CONSTRAINT system_configs_pkey PRIMARY KEY (key);


--
-- Name: tenant_traffic tenant_traffic_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.tenant_traffic
    ADD CONSTRAINT tenant_traffic_pkey PRIMARY KEY (id);


--
-- Name: product_commission_policy uk_product_commission_product; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.product_commission_policy
    ADD CONSTRAINT uk_product_commission_product UNIQUE (tenant_id, product_id);


--
-- Name: user_addresses user_addresses_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_addresses
    ADD CONSTRAINT user_addresses_pkey PRIMARY KEY (id);


--
-- Name: user_brokerages user_brokerages_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_brokerages
    ADD CONSTRAINT user_brokerages_pkey PRIMARY KEY (id);


--
-- Name: user_collections user_collections_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_collections
    ADD CONSTRAINT user_collections_pkey PRIMARY KEY (id);


--
-- Name: user_collections user_collections_user_id_product_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_collections
    ADD CONSTRAINT user_collections_user_id_product_id_key UNIQUE (user_id, product_id);


--
-- Name: user_coupons user_coupons_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_coupons
    ADD CONSTRAINT user_coupons_pkey PRIMARY KEY (id);


--
-- Name: user_extracts user_extracts_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_extracts
    ADD CONSTRAINT user_extracts_pkey PRIMARY KEY (id);


--
-- Name: user_groups user_groups_name_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_groups
    ADD CONSTRAINT user_groups_name_key UNIQUE (name);


--
-- Name: user_groups user_groups_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_groups
    ADD CONSTRAINT user_groups_pkey PRIMARY KEY (id);


--
-- Name: user_red_packets user_red_packets_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_red_packets
    ADD CONSTRAINT user_red_packets_pkey PRIMARY KEY (id);


--
-- Name: user_tags user_tags_name_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_tags
    ADD CONSTRAINT user_tags_name_key UNIQUE (name);


--
-- Name: user_tags user_tags_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.user_tags
    ADD CONSTRAINT user_tags_pkey PRIMARY KEY (id);


--
-- Name: watch_reward_records watch_reward_records_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records
    ADD CONSTRAINT watch_reward_records_pkey PRIMARY KEY (id);


--
-- Name: watch_reward_records watch_reward_records_reward_id_member_id_key; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records
    ADD CONSTRAINT watch_reward_records_reward_id_member_id_key UNIQUE (reward_id, member_id);


--
-- Name: watch_rewards watch_rewards_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards
    ADD CONSTRAINT watch_rewards_pkey PRIMARY KEY (id);


--
-- Name: wechat_pay_config wechat_pay_config_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.wechat_pay_config
    ADD CONSTRAINT wechat_pay_config_pkey PRIMARY KEY (id);


--
-- Name: withdraws withdraws_pkey; Type: CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.withdraws
    ADD CONSTRAINT withdraws_pkey PRIMARY KEY (id);


--
-- Name: idx_auto_tag_rules_is_enabled; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_auto_tag_rules_is_enabled ON tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules USING btree (is_enabled);


--
-- Name: idx_auto_tag_rules_tag_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_auto_tag_rules_tag_id ON tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules USING btree (tag_id);


--
-- Name: idx_cart_items_product_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_cart_items_product_id ON tenant_69947e17bf10cf53de12a6082a1fe610.cart_items USING btree (product_id);


--
-- Name: idx_cart_items_user_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_cart_items_user_id ON tenant_69947e17bf10cf53de12a6082a1fe610.cart_items USING btree (user_id);


--
-- Name: idx_complaint_logs_complaint_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_logs_complaint_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs USING btree (complaint_id);


--
-- Name: idx_complaint_logs_created_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_logs_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs USING btree (created_at DESC);


--
-- Name: idx_complaint_logs_operator_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_logs_operator_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs USING btree (operator_id);


--
-- Name: idx_complaint_media_complaint_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_media_complaint_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_media USING btree (complaint_id);


--
-- Name: idx_complaint_notifications_complaint_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_notifications_complaint_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications USING btree (complaint_id);


--
-- Name: idx_complaint_notifications_created_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_notifications_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications USING btree (created_at DESC);


--
-- Name: idx_complaint_notifications_target_operator; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_notifications_target_operator ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications USING btree (target_operator_id);


--
-- Name: idx_complaint_orders_complaint_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_orders_complaint_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders USING btree (complaint_id);


--
-- Name: idx_complaint_orders_out_trade_no; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_orders_out_trade_no ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders USING btree (out_trade_no);


--
-- Name: idx_complaint_orders_transaction_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_orders_transaction_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders USING btree (transaction_id);


--
-- Name: idx_complaint_quick_replies_category; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_quick_replies_category ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_quick_replies USING btree (category);


--
-- Name: idx_complaint_quick_replies_is_active; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaint_quick_replies_is_active ON tenant_69947e17bf10cf53de12a6082a1fe610.complaint_quick_replies USING btree (is_active);


--
-- Name: idx_complaints_assigned; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaints_assigned ON tenant_69947e17bf10cf53de12a6082a1fe610.complaints USING btree (assigned_operator_id);


--
-- Name: idx_complaints_complaint_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaints_complaint_id ON tenant_69947e17bf10cf53de12a6082a1fe610.complaints USING btree (complaint_id);


--
-- Name: idx_complaints_created_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaints_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.complaints USING btree (created_at DESC);


--
-- Name: idx_complaints_state; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaints_state ON tenant_69947e17bf10cf53de12a6082a1fe610.complaints USING btree (complaint_state);


--
-- Name: idx_complaints_time; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_complaints_time ON tenant_69947e17bf10cf53de12a6082a1fe610.complaints USING btree (complaint_time DESC);


--
-- Name: idx_diy_pages_is_home; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_diy_pages_is_home ON tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages USING btree (is_home);


--
-- Name: idx_diy_pages_is_published; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_diy_pages_is_published ON tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages USING btree (is_published);


--
-- Name: idx_diy_pages_type; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_diy_pages_type ON tenant_69947e17bf10cf53de12a6082a1fe610.diy_pages USING btree (type);


--
-- Name: idx_feedbacks_created_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_feedbacks_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks USING btree (created_at DESC);


--
-- Name: idx_feedbacks_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_feedbacks_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks USING btree (member_id);


--
-- Name: idx_feedbacks_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_feedbacks_status ON tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks USING btree (status);


--
-- Name: idx_feedbacks_type; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_feedbacks_type ON tenant_69947e17bf10cf53de12a6082a1fe610.feedbacks USING btree (type);


--
-- Name: idx_group_activities_group_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_group_activities_group_id ON tenant_69947e17bf10cf53de12a6082a1fe610.group_activities USING btree (group_id);


--
-- Name: idx_group_activities_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_group_activities_status ON tenant_69947e17bf10cf53de12a6082a1fe610.group_activities USING btree (status);


--
-- Name: idx_group_members_group_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_group_members_group_id ON tenant_69947e17bf10cf53de12a6082a1fe610.group_members USING btree (group_id);


--
-- Name: idx_group_members_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_group_members_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.group_members USING btree (member_id);


--
-- Name: idx_groupon_activities_product_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_activities_product_id ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_activities USING btree (product_id);


--
-- Name: idx_groupon_activities_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_activities_status ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_activities USING btree (status);


--
-- Name: idx_groupon_groups_activity_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_groups_activity_id ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups USING btree (activity_id);


--
-- Name: idx_groupon_groups_expire; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_groups_expire ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups USING btree (expire_at);


--
-- Name: idx_groupon_groups_leader_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_groups_leader_id ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups USING btree (leader_id);


--
-- Name: idx_groupon_groups_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_groups_status ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups USING btree (status);


--
-- Name: idx_groupon_members_group_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_members_group_id ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_members USING btree (group_id);


--
-- Name: idx_groupon_members_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_groupon_members_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.groupon_members USING btree (member_id);


--
-- Name: idx_member_tags_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_member_tags_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.member_tags USING btree (member_id);


--
-- Name: idx_member_tags_tag_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_member_tags_tag_id ON tenant_69947e17bf10cf53de12a6082a1fe610.member_tags USING btree (tag_id);


--
-- Name: idx_members_invite_code; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE UNIQUE INDEX idx_members_invite_code ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (invite_code) WHERE (invite_code IS NOT NULL);


--
-- Name: idx_members_level; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_members_level ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (level);


--
-- Name: idx_members_phone; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_members_phone ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (phone);


--
-- Name: idx_members_promoter_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_members_promoter_id ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (promoter_id);


--
-- Name: idx_members_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_members_status ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (status);


--
-- Name: idx_members_wx_openid; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_members_wx_openid ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (wx_openid);


--
-- Name: idx_members_wx_unionid; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_members_wx_unionid ON tenant_69947e17bf10cf53de12a6082a1fe610.members USING btree (wx_unionid);


--
-- Name: idx_operators_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_operators_status ON tenant_69947e17bf10cf53de12a6082a1fe610.operators USING btree (status);


--
-- Name: idx_operators_username; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_operators_username ON tenant_69947e17bf10cf53de12a6082a1fe610.operators USING btree (username);


--
-- Name: idx_pcp_product_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_pcp_product_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_commission_policy USING btree (product_id);


--
-- Name: idx_pcp_tenant_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_pcp_tenant_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_commission_policy USING btree (tenant_id);


--
-- Name: idx_playbacks_room_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_playbacks_room_id ON tenant_69947e17bf10cf53de12a6082a1fe610.playbacks USING btree (room_id);


--
-- Name: idx_playbacks_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_playbacks_status ON tenant_69947e17bf10cf53de12a6082a1fe610.playbacks USING btree (status);


--
-- Name: idx_playbacks_visibility; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_playbacks_visibility ON tenant_69947e17bf10cf53de12a6082a1fe610.playbacks USING btree (visibility);


--
-- Name: idx_product_reviews_created_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_product_reviews_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews USING btree (created_at DESC);


--
-- Name: idx_product_reviews_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_product_reviews_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews USING btree (member_id);


--
-- Name: idx_product_reviews_order_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_product_reviews_order_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews USING btree (order_id);


--
-- Name: idx_product_reviews_product_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_product_reviews_product_id ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews USING btree (product_id);


--
-- Name: idx_product_reviews_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_product_reviews_status ON tenant_69947e17bf10cf53de12a6082a1fe610.product_reviews USING btree (status);


--
-- Name: idx_promoters_invite_code; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_promoters_invite_code ON tenant_69947e17bf10cf53de12a6082a1fe610.promoters USING btree (invite_code);


--
-- Name: idx_promoters_parent_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_promoters_parent_id ON tenant_69947e17bf10cf53de12a6082a1fe610.promoters USING btree (parent_id);


--
-- Name: idx_red_packet_claims_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_red_packet_claims_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.red_packet_claims USING btree (member_id);


--
-- Name: idx_red_packet_claims_packet_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_red_packet_claims_packet_id ON tenant_69947e17bf10cf53de12a6082a1fe610.red_packet_claims USING btree (red_packet_id);


--
-- Name: idx_red_packets_room_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_red_packets_room_id ON tenant_69947e17bf10cf53de12a6082a1fe610.red_packets USING btree (room_id);


--
-- Name: idx_red_packets_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_red_packets_status ON tenant_69947e17bf10cf53de12a6082a1fe610.red_packets USING btree (status);


--
-- Name: idx_rtc_participants_session; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_participants_session ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_participants USING btree (session_id);


--
-- Name: idx_rtc_participants_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_participants_status ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_participants USING btree (session_id, status);


--
-- Name: idx_rtc_participants_user; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_participants_user ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_participants USING btree (user_id);


--
-- Name: idx_rtc_requests_expires_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_requests_expires_at ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests USING btree (expires_at);


--
-- Name: idx_rtc_requests_room_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_requests_room_status ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests USING btree (room_id, status);


--
-- Name: idx_rtc_requests_tenant_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_requests_tenant_id ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests USING btree (tenant_id);


--
-- Name: idx_rtc_requests_user; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_requests_user ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_requests USING btree (user_id);


--
-- Name: idx_rtc_sessions_invite_code; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_sessions_invite_code ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_sessions USING btree (invite_code);


--
-- Name: idx_rtc_sessions_room_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_sessions_room_status ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_sessions USING btree (room_id, status);


--
-- Name: idx_rtc_sessions_tenant_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_rtc_sessions_tenant_id ON tenant_69947e17bf10cf53de12a6082a1fe610.live_rtc_sessions USING btree (tenant_id);


--
-- Name: idx_seckill_activities_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_seckill_activities_status ON tenant_69947e17bf10cf53de12a6082a1fe610.seckill_activities USING btree (status);


--
-- Name: idx_seckill_activities_time; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_seckill_activities_time ON tenant_69947e17bf10cf53de12a6082a1fe610.seckill_activities USING btree (start_time, end_time);


--
-- Name: idx_seckill_orders_member; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_seckill_orders_member ON tenant_69947e17bf10cf53de12a6082a1fe610.seckill_orders USING btree (activity_id, seckill_product_id, member_id);


--
-- Name: idx_seckill_products_activity_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_seckill_products_activity_id ON tenant_69947e17bf10cf53de12a6082a1fe610.seckill_products USING btree (activity_id);


--
-- Name: idx_seckill_products_product_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_seckill_products_product_id ON tenant_69947e17bf10cf53de12a6082a1fe610.seckill_products USING btree (product_id);


--
-- Name: idx_sensitive_words_unique; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE UNIQUE INDEX idx_sensitive_words_unique ON tenant_69947e17bf10cf53de12a6082a1fe610.sensitive_words USING btree (word, COALESCE(room_id, ''::character varying));


--
-- Name: idx_share_records_created_at; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_share_records_created_at ON tenant_69947e17bf10cf53de12a6082a1fe610.share_records USING btree (created_at DESC);


--
-- Name: idx_share_records_promoter_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_share_records_promoter_id ON tenant_69947e17bf10cf53de12a6082a1fe610.share_records USING btree (promoter_id);


--
-- Name: idx_share_records_promoter_type; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_share_records_promoter_type ON tenant_69947e17bf10cf53de12a6082a1fe610.share_records USING btree (promoter_id, share_type);


--
-- Name: idx_share_records_share_type; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_share_records_share_type ON tenant_69947e17bf10cf53de12a6082a1fe610.share_records USING btree (share_type);


--
-- Name: idx_share_records_target_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_share_records_target_id ON tenant_69947e17bf10cf53de12a6082a1fe610.share_records USING btree (target_id);


--
-- Name: idx_shop_diy_configs_tenant; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_shop_diy_configs_tenant ON tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs USING btree (tenant_id);


--
-- Name: idx_shop_diy_configs_type; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_shop_diy_configs_type ON tenant_69947e17bf10cf53de12a6082a1fe610.shop_diy_configs USING btree (config_type);


--
-- Name: idx_traffic_detail_group; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_traffic_detail_group ON tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail USING btree (group_id);


--
-- Name: idx_traffic_detail_room; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_traffic_detail_room ON tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail USING btree (room_id);


--
-- Name: idx_traffic_detail_time; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_traffic_detail_time ON tenant_69947e17bf10cf53de12a6082a1fe610.room_traffic_detail USING btree (time_point);


--
-- Name: idx_user_addresses_user_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_user_addresses_user_id ON tenant_69947e17bf10cf53de12a6082a1fe610.user_addresses USING btree (user_id);


--
-- Name: idx_user_collections_user_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_user_collections_user_id ON tenant_69947e17bf10cf53de12a6082a1fe610.user_collections USING btree (user_id);


--
-- Name: idx_user_coupons_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_user_coupons_status ON tenant_69947e17bf10cf53de12a6082a1fe610.user_coupons USING btree (user_id, status);


--
-- Name: idx_user_coupons_user_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_user_coupons_user_id ON tenant_69947e17bf10cf53de12a6082a1fe610.user_coupons USING btree (user_id);


--
-- Name: idx_user_groups_is_enabled; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_user_groups_is_enabled ON tenant_69947e17bf10cf53de12a6082a1fe610.user_groups USING btree (is_enabled);


--
-- Name: idx_user_groups_type; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_user_groups_type ON tenant_69947e17bf10cf53de12a6082a1fe610.user_groups USING btree (type);


--
-- Name: idx_watch_reward_records_member_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_watch_reward_records_member_id ON tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records USING btree (member_id);


--
-- Name: idx_watch_reward_records_reward_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_watch_reward_records_reward_id ON tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records USING btree (reward_id);


--
-- Name: idx_watch_reward_records_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_watch_reward_records_status ON tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records USING btree (status);


--
-- Name: idx_watch_rewards_room_id; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_watch_rewards_room_id ON tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards USING btree (room_id);


--
-- Name: idx_watch_rewards_status; Type: INDEX; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

CREATE INDEX idx_watch_rewards_status ON tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards USING btree (status);


--
-- Name: auto_tag_rules auto_tag_rules_tag_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.auto_tag_rules
    ADD CONSTRAINT auto_tag_rules_tag_id_fkey FOREIGN KEY (tag_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.user_tags(id) ON DELETE CASCADE;


--
-- Name: complaint_operation_logs fk_complaint_logs_complaint; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_operation_logs
    ADD CONSTRAINT fk_complaint_logs_complaint FOREIGN KEY (complaint_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: complaint_media fk_complaint_media_complaint; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_media
    ADD CONSTRAINT fk_complaint_media_complaint FOREIGN KEY (complaint_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: complaint_notifications fk_complaint_notifications_complaint; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_notifications
    ADD CONSTRAINT fk_complaint_notifications_complaint FOREIGN KEY (complaint_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: complaint_orders fk_complaint_orders_complaint; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.complaint_orders
    ADD CONSTRAINT fk_complaint_orders_complaint FOREIGN KEY (complaint_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.complaints(complaint_id) ON DELETE CASCADE;


--
-- Name: group_activities group_activities_group_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.group_activities
    ADD CONSTRAINT group_activities_group_id_fkey FOREIGN KEY (group_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.user_groups(id) ON DELETE CASCADE;


--
-- Name: group_members group_members_group_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.group_members
    ADD CONSTRAINT group_members_group_id_fkey FOREIGN KEY (group_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.user_groups(id) ON DELETE CASCADE;


--
-- Name: group_members group_members_member_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.group_members
    ADD CONSTRAINT group_members_member_id_fkey FOREIGN KEY (member_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.members(id) ON DELETE CASCADE;


--
-- Name: groupon_groups groupon_groups_activity_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups
    ADD CONSTRAINT groupon_groups_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.groupon_activities(id);


--
-- Name: groupon_members groupon_members_group_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.groupon_members
    ADD CONSTRAINT groupon_members_group_id_fkey FOREIGN KEY (group_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.groupon_groups(id);


--
-- Name: live_room_schemes live_room_schemes_room_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.live_room_schemes
    ADD CONSTRAINT live_room_schemes_room_id_fkey FOREIGN KEY (room_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.live_rooms(id) ON DELETE CASCADE;


--
-- Name: member_tags member_tags_member_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.member_tags
    ADD CONSTRAINT member_tags_member_id_fkey FOREIGN KEY (member_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.members(id) ON DELETE CASCADE;


--
-- Name: member_tags member_tags_tag_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.member_tags
    ADD CONSTRAINT member_tags_tag_id_fkey FOREIGN KEY (tag_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.user_tags(id) ON DELETE CASCADE;


--
-- Name: playbacks playbacks_room_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.playbacks
    ADD CONSTRAINT playbacks_room_id_fkey FOREIGN KEY (room_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.live_rooms(id) ON DELETE CASCADE;


--
-- Name: seckill_products seckill_products_activity_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.seckill_products
    ADD CONSTRAINT seckill_products_activity_id_fkey FOREIGN KEY (activity_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.seckill_activities(id);


--
-- Name: watch_reward_records watch_reward_records_reward_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.watch_reward_records
    ADD CONSTRAINT watch_reward_records_reward_id_fkey FOREIGN KEY (reward_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards(id) ON DELETE CASCADE;


--
-- Name: watch_rewards watch_rewards_room_id_fkey; Type: FK CONSTRAINT; Schema: tenant_69947e17bf10cf53de12a6082a1fe610; Owner: -
--

ALTER TABLE ONLY tenant_69947e17bf10cf53de12a6082a1fe610.watch_rewards
    ADD CONSTRAINT watch_rewards_room_id_fkey FOREIGN KEY (room_id) REFERENCES tenant_69947e17bf10cf53de12a6082a1fe610.live_rooms(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict vT60n2IoHO4rvghL4eXmOcc9uxWkssgzJd4kqnk1kfayGKqwyDHqgb4wLeVHfx1

