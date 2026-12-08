package model

import "time"

// RefreshToken records one issued refresh token. Only its SHA-256 hash is
// stored, so a leaked database does not hand out usable tokens.
type RefreshToken struct {
	ID        uint       `gorm:"primaryKey"`
	UserID    uint       `gorm:"not null;index"`
	TokenHash string     `gorm:"not null;uniqueIndex"`
	ExpiresAt time.Time  `gorm:"not null"`
	RevokedAt *time.Time // nil while the token is still usable
	CreatedAt time.Time
}
