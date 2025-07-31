package handlers

import (
	"html/template"
	"log"
	"net/http"
)

type ErrorData struct {
	StatusCode int
	Message    string
}

// renderError génère et affiche une page d'erreur
func RenderError(w http.ResponseWriter, statusCode int, message string) {
	// Définir le code de statut HTTP de la réponse
	w.WriteHeader(statusCode)

	// Préparer les données pour le template d'erreur
	errorData := ErrorData{
		StatusCode: statusCode,
		Message:    message,
	}

	// Exécuter le template d'erreur avec les données
	if err := template.Must(template.ParseFiles("templates/error.html")).Execute(w, errorData); err != nil {
		// Fallback en cas d'erreur lors du rendu du template
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		log.Printf("Error fetching locations: %v", err)
	}
}
