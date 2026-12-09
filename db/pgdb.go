package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "0302"
	db       = "login_portal"
)

var DB *sql.DB

func Connect() int {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s database=%s sslmode=disable", host, port, user, password, db)

	db, err := sql.Open("postgres", psqlInfo)

	DB = db
	if err != nil {
		panic(err)
	}

	err2 := db.Ping()
	if err2 != nil {
		log.Fatal(err2)
	}

	fmt.Println("Database connected!")

	return 0

}
func Close() {
	DB.Close()
}
