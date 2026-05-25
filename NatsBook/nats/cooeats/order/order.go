package main

import (
	"encoding/json"
	"fmt"
	"github.com/nats-io/nats.go"
	"time"
)

type Order struct {
	OrderID string `json:"order_id"`
	Item    string `json:"item"`
}

type OrderStatus struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

func main() {
	menu := map[string]int{
		"Pizza":     10,
		"Sushi":     15,
		"Burger":    8,
		"Pasta":     12,
		"Ice cream": 5,
		"fries":     4,
		"milkshake": 6,
		"hot dog":   7,
	}

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		fmt.Println("Error connecting to NATS:", err)
		return
	}
	defer nc.Close()
	// Subscribe to incoming orders
	nc.Subscribe("restaurant.menu", func(msg *nats.Msg) {
		var order Order
		//여기선 Unmarshal 쓰네
		if err := json.Unmarshal(msg.Data, &order); err != nil {
			fmt.Println(err)
			return
		}

		// Check if the ordered item is in the menu
		if price, exists := menu[order.Item]; exists {
			// Valid order: Process it
			fmt.Printf("Processing order %s for item: %s (Price: $%d)\n", order.OrderID, order.Item, price)
			// Simulate order processing and status updates
			statuses := []string{
				"Preparing",
				"Ready for Delivery",
			}
			for _, status := range statuses {
				time.Sleep(5 * time.Second) // Simulate time between status updates
				// Publish status updates to the "order.status" topic
				statusUpdate := OrderStatus{
					OrderID: order.OrderID,
					Status:  status,
				}
				statusData, _ := json.Marshal(statusUpdate)
				nc.Publish("order.status", statusData)
			}
		} else {
			// Invalid order: Item not on the menu
			fmt.Printf("Order %s for item '%s' is invalid. Item not on the menu.\n", order.OrderID, order.Item)
			// Publish an invalid order status
			statusUpdate := OrderStatus{
				OrderID: order.OrderID,
				Status:  "Invalid order: Item not on the menu",
			}
			statusData, _ := json.Marshal(statusUpdate)
			nc.Publish("order.status", statusData)
		}
	})

	select {}
}
