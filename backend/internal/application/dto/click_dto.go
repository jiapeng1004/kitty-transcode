package dto

import "time"

// ClickRequestDTO 表示创建点击记录的请求DTO
type ClickRequestDTO struct {
	URL       string `json:"url" binding:"required"`
	IP        string `json:"ip" binding:"required"`
	UserAgent string `json:"userAgent" binding:"required"`
	Referer   string `json:"referer"`
}

// ClickResponseDTO 表示点击记录的响应DTO
type ClickResponseDTO struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"userAgent"`
	Referer   string    `json:"referer"`
	CreatedAt time.Time `json:"createdAt"`
}

// ClickCountResponseDTO 表示点击计数的响应DTO
type ClickCountResponseDTO struct {
	Count int64 `json:"count"`
}
