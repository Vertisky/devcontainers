package main

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

func main() {
	// Initialize Viper
	viper.SetConfigName("containers") // name of the file without extension
	viper.SetConfigType("yaml")       // type of the config file
	viper.AddConfigPath(".")          // path to look for the config file in

	// Read the config file
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	// Unmarshal into Config struct
	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		log.Fatalf("Error unmarshaling config: %v", err)
	}

	// Print loaded config
	fmt.Printf("Loaded Config: %+v\n", config)
}
