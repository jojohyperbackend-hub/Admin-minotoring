package handlers

import (
	"admin-monitoring-db/models"
	"html/template"
	"log"
	"net/http"
)

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	// cek cookie login
	cookie, err := r.Cookie("logged_in")
	if err != nil || cookie.Value != "true" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	metrics, err := models.GetDatabaseMetrics()
	if err != nil {
		log.Println("Error get metrics:", err)
		http.Error(w, "Gagal ambil data", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("views/dashboard.html")
	if err != nil {
		log.Println("Error parse template:", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, metrics)
}
