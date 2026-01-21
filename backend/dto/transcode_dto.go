package dto

import "time"

// CreateTranscodeTaskRequest 表示创建转码任务的请求
// Source 支持 HTTP/HTTPS URL 或 共享存储的相对路径
// CallbackURL 为回调基础地址，服务会在其下追加 /progress 和 /result 进行回调
type CreateTranscodeTaskRequest struct {
	Source       string        `json:"source" binding:"required"`
	CallbackURL  string        `json:"callbackUrl" binding:"required"`
	OutputPreset string        `json:"outputPreset"`
	Formats      []TransFormat `json:"formats,omitempty"`
	Priority     int           `json:"priority,omitempty"` // 优先级，默认 0
}

type TransFormat struct {
	Format       string `json:"format,omitempty"`
	VideoWidth   int    `json:"videoWidth,omitempty"`
	VideoHeight  int    `json:"videoHeight,omitempty"`
	VideoBitrate string `json:"videoBitrate,omitempty"`
	AudioBitrate string `json:"audioBitrate,omitempty"`
}

// CreateTranscodeTaskResponse 返回任务ID
type CreateTranscodeTaskResponse struct {
	TaskID string `json:"taskId"`
}

// TranscodeTaskResponse 用于查询任务详情
type TranscodeTaskResponse struct {
	ID            string     `json:"id"`
	Source        string     `json:"source"`
	SourceType    string     `json:"sourceType"`
	OutputRelPath string     `json:"outputrelPath"`
	OutputURL     string     `json:"outputUrl"`
	CallbackURL   string     `json:"callbackUrl"`
	OutputPreset  string     `json:"outputPreset"`
	VideoWidth    int        `json:"videoWidth"`
	VideoHeight   int        `json:"videoHeight"`
	VideoBitrate  string     `json:"videoBitrate"`
	AudioBitrate  string     `json:"audioBitrate"`
	Priority      int        `json:"priority"`
	Paused        bool       `json:"paused"`
	Status        string     `json:"status"`
	Progress      float64    `json:"progress"`
	ErrorMessage  string     `json:"errorMessage"`
	CreatedAt     *time.Time `json:"createdAt"`
	UpdatedAt     *time.Time `json:"updatedAt"`
}

// UpdatePriorityRequest 修改优先级请求
type UpdatePriorityRequest struct {
	Priority int `json:"priority" binding:"required"`
}
