package main

import (
	"encoding/json"
	"net/http"

	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/pkg/errors"
)

const (
	apiPrefix           = "/api/v1"
	helloRoute          = apiPrefix + "/hello"
	maxRequestBodyBytes = 1 << 20
)

type helloResponse struct {
	Message string `json:"message"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	if p.serveMCPIfMatch(w, r) {
		return
	}

	p.apiRouter().ServeHTTP(w, r)
}

func (p *Plugin) apiRouter() http.Handler {
	p.routerOnce.Do(func() {
		api := http.NewServeMux()
		api.HandleFunc("GET "+helloRoute, p.handleHello)

		root := http.NewServeMux()
		root.Handle(apiPrefix+"/", requireUser(api))
		p.router = root
	})
	return p.router
}

func requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Mattermost-User-Id") == "" {
			writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "Sign in to Mattermost first."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (p *Plugin) handleHello(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("Mattermost-User-Id")
	message, err := p.hello(userID)
	if errors.Is(err, errNotAuthorized) {
		writeJSON(w, http.StatusForbidden, errorResponse{Error: "Only active users can do this."})
		return
	}
	if err != nil {
		p.API.LogError("Failed to answer the hello request", "user_id", userID, "err", err.Error())
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "Something went wrong. Try again, or ask a System Admin to check the server logs."})
		return
	}

	writeJSON(w, http.StatusOK, helloResponse{Message: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
