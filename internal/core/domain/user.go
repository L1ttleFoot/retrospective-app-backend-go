package domain

import (
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

type User struct {
	ID           string
	TelegramID   *int64
	Username     string
	DisplayName  string
	Password     string
	AccessToken  string
	RefreshToken string
	Roles        []string
	IsGuest      bool
	CreatedAt    time.Time
}

type TelegramAuthData struct {
	ID        int64
	FirstName string
	LastName  string
	Username  string
}

func NewUser(
	id string,
	username string,
	displayName string,
	password string,
	accessToken string,
	refreshToken string,
	roles []string,
	isGuest bool,
) User {
	return User{
		ID:           id,
		Username:     username,
		DisplayName:  displayName,
		Password:     password,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Roles:        roles,
		IsGuest:      isGuest,
	}
}

func NewUserUninit(username string, password string) User {
	return User{ID: UninitId, Username: username, Password: password}
}

func (u *User) Validate() error {
	return nil
}

type UserPatch struct {
	Username    Nullable[string]
	DisplayName Nullable[string]
}

func NewUserPatch(
	username Nullable[string],
	displayName Nullable[string],
) UserPatch {
	return UserPatch{
		Username:    username,
		DisplayName: displayName,
	}
}

func (p *UserPatch) ValidatePatchUser() error {
	if p.Username.Set && p.Username.Value == nil {
		return fmt.Errorf("username is required: %w", core_errors.ErrInvalidArgument)
	}
	if p.DisplayName.Set && p.DisplayName.Value == nil {
		return fmt.Errorf("display name is required: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (u *User) ApplyPatch(patch UserPatch) {
	if patch.Username.Set {
		u.Username = *patch.Username.Value
	}

	if patch.DisplayName.Set {
		if patch.DisplayName.Value == nil {
			u.DisplayName = ""
		} else {
			u.DisplayName = *patch.DisplayName.Value
		}
	}
}
