package db

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "0302"
	db       = "login_portal"
)

func Connect() int {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s db=%s sslmode=disable", host, port, user, password, db)

	db, err := sql.Open("postgres", psqlInfo)

	if err != nil {
		panic(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Database connected!")

	return 0

}
