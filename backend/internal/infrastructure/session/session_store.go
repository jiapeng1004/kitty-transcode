package session

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Session 表示用户会话
type Session struct {
	ID        string
	ClientID  string // 关联的 Client ID (AK/SK holder)
	AK        string // 用户的 AK
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionStore 会话存储接口
type SessionStore interface {
	Create(clientID, ak string, ttl time.Duration) (*Session, error)
	Get(sessionID string) (*Session, error)
	Delete(sessionID string) error
	CleanExpired()
}

// MemorySessionStore 内存会话存储实现 (MVP版本)
type MemorySessionStore struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// NewMemorySessionStore 创建内存会话存储
func NewMemorySessionStore() *MemorySessionStore {
	store := &MemorySessionStore{
		sessions: make(map[string]*Session),
	}

	// 启动定期清理过期会话
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			store.CleanExpired()
		}
	}()

	return store
}

// Create 创建新会话
func (s *MemorySessionStore) Create(clientID, ak string, ttl time.Duration) (*Session, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	session := &Session{
		ID:        sessionID,
		ClientID:  clientID,
		AK:        ak,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(ttl),
	}

	s.mu.Lock()
	s.sessions[sessionID] = session
	s.mu.Unlock()

	return session, nil
}

// Get 获取会话
func (s *MemorySessionStore) Get(sessionID string) (*Session, error) {
	s.mu.RLock()
	session, exists := s.sessions[sessionID]
	s.mu.RUnlock()

	if !exists {
		return nil, ErrSessionNotFound
	}

	if time.Now().After(session.ExpiresAt) {
		s.Delete(sessionID)
		return nil, ErrSessionExpired
	}

	return session, nil
}

// Delete 删除会话
func (s *MemorySessionStore) Delete(sessionID string) error {
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()
	return nil
}

// CleanExpired 清理过期会话
func (s *MemorySessionStore) CleanExpired() {
	now := time.Now()
	s.mu.Lock()
	for id, session := range s.sessions {
		if now.After(session.ExpiresAt) {
			delete(s.sessions, id)
		}
	}
	s.mu.Unlock()
}

func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var (
	ErrSessionNotFound = NewSessionError("session not found")
	ErrSessionExpired  = NewSessionError("session expired")
)

type SessionError struct {
	message string
}

func (e *SessionError) Error() string {
	return e.message
}

func NewSessionError(message string) *SessionError {
	return &SessionError{message: message}
}
