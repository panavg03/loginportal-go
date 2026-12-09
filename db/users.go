package db

import (
	"fmt"
	"log"
)

func RegisterDB(username string, hashpwd string) int {

	sqlQ := `INSERT INTO users(username,password) VALUES ($1,$2)`
	_, err := DB.Exec(sqlQ, username, hashpwd)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println("Added successfully!!!")

	return 0
}
