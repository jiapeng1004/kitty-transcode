package entity

import (
	"gin-statistic/entity/valueobject"
	"time"
)

// Click 表示点击实体
type Click struct {
	ID        string
	URL       string
	IP        *valueobject.IPAddress
	UserAgent *valueobject.UserAgent
	Referer   string
	CreatedAt time.Time
}

// NewClick 创建一个新的Click实例
func NewClick(url string, ip *valueobject.IPAddress, userAgent *valueobject.UserAgent, referer string) *Click {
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
