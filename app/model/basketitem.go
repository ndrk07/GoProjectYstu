package model

import validation "github.com/go-ozzo/ozzo-validation/v4"

type BasketItem struct {
	Id         int
	User_id    int
	Product_id int
	Quantity   int
}

func (b *BasketItem) Validate() error {
	return validation.ValidateStruct(
		b,
		validation.Field(&b.Id, validation.Required),
		validation.Field(&b.User_id, validation.Required),
		validation.Field(&b.Product_id, validation.Required),
		validation.Field(&b.Quantity, validation.Required),
	)
}
