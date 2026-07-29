// Package utils 提供通用工具：Token、日志、字符串/字节、时间与重试、并发辅助与错误包装。
package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sync"
)

var (
	ErrTokenInvalid = errors.New("utils: invalid token")
	ErrTokenMissing = errors.New("utils: token not found")
)

// TokenManager 管理 id → token 映射，可安全并发使用。
type TokenManager struct {
	mu     sync.RWMutex
	tokens map[string]string
}

// Constructor 初始化空的 Token 管理器。
func (this *TokenManager) Constructor() {
	this.tokens = make(map[string]string)
}

func (this *TokenManager) ensure() {
	if this.tokens == nil {
		this.tokens = make(map[string]string)
	}
}

// Create 为 id 生成新 token 并覆盖旧值。
func (this *TokenManager) Create(id string) (string, error) {
	if id == "" {
		return "", ErrTokenMissing
	}
	token, err := randomToken(16)
	if err != nil {
		return "", err
	}
	this.mu.Lock()
	this.ensure()
	this.tokens[id] = token
	this.mu.Unlock()
	return token, nil
}

// Check 校验 id 对应的 token（恒定时间比较）。
func (this *TokenManager) Check(id, token string) bool {
	if id == "" || token == "" {
		return false
	}
	this.mu.RLock()
	defer this.mu.RUnlock()
	want, ok := this.tokens[id]
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(want), []byte(token)) == 1
}

// Update 在旧 token 校验通过后轮换为新 token。
func (this *TokenManager) Update(id, token string) (string, error) {
	if id == "" {
		return "", ErrTokenMissing
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	this.ensure()
	want, ok := this.tokens[id]
	if !ok || subtle.ConstantTimeCompare([]byte(want), []byte(token)) != 1 {
		return "", ErrTokenInvalid
	}
	next, err := randomToken(16)
	if err != nil {
		return "", err
	}
	this.tokens[id] = next
	return next, nil
}

// Delete 在 token 校验通过后删除记录。
func (this *TokenManager) Delete(id, token string) error {
	if id == "" {
		return ErrTokenMissing
	}
	this.mu.Lock()
	defer this.mu.Unlock()
	want, ok := this.tokens[id]
	if !ok || subtle.ConstantTimeCompare([]byte(want), []byte(token)) != 1 {
		return ErrTokenInvalid
	}
	delete(this.tokens, id)
	return nil
}

// Len 返回当前托管的 token 数量。
func (this *TokenManager) Len() int {
	this.mu.RLock()
	defer this.mu.RUnlock()
	return len(this.tokens)
}

// Clear 清空全部 token。
func (this *TokenManager) Clear() {
	this.mu.Lock()
	this.tokens = make(map[string]string)
	this.mu.Unlock()
}

func randomToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// —— 包级默认管理器 ——

var defaultTokens = func() *TokenManager {
	m := &TokenManager{}
	m.Constructor()
	return m
}()

// TokenID 使用默认管理器为 id 创建 token；失败时返回空字符串。
func TokenID(id string) string {
	tok, err := defaultTokens.Create(id)
	if err != nil {
		return ""
	}
	return tok
}

// CheckToken 使用默认管理器校验 token。
func CheckToken(id, token string) bool {
	return defaultTokens.Check(id, token)
}

// UpdateToken 使用默认管理器轮换 token。
func UpdateToken(id, token string) (string, error) {
	return defaultTokens.Update(id, token)
}

// DeleteToken 使用默认管理器删除 token。
func DeleteToken(id, token string) error {
	return defaultTokens.Delete(id, token)
}
