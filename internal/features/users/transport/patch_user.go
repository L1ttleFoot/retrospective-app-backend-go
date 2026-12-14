package users_transport

import (
	"golang-clean-server/internal/core/domain"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	core_types "golang-clean-server/internal/core/transport/types"
	"net/http"
)

type PatchUserRequest struct {
	Username    core_types.Nullable[string] `json:"username"`
	DisplayName core_types.Nullable[string] `json:"displayName"`
}

type PatchUserResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

func (h *UsersHandler) PatchUser(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	claims := core_service_tokens.FromContext(ctx)

	var request PatchUserRequest

	if err := core_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	userPatch := userPatchFromRequest(request)

	userDomain, err := h.usersService.PatchUser(ctx, claims.UserID, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed tp patch user")
		return
	}

	response := PatchUserResponse{
		ID:          userDomain.ID,
		Username:    userDomain.Username,
		DisplayName: userDomain.DisplayName,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(
		request.Username.ToDomain(),
		request.DisplayName.ToDomain(),
	)
}
