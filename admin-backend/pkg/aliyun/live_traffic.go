package aliyun

import (
	"context"
	"fmt"
	"strconv"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	live "github.com/alibabacloud-go/live-20161101/v2/client"
	"github.com/alibabacloud-go/tea/tea"
)

// LiveTrafficClient wraps Aliyun Live API client for traffic data
type LiveTrafficClient struct {
	client *live.Client
	domain string
}

// TrafficData represents traffic consumption data from Aliyun
type TrafficData struct {
	StreamName string    `json:"stream_name"`
	AppName    string    `json:"app_name"`
	Traffic    float64   `json:"traffic"`     // in bytes
	TrafficGB  float64   `json:"traffic_gb"`  // in GB
	Bandwidth  float64   `json:"bandwidth"`   // in bps
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
}

// NewLiveTrafficClient creates a new Aliyun Live traffic client
func NewLiveTrafficClient(accessKeyID, accessKeySecret, regionID, domain string) (*LiveTrafficClient, error) {
	config := &openapi.Config{
		AccessKeyId:     tea.String(accessKeyID),
		AccessKeySecret: tea.String(accessKeySecret),
		RegionId:        tea.String(regionID),
	}
	config.Endpoint = tea.String(fmt.Sprintf("live.%s.aliyuncs.com", regionID))

	client, err := live.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create live client: %w", err)
	}

	return &LiveTrafficClient{
		client: client,
		domain: domain,
	}, nil
}

// GetDomainTrafficData gets traffic data for the live domain
func (c *LiveTrafficClient) GetDomainTrafficData(ctx context.Context, startTime, endTime time.Time) ([]*TrafficData, error) {
	request := &live.DescribeLiveDomainTrafficDataRequest{
		DomainName: tea.String(c.domain),
		StartTime:  tea.String(startTime.UTC().Format("2006-01-02T15:04:05Z")),
		EndTime:    tea.String(endTime.UTC().Format("2006-01-02T15:04:05Z")),
	}

	response, err := c.client.DescribeLiveDomainTrafficData(request)
	if err != nil {
		return nil, fmt.Errorf("failed to get domain traffic data: %w", err)
	}

	var result []*TrafficData
	if response.Body != nil && response.Body.TrafficDataPerInterval != nil {
		for _, item := range response.Body.TrafficDataPerInterval.DataModule {
			if item.TrafficValue != nil {
				trafficBytes, _ := strconv.ParseFloat(*item.TrafficValue, 64)
				result = append(result, &TrafficData{
					Traffic:   trafficBytes,
					TrafficGB: trafficBytes / (1024 * 1024 * 1024),
					StartTime: startTime,
					EndTime:   endTime,
				})
			}
		}
	}

	return result, nil
}

// GetStreamTrafficData gets traffic data for a specific stream
func (c *LiveTrafficClient) GetStreamTrafficData(ctx context.Context, appName, streamName string, startTime, endTime time.Time) (*TrafficData, error) {
	request := &live.DescribeLiveStreamBitRateDataRequest{
		DomainName: tea.String(c.domain),
		AppName:    tea.String(appName),
		StreamName: tea.String(streamName),
		StartTime:  tea.String(startTime.UTC().Format("2006-01-02T15:04:05Z")),
		EndTime:    tea.String(endTime.UTC().Format("2006-01-02T15:04:05Z")),
	}

	response, err := c.client.DescribeLiveStreamBitRateData(request)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream traffic data: %w", err)
	}

	var totalTraffic float64
	if response.Body != nil && response.Body.FrameRateAndBitRateInfos != nil {
		for _, info := range response.Body.FrameRateAndBitRateInfos.FrameRateAndBitRateInfo {
			if info.BitRate != nil {
				// BitRate is in Kbps, convert to bytes for the duration
				duration := endTime.Sub(startTime).Seconds()
				trafficBytes := (float64(*info.BitRate) * 1000 / 8) * duration
				totalTraffic += trafficBytes
			}
		}
	}

	return &TrafficData{
		StreamName: streamName,
		AppName:    appName,
		Traffic:    totalTraffic,
		TrafficGB:  totalTraffic / (1024 * 1024 * 1024),
		StartTime:  startTime,
		EndTime:    endTime,
	}, nil
}

// GetOnlineStreams gets list of currently online streams
func (c *LiveTrafficClient) GetOnlineStreams(ctx context.Context, appName string) ([]string, error) {
	request := &live.DescribeLiveStreamsOnlineListRequest{
		DomainName: tea.String(c.domain),
		AppName:    tea.String(appName),
	}

	response, err := c.client.DescribeLiveStreamsOnlineList(request)
	if err != nil {
		return nil, fmt.Errorf("failed to get online streams: %w", err)
	}

	var streams []string
	if response.Body != nil && response.Body.OnlineInfo != nil {
		for _, info := range response.Body.OnlineInfo.LiveStreamOnlineInfo {
			if info.StreamName != nil {
				streams = append(streams, *info.StreamName)
			}
		}
	}

	return streams, nil
}
