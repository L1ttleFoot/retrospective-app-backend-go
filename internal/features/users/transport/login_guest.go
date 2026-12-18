package users_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type LoginGuestRequest struct {
	DisplayName string `json:"displayName" validate:"required"`
}

type LoginGuestResponse struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	AccessToken string   `json:"token"`
	Roles       []string `json:"roles"`
	IsGuest     bool     `json:"isGuest"`
}

func (h *UsersHandler) LoginGuest(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	var request LoginGuestRequest

	if err := core_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	userDomain, err := h.usersService.LoginGuest(ctx, request.DisplayName)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to login as a guest")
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

	response := LoginGuestResponse{
		ID:          userDomain.ID,
		Username:    userDomain.Username,
		DisplayName: userDomain.DisplayName,
		Roles:       userDomain.Roles,
		IsGuest:     userDomain.IsGuest,
		AccessToken: userDomain.AccessToken,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
