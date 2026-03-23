package queue

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	Writer *kafka.Writer
}

func NewKafkaProducer(broker, topic string) *KafkaProducer {
	return &KafkaProducer{
		Writer: &kafka.Writer{
			Addr:                   kafka.TCP(broker),
			Topic:                  topic,
			Balancer:               &kafka.LeastBytes{},
			AllowAutoTopicCreation: true,
		},
	}
}

func (k *KafkaProducer) Publish(message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("kafka marshal error: %v", err)
		return err
	}

	err = k.Writer.WriteMessages(context.Background(),
		kafka.Message{
			Value: data,
		},
	)
	if err != nil {
		log.Printf("kafka publish error: %v", err)
		return err
	}

	return nil
}

func (k *KafkaProducer) Close() {
	if err := k.Writer.Close(); err != nil {
		log.Printf("kafka close error: %v", err)
	}
}
