package model

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func (p *Product) Validate() error {
	return validation.ValidateStruct(
		p,
		validation.Field(&p.Name, validation.Required, validation.Length(2, 100)),
		validation.Field(&p.Quantity, validation.Required),
		validation.Field(&p.Price, validation.Required),
	)
}
