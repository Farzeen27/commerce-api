package common

import (
	"encoding/json"
	"log"
	"os"
)

type Configuration struct {
	ConnectionString  string
	RestApiServerPort string
}

var Config Configuration

func LoadConfig() Configuration {

	file, err := os.Open("config/config.json")

	if err != nil {
		log.Fatalln("Cannot open config file", err)
	}

	decoder := json.NewDecoder(file)

	Config = Configuration{}

	err = decoder.Decode(&Config)

	if err != nil {
		log.Fatalln("Cannot get configuration from file", err)
	}

	file.Close()
	return Config
}
