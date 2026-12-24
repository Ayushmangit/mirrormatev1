package store

import (
	"context"
	"database/sql"
	"time"

	domain "github.com/Ayushmangit/mirrormatev1/internal/Domain"
)

const context_timeout_duration = 10 * time.Second

type Storage struct {
	User interface {
		Create(ctx context.Context, user *domain.User) error
		GetByEmail(ctx context.Context, email string) (*domain.User, error)
		GetByID(ctx context.Context, id int64) (*domain.User, error)
		SearchByHandle(ctx context.Context, handle string, limit int) ([]domain.PublicUser, error)
		GetByHandle(ctx context.Context, handle string) (*domain.User, error)
	}
	Post interface {
		Create(ctx context.Context, post *domain.Post) error
		List(ctx context.Context, handle string, limit int, cursor *int64) (*domain.PostPage, error)
		Update(ctx context.Context, post *domain.Post) error
		ListDiscover(ctx context.Context, limit int, cursor *int64) (*domain.PostPage, error)
	}
	Follow interface {
		Follow(ctx context.Context, followerID int64, handle string) error
		UnFollow(ctx context.Context, followerID int64, handle string) error
	}
	Feed interface {
		List(ctx context.Context, ids []int64, limit int, cursor int64) (*domain.Page, error)
	}
	CareerPreference interface {
		Create(ctx context.Context, preference *domain.CareerPreference) error
		GetByUserID(ctx context.Context, userID int64) (*domain.CareerPreference, error)
		Update(ctx context.Context, preference *domain.CareerPreference) error
	}
	Skill interface {
		Upsert(ctx context.Context, skill *domain.Skill) error
		GetByUserID(ctx context.Context, userID int64) (*domain.Skill, error)
	}
	Education interface {
		Create(ctx context.Context, education *domain.Education) error
		Update(ctx context.Context, education *domain.Education) error
		ListByUserID(ctx context.Context, userID int64) ([]domain.Education, error)
	}
	Company interface {
		Create(ctx context.Context, company *domain.Company) error
		Update(ctx context.Context, company *domain.Company) error
		GetByID(ctx context.Context, companyID int64) (*domain.Company, error)
		Search(ctx context.Context, query string, limit int) ([]domain.Company, error)
	}
	Employment interface {
		Create(ctx context.Context, employment *domain.Employment) error
		GetByID(ctx context.Context, employmentID, userID int64) (*domain.Employment, error)
		ListByUserID(ctx context.Context, userID int64) ([]domain.Employment, error)
		Update(ctx context.Context, employment *domain.Employment) error
		Delete(ctx context.Context, employmentID, userID int64) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		User:             NewUserStore(db),
		Post:             NewPostStore(db),
		Follow:           NewFollowStore(db),
		Feed:             NewFeedStore(db),
		CareerPreference: NewCareerPreferenceStore(db),
		Skill:            NewSkillStore(db),
		Education:        NewEducationStore(db),
		Company:          NewCompanyStore(db),
		Employment:       NewEmploymentStore(db),
	}
}
