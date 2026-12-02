package avro

import (
	"fmt"

	"github.com/IBM/sarama"
	"github.com/dummy/internal/pubsub/kafka"
	"github.com/dummy/pkg/pubsub"
	hambaavro "github.com/hamba/avro"
)

/* Avro struct implements PublisherSubscriber interface */
type Avro struct {
	Config   AvroConfig
	Producer sarama.SyncProducer
	Consumer *kafka.Consumer
}

type AvroConfig struct {
	Name                 string
	URL                  string
	Version              string
	Subject              string
	SchemaUser           string
	SchemaPassword       string
	schemaVersion        string
	subject              string
	schemaRegistryClient SchemaRegistryClientInterface
	schema               hambaavro.Schema
	schemaID             int
	kafkaConfig          kafka.KafkaConfig
}

func NewConsumer() *Avro {

	return &Avro{
		Config: AvroConfig{
			Name: "avrobroker",
			kafkaConfig: kafka.KafkaConfig{
				Name: "kafkabroker",
			},
		},
	}
}

func (avro *Avro) GetBrokerName() string {
	return avro.Config.Name
}

/*
Publish message to pubsub(kafka or kafka_using_avro_config )
*/
func (avro *Avro) PublishEvent(key string, value interface{}, headers map[string]string) error {
	return nil
}

/*
Subscribe read messages from the pubsub(kafka or kafka_using_avro_config)
*/
func (avro *Avro) Subscribe() (*pubsub.Message, error) {
	return nil, nil
}

/*
Subscribe & call commit function
*/
func (avro *Avro) SubscribeWithCommit(pubsub.CommitFunc) (*pubsub.Message, error) {
	return nil, nil
}

/*
Bind converts message received from Subscribe() to specified target
*/
func (avro *Avro) Bind(message []byte, target interface{}) error {
	return nil
}

/*
Commit the messages(within partition) until offset value
*/
func (avro *Avro) CommitOffset(offsets pubsub.TopicPartition) {

}

/*
Ping() checks for the health of the pubsub
*/
func (avro *Avro) Ping() error {
	return nil
}

/*
tIsSet() can be used to check if PubSub is initialized with a valid connection
*/
func (avro *Avro) IsSet() bool {
	return false
}

/*
StopConsume can be used to stop a consumer from consuming messages
*/
func (avro *Avro) StopConsume() {

}

func init() {
	fmt.Println("Registering avro")
	pubsub.Register("avro", NewConsumer())
}
