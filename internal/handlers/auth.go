package handlers

import (
	"net/http"
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.Render(w, r, "register", PageData{Title: "Register"})
		return
	}
	// TODO: Handle POST registration
	w.Write([]byte("Register POST Stub"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.Render(w, r, "login", PageData{Title: "Login"})
		return
	}
	// TODO: Handle POST login
	w.Write([]byte("Login POST Stub"))
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.SetSessionCookie(w, nil)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
