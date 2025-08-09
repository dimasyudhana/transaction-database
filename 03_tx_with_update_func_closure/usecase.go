package main

import (
	"context"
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
	return u.discountRepository.AddDiscount(ctx, userId, points, func(user *User) (bool, error) {
		err := user.UsePointsAsDiscount(points)
		if err != nil {
			return false, err
		}
		return true, nil
	})
}
