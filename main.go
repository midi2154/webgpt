package main

import (
	"fmt"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Method:", r.Method)
	fmt.Println("URL Path:", r.URL.Path)
	fmt.Println("Header:", r.Header.Get("User-Agent"))

	if r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html")

		html := `
		<form action="/submit" method="POST">
			<input name="username" placeholder="Enter your name">
			<input name="email" placeholder="Enter your email address">
			<input type="password" name="password" placeholder="Enter your password">
			<button type="submit">Send</button>
		</form>
		`

		fmt.Fprintln(w, html)
	}
}

func submit(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		fmt.Println("Name:", name)
		fmt.Println("Email:", email)
		fmt.Println("Password:", password)

		fmt.Fprintln(w, "Hello", name)
	}
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/submit", submit)

	fmt.Println("Server is active on :8080")
	http.ListenAndServe(":8080", nil)
}
