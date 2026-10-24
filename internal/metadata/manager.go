package metadata

type Manager struct {
}

// ---------------------------------------------------------------------------------------------------------------------

type SearchMovieQuery struct {
	Type    MediaType
	Name    *string
	Year    *int
	Season  *int
	Episode *int
}

func (m *Manager) SearchMovie(query SearchMovieQuery) ([]Media, error) {
	// todo: use providers to search movie
	return nil, nil
}
