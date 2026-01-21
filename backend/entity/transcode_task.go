package entity

import (
	"time"

	"gitee.com/jiapengCode/gormify"
)

// TaskStatus 表示转码任务状态
type TaskStatus string

const (
	TaskStatusPending  TaskStatus = "PENDING"
	TaskStatusRunning  TaskStatus = "RUNNING"
	TaskStatusSuccess  TaskStatus = "SUCCESS"
	TaskStatusFailed   TaskStatus = "FAILED"
	TaskStatusCanceled TaskStatus = "CANCELED"
)

// TranscodeTask 表示一个转码任务
// Source: 原始输入（URL 或 共享存储相对路径）
// SourceType: "URL" 或 "RELATIVE_PATH"
// OutputRelPath: 输出文件的磁盘相对路径（相对输出根目录或共享根目录）
// CallbackURL: 任务进度和结果回调基础地址
// Progress: 0~100 的进度百分比
// ErrorMessage: 失败时的错误信息
// OutputPreset: 预设转码配置标识，例如 "mp4_720p"
type TranscodeTask struct {
	gormify.Model
	Pid           string
	Source        string
	SourceType    string
	OutputRelPath string
	CallbackURL   string
	OutputPreset  string
	VideoWidth    int
	VideoHeight   int
	VideoBitrate  string
	AudioBitrate  string
	Priority      int  // 优先级，数字越大优先级越高
	Paused        bool // 是否暂停
	Status        TaskStatus
	Progress      float64
	ErrorMessage  string
}

// NewTranscodeTask 创建新的转码任务实体
func NewTranscodeTask(id string, source string, sourceType string, callbackURL string, preset string, videoWidth, videoHeight int, videoBitrate, audioBitrate string, priority int) *TranscodeTask {
	now := time.Now()
	return &TranscodeTask{
		Model: gormify.Model{
			ID:        id,
			CreatedAt: &now,
			UpdatedAt: &now,
		},
		Source:       source,
		SourceType:   sourceType,
		CallbackURL:  callbackURL,
		OutputPreset: preset,
		VideoWidth:   videoWidth,
		VideoHeight:  videoHeight,
		VideoBitrate: videoBitrate,
		AudioBitrate: audioBitrate,
		Priority:     priority,
		Paused:       false,
		Status:       TaskStatusPending,
		Progress:     0,
	}
}

// Pause 暂停任务
func (t *TranscodeTask) Pause() error {
	if t.Status != TaskStatusRunning {
		return nil
	}
	t.Paused = true
	now := time.Now()
	t.UpdatedAt = &now
	return nil
}

// Resume 恢复任务
func (t *TranscodeTask) Resume() error {
	t.Paused = false
	now := time.Now()
	t.UpdatedAt = &now
	return nil
}

// SetPriority 设置优先级
func (t *TranscodeTask) SetPriority(priority int) {
	t.Priority = priority
	now := time.Now()
	t.UpdatedAt = &now
}
