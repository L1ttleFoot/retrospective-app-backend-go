package admin_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type RoleResponse struct {
	ID         int    `json:"id"`
	Role       string `json:"role"`
	UsersCount int    `json:"usersCount"`
}

type GetRolesResponse struct {
	Roles []RoleResponse `json:"roles"`
}

func (h *AdminHandler) GetRoles(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	roleDomains, err := h.adminService.GetRoles(ctx, claims.UserID)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get roles")
		return
	}

	rolesResponse := make([]RoleResponse, 0, len(roleDomains))

	for _, r := range roleDomains {

		rolesResponse = append(rolesResponse, RoleResponse{
			ID:         r.ID,
			Role:       r.Role,
			UsersCount: r.UsersCount,
		})

	}

	response := GetRolesResponse{
		Roles: rolesResponse,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
