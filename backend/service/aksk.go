package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BuildSignedQuery 使用 AK/SK 对查询参数进行签名，并返回带签名的新参数集合。
// 约定：
//  1. 所有 key 按 ASCII 正序排序；
//  2. 参与签名的字符串为 key1=value1&key2=value2...
//  3. 使用 sha256(canonical + sk) 计算摘要，十六进制编码作为 sign。
func BuildSignedQuery(params map[string]string, ak, sk string) map[string]string {
	// 复制一份，避免修改调用方 map
	cp := make(map[string]string, len(params)+2)
	for k, v := range params {
		if strings.ToLower(k) == "sign" {
			continue
		}
		cp[k] = v
	}
	cp["ak"] = ak

	// 生成规范字符串
	keys := make([]string, 0, len(cp))
	for k := range cp {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(k))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(cp[k]))
	}
	canonical := b.String()

	sum := sha256.Sum256([]byte(canonical + sk))
	cp["sign"] = hex.EncodeToString(sum[:])

	return cp
}

// VerifySignedQuery 验证查询参数中的签名。
// lookupSK 用于根据 ak 查询对应的 sk。
func VerifySignedQuery(values url.Values, lookupSK func(ak string) (string, error)) error {
	ak := values.Get("ak")
	sign := values.Get("sign")
	// 秒时间戳
	ts := values.Get("ts")
	// 时间戳范围在+30秒 到 - 600 秒
	if ts != "" {
		tsInt, err := strconv.ParseInt(ts, 10, 64)
		if err != nil {
			return errors.New("invalid ts")
		}
		now := time.Now().Unix()
		if now < tsInt-30 || now > tsInt+600 {
			return errors.New("invalid ts")
		}
	}
	if ak == "" || sign == "" {
		return errors.New("invalid ak or sign")
	}

	sk, err := lookupSK(ak)
	if err != nil || sk == "" {
		return errors.New("invalid ak")
	}

	// 把所有参数取出来（除 sign），按 ASCII 排序
	cp := make(map[string]string, len(values))
	for k, vs := range values {
		if strings.ToLower(k) == "sign" {
			continue
		}
		if len(vs) > 0 {
			cp[k] = vs[0]
		}
	}

	keys := make([]string, 0, len(cp))
	for k := range cp {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(url.QueryEscape(k))
		b.WriteByte('=')
		b.WriteString(url.QueryEscape(cp[k]))
	}
	canonical := b.String()

	key := []byte(sk)
	data := []byte(canonical)
	h := hmac.New(sha256.New, key)
	n, err := h.Write(data)
	if n != len(data) || err != nil {
		return errors.New("hmac write error")
	}
	signAct := hex.EncodeToString(h.Sum(nil))
	if strings.EqualFold(sign, signAct) {
		return nil
	}
	return errors.New(fmt.Sprintf("invalid sign, expect %s, got %s", signAct, sign))
}
