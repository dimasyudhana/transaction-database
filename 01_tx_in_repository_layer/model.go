package main

import "context"

type DiscountRepository interface {
	AddDiscount(ctx context.Context, userId int, points int) error
}

type DiscountUsecase interface {
	AddDiscount(ctx context.Context, userId int, points int) error
}
