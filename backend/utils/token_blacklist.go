package utils

import (
	"sync"
	"time"
)

// tokenBlacklist menyimpan token JWT yang sudah di-logout di memori server
// hingga waktu kedaluwarsa alaminya tercapai.
// Catatan: untuk deployment multi-instance/production, gunakan store persisten seperti Redis atau tabel DB.
var (
	blacklistMu sync.RWMutex
	blacklisted = make(map[string]time.Time)
)

// RevokeToken menandai token JWT agar tidak lagi diterima oleh AuthMiddleware.
func RevokeToken(tokenString string, expiresAt time.Time) {
	if tokenString == "" {
		return
	}
	blacklistMu.Lock()
	defer blacklistMu.Unlock()

	now := time.Now()
	for tok, exp := range blacklisted {
		if now.After(exp) {
			delete(blacklisted, tok)
		}
	}
	blacklisted[tokenString] = expiresAt
}

// IsTokenRevoked memeriksa apakah token JWT telah di-logout.
func IsTokenRevoked(tokenString string) bool {
	blacklistMu.RLock()
	exp, exists := blacklisted[tokenString]
	blacklistMu.RUnlock()
	if !exists {
		return false
	}
	return time.Now().Before(exp)
}
