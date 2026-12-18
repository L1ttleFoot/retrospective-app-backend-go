package users_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type TelegramLoginRequest struct {
	IDToken string `json:"id_token" validate:"required"`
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

	userDomain, err := h.usersService.LoginWithTelegram(ctx, request.IDToken)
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
		DisplayName: userDomain.DisplayName,
		Roles:       userDomain.Roles,
		AccessToken: userDomain.AccessToken,
		IsGuest:     userDomain.IsGuest,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
