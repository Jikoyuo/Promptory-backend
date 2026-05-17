package websocket

import (
	"time"
)

type Action string

const (
	ActionSubscribe   Action = "subscribe"
	ActionUnsubscribe Action = "unsubscribe"
	ActionBroadcast   Action = "broadcast"
	ActionAlert       Action = "alert"
)

type Message struct {
	Action  Action     `json:"action"`
	Topics  []string   `json:"topics"`
	Payload interface{} `json:"payload,omitempty"`
}

type AlertPayload struct {
	Type        string      `json:"type"`
	ProductID   string      `json:"product_id"`
	ProductName string      `json:"product_name"`
	WarehouseID string      `json:"warehouse_id"`
	CurrentQty  float64     `json:"current_qty"`
	ReorderPoint float64    `json:"reorder_point"`
	OrgID       string      `json:"org_id"`
	Severity    string      `json:"severity"`
	Timestamp   string      `json:"timestamp"`
}

type BroadcastPayload struct {
	OrgID   string      `json:"org_id"`
	Topic   string      `json:"topic"`
	Data    interface{} `json:"data"`
}

func NewAlertMessage(productID, productName, warehouseID, orgID string, currentQty, reorderPoint float64, severity string) Message {
	return Message{
		Action: ActionAlert,
		Topics: []string{string(TopicAlerts)},
		Payload: AlertPayload{
			Type:         "low_stock",
			ProductID:    productID,
			ProductName:  productName,
			WarehouseID:  warehouseID,
			CurrentQty:   currentQty,
			ReorderPoint: reorderPoint,
			OrgID:        orgID,
			Severity:     severity,
			Timestamp:    timestampNow(),
		},
	}
}

func NewBroadcastMessage(topic string, orgID string, data interface{}) Message {
	return Message{
		Action: ActionBroadcast,
		Topics: []string{topic},
		Payload: BroadcastPayload{
			OrgID: orgID,
			Topic: topic,
			Data:  data,
		},
	}
}

func timestampNow() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}