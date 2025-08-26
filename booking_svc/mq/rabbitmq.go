package mq

import (
	"github.com/streadway/amqp"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ() (*RabbitMQ, error) {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &RabbitMQ{conn: conn, channel: ch}, nil
}

func (r *RabbitMQ) Publish(queue string, body interface{}) error {
	q, _ := r.channel.QueueDeclare(queue, false, false, false, false, nil)
	err := r.channel.Publish("", q.Name, false, false,
		amqp.Publishing{ContentType: "application/json", Body: toBytes(body)})
	return err
}

func (r *RabbitMQ) Consume(queue string, handler func([]byte)) {
	q, _ := r.channel.QueueDeclare(queue, false, false, false, false, nil)
	msgs, _ := r.channel.Consume(q.Name, "", true, false, false, false, nil)
	go func() {
		for d := range msgs {
			handler(d.Body)
		}
	}()
}

func (r *RabbitMQ) Close() {
	r.channel.Close()
	r.conn.Close()
}
