# Gstack QA Rollout Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 为 `admin-web`、`tenant-web`、`h5-web` 建立一套可重复执行的 `gstack` 页面验收与回归测试方案。

**Architecture:** 先以浏览器侧关键链路回归为主，不替代 Go 单元测试和接口测试。方案按业务风险分层，先覆盖登录、商品、订单、支付/退款、直播、租户管理等高风险路径，再补充页面巡检、响应式截图、上线 smoke test。

**Tech Stack:** `gstack` browse/qa/investigate/review/canary、Vue 3、Element Plus、uni-app、Go Echo backend。

---

### Task 1: Establish Local QA Preconditions

**Files:**
- Create: `docs/plans/2026-04-10-gstack-qa-plan.md`
- Verify: `README.md`
- Verify: `AGENTS.md`

**Step 1: Start the required local services**

Run:

```powershell
cd E:\chongou\admin-backend
go run cmd/admin/main.go
```

Run:

```powershell
cd E:\chongou\tenant-backend
go run cmd/tenant/main.go
```

Run:

```powershell
cd E:\chongou\frontend\admin-web
npm run dev
```

Run:

```powershell
cd E:\chongou\frontend\tenant-web
npm run dev
```

Run:

```powershell
cd E:\chongou\frontend\h5-web
npm run dev:h5
```

Expected:
- Admin backend on `http://localhost:8080`
- Tenant backend on `http://localhost:8081`
- Admin web on `http://localhost:3000`
- Tenant web on `http://localhost:3001`
- H5 web on `http://localhost:5173`

**Step 2: Prepare QA accounts and tenant context**

Prepare:
- 1 platform admin account
- 1 tenant admin account
- 1 H5 customer account
- 1 test tenant with complete product, order, coupon, and live-room data

Expected:
- All three ends can log in without manual data patching during QA
- Tenant-scoped pages only show the test tenant's data

**Step 3: Define evidence output conventions**

Recommended output folders:

```text
E:\chongou\.artifacts\gstack\admin-web\
E:\chongou\.artifacts\gstack\tenant-web\
E:\chongou\.artifacts\gstack\h5-web\
```

Expected:
- Every QA run stores screenshots by system and scenario
- Failures can be attached to bug reports directly

### Task 2: Prioritize High-Risk Regression Paths

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Rank business flows by release risk**

Priority order:
1. Authentication and permission routing
2. Product create/edit/on-off shelf
3. Order list, order detail, shipping, refund
4. Marketing flows: coupon, seckill, group buy
5. Live-room configuration and playback entry
6. Tenant management and audit in platform admin
7. H5 add-to-cart, checkout, payment submit

Expected:
- Every release at least covers P0 and P1 flows

**Step 2: Freeze a minimum smoke test pack**

P0 smoke pack:
- Admin login and dashboard load
- Tenant login and dashboard load
- H5 home page load
- One list page with API data loads correctly in each frontend
- Browser console has no blocking error
- Network has no obvious 401, 403, 404, 500 in core page loads

Expected:
- This pack can run before every merge or deploy

### Task 3: Define Admin Web QA Flows

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Cover platform login and permission checks**

Scenarios:
- Login success
- Login failure toast on wrong password
- Logout and redirect
- Permission-based menu rendering
- Protected route refresh keeps session

Suggested `gstack` actions:

```bash
$B goto http://localhost:3000/login
$B snapshot -i
$B fill @e1 "admin@example.com"
$B fill @e2 "password"
$B click @e3
$B snapshot -D
$B console --errors
$B network
```

**Step 2: Cover tenant management**

Scenarios:
- Tenant list renders
- Filter/search works
- Open tenant detail
- Approve or disable flow opens correct dialog
- Submit action shows success feedback

Expected:
- Table data loads
- Dialog submit triggers expected request
- No cross-page stale state after closing dialog

**Step 3: Cover platform ops pages with evidence**

Scenarios:
- Traffic package page
- Prepaid balance page
- Live-service config page
- Operation log page

Evidence:
- One full-page screenshot per module
- One console/network capture after first load

