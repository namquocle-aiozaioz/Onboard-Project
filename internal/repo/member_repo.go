package repo

import (
	"context"

	"github.com/onboard-project1/internal/model"
	"gorm.io/gorm"
)

type MemberRepository struct {
	DB *gorm.DB
}

func NewMemberRepository(db *gorm.DB) *MemberRepository {
	return &MemberRepository{DB: db}
}

func (r *MemberRepository) FindAll(ctx context.Context) ([]model.Member, error) {
	var members []model.Member

	err := r.DB.WithContext(ctx).Find(&members).Error
	if err != nil {
		return nil, err
	}

	return members, nil
}
