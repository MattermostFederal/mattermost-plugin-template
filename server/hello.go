package main

import (
	"fmt"
	"net/http"

	"github.com/pkg/errors"
)

var errNotAuthorized = errors.New("hello needs a signed-in, active user")

func (p *Plugin) hello(userID string) (string, error) {
	if userID == "" {
		return "", errNotAuthorized
	}

	user, appErr := p.API.GetUser(userID)
	if appErr != nil {
		if appErr.StatusCode == http.StatusNotFound {
			return "", errNotAuthorized
		}
		return "", errors.Wrap(appErr, "failed to look up the user")
	}
	if user.DeleteAt != 0 {
		return "", errNotAuthorized
	}

	return fmt.Sprintf("Hello, @%s, from %s!", user.Username, manifest.Name), nil
}
