package mq

import (
	"encoding/json"
	"log"
)

// OrderPaidHandler 订单支付成功处理器类型
type OrderPaidHandler func(msg *OrderPaidMessage) error

// OrderRefundHandler 订单退款处理器类型
type OrderRefundHandler func(msg *OrderRefundMessage) error

// StockDeductHandler 库存扣减处理器类型
type StockDeductHandler func(msg *StockDeductMessage) error

// StockReleaseHandler 库存释放处理器类型
type StockReleaseHandler func(msg *StockReleaseMessage) error

// CommissionCalcHandler 佣金计算处理器类型
type CommissionCalcHandler func(msg *CommissionCalcMessage) error

// LiveTrafficHandler 直播流量处理器类型
type LiveTrafficHandler func(msg *LiveTrafficMessage) error

// ConsumerManager 消费者管理器
type ConsumerManager struct {
	orderPaidHandler     OrderPaidHandler
	orderRefundHandler   OrderRefundHandler
	stockDeductHandler   StockDeductHandler
	stockReleaseHandler  StockReleaseHandler
	commissionCalcHandler CommissionCalcHandler
	liveTrafficHandler   LiveTrafficHandler
}

// NewConsumerManager 创建消费者管理器
func NewConsumerManager() *ConsumerManager {
	return &ConsumerManager{}
}

// SetOrderPaidHandler 设置订单支付处理器
func (m *ConsumerManager) SetOrderPaidHandler(h OrderPaidHandler) {
	m.orderPaidHandler = h
}

// SetOrderRefundHandler 设置订单退款处理器
func (m *ConsumerManager) SetOrderRefundHandler(h OrderRefundHandler) {
	m.orderRefundHandler = h
}

// SetStockDeductHandler 设置库存扣减处理器
func (m *ConsumerManager) SetStockDeductHandler(h StockDeductHandler) {
	m.stockDeductHandler = h
}

// SetStockReleaseHandler 设置库存释放处理器
func (m *ConsumerManager) SetStockReleaseHandler(h StockReleaseHandler) {
	m.stockReleaseHandler = h
}

// SetCommissionCalcHandler 设置佣金计算处理器
func (m *ConsumerManager) SetCommissionCalcHandler(h CommissionCalcHandler) {
	m.commissionCalcHandler = h
}

// SetLiveTrafficHandler 设置直播流量处理器
func (m *ConsumerManager) SetLiveTrafficHandler(h LiveTrafficHandler) {
	m.liveTrafficHandler = h
}

// StartConsumers 启动所有消费者
func (m *ConsumerManager) StartConsumers() error {
	// 订单支付成功消费者
	if m.orderPaidHandler != nil {
		if err := Consume(QueueOrderPaid, func(body []byte) error {
			var msg OrderPaidMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				log.Printf("Failed to unmarshal order paid message: %v", err)
				return err
			}
			return m.orderPaidHandler(&msg)
		}); err != nil {
			return err
		}
		log.Println("Started consumer for queue:", QueueOrderPaid)
	}

	// 订单退款消费者
	if m.orderRefundHandler != nil {
		if err := Consume(QueueOrderRefund, func(body []byte) error {
			var msg OrderRefundMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				log.Printf("Failed to unmarshal order refund message: %v", err)
				return err
			}
			return m.orderRefundHandler(&msg)
		}); err != nil {
			return err
		}
		log.Println("Started consumer for queue:", QueueOrderRefund)
	}

	// 库存扣减消费者
	if m.stockDeductHandler != nil {
		if err := Consume(QueueStockDeduct, func(body []byte) error {
			var msg StockDeductMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				log.Printf("Failed to unmarshal stock deduct message: %v", err)
				return err
			}
			return m.stockDeductHandler(&msg)
		}); err != nil {
			return err
		}
		log.Println("Started consumer for queue:", QueueStockDeduct)
	}

	// 库存释放消费者
	if m.stockReleaseHandler != nil {
		if err := Consume(QueueStockRelease, func(body []byte) error {
			var msg StockReleaseMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				log.Printf("Failed to unmarshal stock release message: %v", err)
				return err
			}
			return m.stockReleaseHandler(&msg)
		}); err != nil {
			return err
		}
		log.Println("Started consumer for queue:", QueueStockRelease)
	}

	// 佣金计算消费者
	if m.commissionCalcHandler != nil {
		if err := Consume(QueueCommissionCalc, func(body []byte) error {
			var msg CommissionCalcMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				log.Printf("Failed to unmarshal commission calc message: %v", err)
				return err
			}
			return m.commissionCalcHandler(&msg)
		}); err != nil {
			return err
		}
		log.Println("Started consumer for queue:", QueueCommissionCalc)
	}

	// 直播流量消费者
	if m.liveTrafficHandler != nil {
		if err := Consume(QueueLiveTraffic, func(body []byte) error {
			var msg LiveTrafficMessage
			if err := json.Unmarshal(body, &msg); err != nil {
				log.Printf("Failed to unmarshal live traffic message: %v", err)
				return err
			}
			return m.liveTrafficHandler(&msg)
		}); err != nil {
			return err
		}
		log.Println("Started consumer for queue:", QueueLiveTraffic)
	}

	return nil
}
