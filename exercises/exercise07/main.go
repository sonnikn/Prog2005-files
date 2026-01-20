// Package main provides a user processing application that demonstrates
// configuration management and user operations. The application can run
// with or without detailed logging based on the configuration settings.
// It creates a user, configures the application settings, and processes
// the user with optional diagnostic output.
package main

import (
	"fmt"
	"log"
	"math/rand"
)

// Constants
const (
	AppVersion = "1.0.0"
	MaxRetries = 3
	Timeout    = 30
)

// Structs
type Config struct {
	AppName    string
	Retries    int
	TimeoutSec int
	EnableLogs bool
}

type User struct {
	ID       int
	Username string
	Email    string
}

// Functions
func CreateConfig(appName string, enableLogs bool) Config {
	return Config{
		AppName:    appName,
		Retries:    MaxRetries,
		TimeoutSec: Timeout,
		EnableLogs: enableLogs,
	}
}

func CreateUser(id int, username, email string) User {
	return User{
		ID:       id,
		Username: username,
		Email:    email,
	}
}

func ProcessUser(user User, config Config) {
	if config.EnableLogs {
		log.Printf("Processing user: %s (ID: %d)", user.Username, user.ID)
		log.Printf("Email: %s", user.Email)
		log.Printf("Config - App: %s, Retries: %d, Timeout: %ds",
			config.AppName, config.Retries, config.TimeoutSec)
	} else {
		fmt.Printf("Processing user: %s\n", user.Username)
	}
}

func main() {
	// This needs to be split into debug and main applications
	config := CreateConfig("MyApp", true)
	user := CreateUser(rand.Intn(1000), "gopher", "gopher@example.com")

	fmt.Printf("App Version: %s\n", AppVersion)
	ProcessUser(user, config)
}
