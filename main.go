package main

import (
	"fmt"
	"log"
	database "loginportal.com/db"
	"net/http"
	_ "time"
)

type login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

var users = map[string]login{}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		e := http.StatusMethodNotAllowed
		http.Error(w, "Invalid Status Method", e)
		return
	}
	username := r.FormValue("username")
	password := r.FormValue("password")

	if len(username) < 8 || len(password) < 8 {
		e := http.StatusNotAcceptable
		http.Error(w, "Invalid username or password", e)
		return
	}

	if _, ok := users[username]; ok {
		err := http.StatusConflict
		http.Error(w, "User already exists", err)
		return
	}
	hashedPassword, _ := hashPassword(password)

	users[username] = login{
		HashedPassword: hashedPassword,
	}
	database.RegisterDB(username, hashedPassword)
	fmt.Println("User registered!!!")
}
func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		e := http.StatusMethodNotAllowed
		http.Error(w, "Invalid Status Method", e)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	if len(username) < 8 || len(password) < 8 {
		e := http.StatusNotAcceptable
		http.Error(w, "Invalid username or password", e)
		return
	}

	if user, ok := users[username]; !ok || checkHashPassword(user.HashedPassword, password) {
		err := http.StatusUnauthorized
		http.Error(w, "Invalid username or password", err)
		return
	}

	fmt.Fprintln(w, "Login Successful!!!")

}
func Logout(w http.ResponseWriter, r *http.Request)    {}
func Protected(w http.ResponseWriter, r *http.Request) {}
func main() {

	http.HandleFunc("/login", Login)
	http.HandleFunc("/register", Register)
	http.HandleFunc("/Protected", Protected)
	http.HandleFunc("/logout", Logout)
	database.Connect()
	fmt.Println("Starting")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
		log.Panicln(err)

	}
	fmt.Println("Serving on :8080")
}
