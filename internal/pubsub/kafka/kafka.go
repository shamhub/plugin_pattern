package kafka

import (
	"fmt"

	"github.com/IBM/sarama"
	"github.com/dummy/pkg/pubsub"
)

/* Kafka struct implements pubsub.PublisherSubscriber interface */
type Kafka struct {
	Config   *KafkaConfig
	Producer sarama.SyncProducer
	Consumer *Consumer
}

/* Wrapper of sarama consumergroup */
type Consumer struct {
}

func NewConsumer() *Kafka {

	return &Kafka{
		Config: &KafkaConfig{
			Name: "kafkabroker",
		},
	}

}

func (k *Kafka) GetBrokerName() string {
	return k.Config.Name
}

/*
Publish message to pubsub(kafka or kafka_using_avro_config )
*/
func (kafka *Kafka) PublishEvent(key string, value interface{}, headers map[string]string) error {
	return nil
}

/*
Subscribe read messages from the pubsub(kafka or kafka_using_avro_config)
*/
func (kafka *Kafka) Subscribe() (*pubsub.Message, error) {
	return nil, nil
}

/*
Subscribe & call commit function
*/
func (kafka *Kafka) SubscribeWithCommit(pubsub.CommitFunc) (*pubsub.Message, error) {
	return nil, nil
}

/*
Bind converts message received from Subscribe() to specified target
*/
func (kafka *Kafka) Bind(message []byte, target interface{}) error {
	return nil
}

/*
Commit the messages(within partition) until offset value
*/
func (kafka *Kafka) CommitOffset(offsets pubsub.TopicPartition) {

}

/*
Ping() checks for the health of the pubsub
*/
func (kafka *Kafka) Ping() error {
	return nil
}

/*
tIsSet() can be used to check if PubSub is initialized with a valid connection
*/
func (kafka *Kafka) IsSet() bool {
	return false
}

/*
StopConsume can be used to stop a consumer from consuming messages
*/
func (kafka *Kafka) StopConsume() {

}

func init() {
	fmt.Println("Registering kafka")
	pubsub.Register("kafka", NewConsumer())
}
