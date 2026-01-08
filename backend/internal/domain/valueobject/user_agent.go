package valueobject

// UserAgent 表示用户代理值对象
type UserAgent struct {
	value string
}

// NewUserAgent 创建一个新的UserAgent实例
func NewUserAgent(userAgent string) *UserAgent {
	return &UserAgent{value: userAgent}
}

// Value 获取用户代理的字符串值
func (u *UserAgent) Value() string {
	return u.value
}

// String 实现Stringer接口
func (u *UserAgent) String() string {
	return u.value
}
