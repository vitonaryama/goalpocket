package services

import (
	"errors"
	"strings"

	"goalpocket-backend/models"
	"goalpocket-backend/repositories"

	"gorm.io/gorm"
)

type UserService struct {
	userRepo     *repositories.UserRepository
	reminderRepo *repositories.ReminderRepository
}

func NewUserService(userRepo *repositories.UserRepository, reminderRepo *repositories.ReminderRepository) *UserService {
	return &UserService{
		userRepo:     userRepo,
		reminderRepo: reminderRepo,
	}
}

func (s *UserService) GetProfile(userID uint64) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateProfile(userID uint64, name, email string) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if email != user.Email {
		if existing, err := s.userRepo.FindByEmail(email); err == nil && existing.ID != user.ID {
			return nil, ErrEmailExists
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	user.Name = name
	user.Email = email
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetReminder(userID uint64) (*models.SavingsReminder, error) {
	rem, err := s.reminderRepo.FindByUser(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return &models.SavingsReminder{
				UserID:    userID,
				IsEnabled: false,
				Frequency: "monthly",
			}, nil
		}
		return nil, err
	}
	return rem, nil
}

func (s *UserService) UpdateReminder(userID uint64, isEnabled bool, frequency string, reminderTime *string) (*models.SavingsReminder, error) {
	rem := &models.SavingsReminder{
		UserID:       userID,
		IsEnabled:    isEnabled,
		Frequency:    frequency,
		ReminderTime: reminderTime,
	}
	if err := s.reminderRepo.Upsert(rem); err != nil {
		return nil, err
	}
	return s.reminderRepo.FindByUser(userID)
}
