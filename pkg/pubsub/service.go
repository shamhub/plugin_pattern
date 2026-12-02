package pubsub

import (
	"fmt"

	eventhub "github.com/Azure/azure-event-hubs-go"
	"github.com/dummy/pkg/config"
)

var (
	registry = make(map[string]PublisherSubscriber)
)

type PublisherSubscriber interface {
	GetBrokerName() string

	/* Publish message to pubsub(kafka or kafka_using_avro_config ) */
	PublishEvent(key string, value interface{}, headers map[string]string) error

	/* Subscribe read messages from the pubsub(kafka or kafka_using_avro_config) */
	Subscribe() (*Message, error)

	/* Subscribe & call commit function */
	SubscribeWithCommit(CommitFunc) (*Message, error)

	/* Bind converts message received from Subscribe() to specified target */
	Bind(message []byte, target interface{}) error

	/* Commit the messages(within partition) until offset value */
	CommitOffset(offsets TopicPartition)

	/* Ping() checks for the health of the pubsub */
	Ping() error

	/* tIsSet() can be used to check if PubSub is initialized with a valid connection*/
	IsSet() bool

	/* StopConsume can be used to stop a consumer from consuming messages */
	StopConsume()
}

type Message struct {
	SchemaID   string
	SchemaName string
	Topic      string
	Partition  int
	Offset     int64
	Key        string
	Value      string
	Headers    map[string]string
	Event      *eventhub.Event
}

type TopicPartition struct {
	Topic     string
	Partition int
	Offset    int64
	Metadata  *string
	Error     error
}

type CommitFunc func(message *Message) (bool, bool)

func Register(kind string, c PublisherSubscriber) {
	if _, ok := registry[kind]; ok {
		err := fmt.Sprintf("Implementation: %s has already been added to the registry", kind)
		panic(err)
	}
	registry[kind] = c
}

func GetPubSubInterface(envConfig config.Config) (PublisherSubscriber, error) {
	consumerTypeEnv := envConfig.Get("CONSUMER_TYPE")
	if consumerTypeEnv == "" {
		panic("set CONSUMER_TYPE")
	}

	if _, ok := registry[consumerTypeEnv]; ok {
		return registry[consumerTypeEnv], nil
	}
	return nil, fmt.Errorf("%s is not a registered pubsub type", consumerTypeEnv)
}
