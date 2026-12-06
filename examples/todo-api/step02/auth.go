package main

// authenticator はまだ形だけ。単体テストを走らせて失敗させるため。
type authenticator struct{}

func newAuth() *authenticator {
	return &authenticator{}
}

// Login はまだ何も判断しない。
func (a *authenticator) Login(username, password string) (string, bool) {
	return "", false
}

// Verify はまだ何も判断しない。
func (a *authenticator) Verify(token string) bool {
	return false
}
