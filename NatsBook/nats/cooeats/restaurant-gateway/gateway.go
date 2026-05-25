package main

import (
	"fmt"
	"github.com/nats-io/nats.go"
	"math/rand"
	"time"
)

// Function to generate dynamic menu updates
func generateUpdate() string {
	updates := []string{
		"New item added: Burger for $8!",
		"Half price on Pizza today only!",
		"Buy one Sushi, get one free!",
		"Special offer: Pasta for $7!",
		"Limited time: Ice Cream for $3!",
	}
	return updates[rand.Intn(len(updates))]
}

func main() {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		fmt.Println("Error connecting to NATS:", err)
		return
	}

	defer nc.Close()

	menu := map[string]int{
		"pizza":     10,
		"sushi":     15,
		"burger":    8,
		"pasta":     12,
		"ice cream": 5,
		"fries":     4,
		"milkshake": 6,
		"hot dog":   7,
	}

	nc.Subscribe("restaurant.menu", func(msg *nats.Msg) {
		//construct a JSON representation of the menu
		//이걸 왜 수동으로 하는 지는 모르겠음
		menuResponse := `{`
		for item, price := range menu {
			menuResponse += fmt.Sprintf(`"%s": %d,`, item, price)
		}
		// Remove last comma and close JSON
		menuResponse = menuResponse[:len(menuResponse)-1] + `}`
		fmt.Println(menuResponse)
		msg.Respond([]byte(menuResponse))
		fmt.Println("Sent menu to customer.")
	})
	// Publish/Subscribe: Publish menu updates periodically

	go func() {
		for {
			time.Sleep(10 * time.Second) // Publish updates every 10 seconds
			update := generateUpdate()
			nc.Publish("restaurant.updates", []byte(update))
			fmt.Println("Published menu update:", update)
		}
	}()
	// Keep the connection alive
	select {}
}
