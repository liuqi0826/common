package utils

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestTokenManagerCreateCheckDelete(t *testing.T) {
	m := &TokenManager{}
	m.Constructor()
	tok, err := m.Create("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if tok == "" || len(tok) != 32 {
		t.Fatalf("token length: got %q len=%d", tok, len(tok))
	}
	if !m.Check("user-1", tok) {
		t.Fatal("Check should succeed")
	}
	if m.Check("user-1", "deadbeef") {
		t.Fatal("Check should reject wrong token")
	}
	if err := m.Delete("user-1", tok); err != nil {
		t.Fatal(err)
	}
	if m.Check("user-1", tok) {
		t.Fatal("Check after delete should fail")
	}
	if m.Len() != 0 {
		t.Fatalf("Len: got %d", m.Len())
	}
}

func TestTokenManagerUpdate(t *testing.T) {
	m := &TokenManager{}
	m.Constructor()
	old, err := m.Create("u")
	if err != nil {
		t.Fatal(err)
	}
	next, err := m.Update("u", old)
	if err != nil {
		t.Fatal(err)
	}
	if next == old {
		t.Fatal("Update should rotate token")
	}
	if m.Check("u", old) {
		t.Fatal("old token should be invalid")
	}
	if !m.Check("u", next) {
		t.Fatal("new token should be valid")
	}
	if _, err := m.Update("u", old); err != ErrTokenInvalid {
		t.Fatalf("Update with old token: got %v want ErrTokenInvalid", err)
	}
}

func TestPackageTokenAPI(t *testing.T) {
	defaultTokens.Clear()
	tok := TokenID("pkg")
	if tok == "" {
		t.Fatal("TokenID empty")
	}
	if !CheckToken("pkg", tok) {
		t.Fatal("CheckToken failed")
	}
	next, err := UpdateToken("pkg", tok)
	if err != nil || next == "" {
		t.Fatalf("UpdateToken: %v %q", err, next)
	}
	if err := DeleteToken("pkg", next); err != nil {
		t.Fatal(err)
	}
}

func TestTokenManagerConcurrent(t *testing.T) {
	m := &TokenManager{}
	m.Constructor()
	const n = 200
	var wg sync.WaitGroup
	wg.Add(n)
	var okCount atomic.Int64

	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			id := fmt.Sprintf("id-%d", i)
			tok, err := m.Create(id)
			if err != nil {
				t.Errorf("Create: %v", err)
				return
			}
			if m.Check(id, tok) {
				okCount.Add(1)
			}
			_, _ = m.Update(id, tok)
		}()
	}
	wg.Wait()
	if okCount.Load() == 0 {
		t.Fatal("no successful checks")
	}
}
