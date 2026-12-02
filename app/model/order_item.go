package model

import validation "github.com/go-ozzo/ozzo-validation/v4"

type OrderItem struct {
	Id         int
	Order_id   int
	Product_id int
	Quantity   int
	Price      float64
}

func (oi *OrderItem) Validate() error {
	return validation.ValidateStruct(
		oi,
		validation.Field(&oi.Order_id, validation.Required),
		validation.Field(&oi.Product_id, validation.Required),
		validation.Field(&oi.Quantity, validation.Required),
		validation.Field(&oi.Price, validation.Required),
	)
}
