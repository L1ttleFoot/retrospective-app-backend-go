package user_repository

import "golang-clean-server/internal/core/domain"

type UserModel struct {
	ID          string
	Username    string
	DisplayName string
	Password    string
	IsGuest     bool
}

func (m UserModel) userModelToDomain() domain.User {
	return domain.NewUser(
		m.ID,
		m.Username,
		m.DisplayName,
		"",
		"",
		"",
		nil,
		m.IsGuest,
	)
}
