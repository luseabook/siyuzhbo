package sms

import (
	"context"
	"encoding/json"
	"fmt"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	"github.com/alibabacloud-go/tea/tea"
)

// Config represents SMS configuration
type Config struct {
	AccessKeyID     string `json:"access_key_id" yaml:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret" yaml:"access_key_secret"`
	SignName        string `json:"sign_name" yaml:"sign_name"`
	Endpoint        string `json:"endpoint" yaml:"endpoint"` // default: dysmsapi.aliyuncs.com
}

// Client represents an SMS client
type Client struct {
	client *dysmsapi.Client
	config Config
}

// NewClient creates a new SMS client
func NewClient(cfg Config) (*Client, error) {
	if cfg.Endpoint == "" {
		cfg.Endpoint = "dysmsapi.aliyuncs.com"
	}

	config := &openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKeyID),
		AccessKeySecret: tea.String(cfg.AccessKeySecret),
		Endpoint:        tea.String(cfg.Endpoint),
	}

	client, err := dysmsapi.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create SMS client: %w", err)
	}

	return &Client{
		client: client,
		config: cfg,
	}, nil
}

// SendVerificationCode sends a verification code SMS
func (c *Client) SendVerificationCode(ctx context.Context, phone string, code string) error {
	templateParam := map[string]string{
		"code": code,
	}
	return c.SendSMS(ctx, phone, "SMS_VERIFICATION_CODE", templateParam)
}

// SendOrderNotification sends an order notification SMS
func (c *Client) SendOrderNotification(ctx context.Context, phone string, orderNo string, status string) error {
	templateParam := map[string]string{
		"orderNo": orderNo,
		"status":  status,
	}
	return c.SendSMS(ctx, phone, "SMS_ORDER_NOTIFICATION", templateParam)
}

// SendShipmentNotification sends a shipment notification SMS
func (c *Client) SendShipmentNotification(ctx context.Context, phone string, orderNo string, expressCompany string, expressNo string) error {
	templateParam := map[string]string{
		"orderNo":        orderNo,
		"expressCompany": expressCompany,
		"expressNo":      expressNo,
	}
	return c.SendSMS(ctx, phone, "SMS_SHIPMENT_NOTIFICATION", templateParam)
}

// SendSMS sends an SMS with the specified template
func (c *Client) SendSMS(ctx context.Context, phone string, templateCode string, templateParam map[string]string) error {
	paramJSON, err := json.Marshal(templateParam)
	if err != nil {
		return fmt.Errorf("failed to marshal template param: %w", err)
	}

	request := &dysmsapi.SendSmsRequest{
		PhoneNumbers:  tea.String(phone),
		SignName:      tea.String(c.config.SignName),
		TemplateCode:  tea.String(templateCode),
		TemplateParam: tea.String(string(paramJSON)),
	}

	response, err := c.client.SendSms(request)
	if err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	if *response.Body.Code != "OK" {
		return fmt.Errorf("SMS send failed: %s - %s", *response.Body.Code, *response.Body.Message)
	}

	return nil
}

// SendBatchSMS sends SMS to multiple phones
func (c *Client) SendBatchSMS(ctx context.Context, phones []string, templateCode string, templateParams []map[string]string) error {
	if len(phones) != len(templateParams) {
		return fmt.Errorf("phones and templateParams must have the same length")
	}

	phonesJSON, err := json.Marshal(phones)
	if err != nil {
		return fmt.Errorf("failed to marshal phones: %w", err)
	}

	signNames := make([]string, len(phones))
	for i := range signNames {
		signNames[i] = c.config.SignName
	}
	signNamesJSON, err := json.Marshal(signNames)
	if err != nil {
		return fmt.Errorf("failed to marshal sign names: %w", err)
	}

	paramsJSON, err := json.Marshal(templateParams)
	if err != nil {
		return fmt.Errorf("failed to marshal template params: %w", err)
	}

	request := &dysmsapi.SendBatchSmsRequest{
		PhoneNumberJson:   tea.String(string(phonesJSON)),
		SignNameJson:      tea.String(string(signNamesJSON)),
		TemplateCode:      tea.String(templateCode),
		TemplateParamJson: tea.String(string(paramsJSON)),
	}

	response, err := c.client.SendBatchSms(request)
	if err != nil {
		return fmt.Errorf("failed to send batch SMS: %w", err)
	}

	if *response.Body.Code != "OK" {
		return fmt.Errorf("batch SMS send failed: %s - %s", *response.Body.Code, *response.Body.Message)
	}

	return nil
}

// QuerySendDetails queries SMS send details
func (c *Client) QuerySendDetails(ctx context.Context, phone string, bizID string, sendDate string, pageSize int64, currentPage int64) (*dysmsapi.QuerySendDetailsResponse, error) {
	request := &dysmsapi.QuerySendDetailsRequest{
		PhoneNumber: tea.String(phone),
		BizId:       tea.String(bizID),
		SendDate:    tea.String(sendDate),
		PageSize:    tea.Int64(pageSize),
		CurrentPage: tea.Int64(currentPage),
	}

	response, err := c.client.QuerySendDetails(request)
	if err != nil {
		return nil, fmt.Errorf("failed to query send details: %w", err)
	}

	return response, nil
}
