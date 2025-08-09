package main

import (
	"database/sql"
	"errors"
)

type txProvider interface {
	Transact(txFunc func(adapters Adapters) error) error
}

type Adapters struct {
	UserRepository     UserRepository
	DiscountRepository DiscountRepository
	AuditLogRepository AuditLogRepository
}

type TransactionProvider struct {
	db *sql.DB
}

func NewTransactionProvider(db *sql.DB) *TransactionProvider {
	return &TransactionProvider{
		db: db,
	}
}

func (p *TransactionProvider) Transact(txFunc func(adapters Adapters) error) error {
	return withTransaction(p.db, func(tx *sql.Tx) error {
		adapters := Adapters{
			UserRepository:     NewUserRepository(tx),
			DiscountRepository: NewDiscountRepository(tx),
			AuditLogRepository: NewAuditLogRepository(tx),
		}

		return txFunc(adapters)
	})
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

	rollbackErr := tx.Rollback()
	if rollbackErr != nil {
		return errors.Join(err, rollbackErr)
	}

	return err
}
