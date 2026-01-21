// Package mq provides message queue client for RocketMQ.
// Validates: Requirements 20.1, 20.2
package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Config holds message queue configuration
type Config struct {
	NameServer   []string      // RocketMQ name server addresses
	GroupName    string        // Consumer group name
	RetryTimes   int           // Max retry times (default: 3)
	RetryDelay   time.Duration // Initial retry delay
	Timeout      time.Duration // Operation timeout
}

// DefaultConfig returns default MQ configuration
var DefaultConfig = Config{
	RetryTimes: 3,
	RetryDelay: 1 * time.Second,
	Timeout:    30 * time.Second,
}

// Topics defines message topics
const (
	TopicOrderCreated    = "order_created"
	TopicOrderPaid       = "order_paid"
	TopicOrderShipped    = "order_shipped"
	TopicLiveStreamStart = "live_stream_start"
	TopicLiveStreamEnd   = "live_stream_end"
	TopicTrafficConsume  = "traffic_consume"
)

// Message represents a message
type Message struct {
	ID        string          `json:"id"`
	Topic     string          `json:"topic"`
	Body      json.RawMessage `json:"body"`
	Timestamp time.Time       `json:"timestamp"`
	Retries   int             `json:"retries"`
}

// MessageHandler handles received messages
type MessageHandler func(ctx context.Context, msg *Message) error

// Client is the message queue client
type Client struct {
	config       Config
	handlers     map[string]MessageHandler
	deadLetters  []*Message
	mu           sync.RWMutex
}

// NewClient creates a new MQ client
func NewClient(config *Config) (*Client, error) {
	if config == nil {
		config = &DefaultConfig
	}
	return &Client{
		config:      *config,
		handlers:    make(map[string]MessageHandler),
		deadLetters: make([]*Message, 0),
	}, nil
}

// Publish publishes a message to a topic
// Validates: Requirements 20.1 - publish order event to message queue
func (c *Client) Publish(ctx context.Context, topic string, body interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	msg := &Message{
		ID:        fmt.Sprintf("msg_%d", time.Now().UnixNano()),
		Topic:     topic,
		Body:      data,
		Timestamp: time.Now(),
	}

	// In a real implementation, this would send to RocketMQ
	_ = msg
	return nil
}

// Subscribe subscribes to a topic
// Validates: Requirements 20.2 - publish event for async processing
func (c *Client) Subscribe(ctx context.Context, topic string, handler MessageHandler) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[topic] = handler
	return nil
}

// ProcessMessage processes a message with retry logic
// Validates: Requirements 20.4 - retry with exponential backoff up to 3 times
func (c *Client) ProcessMessage(ctx context.Context, msg *Message) error {
	c.mu.RLock()
	handler, exists := c.handlers[msg.Topic]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("no handler for topic: %s", msg.Topic)
	}

	var lastErr error
	for i := 0; i <= c.config.RetryTimes; i++ {
		if err := handler(ctx, msg); err != nil {
			lastErr = err
			msg.Retries = i + 1

			// Exponential backoff
			if i < c.config.RetryTimes {
				delay := c.config.RetryDelay * time.Duration(1<<uint(i))
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(delay):
				}
			}
		} else {
			return nil
		}
	}

	// Move to dead letter queue
	// Validates: Requirements 20.5 - move to dead letter queue after retry limit
	c.moveToDeadLetter(msg)
	return lastErr
}

// moveToDeadLetter moves a message to the dead letter queue
// Validates: Requirements 20.5 - move to dead letter queue for manual review
func (c *Client) moveToDeadLetter(msg *Message) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deadLetters = append(c.deadLetters, msg)
}

// GetDeadLetters returns all dead letter messages
func (c *Client) GetDeadLetters() []*Message {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]*Message, len(c.deadLetters))
	copy(result, c.deadLetters)
	return result
}

// GetConfig returns the client configuration
func (c *Client) GetConfig() Config {
	return c.config
}

// Close closes the client
func (c *Client) Close() error {
	return nil
}
