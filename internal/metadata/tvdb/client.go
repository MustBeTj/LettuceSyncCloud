package tvdb

import (
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
)

type Client struct {
	url string
}

func NewClient() *Client {
	return &Client{
		url: "https://api4.thetvdb.com/v4",
	}
}

// ---------------------------------------------------------------------------------------------------------------------

func (c *Client) GetAccessToken() (*string, error) {
	// todo: get access token
	// hit the database first, then the /login endpoint
	return nil, nil
}

// ---------------------------------------------------------------------------------------------------------------------

type SearchMovieQuery struct {
	Name *string
	Year *string
}

type SearchMovieResponse struct {
}

func (c *Client) SearchMovie(query SearchMovieQuery) (*SearchMovieResponse, error) {
	// todo: search movie in tvdb
	clog.InfoValue("searching for movie", query)
	return nil, nil
}
