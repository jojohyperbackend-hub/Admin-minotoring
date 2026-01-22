package handlers

import (
	"admin-monitoring-db/models"
	"log"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.ServeFile(w, r, "views/login.html")
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	// Cek login
	ok, err := models.AuthenticateUser(username, password)
	if err != nil {
		log.Println("Auth error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if !ok {
		// user tidak ada → buat baru
		err := models.CreateUser(username, password)
		if err != nil {
			log.Println("Create user error:", err)
			http.Error(w, "Gagal membuat user", http.StatusInternalServerError)
			return
		}
	}

	// Set cookie sederhana
	http.SetCookie(w, &http.Cookie{
		Name:   "logged_in",
		Value:  "true",
		Path:   "/",
		MaxAge: 3600, // 1 jam
	})

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
