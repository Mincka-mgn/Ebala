package main

// SnowAssemblyDraft holds unfinished input independently of saved calculations.
type SnowAssemblyDraft struct {
	Constructed bool                  `json:"constructed,omitempty"`
	Spans       []snowAssemblyRawSpan `json:"spans"`
	Joins       []snowAssemblyRawJoin `json:"joins,omitempty"`
	Pair        int                   `json:"visible_pair,omitempty"`
	BlockID     int                   `json:"block_id,omitempty"`
	Region      int                   `json:"region_selection"`
	Terrain     int                   `json:"terrain_selection"`
	Units       int                   `json:"units_selection"`
	Ground      string                `json:"ground"`
	Gamma       string                `json:"gamma"`
	January     string                `json:"january"`
	WinterWind  string                `json:"winter_wind"`
	Obstructed  bool                  `json:"obstructed,omitempty"`
}

type snowAssemblyRawSpan struct {
	Shape, Mode                          int
	Height, Span, Width, Slope, A, H1, F string
	Warm, Ridge                          bool
	TransportMode                        int
	Transport                            [6]string
	TransportProfile                     string
	Parapet                              bool
	Base                                 SnowAssemblySpan
}

type snowAssemblyRawJoin struct {
	Gap    string
	Canopy bool
}

func (d *SnowAssemblyDraft) valid() bool {
	return d != nil && len(d.Spans) > 0 && len(d.Joins) == len(d.Spans)-1
}
