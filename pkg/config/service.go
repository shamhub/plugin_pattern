package config

// Config provides API to read values of environment variables
type Config interface {
	Get(string) string
	GetOrDefault(string, string) string
	Getenv() string
}
