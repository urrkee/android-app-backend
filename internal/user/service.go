package user

import (
	"errors"
	"net/mail"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func IsValidPassword(password string) bool {
	if len(password) < 8 || len(password) > 32 {
		return false
	}

	var (
		hasUpper   = regexp.MustCompile(`[A-Z]`).MatchString(password)
		hasLower   = regexp.MustCompile(`[a-z]`).MatchString(password)
		hasDigit   = regexp.MustCompile(`[0-9]`).MatchString(password)
		hasSpecial = regexp.MustCompile(`[!@#\$%\^&\*]`).MatchString(password)
	)

	return hasUpper && hasLower && hasDigit && hasSpecial
}

func isValidName(name string) bool {
	return regexp.MustCompile(`^[a-zA-Z]+$`).MatchString(name)
}

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (s *Service) CreateUser(user User) (int64, error) {
	if user.Name == "" || user.LastName == "" || user.Email == "" || user.Password == "" {
		return 0, ErrInvalidInput
	}
	if !isValidEmail(user.Email) {
		return 0, ErrInvalidInput
	}

	if !IsValidPassword(user.Password) {
		return 0, ErrInvalidPassword
	}
	if !isValidName(user.Name) || !isValidName(user.LastName) {
		return 0, ErrInvalidInput
	}
	hash, err := HashPassword(user.Password)
	if err != nil {
		return 0, err
	}

	user.Password = hash

	userID, err := s.repo.CreateUser(user)
	if err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			return 0, err
		}
		return 0, err
	}
	return userID, err
}

func (s *Service) GetUserInfo(token int) (*UserResponse, error) {
	if token == 0 {
		return nil, ErrAuthFailed
	}
	user, err := s.repo.GetUserInfo(token)
	if err != nil {
		return nil, err
	}
	return user, err
}

func (s *Service) FindUserEmailPass(email string, pass string) (*User, error) {
	if email == "" || pass == "" || !isValidEmail(email) {
		return nil, ErrInvalidInput
	}
	if !IsValidPassword(pass) {
		return nil, ErrInvalidPassword
	}

	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrAuthFailed
		}
		return nil, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(pass))
	if err != nil {
		return nil, ErrAuthFailed
	}

	return user, nil
}

func (s *Service) DeleteUser(id int) error {
	if id <= 0 {
		return ErrInvalidInput
	}
	return s.repo.DeleteUser(id)
}

func (s *Service) UpdateUser(user User) error {
	if user.Name == "" || user.LastName == "" || user.Email == "" {
		return ErrInvalidInput
	}
	if !isValidEmail(user.Email) {
		return ErrInvalidInput
	}
	if !isValidName(user.Name) || !isValidName(user.LastName) {
		return ErrInvalidInput
	}

	return s.repo.UpdateUser(user)

}

func (s *Service) UpdateUserPassword(userID int, password string) error {
	if userID == 0 || password == "" {
		return ErrInvalidInput
	}
	if !IsValidPassword(password) {
		return ErrInvalidPassword
	}
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.repo.UpdateUserPassword(userID, hashedPassword)
}
