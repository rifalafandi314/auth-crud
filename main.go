package main

import (
	"auth-crud/engine"
	"os"
)


func main(){

	r := engine.SetEngine()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port="8080"
	}
	r.Run("0.0.0.0:" + port)
}
