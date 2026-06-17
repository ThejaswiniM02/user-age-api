package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	dbsqlc "user-age-api/db/sqlc"
	"user-age-api/internal/models"
	"user-age-api/internal/repository"
)

var ErrUserNotFound = errors.New("user not found")

const dateLayout = "2006-01-02"

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context, page, pageSize int) (models.ListUsersResponse, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dateLayout, req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserWithAgeResponse{}, ErrUserNotFound
		}
		return models.UserWithAgeResponse{}, err
	}

	return toUserWithAgeResponse(user), nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dateLayout, req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserResponse{}, ErrUserNotFound
		}
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	// Check existence first so we can return a 404 rather than a silent no-op.
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}

	return s.repo.Delete(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context, page, pageSize int) (models.ListUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	users, err := s.repo.List(ctx, int32(pageSize), int32(offset))
	if err != nil {
		return models.ListUsersResponse{}, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return models.ListUsersResponse{}, err
	}

	data := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		data = append(data, toUserWithAgeResponse(u))
	}

	return models.ListUsersResponse{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		TotalCount: total,
	}, nil
}

func toUserResponse(u dbsqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  u.Dob.Time.Format(dateLayout),
	}
}

func toUserWithAgeResponse(u dbsqlc.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		Dob:  u.Dob.Time.Format(dateLayout),
		Age:  CalculateAge(u.Dob.Time, time.Now()),
	}

}