### Task 4: Define Tenant Web QA Flows

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Cover product management**

Scenarios:
- Product list load
- Search/filter/reset
- Open create form
- Required field validation
- Save draft or submit
- Edit existing product
- On-sale / off-sale action

Suggested assertions:
- Validation message appears on empty submit
- Save success toast appears
- Returned list reflects updated status

**Step 2: Cover order and refund**

Scenarios:
- Order list and detail
- Delivery modal
- Export or print action visibility
- Refund review dialog
- Refund status update reflected in list

Expected:
- Order state transitions are visible in UI
- No duplicate submit on dialog confirm

**Step 3: Cover marketing and membership**

Scenarios:
- Coupon create/edit
- Member list
- Distribution or commission page
- Withdrawal audit page

Expected:
- Complex Element Plus forms validate correctly
- Table pagination and filters still work after submit/cancel

**Step 4: Cover live-commerce specific modules**

Scenarios:
- Live room list
- Create or edit live room
- Playback entry
- Robot/configuration panel
- Reward or interaction settings page

Expected:
- No broken tabs, empty drawers, or failed config requests

### Task 5: Define H5 Web QA Flows

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Cover storefront browsing**

Scenarios:
- Home page loads banners and category nav
- Search entry
- Product list
- Product detail

Suggested assertions:
- Hero/banner area visible
- Product cards render count > 0
- Detail page price, sku, add-to-cart button visible

**Step 2: Cover cart and checkout**

Scenarios:
- Add to cart
- Change quantity
- Select address
- Submit order

Expected:
- Cart badge updates
- Checkout summary matches selected SKU
- Submit button enabled only when required selections are complete

**Step 3: Cover order and user center**

Scenarios:
- Order list
- Order detail
- Refund entry
- Profile center
- Coupon page

Expected:
- Mobile layout does not overflow
- Fixed bottom buttons remain clickable

**Step 4: Cover responsive evidence**

Run:

```bash
$B goto http://localhost:5173
$B responsive E:/chongou/.artifacts/gstack/h5-web/home
```

Expected:
- Mobile, tablet, desktop screenshots saved for key pages

### Task 6: Define Standard Gstack Workflows

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Use one standard sequence for every page test**

Sequence:
1. `goto`
2. `snapshot -i`
3. interact through `@e` refs
4. `snapshot -D`
5. `console --errors`
6. `network`
7. `screenshot`

Expected:
- Every bug report includes reproduction and evidence

**Step 2: Use `qa-only` and `investigate` for escalation**

When to use:
- `qa-only`: want report, no code changes
- `qa`: want report plus fixes
- `investigate`: page behavior is broken and root cause is unknown
- `review`: page behavior changed and you want regression-risk review
- `canary`: deployment completed and you need post-release checks

Expected:
- The team uses the right gstack workflow instead of mixing ad-hoc browser testing and debugging

### Task 7: Roll Out a Release Gate

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Define a release checklist**

Before merge:
- Run admin-web smoke pack
- Run tenant-web smoke pack
- Run h5-web smoke pack

Before deploy:
- Re-run smoke pack on built environment
- Check console/network on first-load pages

After deploy:
- Run `canary` on production or staging

Expected:
- UI regressions are caught before business users see them

**Step 2: Define ownership**

Ownership:
- Frontend developer owns page-level regression checks
- Backend developer owns API/data preparation for test accounts
- Release owner owns final smoke pack and evidence archive

Expected:
- QA work is not blocked on one person manually navigating all systems

### Task 8: Expand After the Baseline Is Stable

**Files:**
- Modify: `docs/plans/2026-04-10-gstack-qa-plan.md`

**Step 1: Add second-wave scenarios**

Add after baseline:
- File upload
- Rich text/editor pages
- Drawer and nested dialog flows
- Permission edge cases
- Empty state and slow network state
- Multi-tab or back-navigation behavior

**Step 2: Add long-term automation candidates**

Candidates:
- Daily smoke for login and dashboard
- Pre-release H5 purchase path
- Weekly tenant management audit path

Expected:
- `gstack` evolves from manual QA assistant to repeatable release guardrail
