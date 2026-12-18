package core_middleware

import (
	core_errors "golang-clean-server/internal/core/errors"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

func RequireNonGuest() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			responseHandler := core_response.NewResponseHandler(log, w)

			claims := core_service_tokens.FromContextOptional(ctx)

			if claims == nil || claims.IsGuest {
				responseHandler.ErrorResponse(core_errors.ErrForbidden, "guests are not allowed")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
