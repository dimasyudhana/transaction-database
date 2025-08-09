package main

import (
	"context"
	"errors"
)

type discountUsecase struct {
	txProvider txProvider
}

func NewDiscountUsecase(txProvider txProvider) DiscountUsecase {
	return &discountUsecase{
		txProvider: txProvider,
	}
}

func (u *discountUsecase) AddDiscount(ctx context.Context, userId int, points int) error {

	if points <= 0 {
		return errors.New("points must be greater than 0")
	}

	discountPercent, discountAmount := u.calculateDiscount(points)
	if discountPercent == 0 {
		return errors.New("insufficient points for any discount tier")
	}

	return u.txProvider.Transact(func(adapters Adapters) error {

		if err := adapters.UserRepository.TakePointsIfSufficientWithLock(ctx, userId, points); err != nil {
			return errors.New("error while deducting points: " + err.Error())
		}

		if err := adapters.DiscountRepository.AddDiscount(ctx, userId, discountPercent, discountAmount); err != nil {
			return errors.New("error while adding discount: " + err.Error())
		}

		if err := adapters.AuditLogRepository.SaveAuditLog(ctx, userId, "add_discount"); err != nil {
			return errors.New("error while saving audit log: " + err.Error())
		}

		return nil
	})
}
