package admin_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type UserResponse struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	IsGuest     bool     `json:"isGuest"`
	Roles       []string `json:"roles"`
}

type GetUsersResponse struct {
	Users []UserResponse `json:"users"`
}

func (h *AdminHandler) GetUsers(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	userDomains, err := h.adminService.GetUsers(ctx, claims.UserID)
	if err != nil {
		responseHandler.ErrorResponse(err, "")
		return
	}

	usersResponse := make([]UserResponse, 0, len(userDomains))

	for _, u := range userDomains {

		usersResponse = append(usersResponse, UserResponse{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			IsGuest:     u.IsGuest,
			Roles:       u.Roles,
		})

	}

	response := GetUsersResponse{
		Users: usersResponse,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
