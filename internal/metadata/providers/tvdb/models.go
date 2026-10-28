package tvdb

type LoginRequestResponse struct {
	Status string `json:"status"`
	Data   struct {
		Token string `json:"token"`
	} `json:"data"`
}

type BasicMovieData struct {
	ID           string   `json:"tvdb_id"`
	Name         string   `json:"name"`
	Year         string   `json:"year"`
	FirstAirTime string   `json:"first_air_time"`
	ImageUrl     string   `json:"image_url"`
	Overview     string   `json:"overview"`
	Genres       []string `json:"genres"`
	Country      string   `json:"country"`
	Director     string   `json:"director"`
	Status       string   `json:"status"`
	RemoteIDs    []struct {
		ID         string `json:"id"`
		SourceName string `json:"sourceName"`
	} `json:"remote_ids"`
}

type ExtendedMovieData struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Image      string `json:"image"`
	FirstAired string `json:"first_aired"`
	LastAired  string `json:"last_aired"`
}
