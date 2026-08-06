package handlers

import (
	"net/http"

	"github.com/PlinyTheYounger0/pliny_personal_portfolio/static/templates"
)

func (cfg *ApiConfig) IndexPartial(w http.ResponseWriter, r *http.Request) {

	cfg.Logger.InfoContext(r.Context(), "Served partial: "+r.URL.Path)
	component := templates.IndexContent()

	err := component.Render(r.Context(), w)
	if err != nil {
		cfg.respondWithError(w, http.StatusInternalServerError, "Failed to Load Index.", err)
	}
}


func (cfg *ApiConfig) AboutPartial(w http.ResponseWriter, r *http.Request) {

	cfg.Logger.InfoContext(r.Context(), "Served partial: "+r.URL.Path)
	component := templates.AboutContent()

	err := component.Render(r.Context(), w)
	if err != nil {
		cfg.respondWithError(w, http.StatusInternalServerError, "Failed to Load Index.", err)
	}
}
