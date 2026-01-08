package valueobject

import (
	"fmt"
	"net"
)

// IPAddress 表示IP地址值对象
type IPAddress struct {
	value string
}

// NewIPAddress 创建一个新的IPAddress实例
func NewIPAddress(ip string) (*IPAddress, error) {
	if net.ParseIP(ip) == nil {
		return nil, fmt.Errorf("invalid IP address: %s", ip)
	}
	return &IPAddress{value: ip}, nil
}

// Value 获取IP地址的字符串值
func (i *IPAddress) Value() string {
	return i.value
}

// String 实现Stringer接口
func (i *IPAddress) String() string {
	return i.value
}
