package main

import (
	"go.nanomsg.org/mangos/v3/protocol/rep"
	_ "go.nanomsg.org/mangos/v3/transport/tcp"
	"log"
)

//will make the TCP transport available,
//so you just need to set the socket to listen to a TCP port,
//and it will work. Importing other transports requires you
//just to use a URL with the proper format,
//and the library will know how to manage the messages.

func main() {
	url := "tcp://127.0.0.1:40899"
	sock, err := rep.NewSocket()
	if err != nil {
		log.Fatal("can't get new rep socket: %s", err.Error())
	}
	if err = sock.Listen(url); err != nil {
		log.Fatal("can't listen on rep socket: %s", err.Error())
	}

	for {
		msg, err := sock.Recv()
		if err != nil {
			log.Fatal("can't recv on rep socket: %s", err.Error())
		}
		log.Printf(string(msg))
		sock.Send([]byte("Received: " + string(msg)))
	}

}
