package service

import (
	"bytes"
	"encoding/json"
	"gin-statistic/config"
	"gin-statistic/entity"
	"net/http"
	"path"
	"time"
)

// Notifier 负责向业务方回调任务进度与结果
type Notifier interface {
	NotifyProgress(task *entity.TranscodeTask) error
	NotifyResult(task *entity.TranscodeTask) error
}

type HTTPNotifier struct {
	client *http.Client
	config *config.Config
}

// NewHTTPNotifier 创建HTTP回调实现
func NewHTTPNotifier(cfg *config.Config) *HTTPNotifier {
	return &HTTPNotifier{
		client: &http.Client{Timeout: 5 * time.Second},
		config: cfg,
	}
}

type progressPayload struct {
	TaskID   string  `json:"task_id"`
	Status   string  `json:"status"`
	Progress float64 `json:"progress"`
}

type resultPayload struct {
	TaskID        string `json:"task_id"`
	Status        string `json:"status"`
	OutputRelPath string `json:"output_rel_path"`
	OutputURL     string `json:"output_url"`
	ErrorMessage  string `json:"error_message,omitempty"`
}

func (n *HTTPNotifier) NotifyProgress(task *entity.TranscodeTask) error {
	if task.CallbackURL == "" {
		return nil
	}
	url := task.CallbackURL

	payload := progressPayload{
		TaskID:   task.ID,
		Status:   string(task.Status),
		Progress: task.Progress,
	}

	return n.postJSON(url, payload)
}

func (n *HTTPNotifier) NotifyResult(task *entity.TranscodeTask) error {
	if task.CallbackURL == "" {
		return nil
	}
	url := task.CallbackURL

	payload := resultPayload{
		TaskID:        task.ID,
		Status:        string(task.Status),
		OutputRelPath: task.OutputRelPath,
		OutputURL:     path.Join(n.config.HTTP_DOMAIN, task.OutputRelPath),
		ErrorMessage:  task.ErrorMessage,
	}

	return n.postJSON(url, payload)
}

func (n *HTTPNotifier) postJSON(url string, data interface{}) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}
