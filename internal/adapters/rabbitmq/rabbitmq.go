package rabbitmq

import (
	"encoding/json"
	"github.com/rabbitmq/amqp091-go"
	"github.com/wb-go/wbf/rabbitmq"
	"github.com/wb-go/wbf/zlog"
	"log"
	"notification-service/internal/cfg"
	"notification-service/internal/domain"
	"time"
)

type RabbitMQ struct {
	conn         *rabbitmq.Connection
	channel      *rabbitmq.Channel
	queue        *rabbitmq.Queue
	exchangeName string
	routingKey   string
}

func NewRabbitMQ(cfg *cfg.Config) (*RabbitMQ, error) {
	conn, err := rabbitmq.Connect(cfg.RabbitMQURL, 5, 60*time.Second)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	exchange, err := createExchange(ch)
	if err != nil {
		return nil, err
	}
	queue := createQueue(ch, err)
	if err != nil {
		return nil, err
	}

	// Link queue with exchange
	key, err := bindQueue(err, ch, queue, exchange)
	if err != nil {
		return nil, err
	}

	return &RabbitMQ{
		conn:         conn,
		channel:      ch,
		queue:        &queue,
		exchangeName: exchange.Name(),
		routingKey:   key,
	}, nil
}

func bindQueue(err error, ch *amqp091.Channel, queue rabbitmq.Queue, exchange *rabbitmq.Exchange) (string, error) {
	key := "delayed_routing_key"
	err = ch.QueueBind(
		queue.Name,
		key,             // routing key
		exchange.Name(), // exchange name
		false,
		nil,
	)
	return key, err
}

func createQueue(ch *amqp091.Channel, err error) rabbitmq.Queue {
	manager := rabbitmq.NewQueueManager(ch)
	config := rabbitmq.QueueConfig{
		Durable:    true,
		AutoDelete: false,
		Exclusive:  false,
		NoWait:     false,
		Args:       nil,
	}
	queue, err := manager.DeclareQueue("notifications_queue", config)
	return queue
}

func createExchange(ch *rabbitmq.Channel) (*rabbitmq.Exchange, error) {
	args := amqp091.Table{
		"x-delayed-type": "direct",
	}
	notificationExchange := "delayed_exchange"
	exchange := rabbitmq.NewExchange(notificationExchange, "x-delayed-message")
	exchange.Durable = true
	exchange.Args = args

	err := exchange.BindToChannel(ch)
	if err != nil {
		return nil, err
	}
	return exchange, nil
}

func (r *RabbitMQ) PublishNotification(notification *domain.Notification) error {
	body, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	sendTime := notification.SendTime.UnixMilli()
	now := time.Now().UnixMilli()
	delay := sendTime - now
	if delay < 0 {
		delay = 0
	}

	publisher := rabbitmq.NewPublisher(r.channel, r.exchangeName)
	options := rabbitmq.PublishingOptions{
		Expiration: -1,
		Headers: amqp091.Table{
			"x-delay": delay,
		},
	}
	err = publisher.Publish(body, r.routingKey, "application/json", options)
	if err != nil {
		return err
	}

	log.Printf("Notification %s published to queue", notification.ID)
	return nil
}

func (r *RabbitMQ) ConsumeNotifications() (<-chan []byte, error) {
	ch := make(chan []byte)
	config := rabbitmq.NewConsumerConfig(r.queue.Name)
	config.AutoAck = true
	consumer := rabbitmq.NewConsumer(r.channel, config)
	go func() {
		err := consumer.Consume(ch)
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
		}
	}()

	return ch, nil
}

func (r *RabbitMQ) Close() {
	if r.channel != nil {
		err := r.channel.Close()
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
			return
		}
	}
	if r.conn != nil {
		err := r.conn.Close()
		if err != nil {
			zlog.Logger.Error().Msg(err.Error())
			return
		}
	}
}
