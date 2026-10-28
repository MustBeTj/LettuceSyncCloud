package tvdb

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/Lettuce-Sync/Lettuce-Sync-Cloud/internal/metadata/providers"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/cerr"
	"github.com/Lettuce-Sync/Lettuce-Sync-Common/clog"
)

type Client struct {
	url        string
	tokenStore providers.TokenStore
}

func NewClient(tokenStore providers.TokenStore) *Client {
	return &Client{
		url:        "https://api4.thetvdb.com/v4",
		tokenStore: tokenStore,
	}
}

// ---------------------------------------------------------------------------------------------------------------------

type RequestOptions struct {
	Method  string
	Path    string
	Payload *map[string]string
	Query   *map[string]string
}

func (c *Client) makeRequest(ctx context.Context, opts RequestOptions) (*http.Response, error) {
	lg := clog.NewContext(clog.LogArgs{
		"options": clog.Pretty(opts),
	})

	// prepare payload
	var body io.Reader
	if opts.Payload != nil {
		payload, err := json.Marshal(*opts.Payload)
		if err != nil {
			return nil, lg.Err(cerr.MsgPrepareHttpPayload, err)
		}
		body = bytes.NewReader(payload)
	}

	// prepare url + query params
	requestUrl := c.url + opts.Path
	if opts.Query != nil {
		q := url.Values{}
		for key, value := range *opts.Query {
			q.Set(key, value)
		}
		requestUrl += "?" + q.Encode()
	}

	// prepare request
	req, err := http.NewRequestWithContext(ctx, opts.Method, requestUrl, body)
	if err != nil {
		return nil, lg.Err("could not initialize http request", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// prepare authorization
	if opts.Method == http.MethodGet {
		accessToken, err := c.getAccessToken(ctx)
		if err != nil {
			return nil, lg.ErrMsg("could not retrieve access token")
		}
		req.Header.Set("Authorization", "Bearer "+*accessToken)
	}

	// make request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, lg.Err("could not complete http request", err)
	}
	defer resp.Body.Close()

	return resp, nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (c *Client) reqLogin(ctx context.Context, apiKey string) (*string, error) {
	lg := clog.NewContextEmpty()

	payload := map[string]string{"apikey": apiKey}
	resp, err := c.makeRequest(ctx, RequestOptions{
		Path:    "/login",
		Method:  http.MethodPost,
		Payload: &payload,
	})

	if err != nil {
		return nil, lg.Err("could not make request to /login", err)
	}

	var response LoginRequestResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, lg.Err("could not decode http response", err)
	}

	if response.Status != "success" {
		err := lg.Arg("response", clog.Pretty(response)).ErrMsg("could not retrieve access token")
		return nil, err
	}

	return &response.Data.Token, nil
}

func (c *Client) reqSearchMovies(ctx context.Context, name string, year int) ([]BasicMovieData, error) {
	lg := clog.NewContext(clog.LogArgs{
		"name": name,
		"year": year,
	})

	query := map[string]string{
		"type": "movie",
		"name": name,
		"year": strconv.Itoa(year),
	}

	resp, err := c.makeRequest(ctx, RequestOptions{
		Path:   "/search",
		Method: http.MethodGet,
		Query:  &query,
	})

	if err != nil {
		return nil, lg.Err("unexpected error", err)
	}

	// decode response
	var response struct {
		Status string           `json:"status"`
		Data   []BasicMovieData `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, lg.Err("could not decode http response", err)
	}

	if response.Status != "success" {
		err := lg.Arg("response", clog.Pretty(response)).ErrMsg("search yielded no result")
		return nil, err
	}

	return response.Data, nil
}

func (c *Client) reqExtendedMovie(ctx context.Context, id int) (*ExtendedMovieData, error) {
	lg := clog.NewContext(clog.LogArgs{
		"id": id,
	})

	resp, err := c.makeRequest(ctx, RequestOptions{
		Path:   "/series/" + strconv.Itoa(id) + "/extended",
		Method: http.MethodGet,
	})

	if err != nil {
		return nil, lg.Err("unexpected error", err)
	}

	// decode response
	var response struct {
		Status string `json:"status"`
		Data   ExtendedMovieData
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, lg.Err("could not decode http response", err)
	}

	if response.Status != "success" {
		err := lg.Arg("response", clog.Pretty(response)).ErrMsg("extended search yielded no result")
		return nil, err
	}

	return &response.Data, nil
}

// ---------------------------------------------------------------------------------------------------------------------

func (c *Client) getAccessToken(ctx context.Context) (*string, error) {
	lg := clog.NewContextEmpty()

	credentials, err := c.tokenStore.GetProviderCredentials(ctx, providers.ProviderTVDB)
	if err != nil {
		return nil, lg.ErrMsg("could not retrieve access token")
	}

	if credentials.AccessToken == nil || *credentials.AccessToken == "" {
		clog.InfoTrace("retrieving new access token", clog.LogArgs{
			"provider": providers.ProviderTVDB,
		})

		accessToken, err := c.reqLogin(ctx, credentials.APIKey)
		if err != nil {
			return nil, err
		}

		credentials.AccessToken = accessToken
		if err := c.tokenStore.UpdateProviderAccessToken(
			ctx,
			providers.ProviderTVDB,
			*accessToken,
		); err != nil {
			return nil, err
		}
	}

	return credentials.AccessToken, nil
}

// ---------------------------------------------------------------------------------------------------------------------

type SearchMoviesFilter struct {
	Name string
	Year int
}

func (c *Client) SearchMovies(ctx context.Context, query SearchMoviesFilter) ([]BasicMovieData, error) {
	response, err := c.reqSearchMovies(ctx, query.Name, query.Year)

	if err != nil {
		return nil, err
	}

	return response, err
}

func (c *Client) GetExtendedMovie(ctx context.Context, id int) (*ExtendedMovieData, error) {
	response, err := c.reqExtendedMovie(ctx, id)

	if err != nil {
		return nil, err
	}

	return response, nil
}
