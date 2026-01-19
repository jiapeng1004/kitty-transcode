package test

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"gin-statistic/entity/entity"
	"gin-statistic/infra"
	"gin-statistic/repo"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInsertOne(t *testing.T) {
	config := &infra.Config{
		DB_DSN: "root:123456@tcp(127.0.0.1:3306)/gin_statistic?charset=utf8mb4&parseTime=True&loc=Local",
	}
	logger, err := infra.NewLogger(config)
	if err != nil {
		t.Fatal(err)
	}
	gorm := infra.NewGorm(config, logger)
	provider := repo.NewDbProvider(gorm)

	db, err := provider.ProviderDb(context.Background())
	require.Nil(t, err)

	err = db.AutoMigrate(&entity.Client{})
	require.Nil(t, err)

	clientRepo := repo.NewDbClientRepository(logger, provider)
	ctx := context.Background()
	// 生成随机字节sha1字符串
	akBytes := make([]byte, 32)
	_, err = rand.Read(akBytes)
	require.Nil(t, err)
	ak := base64.URLEncoding.EncodeToString(akBytes)

	skBytes := make([]byte, 32)
	_, err = rand.Read(skBytes)
	require.Nil(t, err)
	sk := base64.URLEncoding.EncodeToString(skBytes)

	client := &entity.Client{
		Ak: ak,
		Sk: sk,
	}
	err = clientRepo.Create(ctx, client)
	o, err := clientRepo.FindByAK(ctx, client.Ak)
	assert.NotNil(t, o)
	assert.EqualValues(t, client.Ak, o.Ak)
	assert.Nil(t, err)
	assert.NotNil(t, client.CreatedAt)
	assert.NotNil(t, client.Id)
}
