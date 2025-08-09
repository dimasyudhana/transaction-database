package main

import (
	"context"
	"errors"
)

type discountUsecase struct {
	discountRepository DiscountRepository
}

func NewDiscountUsecase(
	discountRepository DiscountRepository,
) DiscountUsecase {
	return &discountUsecase{
		discountRepository: discountRepository,
	}
}

func (u *discountUsecase) AddDiscount(ctx context.Context, userId int, points int) error {

	if points <= 0 {
		return errors.New("points must be greater than 0")
	}

	if err := u.discountRepository.AddDiscount(ctx, userId, points); err != nil {
		return err
	}

	return nil
}
