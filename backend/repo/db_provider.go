package repo

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type DbProvider interface {
	// SupportTxDB 获取数据库连接,有事务获取事务db否则获取普通db
	SupportTxDB(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
	// RequireTxDb 获取数据库连接,有事务获取事务db否则报错
	RequireTxDb(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
	// RequireNewTxDb 获取数据库连接,有事务获取事务db否则报错
	RequireNewTxDb(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
	// ProviderDb 获取数据库连接,无事务获取普通db否则报错
	ProviderDb(ctx context.Context) (*gorm.DB, error)
	mustEmbedDefaultDb()
}

type dbProviderTxKey struct{}

// DefaultDbProvider 默认数据库嵌入提供者
type DefaultDbProvider struct {
	db *gorm.DB
}

func NewDbProvider(db *gorm.DB) *DefaultDbProvider {
	return &DefaultDbProvider{
		db: db,
	}
}

func (receiver *DefaultDbProvider) SupportTxDB(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error {
	// 先获取上下文db
	db := ctx.Value(dbProviderTxKey{})
	if db != nil {
		return fn(ctx, db.(*gorm.DB))
	}
	providerDb, err := receiver.ProviderDb(ctx)
	if err != nil {
		return err
	}
	return fn(ctx, providerDb)
}

func (receiver *DefaultDbProvider) RequireTxDb(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) (err error) {
	// 先获取上下文db
	db := ctx.Value(dbProviderTxKey{})
	if db != nil {
		return fn(ctx, db.(*gorm.DB))
	}
	return receiver.RequireNewTxDb(ctx, fn)
}

func (receiver *DefaultDbProvider) RequireNewTxDb(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error {
	db, err := receiver.ProviderDb(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, dbProviderTxKey{}, tx), tx)
	})
}

func (receiver *DefaultDbProvider) ProviderDb(_ context.Context) (*gorm.DB, error) {
	if receiver.db == nil {
		return nil, errors.New("db is nil")
	}
	return receiver.db, nil
}

func (receiver *DefaultDbProvider) mustEmbedDefaultDb() {
}
