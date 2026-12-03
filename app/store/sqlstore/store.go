package sqlstore

import "database/sql"

type Store struct {
	db                   *sql.DB
	userRepository       *UserRepository
	productRepository    *ProductRepository
	basketItemRepository *BasketItemRepository
	orderRepository      *OrderRepository
	orderItemRepository  *OrderItemRepository
}

func New(db *sql.DB) *Store {
	return &Store{
		db: db,
	}
}

func (s *Store) User() *UserRepository {
	if s.userRepository != nil {
		return s.userRepository
	}

	s.userRepository = &UserRepository{
		store: s,
	}
	return s.userRepository
}

func (s *Store) Product() *ProductRepository {
	if s.productRepository != nil {
		return s.productRepository
	}

	s.productRepository = &ProductRepository{
		store: s,
	}
	return s.productRepository
}

func (s *Store) BasketItem() *BasketItemRepository {
	if s.basketItemRepository != nil {
		return s.basketItemRepository
	}

	s.basketItemRepository = &BasketItemRepository{
		store: s,
	}
	return s.basketItemRepository
}

func (s *Store) Order() *OrderRepository {
	if s.orderRepository != nil {
		return s.orderRepository
	}

	s.orderRepository = &OrderRepository{
		store: s,
	}
	return s.orderRepository
}

func (s *Store) OrderItem() *OrderItemRepository {
	if s.orderItemRepository != nil {
		return s.orderItemRepository
	}

	s.orderItemRepository = &OrderItemRepository{
		store: s,
	}
	return s.orderItemRepository
}
