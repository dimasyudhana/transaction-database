package main

import (
	"context"
	"fmt"
)

type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type SuccessResponse struct {
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ConvertPointsRequest struct {
	UserId int `json:"user_id"`
	Points int `json:"points"`
}

type DiscountTier struct {
	Points          int     `json:"points"`
	DiscountPercent int     `json:"discount_percent"`
	DiscountAmount  float32 `json:"discount_amount"`
	Available       bool    `json:"available"`
}

func (u *discountUsecase) calculateDiscount(points int) (int, float32) {
	switch {
	case points >= 500:
		return 50, 0.50
	case points >= 200:
		return 20, 0.20
	case points >= 100:
		return 10, 0.10
	default:
		return 0, 0.0
	}
}

func (u *discountUsecase) GetAvailableDiscountTiers(ctx context.Context, userId int) ([]DiscountTier, error) {
	var userPoints int

	err := u.txProvider.Transact(func(adapters Adapters) error {
		points, err := adapters.UserRepository.GetPoints(ctx, userId)
		if err != nil {
			return err
		}
		userPoints = points
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to get user points: %w", err)
	}

	allTiers := []DiscountTier{
		{
			Points:          100,
			DiscountPercent: 10,
			DiscountAmount:  0.10,
			Available:       userPoints >= 100,
		},
		{
			Points:          200,
			DiscountPercent: 20,
			DiscountAmount:  0.20,
			Available:       userPoints >= 200,
		},
		{
			Points:          500,
			DiscountPercent: 50,
			DiscountAmount:  0.50,
			Available:       userPoints >= 500,
		},
	}

	return allTiers, nil
}
