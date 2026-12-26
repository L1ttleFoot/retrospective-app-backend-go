package core_response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	core_errors "golang-clean-server/internal/core/errors"
	core_logger "golang-clean-server/internal/core/logger"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func errorResponse(t *testing.T, err error) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/messages", nil)
	ctx := core_logger.ToContext(req.Context(), &core_logger.Logger{Logger: zap.NewNop()})
	rr := httptest.NewRecorder()

	NewResponseHandler(core_logger.FromContext(ctx), rr).ErrorResponse(err, "failed to create message")

	return rr
}

func TestResponseHandler_ErrorResponse_LockedIs403(t *testing.T) {
	rr := errorResponse(t, fmt.Errorf("%w: доска заблокирована", core_errors.ErrLocked))

	require.Equal(t, http.StatusForbidden, rr.Code)

	var body map[string]string
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	require.Equal(t, "Доска заблокирована", body["error"])
}

func TestResponseHandler_ErrorResponse_ForbiddenStays403(t *testing.T) {
	rr := errorResponse(t, fmt.Errorf("%w: нет прав", core_errors.ErrForbidden))

	require.Equal(t, http.StatusForbidden, rr.Code)

	var body map[string]string
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	require.Equal(t, "Доступ запрещен", body["error"])
}
