package httpapi

import (
	"net/http"
	"strconv"

	"orbital-lidar-control/internal/domain"
)

type station_operatorRequest struct {
	Name string                     `json:"name"`
	Role domain.StationOperatorRole `json:"role"`
}

func (a *API) createStationOperator(w http.ResponseWriter, r *http.Request) {
	var in station_operatorRequest
	if !decode(w, r, &in) {
		return
	}
	station_operator, err := a.service.RegisterStationOperator(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, station_operator)
}

func (a *API) pass_windowProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.PassWindowProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) orbital_windowVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startOrbitalWindow(w http.ResponseWriter, r *http.Request) {
	a.changeOrbitalWindow(w, r, "start")
}
func (a *API) completeOrbitalWindow(w http.ResponseWriter, r *http.Request) {
	a.changeOrbitalWindow(w, r, "complete")
}
func (a *API) cancelOrbitalWindow(w http.ResponseWriter, r *http.Request) {
	a.changeOrbitalWindow(w, r, "cancel")
}

func (a *API) changeOrbitalWindow(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.orbital_windowVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartOrbitalWindow(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteOrbitalWindow(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelOrbitalWindow(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
