package model

import "github.com/google/uuid"

type Member struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name     string
	Username string `gorm:"unique"`
	Password string
	TimeStamp
}
