package main

import (
	"fmt"
	// "net/http"
	// "time"

	database "loginportal.com/db"
)

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

func main() {
	fmt.Println("Starting")

	database.Connect()
}
