package main 

import (
	"fmt"
	"os"
	"net/http"
	"github.com/gorilla/sessions"
)

var store *sessions.CookieStore

func init() {
    key := []byte(os.Getenv("SESSION_SECRET"))
	if len(key) == 0 {
		panic("SESSION_SECRET environment variable is not set")
	}
    store = sessions.NewCookieStore(key)
    store.Options = &sessions.Options{
        Path:     "/",
        MaxAge:   86400,
        HttpOnly: true,
        SameSite: http.SameSiteStrictMode,
    }
}
func secret(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "forum-session")
	if err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}
	// check if the user is authenticated
	if auth, ok := session.Values["authenticated"].(bool); !ok || !auth {
		http.Error(w, "Not registered", http.StatusForbidden)
		return
	}

	// print secret message
	fmt.Fprintln(w, "The forum is big")
}

// parse form, query DB, then assign
func login(w http.ResponseWriter, r *http.Request) {
	 if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    email    := r.FormValue("email")
    password := r.FormValue("password")

	user, err := repository.GetUserByEmail(email) // DB lookup
    if err != nil || user.Password != password {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

	session, err := store.Get(r, "forum-session")
	if err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	//set user as authenticated
	session.Values["authenticated"] = true
	session.Values["userID"]        = user.ID
	session.Values["username"]      = user.Username

	if err := session.Save(r, w); err != nil {
		http.Error(w, "Could not save session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func logout(w http.ResponseWriter, r *http.Request) {
	session, err := store.Get(r, "forum-session")
	if err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	session.Options.MaxAge = -1  // delete the cookie
	if err := session.Save(r, w); err != nil {
		http.Error(w, "Could not clear session", http.StatusInternalServerError)
		return
	}

	 http.Redirect(w, r, "/login", http.StatusSeeOther)
}