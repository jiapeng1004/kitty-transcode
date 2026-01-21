package entity

import (
	"gitee.com/jiapengCode/gormify"
)

// Client 客户端信息
// 代表一个拥有 AK/SK 凭证的调用方
type Client struct {
	gormify.Model
	Ak string `json:"ak" gorm:"column:ak;uniqueIndex;size:64;not null"`
	Sk string `json:"sk" gorm:"column:sk;size:64;not null"`
}

func NewClient(ak string, sk string) (*Client, error) {
	return &Client{
		Ak: ak,
		Sk: sk,
	}, nil
}
