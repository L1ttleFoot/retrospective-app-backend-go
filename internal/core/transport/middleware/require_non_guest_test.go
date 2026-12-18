package core_middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newProtectedRequest(claims *core_service_tokens.TokenClaims) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/boards", nil)
	ctx := core_logger.ToContext(req.Context(), &core_logger.Logger{Logger: zap.NewNop()})
	if claims != nil {
		ctx = core_service_tokens.WithClaims(ctx, claims)
	}
	return req.WithContext(ctx)
}

func TestRequireNonGuest_DeniesGuest(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := RequireNonGuest()(next)
	req := newProtectedRequest(&core_service_tokens.TokenClaims{UserID: "g1", Roles: []string{"USER"}, IsGuest: true})
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusForbidden, rr.Code)
	require.False(t, nextCalled)
}

func TestRequireNonGuest_AllowsUser(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := RequireNonGuest()(next)
	req := newProtectedRequest(&core_service_tokens.TokenClaims{UserID: "u1", Roles: []string{"USER"}, IsGuest: false})
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.True(t, nextCalled)
}

func TestRequireNonGuest_NoClaims(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := RequireNonGuest()(next)
	req := newProtectedRequest(nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusForbidden, rr.Code)
	require.False(t, nextCalled)
}
