package kafka

import (
	"github.com/IBM/sarama"
	"github.com/dummy/pkg/pubsub"
)

type KafkaConfig struct {
	Name              string
	Brokers           string
	MaxRetry          int
	RetryFrequency    int
	Topics            []string
	GroupID           string
	Config            *sarama.Config
	ConnRetryDuration int
	Offsets           []pubsub.TopicPartition
	//SASL            SASLConfig
}
