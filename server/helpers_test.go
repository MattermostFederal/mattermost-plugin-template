package main

import (
	"net/http"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
)

const (
	regularUserID     = "regularuserid"
	systemAdminID     = "systemadminid"
	deactivatedUserID = "deactivateduserid"
	missingUserID     = "missinguserid"
	brokenLookupID    = "brokenlookupid"
)

func newTestPlugin(t *testing.T) (*Plugin, *plugintest.API) {
	t.Helper()
	api := &plugintest.API{}
	t.Cleanup(func() { api.AssertExpectations(t) })
	p := &Plugin{}
	p.SetAPI(api)
	return p, api
}

func stubUsers(api *plugintest.API) {
	api.On("GetUser", regularUserID).Return(&model.User{Id: regularUserID, Username: "alice", Roles: model.SystemUserRoleId}, nil).Maybe()
	api.On("GetUser", systemAdminID).Return(&model.User{Id: systemAdminID, Username: "sysadmin", Roles: model.SystemAdminRoleId + " " + model.SystemUserRoleId}, nil).Maybe()
	api.On("GetUser", deactivatedUserID).Return(&model.User{Id: deactivatedUserID, Username: "gone", DeleteAt: 1}, nil).Maybe()
	api.On("GetUser", missingUserID).Return(nil, model.NewAppError("GetUser", "app.user.missing.app_error", nil, "", http.StatusNotFound)).Maybe()
	api.On("GetUser", brokenLookupID).Return(nil, model.NewAppError("GetUser", "app.user.get.app_error", nil, "database is down", http.StatusInternalServerError)).Maybe()
}
