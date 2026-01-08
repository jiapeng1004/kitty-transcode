package entity

import (
	"time"

	"github.com/google/uuid"
)

// Client 客户端信息
// 代表一个拥有 AK/SK 凭证的调用方
type Client struct {
	ID        string
	Ak        string
	Sk        string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewClient(ak string, sk string) (*Client, error) {
	newUUID, err := uuid.NewUUID()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &Client{
		ID:        newUUID.String(),
		Ak:        ak,
		Sk:        sk,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
