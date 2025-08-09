package main

import (
	"context"
	"errors"
)

type discountUsecase struct {
	userRepository     UserRepository
	discountRepository DiscountRepository
	auditLogRepository AuditLogRepository
}

func NewDiscountUsecase(
	userRepository UserRepository,
	discountRepository DiscountRepository,
	auditLogRepository AuditLogRepository,
) DiscountUsecase {
	return &discountUsecase{
		userRepository:     userRepository,
		discountRepository: discountRepository,
		auditLogRepository: auditLogRepository,
	}
}

func (u *discountUsecase) AddDiscount(ctx context.Context, userId int, points int) error {
	if points <= 0 {
		return errors.New("points must be greater than 0")
	}

	currentPoints, err := u.userRepository.GetPoints(ctx, userId)
	if err != nil {
		return err
	}

	if currentPoints < points {
		return errors.New("insufficient points")
	}

	if err := u.userRepository.TakePoints(ctx, userId, points); err != nil {
		return err
	}

	discountValue := points * 1000

	if err := u.discountRepository.AddDiscount(ctx, userId, discountValue, float32(discountValue)/1000); err != nil {
		return err
	}

	if err := u.auditLogRepository.SaveAuditLog(ctx, userId, "add_discount"); err != nil {
		return err
	}

	return nil
}
