package kafka

import ( 
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
	"github.com/Rtran04/metropulse/internal/wmata"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokers []string, topic string) *Producer {
	return  &Producer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *Producer) PublishPredictions(ctx context.Context, predictions *wmata.PredictionsResponse) error {
	data, err := json.Marshal(predictions)
	if err != nil {
		return fmt.Errorf("failed to marshal: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key: []byte(predictions.FetchedAt.Format("2006-01-02T15:05")),
		Value: data,
	})

	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}