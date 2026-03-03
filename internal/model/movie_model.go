package model

import "github.com/google/uuid"

type Movie struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name      string
	Star      int
	Actor     string
	CreatedBy uuid.UUID
	Member    Member `gorm:"foreignKey:CreatedBy"`
	TimeStamp
}
