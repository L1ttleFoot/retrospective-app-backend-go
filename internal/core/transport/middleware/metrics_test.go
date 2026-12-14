package core_middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func requestsCount(t *testing.T, path string) float64 {
	t.Helper()

	families, err := prometheus.DefaultGatherer.Gather()
	require.NoError(t, err)

	for _, family := range families {
		if family.GetName() != "http_requests_total" {
			continue
		}
		for _, metric := range family.GetMetric() {
			labels := make(map[string]string)
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			if labels["path"] == path && labels["method"] == http.MethodGet && labels["status"] == "200" {
				return metric.GetCounter().GetValue()
			}
		}
	}

	return 0
}

func TestMetrics_UsesRoutePatternAsLabel(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/boards/{id}", func(w http.ResponseWriter, r *http.Request) {})

	handler := ChainMiddleware(mux, Metrics())

	const pattern = "GET /api/boards/{id}"

	before := requestsCount(t, pattern)

	req := httptest.NewRequest(http.MethodGet, "/api/boards/11111111-1111-1111-1111-111111111111", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	after := requestsCount(t, pattern)
	require.Equal(t, before+1, after, "путь в метрике должен быть шаблоном маршрута, а не URL с id")
}
