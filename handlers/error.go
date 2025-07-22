package handlers

import (
	"html/template"
	"net/http"
)

type ErrorData struct {
	StatusCode int
	Message    string
}

// renderError génère et affiche une page d'erreur personnalisée avec ASCII art
func RenderError(w http.ResponseWriter, statusCode int, message string) {
	// Définir le code de statut HTTP de la réponse
	w.WriteHeader(statusCode)

	// Générer l'ASCII art du titre d'erreur avec le style standard

	// Préparer les données pour le template d'erreur
	errorData := ErrorData{
		StatusCode: statusCode,
		Message:    message,
	}

	// Exécuter le template d'erreur avec les données
	if err := template.Must(template.ParseFiles("templates/error.html")).Execute(w, errorData); err != nil {
		// Fallback en cas d'erreur lors du rendu du template
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
