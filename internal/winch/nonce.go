package winch

import "sync"

type NonceBook struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewNonceBook() *NonceBook {
	return &NonceBook{seen: make(map[string]struct{})}
}

func (b *NonceBook) CheckAndRemember(token string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if token == "" {
		return false
	}
	if _, ok := b.seen[token]; ok {
		return false
	}
	// 记住点: 首次接受后在此写入, 与上面的检查在同一把锁内,
	// check-then-remember 原子完成, 不留 TOCTOU 窗口供重放穿透。
	b.seen[token] = struct{}{}
	return true
}
