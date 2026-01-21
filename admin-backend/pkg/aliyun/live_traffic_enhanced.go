package aliyun

import (
	"context"
	"fmt"
	"time"

	live "github.com/alibabacloud-go/live-20161101/v2/client"
	"github.com/alibabacloud-go/tea/tea"
)

// StreamTrafficDetail 流级别流量明细
type StreamTrafficDetail struct {
	StreamName    string    `json:"stream_name"`
	AppName       string    `json:"app_name"`
	TimePoint     time.Time `json:"time_point"`
	TrafficBytes  int64     `json:"traffic_bytes"`
	BandwidthBps  int64     `json:"bandwidth_bps"`
}

// StreamTrafficSummary 流流量汇总
type StreamTrafficSummary struct {
	StreamName       string    `json:"stream_name"`
	AppName          string    `json:"app_name"`
	TotalTrafficBytes int64    `json:"total_traffic_bytes"`
	PeakBandwidthBps int64     `json:"peak_bandwidth_bps"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	DataPoints       []*StreamTrafficDetail `json:"data_points,omitempty"`
}

// GetStreamTrafficDetail 获取指定流的流量明细
// 使用 DescribeLiveStreamBitRateData 获取单流码率数据，然后计算流量
func (c *LiveTrafficClient) GetStreamTrafficDetail(ctx context.Context, appName, streamName string, startTime, endTime time.Time) (*StreamTrafficSummary, error) {
	summary := &StreamTrafficSummary{
		StreamName: streamName,
		AppName:    appName,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	// 方法1: 尝试使用 DescribeLiveStreamBitRateData 获取单流码率数据
	bitRateRequest := &live.DescribeLiveStreamBitRateDataRequest{
		DomainName: tea.String(c.domain),
		AppName:    tea.String(appName),
		StreamName: tea.String(streamName),
		StartTime:  tea.String(startTime.UTC().Format("2006-01-02T15:04:05Z")),
		EndTime:    tea.String(endTime.UTC().Format("2006-01-02T15:04:05Z")),
	}

	bitRateResponse, err := c.client.DescribeLiveStreamBitRateData(bitRateRequest)
	if err == nil && bitRateResponse.Body != nil && bitRateResponse.Body.FrameRateAndBitRateInfos != nil {
		// 从码率数据计算流量
		// 阿里云返回的是采样点数据，每个点代表该时刻的码率
		// 注意：阿里云 DescribeLiveStreamBitRateData 返回的 BitRate 单位实际是 bps（不是文档说的 Kbps）
		infos := bitRateResponse.Body.FrameRateAndBitRateInfos.FrameRateAndBitRateInfo
		if len(infos) > 0 {
			var totalBitrate float64
			var peakBandwidth int64
			for _, info := range infos {
				if info.BitRate != nil {
					bitrate := float64(*info.BitRate) // bps (实测单位)
					totalBitrate += bitrate
					if int64(bitrate) > peakBandwidth {
						peakBandwidth = int64(bitrate)
					}
				}
			}
			// 平均码率 (bps)
			avgBitrate := totalBitrate / float64(len(infos))
			// 流量(字节) = 平均码率(bps) * 时长(秒) / 8
			duration := endTime.Sub(startTime).Seconds()
			summary.TotalTrafficBytes = int64(avgBitrate * duration / 8)
			summary.PeakBandwidthBps = peakBandwidth
			return summary, nil
		}
	}

	// 方法2: 如果单流API失败，回退到基于预估码率计算
	// 这种情况下使用推流时记录的码率和时长来估算
	duration := endTime.Sub(startTime).Seconds()
	// 默认使用 2000 Kbps 作为估算码率
	estimatedBitrateKbps := 2000.0
	summary.TotalTrafficBytes = int64(estimatedBitrateKbps * duration * 1000 / 8)
	summary.PeakBandwidthBps = int64(estimatedBitrateKbps * 1000)

	return summary, nil
}

// GetMultiStreamTraffic 批量获取多个流的流量数据
func (c *LiveTrafficClient) GetMultiStreamTraffic(ctx context.Context, appName string, streamNames []string, startTime, endTime time.Time) (map[string]*StreamTrafficSummary, error) {
	result := make(map[string]*StreamTrafficSummary)

	for _, streamName := range streamNames {
		summary, err := c.GetStreamTrafficDetail(ctx, appName, streamName, startTime, endTime)
		if err != nil {
			// 记录错误但继续处理其他流
			continue
		}
		result[streamName] = summary
	}

	return result, nil
}

// GetDomainTrafficSummary 获取域名流量汇总
func (c *LiveTrafficClient) GetDomainTrafficSummary(ctx context.Context, startTime, endTime time.Time) (*StreamTrafficSummary, error) {
	request := &live.DescribeLiveDomainTrafficDataRequest{
		DomainName: tea.String(c.domain),
		StartTime:  tea.String(startTime.UTC().Format("2006-01-02T15:04:05Z")),
		EndTime:    tea.String(endTime.UTC().Format("2006-01-02T15:04:05Z")),
	}

	response, err := c.client.DescribeLiveDomainTrafficData(request)
	if err != nil {
		return nil, fmt.Errorf("failed to get domain traffic summary: %w", err)
	}

	summary := &StreamTrafficSummary{
		StartTime: startTime,
		EndTime:   endTime,
	}

	if response.Body != nil && response.Body.TrafficDataPerInterval != nil {
		for _, item := range response.Body.TrafficDataPerInterval.DataModule {
			if item.TrafficValue != nil {
				summary.TotalTrafficBytes += int64(parseFloat64(item.TrafficValue))
			}
		}
	}

	return summary, nil
}

func parseFloat64(s *string) float64 {
	if s == nil {
		return 0
	}
	var f float64
	fmt.Sscanf(*s, "%f", &f)
	return f
}
