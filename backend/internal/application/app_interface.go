package application

import (
	"context"
	"errors"
)

var (
	NotSupportedError = errors.New("not supported")
)

// Transactional 事务逻辑接口,默认通过context传递
type Transactional interface {
	// BeginTransaction 开启事务上下文
	BeginTransaction(ctx context.Context) (context.Context, error)
	// BeginTransactionFunc  开启事务上下文函数
	BeginTransactionFunc(ctx context.Context, fn func(ctx context.Context) error) error
	// Commit 提交事务
	Commit(ctx context.Context) error
	// Rollback 回滚事务
	Rollback(ctx context.Context) error
}

type DefaultTransactional struct {
}

func (d *DefaultTransactional) BeginTransaction(_ context.Context) (context.Context, error) {
	return nil, NotSupportedError
}

func (d *DefaultTransactional) BeginTransactionFunc(ctx context.Context, fn func(ctx context.Context) error) error {
	transaction, err := d.BeginTransaction(ctx)
	if err != nil {
		return err
	}
	return fn(transaction)
}

func (d *DefaultTransactional) Commit(_ context.Context) error {
	return NotSupportedError
}

func (d *DefaultTransactional) Rollback(_ context.Context) error {
	return NotSupportedError
}
