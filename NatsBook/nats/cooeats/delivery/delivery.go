package main

import (
	"encoding/json"
	"fmt"
	"github.com/nats-io/nats.go"
	"time"
)

// Order structure to hold the order ID and item
type Order struct {
	OrderID string `json:"order_id"`
	Item    string `json:"item"`
}

// Order Status structure to simulate status updates
type OrderStatus struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

func main() {

}
