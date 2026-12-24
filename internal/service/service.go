package service

import (
	"context"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/Ayushmangit/mirrormatev1/internal/store"
	"github.com/Ayushmangit/mirrormatev1/internal/store/cachex"
)

type Service struct {
	User interface {
		Register(ctx context.Context, payload domain.RegisterPayload) error
		Login(ctx context.Context, payload domain.LoginPayload) (string, error)
		Search(ctx context.Context, handle string, limit int) ([]domain.PublicUser, error)
		GetByHandle(ctx context.Context, handle string) (*domain.User, error)
	}
	Post interface {
		Create(ctx context.Context, payload domain.CreatePostPayload) error
		List(ctx context.Context, handle string, limit int, cursor *int64) (*domain.PostPage, error)
		Update(ctx context.Context, post *domain.Post) error
		ListDiscover(ctx context.Context, limit int, cursor *int64) (*domain.PostPage, error)
	}
	Follow interface {
		Follow(ctx context.Context, followerID int64, handle string) error
		UnFollow(ctx context.Context, followerID int64, handle string) error
	}
	Feed interface {
		List(ctx context.Context, limit int, user, cursor int64) (*domain.Page, error)
	}
	CareerPreference interface {
		Save(ctx context.Context, preference *domain.CareerPreference) error
		GetByUserID(ctx context.Context, userID int64) (*domain.CareerPreference, error)
	}
	Skill interface {
		Update(ctx context.Context, userID int64, payload domain.CreateSkillPayload) (*domain.Skill, error)
		Get(ctx context.Context, userID int64) (*domain.Skill, error)
	}
	Education interface {
		Create(ctx context.Context, userID int64, payload domain.CreateEducationPayload) (*domain.Education, error)
		List(ctx context.Context, userID int64) ([]domain.Education, error)
		Update(ctx context.Context, education *domain.Education) error
	}
	Employment interface {
		Create(ctx context.Context, userID int64, payload domain.CreateEmploymentPayload) (*domain.Employment, error)
		Get(ctx context.Context, employmentID, userID int64) (*domain.Employment, error)
		List(ctx context.Context, userID int64) ([]domain.Employment, error)
		Update(ctx context.Context, employmentID, userID int64, payload domain.CreateEmploymentPayload) (*domain.Employment, error)
		Delete(ctx context.Context, employmentID, userID int64) error
	}
	Company interface {
		Create(ctx context.Context, payload domain.CreateCompanyPayload) (*domain.Company, error)
		Search(ctx context.Context, query string, limit int) ([]domain.Company, error)
	}
}

type AuthConfig struct {
	Secret string
	Exp    time.Duration
	Iss    string
	Aud    string
}

func New(storage store.Storage, auth auth.Authenticator, authCfg AuthConfig, tl cachex.Storage) Service {
	return Service{
		User:             NewUserService(storage, auth, authCfg),
		Post:             NewPostService(storage),
		Follow:           NewFollowService(storage, tl),
		Feed:             NewFeedService(storage, tl),
		CareerPreference: NewCareerPreferenceService(storage),
		Skill:            NewSkillService(storage),
		Education:        NewEducationService(storage),
		Employment:       NewEmploymentService(storage),
		Company:          NewCompanyService(storage),
	}
}
