# Live Room External Products Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Let each live-room product be either an internal product or an external-link product with its own independent purchase URL.

**Architecture:** Extend `room_products` to store a product type plus optional external-link fields. Keep internal-product logic intact, branch external-product validation and navigation where needed, and preserve existing live-room/public product list APIs so H5 and playback pages can render a mixed list.

**Tech Stack:** Go / Echo / PostgreSQL / Vue 3 / uni-app / TypeScript

---

### Task 1: Lock In Request Validation And Click Routing

**Files:**
- Create: `E:/chongou/tenant-backend/internal/tenant/handler/room_product_handler_external_test.go`
- Create: `E:/chongou/frontend/h5-web/src/utils/liveRoomProduct.test.ts`
- Create: `E:/chongou/frontend/h5-web/src/utils/liveRoomProduct.ts`

**Step 1: Write failing backend validation tests**

Cover:
- internal product requires `product_id`
- external product requires `external_url` and `external_title`
- external URL must be valid `https`

**Step 2: Run test to verify it fails**

Run: `go test ./internal/tenant/handler -run TestValidateAddRoomProductRequest -v`

**Step 3: Write failing H5 routing tests**

Cover:
- internal room product resolves to `/pages/goods/detail?id=...`
- external room product resolves to `/pages/webview/index?...` or direct target metadata
- unsupported external URL is rejected

**Step 4: Run test to verify it fails**

Run: `npm test -- liveRoomProduct`

### Task 2: Extend Backend Data Model

**Files:**
- Modify: `E:/chongou/tenant-backend/api/models/live.go`
- Modify: `E:/chongou/tenant-backend/internal/tenant/repository/room_product_repository.go`
- Modify: `E:/chongou/tenant-backend/internal/tenant/service/room_product_service.go`
- Modify: `E:/chongou/tenant-backend/internal/tenant/handler/room_product_handler.go`
- Modify: `E:/chongou/tenant-backend/internal/tenant/service/live_screen_service.go`
- Modify: `E:/chongou/tenant-backend/internal/tenant/handler/live_screen_handler.go`
- Create: `E:/chongou/tenant-backend/migrations/057_room_products_external_links.sql`
- Modify: `E:/chongou/tenant-backend/pkg/database/tables.go`
- Modify: `E:/chongou/database/init.sql`
- Modify: `E:/chongou/database/tenant_template.sql`

**Step 1: Add schema fields**

Add:
- `product_type`
- nullable `product_id`
- `external_url`
- `external_title`
- `external_image`
- `external_price`

**Step 2: Update repository/service branching**

Internal products:
- validate product exists and is online
- keep `in_cart` semantics

External products:
- skip product-library lookup
- bypass cart requirement for explaining
- list to public users when `is_online=true`

**Step 3: Keep identifier compatibility**

Make operator actions resolve by room-product `id`, with fallback for old internal `product_id` callers.

### Task 3: Update Tenant Live Control

**Files:**
- Modify: `E:/chongou/frontend/tenant-web/src/api/live.ts`
- Modify: `E:/chongou/frontend/tenant-web/src/components/live/RoomProductForm.vue`
- Modify: `E:/chongou/frontend/tenant-web/src/components/live/RoomProductList.vue`
- Modify: `E:/chongou/frontend/tenant-web/src/views/live/screen.vue`
- Modify: `E:/chongou/frontend/tenant-web/src/composables/useLiveWebSocket.ts`

**Step 1: Extend room-product typings**

Expose product type and external-link fields.

**Step 2: Add external product creation flow**

Keep existing batch internal-product picker.
Add external-product form with title, url, image, price.

**Step 3: Adjust product actions**

External products:
- no cart up/down buttons
- still support explain, hide/show, remove

### Task 4: Update H5 And Playback Navigation

**Files:**
- Modify: `E:/chongou/frontend/h5-web/src/pages/live/room.vue`
- Modify: `E:/chongou/frontend/h5-web/src/pages/live/playback.vue`
- Modify: `E:/chongou/frontend/h5-web/src/pages/live/PlaybackPlayer.vue`
- Modify: `E:/chongou/frontend/h5-web/src/types/models.ts`
- Modify: `E:/chongou/frontend/h5-web/src/utils/liveRoomProduct.ts`

**Step 1: Branch click behavior by product type**

Internal:
- keep current detail-page navigation

External:
- direct jump to external purchase URL

**Step 2: Keep UX safe**

For invalid/unsupported external URLs, fall back to copy-link messaging instead of dead navigation.

### Task 5: Verification

**Files:**
- Test: `E:/chongou/tenant-backend/internal/tenant/handler/room_product_handler_external_test.go`
- Test: `E:/chongou/frontend/h5-web/src/utils/liveRoomProduct.test.ts`

**Step 1: Run backend tests**

Run: `go test ./internal/tenant/handler ./internal/tenant/service ./internal/tenant/repository`

**Step 2: Run H5 tests/build**

Run: `npm test -- liveRoomProduct`

Run: `npm run build`

**Step 3: Spot-check tenant-web build**

Run: `npm run build`
