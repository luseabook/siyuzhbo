package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"live-commerce-admin/internal/admin/service"
	"live-commerce-admin/pkg/aliyun"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"

	"github.com/labstack/echo/v4"
)

// LiveCallbackHandler handles Aliyun Live stream callbacks
type LiveCallbackHandler struct {
	db              *database.PostgresPool
	log             *logger.Logger
	callbackHandler *aliyun.CallbackHandler
	trafficSyncSvc  *service.TrafficAutoSyncService
}

// NewLiveCallbackHandler creates a new LiveCallbackHandler
func NewLiveCallbackHandler(db *database.PostgresPool, log *logger.Logger, trafficSyncSvc *service.TrafficAutoSyncService) *LiveCallbackHandler {
	h := &LiveCallbackHandler{
		db:             db,
		log:            log,
		trafficSyncSvc: trafficSyncSvc,
	}

	// Create callback handler with custom handlers
	h.callbackHandler = aliyun.NewCallbackHandler(
		aliyun.WithOnPublish(h.onPublish),
		aliyun.WithOnPublishDone(h.onPublishDone),
		aliyun.WithOnRecordDone(h.onRecordDone),
	)

	return h
}

// HandleCallback handles GET/POST /api/v1/live/callback - Aliyun Live stream callback
// Requirements 16.3, 16.4: Handle stream status callbacks
// Note: Aliyun sends callbacks via GET with query parameters
func (h *LiveCallbackHandler) HandleCallback(c echo.Context) error {
	var callback aliyun.StreamCallback

	// Aliyun sends callbacks via GET with query parameters
	if c.Request().Method == "GET" {
		// Parse width and height
		width := 0
		height := 0
		if w := c.QueryParam("width"); w != "" {
			fmt.Sscanf(w, "%d", &width)
		}
		if ht := c.QueryParam("height"); ht != "" {
			fmt.Sscanf(ht, "%d", &height)
		}
		
		callback = aliyun.StreamCallback{
			Action:    c.QueryParam("action"),
			App:       c.QueryParam("appname"), // Aliyun uses 'appname' not 'app'
			ID:        c.QueryParam("id"),
			IP:        c.QueryParam("ip"),
			Node:      c.QueryParam("node"),
			Stream:    c.QueryParam("id"), // Aliyun uses 'id' as stream name
			Time:      c.QueryParam("time"),
			RecordURL: c.QueryParam("record_url"),
			Width:     width,
			Height:    height,
		}
	} else {
		// POST request with JSON body
		if err := c.Bind(&callback); err != nil {
			h.log.Error("Failed to parse callback", "error", err)
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid callback data"})
		}
	}

	h.log.Info("Received live callback",
		"action", callback.Action,
		"stream", callback.Stream,
		"app", callback.App,
		"ip", callback.IP,
		"width", callback.Width,
		"height", callback.Height)

	// Process callback
	update, err := h.callbackHandler.HandleCallback(&callback)
	if err != nil {
		h.log.Error("Failed to handle callback", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	h.log.Info("Callback processed",
		"tenant_id", update.TenantID,
		"room_id", update.RoomID,
		"status", update.Status)

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// onPublish handles publish events (stream started)
func (h *LiveCallbackHandler) onPublish(cb *aliyun.StreamCallback, update *aliyun.RoomStatusUpdate) error {
	h.log.Info("Stream started",
		"tenant_id", update.TenantID,
		"room_id", update.RoomID,
		"stream", cb.Stream,
		"ip", cb.IP)

	ctx := context.Background()

	// Mark the push URL log used; its id identifies this push session, since
	// push_url_logs has no group_id column.
	var groupID string
	query := `
		UPDATE admin.push_url_logs 
		SET status = 'used', used_at = NOW() 
		WHERE stream_name = $1 AND status = 'generated'
		RETURNING id
	`
	err := h.db.Pool().QueryRow(ctx, query, cb.Stream).Scan(&groupID)
	if err != nil {
		h.log.Warn("Failed to update push URL log", "error", err, "stream", cb.Stream)
		// Generate a group_id if not found
		groupID = fmt.Sprintf("G%d", time.Now().Unix())
	}

	// Update tenant schema live room status and create push data record
	if update.TenantID != "" && update.RoomID != "" {
		schemaName := "tenant_" + update.TenantID
		// The tenant id comes from the stream name, so validate it before it is
		// interpolated into SQL as a schema identifier.
		if err := database.ValidateSchemaName(schemaName); err != nil {
			h.log.Warn("Rejected callback with invalid tenant id", "tenant_id", update.TenantID, "error", err)
			return nil
		}
		
		// Update room status
		roomQuery := `UPDATE ` + schemaName + `.live_rooms SET status = 'live', started_at = NOW() WHERE id = $1`
		_, err = h.db.Pool().Exec(ctx, roomQuery, update.RoomID)
		if err != nil {
			h.log.Warn("Failed to update room status", "error", err, "room_id", update.RoomID)
		} else {
			h.log.Info("Room status updated to live", "room_id", update.RoomID)
		}

		// 先关闭之前未结束的推流记录（处理推流中断后快速重连的情况）
		startTime := time.Now().Unix()
		closeOldQuery := fmt.Sprintf(`
			UPDATE %s.room_live_push_data 
			SET end_time = $1, sync_status = CASE WHEN sync_status = 0 THEN 1 ELSE sync_status END
			WHERE room_id = $2 AND end_time = 0
		`, schemaName)
		result, _ := h.db.Pool().Exec(ctx, closeOldQuery, startTime, update.RoomID)
		if result.RowsAffected() > 0 {
			h.log.Info("Closed previous unclosed push records", "room_id", update.RoomID, "count", result.RowsAffected())
		}

		// Create push data record for traffic statistics
		pushDataQuery := fmt.Sprintf(`
			INSERT INTO %s.room_live_push_data 
			(room_id, group_id, start_time, end_time, duration, peak_viewers, total_viewers, traffic_used, aliyun_traffic_bytes, aliyun_bandwidth_peak, sync_status, created_at)
			VALUES ($1, $2, $3, 0, 0, 0, 0, 0, 0, 0, 0, NOW())
		`, schemaName)
		_, err = h.db.Pool().Exec(ctx, pushDataQuery, update.RoomID, groupID, startTime)
		if err != nil {
			h.log.Warn("Failed to create push data record", "error", err, "room_id", update.RoomID)
		} else {
			h.log.Info("Push data record created", "room_id", update.RoomID, "group_id", groupID)
		}
	}

	return nil
}

// onPublishDone handles publish_done events (stream ended)
func (h *LiveCallbackHandler) onPublishDone(cb *aliyun.StreamCallback, update *aliyun.RoomStatusUpdate) error {
	h.log.Info("Stream ended",
		"tenant_id", update.TenantID,
		"room_id", update.RoomID,
		"stream", cb.Stream)

	ctx := context.Background()

	// Get width/height from callback (already int type)
	width := cb.Width
	height := cb.Height

	// Update push URL log status to 'expired' and add resolution info
	query := `
		UPDATE admin.push_url_logs 
		SET status = 'expired', width = $2, height = $3
		WHERE stream_name = $1 AND status = 'used'
	`
	_, err := h.db.Pool().Exec(ctx, query, cb.Stream, width, height)
	if err != nil {
		h.log.Warn("Failed to update push URL log", "error", err, "stream", cb.Stream)
	}

	// Update tenant schema live room status and get push data info
	if update.TenantID != "" && update.RoomID != "" {
		schemaName := "tenant_" + update.TenantID
		if err := database.ValidateSchemaName(schemaName); err != nil {
			h.log.Warn("Rejected callback with invalid tenant id", "tenant_id", update.TenantID, "error", err)
			return nil
		}
		
		// Update room status
		roomQuery := `UPDATE ` + schemaName + `.live_rooms SET status = 'ended', ended_at = NOW() WHERE id = $1`
		_, err = h.db.Pool().Exec(ctx, roomQuery, update.RoomID)
		if err != nil {
			h.log.Warn("Failed to update room status", "error", err, "room_id", update.RoomID)
		} else {
			h.log.Info("Room status updated to ended", "room_id", update.RoomID)
		}

		// Get the latest push data record for this room to schedule traffic sync
		var pushLogID int64
		var groupID string
		var startTime int64
		pushDataQuery := fmt.Sprintf(`
			SELECT id, group_id, start_time 
			FROM %s.room_live_push_data 
			WHERE room_id = $1 AND end_time = 0
			ORDER BY id DESC LIMIT 1
		`, schemaName)
		
		err = h.db.Pool().QueryRow(ctx, pushDataQuery, update.RoomID).Scan(&pushLogID, &groupID, &startTime)
		if err == nil {
			endTime := time.Now().Unix()
			duration := endTime - startTime
			
			// 根据分辨率估算码率 (Kbps)
			// 1080p: ~4000 Kbps, 720p: ~2000 Kbps, 480p: ~1000 Kbps, 其他: ~1500 Kbps
			avgBitrateKbps := 1500
			if height >= 1080 {
				avgBitrateKbps = 4000
			} else if height >= 720 {
				avgBitrateKbps = 2000
			} else if height >= 480 {
				avgBitrateKbps = 1000
			}
			
			// 预估流量 = 码率(Kbps) * 时长(秒) / 8 * 1000 = 字节
			// 公式: bytes = kbps * 1000 / 8 * seconds = kbps * 125 * seconds
			estimatedTrafficBytes := int64(avgBitrateKbps) * 125 * duration
			estimatedTrafficGB := float64(estimatedTrafficBytes) / (1024 * 1024 * 1024)
			
			// Update end_time, duration, resolution, and estimated traffic
			updateEndQuery := fmt.Sprintf(`
				UPDATE %s.room_live_push_data 
				SET end_time = $1, duration = $2, width = $3, height = $4, 
				    avg_bitrate_kbps = $5, estimated_traffic_bytes = $6, 
				    sync_status = 1
				WHERE id = $7
			`, schemaName)
			h.db.Pool().Exec(ctx, updateEndQuery, endTime, duration, width, height, avgBitrateKbps, estimatedTrafficBytes, pushLogID)
			
			// Update admin.push_url_logs with estimated traffic
			adminUpdateQuery := `
				UPDATE admin.push_url_logs 
				SET estimated_traffic = $1, avg_bitrate_kbps = $2
				WHERE stream_name = $3
			`
			h.db.Pool().Exec(ctx, adminUpdateQuery, estimatedTrafficGB, avgBitrateKbps, cb.Stream)
			
			h.log.Info("Estimated traffic calculated",
				"room_id", update.RoomID,
				"duration", duration,
				"bitrate_kbps", avgBitrateKbps,
				"estimated_bytes", estimatedTrafficBytes,
				"estimated_gb", estimatedTrafficGB)

			// 立即基于预估流量更新消耗统计（用于工作台显示）
			trafficUpdateQuery := `
				UPDATE admin.traffic_allocations 
				SET used = used + $1
				WHERE tenant_id = $2
			`
			_, err = h.db.Pool().Exec(ctx, trafficUpdateQuery, estimatedTrafficGB, update.TenantID)
			if err != nil {
				h.log.Warn("Failed to update traffic allocation", "error", err, "tenant_id", update.TenantID)
			} else {
				h.log.Info("Traffic allocation updated", "tenant_id", update.TenantID, "traffic_gb", estimatedTrafficGB)
			}

			// Schedule traffic sync for actual traffic (will execute after 15 minutes delay)
			if h.trafficSyncSvc != nil {
				h.trafficSyncSvc.OnStreamEnded(
					update.TenantID,
					update.RoomID,
					cb.Stream,
					groupID,
					time.Unix(startTime, 0),
					time.Now(),
					pushLogID,
				)
			}
		}
	}

	return nil
}

// onRecordDone handles record_done events (recording completed)
func (h *LiveCallbackHandler) onRecordDone(cb *aliyun.StreamCallback, update *aliyun.RoomStatusUpdate) error {
	h.log.Info("Recording completed",
		"tenant_id", update.TenantID,
		"room_id", update.RoomID,
		"stream", cb.Stream,
		"record_url", update.RecordURL)

	ctx := context.Background()

	// Store recording URL in tenant schema
	if update.TenantID != "" && update.RoomID != "" && update.RecordURL != "" {
		schemaName := "tenant_" + update.TenantID
		if err := database.ValidateSchemaName(schemaName); err != nil {
			h.log.Warn("Rejected callback with invalid tenant id", "tenant_id", update.TenantID, "error", err)
			return nil
		}
		recordQuery := `
			INSERT INTO ` + schemaName + `.live_recordings (room_id, record_url, created_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (room_id) DO UPDATE SET record_url = $2, updated_at = NOW()
		`
		_, err := h.db.Pool().Exec(ctx, recordQuery, update.RoomID, update.RecordURL)
		if err != nil {
			h.log.Warn("Failed to store recording URL", "error", err, "room_id", update.RoomID)
		}
	}

	return nil
}


// ForbidStreamRequest represents a request to stop a live stream
type ForbidStreamRequest struct {
	TenantID string `json:"tenant_id"`
	RoomID   string `json:"room_id"`
}

// HandleForbidStream handles POST /api/v1/live/forbid - Stop a live stream
func (h *LiveCallbackHandler) HandleForbidStream(c echo.Context) error {
	var req ForbidStreamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	if req.TenantID == "" || req.RoomID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "tenant_id and room_id are required"})
	}

	streamName := req.TenantID + "_" + req.RoomID
	ctx := context.Background()

	h.log.Info("Forbidding stream", "tenant_id", req.TenantID, "room_id", req.RoomID, "stream", streamName)

	// Update tenant schema live room status to ended
	schemaName := "tenant_" + req.TenantID
	roomQuery := `UPDATE ` + schemaName + `.live_rooms SET status = 'ended', ended_at = NOW() WHERE id = $1 AND status IN ('live', 'pushing')`
	result, err := h.db.Pool().Exec(ctx, roomQuery, req.RoomID)
	if err != nil {
		h.log.Error("Failed to update room status", "error", err, "room_id", req.RoomID)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to update room status"})
	}

	if result.RowsAffected() == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "room not found or not in live status"})
	}

	// Update push URL log status
	logQuery := `UPDATE admin.push_url_logs SET status = 'expired' WHERE stream_name = $1 AND status IN ('generated', 'used')`
	_, _ = h.db.Pool().Exec(ctx, logQuery, streamName)

	h.log.Info("Stream forbidden successfully", "stream", streamName)

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "ok",
		"message": "Stream stopped successfully",
	})
}
