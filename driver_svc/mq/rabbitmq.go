package mq

import (
	"fmt"
	"log"

	"github.com/streadway/amqp"
)

func ConsumeBookingCreated() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %s", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %s", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"booking.created", // queue name
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %s", err)
	}

	msgs, err := ch.Consume(
		q.Name,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register consumer: %s", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			fmt.Printf("📩 Received booking.created event: %s\n", d.Body)
		}
	}()

	fmt.Println(" [*] Waiting for booking.created messages...")
	<-forever
}
