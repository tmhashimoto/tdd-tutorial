package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// 教材用の固定ユーザー。本番ではデータベースなどから取る。
var users = map[string]string{"alice": "secret"}

type authenticator struct {
	mu     sync.Mutex
	tokens map[string]bool
}

func newAuth() *authenticator {
	return &authenticator{tokens: map[string]bool{}}
}

// Login はユーザー名とパスワードが合えば、新しいトークンを返す。
func (a *authenticator) Login(username, password string) (string, bool) {
	if pw, ok := users[username]; !ok || pw != password {
		return "", false
	}

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", false
	}
	token := hex.EncodeToString(b)

	a.mu.Lock()
	defer a.mu.Unlock()
	a.tokens[token] = true
	return token, true
}

// Verify はトークンが Login で発行されたものなら true を返す。
func (a *authenticator) Verify(token string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return token != "" && a.tokens[token]
}
