package config

import (
	"fmt"
	"log"
	"os"
)

type GoDotEnvProvider struct {
	defaultFile  string
	overrideFile string
}

// NewGoDotEnvProvider()
// Loads the configuration from configs/ folder
func NewGoDotEnvProvider(configFolder string) *GoDotEnvProvider {
	overridefile, defaultFile := readConfig(configFolder)
	msg := fmt.Sprintf("overridefile: %s, defaultfile: %s \n", overridefile, defaultFile)
	log.Println(msg)

	if defaultFile == "" || overridefile == "" {
		return nil
	}

	return &GoDotEnvProvider{
		defaultFile:  defaultFile,
		overrideFile: overridefile,
	}
}

// Get() reads the value of environment variable(key)
func (*GoDotEnvProvider) Get(key string) string {
	return os.Getenv(key)
}

// Getenv() reads the value of CNTINEL_ENV variable
func (envProvider *GoDotEnvProvider) Getenv() string {
	return envProvider.Get("CNTINEL_ENV")
}

// GetOrDefault() reads the value of environment variable(key)
// if value is nil then returns defaultValue
func (*GoDotEnvProvider) GetOrDefault(key, defaulValue string) string {
	val := os.Getenv(key)
	if val != "" {
		return val
	}
	return defaulValue
}
