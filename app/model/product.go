package model

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Product struct {
	ID       int
	Name     string
	Quantity int
	Price    int
}

func (p *Product) Validate() error {
	return validation.ValidateStruct(
		validation.Field(&p.Name, validation.Required, validation.Length(2, 100)),
		validation.Field(&p.Quantity, validation.Required),
		validation.Field(&p.Price, validation.Required),
	)
}
