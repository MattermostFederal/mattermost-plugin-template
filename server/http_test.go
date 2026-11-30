package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func serve(p *Plugin, method, path, userID string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if userID != "" {
		r.Header.Set("Mattermost-User-Id", userID)
	}
	w := httptest.NewRecorder()
	p.ServeHTTP(&plugin.Context{}, w, r)
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	var body T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

func TestHelloRouteMatchesTheSharedOperation(t *testing.T) {
	for _, userID := range []string{regularUserID, systemAdminID} {
		t.Run(userID, func(t *testing.T) {
			p, api := newTestPlugin(t)
			stubUsers(api)
			want, err := p.hello(userID)
			require.NoError(t, err)

			w := serve(p, http.MethodGet, helloRoute, userID)

			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, want, decode[helloResponse](t, w).Message)
		})
	}
}

func TestHelloRouteRefusesARequestWithoutASession(t *testing.T) {
	p, _ := newTestPlugin(t)

	w := serve(p, http.MethodGet, helloRoute, "")

	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "Sign in to Mattermost first.", decode[errorResponse](t, w).Error)
}

func TestHelloRouteForbidsADeactivatedUser(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	w := serve(p, http.MethodGet, helloRoute, deactivatedUserID)

	require.Equal(t, http.StatusForbidden, w.Code)
	require.Equal(t, "Only active users can do this.", decode[errorResponse](t, w).Error)
}

func TestHelloRouteLogsAndHidesALookupFailure(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)
	api.On("LogError", "Failed to answer the hello request", "user_id", brokenLookupID, "err", mock.Anything).Once()

	w := serve(p, http.MethodGet, helloRoute, brokenLookupID)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.NotContains(t, w.Body.String(), "database")
}

func TestHelloRouteAllowsOnlyGet(t *testing.T) {
	p, _ := newTestPlugin(t)

	w := serve(p, http.MethodPost, helloRoute, regularUserID)

	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
	require.Equal(t, http.MethodGet, w.Header().Get("Allow"))
}

func TestUnknownRouteIsNotFound(t *testing.T) {
	p, _ := newTestPlugin(t)

	require.Equal(t, http.StatusNotFound, serve(p, http.MethodGet, "/api/v1/nope", regularUserID).Code)
}
