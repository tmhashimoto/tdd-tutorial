package main

import "testing"

func TestLoginWithCorrectPasswordReturnsToken(t *testing.T) {
	a := newAuth()

	token, ok := a.Login("alice", "secret")
	if !ok {
		t.Fatalf("Login(alice, secret) が失敗した")
	}
	if token == "" {
		t.Errorf("token が空")
	}
}

func TestLoginWithWrongPasswordFails(t *testing.T) {
	a := newAuth()

	if _, ok := a.Login("alice", "wrong"); ok {
		t.Errorf("間違ったパスワードでログインできてしまった")
	}
}

func TestVerifyAcceptsIssuedToken(t *testing.T) {
	a := newAuth()
	token, _ := a.Login("alice", "secret")

	if !a.Verify(token) {
		t.Errorf("Verify(%q) = false, want true", token)
	}
}

func TestVerifyRejectsUnknownToken(t *testing.T) {
	a := newAuth()

	if a.Verify("unknown") {
		t.Errorf("Verify(unknown) = true, want false")
	}
}
