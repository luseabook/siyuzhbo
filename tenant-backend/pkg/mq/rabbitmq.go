package mq

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQ 消息队列客户端
type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// 队列名称常量
const (
	QueueOrderPaid       = "order.paid"        // 订单支付成功
	QueueOrderRefund     = "order.refund"      // 订单退款
	QueueCommissionCalc  = "commission.calc"   // 佣金计算
	QueueCommissionSettle = "commission.settle" // 佣金结算
	QueueStockDeduct     = "stock.deduct"      // 库存扣减
	QueueStockRelease    = "stock.release"     // 库存释放
	QueueNotification    = "notification"      // 通知消息
	QueueLiveTraffic     = "live.traffic"      // 直播流量统计
)

// 交换机名称
const (
	ExchangeOrder      = "order"
	ExchangeCommission = "commission"
	ExchangeStock      = "stock"
	ExchangeLive       = "live"
)

var client *RabbitMQ

// Init 初始化RabbitMQ连接
func Init() error {
	host := getEnv("RABBITMQ_HOST", "localhost")
	port := getEnv("RABBITMQ_PORT", "5672")
	user := getEnv("RABBITMQ_USER", "admin")
	password := getEnv("RABBITMQ_PASSWORD", "admin123")

	url := fmt.Sprintf("amqp://%s:%s@%s:%s/", user, password, host, port)

	var err error
	var conn *amqp.Connection

	// 重试连接
	for i := 0; i < 5; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to RabbitMQ, retrying in 3s... (%d/5)", i+1)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}

	client = &RabbitMQ{
		conn:    conn,
		channel: ch,
	}

	// 声明交换机和队列
	if err := declareExchangesAndQueues(ch); err != nil {
		return err
	}

	log.Println("RabbitMQ connected successfully")
	return nil
}

// declareExchangesAndQueues 声明交换机和队列
func declareExchangesAndQueues(ch *amqp.Channel) error {
	// 声明交换机
	exchanges := []string{ExchangeOrder, ExchangeCommission, ExchangeStock, ExchangeLive}
	for _, ex := range exchanges {
		err := ch.ExchangeDeclare(ex, "topic", true, false, false, false, nil)
		if err != nil {
			return fmt.Errorf("failed to declare exchange %s: %w", ex, err)
		}
	}

	// 声明队列并绑定
	queues := map[string]struct {
		exchange   string
		routingKey string
	}{
		QueueOrderPaid:        {ExchangeOrder, "order.paid"},
		QueueOrderRefund:      {ExchangeOrder, "order.refund"},
		QueueCommissionCalc:   {ExchangeCommission, "commission.calc"},
		QueueCommissionSettle: {ExchangeCommission, "commission.settle"},
		QueueStockDeduct:      {ExchangeStock, "stock.deduct"},
		QueueStockRelease:     {ExchangeStock, "stock.release"},
		QueueLiveTraffic:      {ExchangeLive, "live.traffic"},
	}

	for queueName, binding := range queues {
		_, err := ch.QueueDeclare(queueName, true, false, false, false, nil)
		if err != nil {
			return fmt.Errorf("failed to declare queue %s: %w", queueName, err)
		}

		err = ch.QueueBind(queueName, binding.routingKey, binding.exchange, false, nil)
		if err != nil {
			return fmt.Errorf("failed to bind queue %s: %w", queueName, err)
		}
	}

	return nil
}

// Publish 发布消息
func Publish(exchange, routingKey string, message interface{}) error {
	if client == nil {
		return fmt.Errorf("RabbitMQ client not initialized")
	}

	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	err = client.channel.Publish(
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

// Consume 消费消息
func Consume(queueName string, handler func([]byte) error) error {
	if client == nil {
		return fmt.Errorf("RabbitMQ client not initialized")
	}

	msgs, err := client.channel.Consume(
		queueName,
		"",
		false, // auto-ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	go func() {
		for msg := range msgs {
			if err := handler(msg.Body); err != nil {
				log.Printf("Error processing message: %v", err)
				msg.Nack(false, true) // 重新入队
			} else {
				msg.Ack(false)
			}
		}
	}()

	return nil
}

// Close 关闭连接
func Close() {
	if client != nil {
		if client.channel != nil {
			client.channel.Close()
		}
		if client.conn != nil {
			client.conn.Close()
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
