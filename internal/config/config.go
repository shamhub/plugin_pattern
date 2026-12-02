package config

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/matryer/resync"
)

// nolint:gocheckingnoglobals
// Introducing a package level variable to load the config
// only once before starting the program because ReadConfig()
// should run only once
var Once resync.Once

// readConfig()
// 1) Loads the environment variable from .env file
// 2) Loads the environment from environment specific file(ex: .dev.env)
// Note: CNTINEL_ENV(in CD phase  stage) needs to be set to load variable for that environment
func readConfig(confLocation string) (overridefile, defaultFile string) {
	Once.Do(func() {
		defaultFile = confLocation + "/.env"

		env := os.Getenv("CNTINEL_ENV")
		if env == "" {
			errorMsg := "CNTINEL_ENV env variable is not set \n"
			panic(errorMsg)
		}

		overridefile = confLocation + "/." + env + ".env"

		err := godotenv.Load(defaultFile)
		if err != nil {
			defaultFile = ""
			panic(err)
		}

		err = godotenv.Overload(overridefile)
		if err != nil {
			overridefile = ""
			panic(err)
		}
	})
	return
}
