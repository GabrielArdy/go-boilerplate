package config

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/spf13/viper"
)

var Conf Config
var Cli Client

func init() {
	loadConfigFile()
}

func loadConfigFile() {
	// Define flag for profile.active
	profileActive := flag.String("profile.active", "", "Active profile (local, development, production)")
	flag.Parse()

	// Get environment from flag or environment variable
	env := *profileActive
	if env == "" {
		env = os.Getenv("PROFILE_ACTIVE")
	}

	// Default to local if not set
	if env == "" {
		log.Fatalf("No profile.active value set. Please set it via --profile.active flag or PROFILE_ACTIVE environment variable.")
		os.Exit(-1)
	}

	// Validate environment
	validEnvs := map[string]bool{
		"local":       true,
		"development": true,
		"production":  true,
	}

	if !validEnvs[env] {
		log.Fatalf("Invalid profile.active value: %s. Valid values are: local, development, production", env)
	}

	// Configure viper
	v := viper.New()
	v.SetConfigName(fmt.Sprintf("config-%s", env))
	v.SetConfigType("yml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("..")

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	// Unmarshal config into Conf struct
	if err := v.Unmarshal(&Conf); err != nil {
		log.Fatalf("Error unmarshaling config: %v", err)
	}

	log.Printf("Configuration loaded successfully from: %s", v.ConfigFileUsed())
}
