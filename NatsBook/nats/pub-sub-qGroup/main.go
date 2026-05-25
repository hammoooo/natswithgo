package main

import (
	"errors"
	"fmt"
	"github.com/nats-io/nats.go"
	"log"
	"os"
	"time"
)

//async sub

//	func main() {
//		nc, err := nats.Connect(nats.DefaultURL)
//		if err != nil {
//			log.Fatal(err)
//		}
//
//		//async sub
//
//		nc.Subscribe("test1", func(msg *nats.Msg) {
//			fmt.Printf("Received a message: %s\n", string(msg.Data))
//		})
//
//		for {
//			time.Sleep(time.Second)
//		}
//
// }

//sync sub

//func main() {
//
//	nc, err := nats.Connect(nats.DefaultURL)
//	if err != nil {
//		log.Fatal(err)
//	}
//	for {
//		sub, err := nc.SubscribeSync("test1")
//		if err != nil {
//			log.Println(err)
//		}
//		m, err := sub.NextMsg(time.Second)
//		if err != nil {
//			if !errors.Is(err, nats.ErrTimeout) {
//				log.Println(err)
//			}
//			continue
//		}
//		fmt.Printf("Received a message: %s\n", string(m.Data))
//	}
//}

//patched sync sub

//func main() {
//
//	nc, err := nats.Connect(nats.DefaultURL)
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// 새로운 sub 계속 생성할 수 도 있기 때문에 loop에서 빼기
//	sub, err := nc.SubscribeSync("test1")
//	if err != nil {
//		log.Println(err)
//	}
//
//	for {
//
//		m, err := sub.NextMsg(time.Second) // 1s 만 기다림
//		if err != nil {
//			if errors.Is(err, nats.ErrTimeout) {
//				log.Println(err)
//			} else {
//				log.Fatal(err)
//			}
//			continue
//		}
//		fmt.Printf("Received a message: %s\n", string(m.Data))
//	}
//}

func main() {

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}

	// 새로운 sub 계속 생성할 수 도 있기 때문에 loop에서 빼기
	sub, err := nc.QueueSubscribeSync("test1", os.Getenv("QUEUE_GROUP"))
	if err != nil {
		log.Println(err)
	}

	for {

		m, err := sub.NextMsg(time.Second) // 1s 만 기다림
		if err != nil {
			if errors.Is(err, nats.ErrTimeout) {
				log.Println(err)
			} else {
				log.Fatal(err)
			}
			continue
		}
		fmt.Printf("Received a message: %s\n", string(m.Data))
	}
}
