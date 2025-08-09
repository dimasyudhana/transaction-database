package main

import (
	"context"
	"database/sql"
	"errors"
)

type discountUsecase struct {
	db                 *sql.DB
	userRepository     UserRepository
	discountRepository DiscountRepository
	auditLogRepository AuditLogRepository
}

func NewDiscountUsecase(
	db *sql.DB,
	userRepository UserRepository,
	discountRepository DiscountRepository,
	auditLogRepository AuditLogRepository,
) DiscountUsecase {
	return &discountUsecase{
		db:                 db,
		userRepository:     userRepository,
		discountRepository: discountRepository,
		auditLogRepository: auditLogRepository,
	}
}

func withTransaction(db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	err = fn(tx)
	if err == nil {
		return tx.Commit()
	}

	_err := tx.Rollback()
	if _err != nil {
		return errors.Join(err, _err)
	}

	return err
}

func (u *discountUsecase) AddDiscount(ctx context.Context, userId int, points int) error {
	return withTransaction(u.db, func(tx *sql.Tx) error {
		if points <= 0 {
			return errors.New("points must be greater than 0")
		}

		currentPoints, err := u.userRepository.GetPoints(ctx, tx, userId)
		if err != nil {
			return err
		}

		if currentPoints < points {
			return errors.New("insufficient points")
		}

		if err := u.userRepository.TakePoints(ctx, tx, userId, points); err != nil {
			return err
		}

		discountValue := points * 1000

		if err := u.discountRepository.AddDiscount(ctx, tx, userId, discountValue, float32(discountValue)/1000); err != nil {
			return err
		}

		if err := u.auditLogRepository.SaveAuditLog(ctx, tx, userId, "add_discount"); err != nil {
			return err
		}

		return nil
	})

}
