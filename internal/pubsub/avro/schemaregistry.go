package avro

type SchemaRegistryClientInterface interface {
	GetSchemaByVersion(subject, version string) (int, string, error)
	GetSchema(id int) (string, error)
}
