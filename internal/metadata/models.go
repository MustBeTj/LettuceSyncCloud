package metadata

type MediaType string

const (
	MediaTypeMovie  MediaType = "movie"
	MediaTypeSeries MediaType = "series"
)

type RelationType string

const (
	RelationTypeGenre  RelationType = "genre"
	RelationTypePerson RelationType = "person"
	RelationTypeRating RelationType = "rating"
	RelationTypeTag    RelationType = "tag"
)

// ---------------------------------------------------------------------------------------------------------------------

type Image struct {
	ID   int64  `json:"id"`
	Path string `json:"path"`
}

// ---------------------------------------------------------------------------------------------------------------------

type Media struct {
	ID       int64     `json:"id"`
	TVDBID   int64     `json:"tvdbId"`
	IMDBID   string    `json:"imdbId"`
	Type     MediaType `json:"type"`
	Name     string    `json:"name"`
	Year     string    `json:"year"`
	SeriesID *int64    `json:"seriesId,omitempty"`
	Season   *int      `json:"season,omitempty"`
	Episode  *int      `json:"episode,omitempty"`
	Metadata MediaMD   `json:"metadata"`
}

// ---------------------------------------------------------------------------------------------------------------------

type MediaMDFirstRelease struct {
	Country string `json:"country"`
	Date    string `json:"date"`
	Details string `json:"details"`
}

type MediaMDTrailer struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Runtime int    `json:"runtime"`
}

type MediaMDPerson struct {
	ID             int64  `json:"id"`
	TVDBID         int64  `json:"tvdbid"`
	IMDBID         string `json:"imdbid"`
	PersonName     string `json:"personName"`
	PersonImage    *Image `json:"personImage"`
	PersonRole     string `json:"personRole"`
	CharacterName  string `json:"characterName,omitempty"`
	CharacterImage *Image `json:"characterImage,omitempty"`
}

type MediaMDGenre struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type MediaMDTag struct {
	ID     int64  `json:"id"`
	TVDBID int64  `json:"tvdbid"`
	Type   string `json:"type"`
	Value  string `json:"value"`
	Label  string `json:"label"`
}

type MediaMDRating struct {
	ID          int64  `json:"id"`
	TVDBID      int64  `json:"tvdbid"`
	Value       string `json:"value"`
	Label       string `json:"label"`
	Country     string `json:"country"`
	Description string `json:"description"`
}

type MediaMD struct {
	Image            *Image               `json:"image"`
	Runtime          int                  `json:"runtime"`
	OriginalCountry  string               `json:"originalCountry"`
	OriginalLanguage string               `json:"originalLanguage"`
	Status           string               `json:"status"`
	FirstRelease     *MediaMDFirstRelease `json:"firstRelease"`
	Trailers         []MediaMDTrailer     `json:"trailers"`
	People           []MediaMDPerson      `json:"people"`
	Genres           []MediaMDGenre       `json:"genres"`
	Tags             []MediaMDTag         `json:"tags"`
	Ratings          []MediaMDRating      `json:"ratings"`
}
