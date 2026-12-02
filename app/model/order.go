package model

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Order struct {
	Id           int     `json:"id"`
	User_id      int     `json:"user_id"`
	Status       string  `json:"status"`
	Total_amount float64 `json:"total_amount"`
}

func (o *Order) Validate() error {
	return validation.ValidateStruct(
		o,
		validation.Field(&o.User_id, validation.Required),
		validation.Field(&o.Status, validation.Required),
		validation.Field(&o.Total_amount, validation.Required),
	)
}
