package httpapi

import (
	"net/http"

	"orbital-lidar-control/internal/domain"
)

func (a *API) listStationOperators(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListStationOperators(r.Context(), domain.StationOperatorRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameStationOperatorRequest struct {
	Name string `json:"name"`
}

func (a *API) renameStationOperator(w http.ResponseWriter, r *http.Request) {
	var in renameStationOperatorRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameStationOperator(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
