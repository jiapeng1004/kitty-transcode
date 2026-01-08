package entity

import (
	valueobject2 "gin-statistic/internal/domain/valueobject"
	"testing"
	"time"
)

func TestNewClick(t *testing.T) {
	url := "https://example.com"
	ip, _ := valueobject2.NewIPAddress("192.168.1.1")
	userAgent := valueobject2.NewUserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	referer := "https://google.com"

	click := NewClick(url, ip, userAgent, referer)

	if click == nil {
		t.Errorf("NewClick returned nil, want non-nil")
		return
	}

	if click.URL != url {
		t.Errorf("Click.URL returned %q, want %q", click.URL, url)
	}

	if click.IP.String() != ip.String() {
		t.Errorf("Click.IP returned %q, want %q", click.IP.String(), ip.String())
	}

	if click.UserAgent.String() != userAgent.String() {
		t.Errorf("Click.UserAgent returned %q, want %q", click.UserAgent.String(), userAgent.String())
	}

	if click.Referer != referer {
		t.Errorf("Click.Referer returned %q, want %q", click.Referer, referer)
	}

	if click.CreatedAt.IsZero() {
		t.Error("Click.CreatedAt returned zero time, want non-zero")
	}

	// 检查创建时间是否接近当前时间（1分钟内）
	if time.Since(click.CreatedAt) > time.Minute {
		t.Errorf("Click.CreatedAt returned %v, want time within 1 minute of now", click.CreatedAt)
	}
}

func TestClick_SetID(t *testing.T) {
	url := "https://example.com"
	ip, _ := valueobject2.NewIPAddress("192.168.1.1")
	userAgent := valueobject2.NewUserAgent("Mozilla/5.0")

	click := NewClick(url, ip, userAgent, "")

	// 初始ID应该是空的
	if click.ID != "" {
		t.Errorf("Click.ID initially returned %q, want empty string", click.ID)
	}

	// 设置ID
	testID := "click-123"
	click.SetID(testID)

	if click.ID != testID {
		t.Errorf("Click.ID after SetID returned %q, want %q", click.ID, testID)
	}
}
