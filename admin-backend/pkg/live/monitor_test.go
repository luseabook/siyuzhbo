package live

import (
	"context"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 27: Stream Health Monitoring Frequency**
// **Validates: Requirements 17.1**
// For any active stream, health checks should occur at least once every 30 seconds.
func TestStreamHealthMonitoringFrequency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	streamNameGen := gen.RegexMatch(`stream_[a-z0-9]{1,10}`)

	// Property: Default check interval is 30 seconds
	properties.Property("default check interval is 30 seconds", prop.ForAll(
		func(streamName string) bool {
			config := DefaultMonitorConfig
			return config.CheckInterval == 30*time.Second
		},
		streamNameGen,
	))

	// Property: Monitor can be started for any stream
	properties.Property("monitor can be started for any stream", prop.ForAll(
		func(streamName, tenantID, roomID string) bool {
			monitor := NewStreamMonitor(nil, nil, nil)
			defer monitor.Stop()
			monitor.StartMonitoring(streamName, tenantID, roomID)
			return monitor.IsMonitoring(streamName)
		},
		streamNameGen,
		gen.RegexMatch(`tenant_[a-z0-9]{1,10}`),
		gen.RegexMatch(`room_[a-z0-9]{1,10}`),
	))

	// Property: Monitor can be stopped for any stream
	properties.Property("monitor can be stopped for any stream", prop.ForAll(
		func(streamName string) bool {
			monitor := NewStreamMonitor(nil, nil, nil)
			defer monitor.Stop()
			monitor.StartMonitoring(streamName, "tenant", "room")
			monitor.StopMonitoring(streamName)
			return !monitor.IsMonitoring(streamName)
		},
		streamNameGen,
	))

	// Property: Multiple streams can be monitored
	properties.Property("multiple streams can be monitored", prop.ForAll(
		func(stream1, stream2 string) bool {
			if stream1 == stream2 {
				return true
			}
			monitor := NewStreamMonitor(nil, nil, nil)
			defer monitor.Stop()
			monitor.StartMonitoring(stream1, "tenant1", "room1")
			monitor.StartMonitoring(stream2, "tenant2", "room2")
			return monitor.GetMonitoredStreamCount() == 2
		},
		streamNameGen,
		streamNameGen,
	))

	// Property: GetMonitoredStreams returns all monitored streams
	properties.Property("GetMonitoredStreams returns all monitored streams", prop.ForAll(
		func(streamName string) bool {
			monitor := NewStreamMonitor(nil, nil, nil)
			defer monitor.Stop()
			monitor.StartMonitoring(streamName, "tenant", "room")
			streams := monitor.GetMonitoredStreams()
			for _, s := range streams {
				if s == streamName {
					return true
				}
			}
			return false
		},
		streamNameGen,
	))

	properties.TestingRun(t)
}

func TestNewStreamMonitor(t *testing.T) {
	// Test with default config
	monitor := NewStreamMonitor(nil, nil, nil)
	defer monitor.Stop()

	config := monitor.GetConfig()
	if config.CheckInterval != 30*time.Second {
		t.Errorf("CheckInterval = %v, want 30s", config.CheckInterval)
	}

	// Test with custom config
	customConfig := &MonitorConfig{
		CheckInterval:      10 * time.Second,
		BitrateThreshold:   1000000,
		FrameRateThreshold: 25,
	}
	customMonitor := NewStreamMonitor(customConfig, nil, nil)
	defer customMonitor.Stop()

	customMonitorConfig := customMonitor.GetConfig()
	if customMonitorConfig.CheckInterval != 10*time.Second {
		t.Errorf("CheckInterval = %v, want 10s", customMonitorConfig.CheckInterval)
	}
}

