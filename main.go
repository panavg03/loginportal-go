package main

import (
	"fmt"
	"log"
	database "loginportal.com/db"
	"net/http"
	"time"
)

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

var users = map[string]Login{}

func main() {
	fmt.Println("Starting")

	http.HandleFunc("/login", login)
	http.HandleFunc("/login", register)
	http.HandleFunc("/login", protected)
	http.HandleFunc("/login", logout)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Error(err)
	}

	func register(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost{
			e:=http.StatusMethodNotAllowed
			http.Error(w,"Invalid Status Method",e)
			return
		}
		username:=r.FormValue("username")
		password:=r.FormValue("password")

		if len(username)<8 || len(password) < 8{
			e=http.StatusNotAcceptable
			http.Error(w,"Invalid username or password",e)
			return
		}

		if _,ok := users[username]; ok{
			err:=http.StatusConflict
			http.Error(w,"User already exists",err)
			return
		}
	}
	func login(w http.ResponseWriter, r *http.Request){}
	func logout(w http.ResponseWriter, r *http.Request){}
	func protected(w http.ResponseWriter, r *http.Request){}

	database.Connect()
}
