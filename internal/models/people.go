package models

type Person struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Image *string `json:"image"`
}

func (p *Person) SetID(id int64) {
	p.ID = id
}