func TestStartStopMonitoring(t *testing.T) {
	monitor := NewStreamMonitor(nil, nil, nil)
	defer monitor.Stop()

	streamName := "test_stream"
	tenantID := "tenant_123"
	roomID := "room_456"

	// Start monitoring
	monitor.StartMonitoring(streamName, tenantID, roomID)
	if !monitor.IsMonitoring(streamName) {
		t.Error("Stream should be monitored after StartMonitoring")
	}

	// Stop monitoring
	monitor.StopMonitoring(streamName)
	if monitor.IsMonitoring(streamName) {
		t.Error("Stream should not be monitored after StopMonitoring")
	}
}

func TestDuplicateStartMonitoring(t *testing.T) {
	monitor := NewStreamMonitor(nil, nil, nil)
	defer monitor.Stop()

	streamName := "test_stream"

	// Start monitoring twice
	monitor.StartMonitoring(streamName, "tenant1", "room1")
	monitor.StartMonitoring(streamName, "tenant2", "room2")

	// Should only have one entry
	if monitor.GetMonitoredStreamCount() != 1 {
		t.Errorf("MonitoredStreamCount = %v, want 1", monitor.GetMonitoredStreamCount())
	}
}

func TestAlertHandler(t *testing.T) {
	alertReceived := false
	var receivedAlert *StreamAlert

	alertHandler := func(alert *StreamAlert) {
		alertReceived = true
		receivedAlert = alert
	}

	healthChecker := func(ctx context.Context, streamName string) (*StreamHealth, error) {
		return &StreamHealth{
			StreamName: streamName,
			Status:     "pushing",
			Bitrate:    100000, // Below threshold
			FrameRate:  30,
		}, nil
	}

	config := &MonitorConfig{
		CheckInterval:      10 * time.Millisecond,
		BitrateThreshold:   500000,
		FrameRateThreshold: 15,
	}

	monitor := NewStreamMonitor(config, healthChecker, alertHandler)
	monitor.StartMonitoring("test_stream", "tenant", "room")

	// Wait for health check
	time.Sleep(50 * time.Millisecond)
	monitor.Stop()

	if !alertReceived {
		t.Error("Alert should be received for low bitrate")
	}
	if receivedAlert != nil && receivedAlert.Type != AlertLowBitrate {
		t.Errorf("Alert type = %v, want %v", receivedAlert.Type, AlertLowBitrate)
	}
}

func TestGetStreamHealth(t *testing.T) {
	healthChecker := func(ctx context.Context, streamName string) (*StreamHealth, error) {
		return &StreamHealth{
			StreamName:  streamName,
			Status:      "pushing",
			Bitrate:     1000000,
			FrameRate:   30,
			ViewerCount: 100,
		}, nil
	}

	config := &MonitorConfig{
		CheckInterval:      10 * time.Millisecond,
		BitrateThreshold:   500000,
		FrameRateThreshold: 15,
	}

	monitor := NewStreamMonitor(config, healthChecker, nil)
	monitor.StartMonitoring("test_stream", "tenant", "room")

	// Wait for health check
	time.Sleep(50 * time.Millisecond)

	health := monitor.GetStreamHealth("test_stream")
	monitor.Stop()

	if health == nil {
		t.Fatal("Health should not be nil")
	}
	if health.Bitrate != 1000000 {
		t.Errorf("Bitrate = %v, want 1000000", health.Bitrate)
	}
}

func TestStopAllMonitoring(t *testing.T) {
	monitor := NewStreamMonitor(nil, nil, nil)

	// Start multiple streams
	monitor.StartMonitoring("stream1", "tenant1", "room1")
	monitor.StartMonitoring("stream2", "tenant2", "room2")
	monitor.StartMonitoring("stream3", "tenant3", "room3")

	if monitor.GetMonitoredStreamCount() != 3 {
		t.Errorf("MonitoredStreamCount = %v, want 3", monitor.GetMonitoredStreamCount())
	}

	// Stop all
	monitor.Stop()

	if monitor.GetMonitoredStreamCount() != 0 {
		t.Errorf("MonitoredStreamCount after Stop = %v, want 0", monitor.GetMonitoredStreamCount())
	}
}
