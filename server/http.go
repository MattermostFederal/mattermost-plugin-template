package main

import (
	"encoding/json"
	"net/http"

	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/pkg/errors"
)

const helloRoute = "/api/v1/hello"

type helloResponse struct {
	Message string `json:"message"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (p *Plugin) ServeHTTP(_ *plugin.Context, w http.ResponseWriter, r *http.Request) {
	if p.serveMCPIfMatch(w, r) {
		return
	}

	switch r.URL.Path {
	case helloRoute:
		p.handleHello(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (p *Plugin) handleHello(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "Use GET."})
		return
	}

	userID := r.Header.Get("Mattermost-User-Id")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Error: "Sign in to Mattermost first."})
		return
	}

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
