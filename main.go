package main

import (
	"log"
	"net/http"
	"text/template"
)

type User struct {
	Email    string
	Password string
}

var tmpl = `
<!DOCTYPE html>
<html>
<head>
    <title>Register Account</title>
</head>
<body>
    <h2>Register</h2>
    <form method="POST" action="/register">
        Email: <input type="email" name="email" required><br>
        Password: <input type="password" name="password" required><br>
        <input type="submit" value="Register">
    </form>
</body>
</html>
`

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		user := User{
			Email:    r.FormValue("email"),
			Password: r.FormValue("password"),
		}
		// Here, you would interact with Facebook API and handle user registration
		log.Printf("New registration: %+v\n", user)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	t, _ := template.New("register").Parse(tmpl)
	t.Execute(w, nil)
}

func main() {
	http.HandleFunc("/register", registerHandler)
	log.Println("Listening on :8080...")
	http.ListenAndServe(":8080", nil)
}
