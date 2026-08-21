package httpapi

import (
	"net/http"

	"orbital-lidar-control/internal/repository"
)

func (a *API) openConjunctionIncident(w http.ResponseWriter, r *http.Request) {
	var in repository.ConjunctionIncidentInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.OpenConjunctionIncident(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) closeConjunctionIncident(w http.ResponseWriter, r *http.Request) {
	if err := a.service.CloseConjunctionIncident(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) startConjunctionIncident(w http.ResponseWriter, r *http.Request) {
	if err := a.service.MarkConjunctionIncidentInProgress(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}
