package users_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type RefreshTokensResponse struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	Roles       []string `json:"roles"`
	AccessToken string   `json:"token"`
	IsGuest     bool     `json:"isGuest"`
}

func (h *UsersHandler) RefreshTokens(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	cookie, err := r.Cookie("refreshToken")
	if err != nil {
		responseHandler.ErrorResponse(err, "Refresh token cookie missing")
		return
	}

	refreshToken := cookie.Value

	userDomain, err := h.usersService.RefreshTokens(ctx, refreshToken)
	if err != nil {
		responseHandler.ErrorResponse(err, "refresh tokens error")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refreshToken",
		Value:    userDomain.RefreshToken,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(core_service_tokens.RefreshTokenTTL.Seconds()),
	})

	response := RefreshTokensResponse{
		ID:          userDomain.ID,
		Username:    userDomain.Username,
		DisplayName: userDomain.DisplayName,
		Roles:       userDomain.Roles,
		AccessToken: userDomain.AccessToken,
		IsGuest:     userDomain.IsGuest,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
