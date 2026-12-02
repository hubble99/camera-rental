package main

import (
    "fmt"
    "log"

    "camera-rental/internal/config"
)


func main() {
	config.LoadEnv()
	jwtSecret, err := config.LoadJWTSecret()
	if err != nil {
		log.Fatalf("load jwt secret: %v", err)
	}

	db := config.InitDB()
	defer db.Close()
	fmt.Println(jwtSecret)
}