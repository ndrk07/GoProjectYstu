package model

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Order struct {
	Id           int
	User_id      int
	Status       string
	Total_amount float64
}

func (o *Order) Validate() error {
	return validation.ValidateStruct(
		o,
		validation.Field(&o.User_id, validation.Required),
		validation.Field(&o.Status, validation.Required),
		validation.Field(&o.Total_amount, validation.Required),
	)
}
