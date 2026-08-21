package domain

type PassWindowProgress struct {
	PassWindowID    string `json:"pass_window_id"`
	OrbitalStations int    `json:"orbital_stations"`
	Required        int    `json:"required"`
	Completed       int    `json:"completed"`
	Accepted        int    `json:"accepted"`
	InProgress      int    `json:"in_progress"`
	Verified        int    `json:"verified"`
	Rejected        int    `json:"rejected"`
	Archived        int    `json:"archived"`
}

func (p PassWindowProgress) Complete() bool {
	return p.Required > 0 && p.Completed >= p.Required && p.Rejected == 0
}

func (p PassWindowProgress) Remaining() int {
	if p.Required <= p.Completed {
		return 0
	}
	return p.Required - p.Completed
}
