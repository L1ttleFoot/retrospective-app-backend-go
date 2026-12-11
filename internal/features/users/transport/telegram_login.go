package users_transport

import (
	"golang-clean-server/internal/core/domain"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type TelegramLoginRequest struct {
	ID        int64  `json:"id" validate:"required"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoURL  string `json:"photo_url"`
	AuthDate  int64  `json:"auth_date" validate:"required"`
	Hash      string `json:"hash" validate:"required"`
}

func (h *UsersHandler) TelegramLoginUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_response.NewResponseHandler(log, w)

	var request TelegramLoginRequest
	if err := core_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate telegram request")
		return
	}

	tgData := domain.TelegramAuthData{
		ID:        request.ID,
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Username:  request.Username,
		PhotoURL:  request.PhotoURL,
		AuthDate:  request.AuthDate,
		Hash:      request.Hash,
	}

	userDomain, err := h.usersService.LoginWithTelegram(ctx, tgData)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to login via telegram")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refreshToken",
		Value:    userDomain.RefreshToken,
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(core_service_tokens.RefreshTokenTTL.Seconds()),
	})

	response := LoginUserResponse{
		ID:          userDomain.ID,
		Username:    userDomain.Username,
		Roles:       userDomain.Roles,
		AccessToken: userDomain.AccessToken,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
