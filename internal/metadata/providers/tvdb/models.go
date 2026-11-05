package tvdb

type LoginRequestResponse struct {
	Status string `json:"status"`
	Data   struct {
		Token string `json:"token"`
	} `json:"data"`
}

type BasicMovieData struct {
	ID       string   `json:"tvdb_id"`
	Name     string   `json:"name"`
	Year     string   `json:"year"`
	Overview string   `json:"overview"`
	Genres   []string `json:"genres"`
	Country  string   `json:"country"`
	Director string   `json:"director"`
}

type ExtendedMovieData struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Year             string `json:"year"`
	Image            string `json:"image"`
	Runtime          int    `json:"runtime"`
	OriginalCountry  string `json:"originalCountry"`
	OriginalLanguage string `json:"originalLanguage"`

	FirstRelease struct {
		Country string `json:"country"`
		Date    string `json:"date"`
		Detail  string `json:"detail"`
	} `json:"first_release"`

	Status struct {
		Name string `json:"name"`
	} `json:"status"`

	Trailers []struct {
		Name    string `json:"name"`
		URL     string `json:"url"`
		Runtime int    `json:"runtime"`
	} `json:"trailers"`

	Genres []struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"genres"`

	Artwork []struct {
		ID     int    `json:"id"`
		Image  string `json:"image"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"artworks"`

	RemoteIDs []struct {
		ID     string `json:"id"`
		Source string `json:"sourceName"`
	} `json:"remote_ids"`

	People []struct {
		CharacterName  string `json:"name"`
		CharacterImage string `json:"image"`
		PersonID       int    `json:"peopleId"`
		PersonName     string `json:"personName"`
		PersonType     string `json:"peopleType"`
		PersonImage    string `json:"personImgURL"`
		IsFeatured     bool   `json:"isFeatured"`
		Sort           int    `json:"sort"`
	} `json:"characters"`

	Tags []struct {
		Type     string `json:"tagName"`
		Name     string `json:"name"`
		HelpText string `json:"HelpText"`
	} `json:"tagOptions"`

	ContentRatings []struct {
		Value       string `json:"name"`
		LongValue   string `json:"fullname"`
		Country     string `json:"country"`
		Description string `json:"description"`
	} `json:"contentRatings"`

	Inspirations []struct {
		Type string `json:"type_name"`
		URL  string `json:"url"`
	} `json:"inspirations"`
}
