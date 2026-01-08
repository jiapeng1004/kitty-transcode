package entity

import (
	valueobject2 "gin-statistic/internal/domain/valueobject"
	"time"
)

// Click 表示点击实体
type Click struct {
	ID        string
	URL       string
	IP        *valueobject2.IPAddress
	UserAgent *valueobject2.UserAgent
	Referer   string
	CreatedAt time.Time
}

// NewClick 创建一个新的Click实例
func NewClick(url string, ip *valueobject2.IPAddress, userAgent *valueobject2.UserAgent, referer string) *Click {
	return &Click{
		URL:       url,
		IP:        ip,
		UserAgent: userAgent,
		Referer:   referer,
		CreatedAt: time.Now(),
	}
}

// SetID 设置点击ID
func (c *Click) SetID(id string) {
	c.ID = id
}
