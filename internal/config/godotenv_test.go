//go:build unit
// +build unit

package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvokeEnvProviderTwice(t *testing.T) {
	// 1. Invoke first time
	configFolder := "../../configs"
	envConfig := NewGoDotEnvProvider(configFolder)
	os.Setenv("TEST_KEY", "")
	assert.NotNil(t, envConfig)
	assert.NotEqual(t, "", envConfig.defaultFile)
	assert.NotEqual(t, "", envConfig.overrideFile)

	assert.Equal(t, ".", envConfig.Get("LOG_PATH"))
	assert.Equal(t, "mongotestdb", envConfig.GetOrDefault("TEST_KEY", "mongotestdb"))

	// 2. Invoke second time
	envConfig = NewGoDotEnvProvider(configFolder)

	assert.Nil(t, envConfig)
}
