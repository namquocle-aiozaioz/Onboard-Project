package service

import (
	"context"

	"github.com/onboard-project1/internal/model"
	"github.com/onboard-project1/internal/repo"
)

type MemberService struct {
	memberRepo *repo.MemberRepository
}

func NewMemberService(memberRepo *repo.MemberRepository) *MemberService {
	return &MemberService{
		memberRepo: memberRepo,
	}
}

func (s *MemberService) FindAll(ctx context.Context) ([]model.Member, error) {
	return s.memberRepo.FindAll(ctx)
}
