package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/mattermost/mattermost-plugin-agents/v2/external/pluginmcp"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	agentsPluginID = "mattermost-ai"
	mcpToolPrefix  = "com_mattermost_plugin-template__"
)

type mcpStub struct {
	registered    []*pluginmcp.Server
	unregistered  []*pluginmcp.Server
	registerErr   error
	unregisterErr error
}

func stubMCP(t *testing.T) *mcpStub {
	t.Helper()
	stub := &mcpStub{}
	origRegister, origUnregister := mcpRegister, mcpUnregister
	mcpRegister = func(server *pluginmcp.Server) error {
		stub.registered = append(stub.registered, server)
		return stub.registerErr
	}
	mcpUnregister = func(server *pluginmcp.Server) error {
		stub.unregistered = append(stub.unregistered, server)
		return stub.unregisterErr
	}
	t.Cleanup(func() {
		mcpRegister, mcpUnregister = origRegister, origUnregister
	})
	return stub
}

func newMCPTestPlugin(t *testing.T) (*Plugin, *plugintest.API) {
	t.Helper()
	p, api := newTestPlugin(t)
	stubUsers(api)
	p.setConfiguration(&configuration{EnableMCP: true})
	require.NoError(t, p.startMCP())
	require.NotNil(t, p.currentMCPServer())
	return p, api
}

type headerTransport struct {
	headers map[string]string
}

func (h headerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	for name, value := range h.headers {
		clone.Header.Set(name, value)
	}
	return http.DefaultTransport.RoundTrip(clone)
}

func mcpSession(t *testing.T, p *Plugin, userID string) *mcp.ClientSession {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.ServeHTTP(&plugin.Context{}, w, r)
	}))
	t.Cleanup(server.Close)

	headers := map[string]string{"Mattermost-Plugin-ID": agentsPluginID}
	if userID != "" {
		headers["X-Mattermost-UserID"] = userID
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0.0.1"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:             server.URL + mcpPath,
		HTTPClient:           &http.Client{Transport: headerTransport{headers}},
		DisableStandaloneSSE: true,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func callHello(t *testing.T, p *Plugin, userID string) *mcp.CallToolResult {
	t.Helper()
	result, err := mcpSession(t, p, userID).CallTool(context.Background(), &mcp.CallToolParams{
		Name:      mcpToolPrefix + "hello",
		Arguments: map[string]any{},
	})
	require.NoError(t, err)
	return result
}

func resultText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	require.NotEmpty(t, result.Content)
	text, ok := result.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	return text.Text
}

func serveMCP(p *Plugin, method, pluginID string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, mcpPath, strings.NewReader("{}"))
	r.Header.Set("Content-Type", "application/json")
	if pluginID != "" {
		r.Header.Set("Mattermost-Plugin-ID", pluginID)
	}
	w := httptest.NewRecorder()
	p.ServeHTTP(&plugin.Context{}, w, r)
	return w
}

func TestOnActivateRegistersTheCommandAndLeavesMCPOffByDefault(t *testing.T) {
	stub := stubMCP(t)
	p, api := newTestPlugin(t)
	api.On("RegisterCommand", mock.AnythingOfType("*model.Command")).Return(nil).Once()

	require.NoError(t, p.OnActivate())

	require.Nil(t, p.currentMCPServer())
	require.Empty(t, stub.registered)
}

func TestOnActivateStartsMCPWhenEnabled(t *testing.T) {
	stub := stubMCP(t)
	p, api := newTestPlugin(t)
	p.setConfiguration(&configuration{EnableMCP: true})
	api.On("RegisterCommand", mock.Anything).Return(nil).Once()

	require.NoError(t, p.OnActivate())

	require.NotNil(t, p.currentMCPServer())
	require.Equal(t, []*pluginmcp.Server{p.currentMCPServer()}, stub.registered)
}

func TestOnActivateFailsWhenTheCommandCannotRegister(t *testing.T) {
	stub := stubMCP(t)
	p, api := newTestPlugin(t)
	p.setConfiguration(&configuration{EnableMCP: true})
	api.On("RegisterCommand", mock.Anything).Return(errors.New("no command")).Once()

	require.EqualError(t, p.OnActivate(), "failed to register the slash command: no command")
	require.Nil(t, p.currentMCPServer())
	require.Empty(t, stub.registered)
}

func TestOnActivateFailsOnAnIncompleteManifest(t *testing.T) {
	stub := stubMCP(t)
	origManifest := manifest
	manifest = &model.Manifest{Id: origManifest.Id, Name: origManifest.Name}
	t.Cleanup(func() { manifest = origManifest })
	p, api := newTestPlugin(t)
	p.setConfiguration(&configuration{EnableMCP: true})
	api.On("RegisterCommand", mock.Anything).Return(nil).Once()

	require.EqualError(t, p.OnActivate(), "failed to start the MCP server: the manifest is missing an id, a version or a name")
	require.Empty(t, stub.registered)
}

func TestActivationSucceedsWhenRegistrationFails(t *testing.T) {
	stub := stubMCP(t)
	stub.registerErr = errors.New("agents is down")
	p, api := newTestPlugin(t)
	p.setConfiguration(&configuration{EnableMCP: true})
	api.On("RegisterCommand", mock.Anything).Return(nil).Once()
	api.On("LogWarn", "MCP registration unavailable; continuing", "err", "agents is down").Once()

	require.NoError(t, p.OnActivate())
	require.NotNil(t, p.currentMCPServer())
}

func TestOnDeactivateUnregistersAndStopsLaterSyncs(t *testing.T) {
	stub := stubMCP(t)
	p, _ := newMCPTestPlugin(t)
	server := p.currentMCPServer()

	require.NoError(t, p.OnDeactivate())
	require.Equal(t, []*pluginmcp.Server{server}, stub.unregistered)
	require.Nil(t, p.currentMCPServer())

	require.NoError(t, p.syncMCPServer())
	require.Nil(t, p.currentMCPServer())
	require.Len(t, stub.registered, 1)
}

func TestOnDeactivateWithoutAServerUnregistersNothing(t *testing.T) {
	stub := stubMCP(t)
	p, _ := newTestPlugin(t)

	require.NoError(t, p.OnDeactivate())
	require.Empty(t, stub.unregistered)
}

func TestUnregisterFailureIsLoggedNotReturned(t *testing.T) {
	stub := stubMCP(t)
	stub.unregisterErr = errors.New("agents is gone")
	p, api := newMCPTestPlugin(t)
	api.On("LogWarn", "MCP unregister failed; continuing", "err", "agents is gone").Once()

	require.NoError(t, p.OnDeactivate())
}

func TestSyncMCPServerDoesNothingBeforeActivation(t *testing.T) {
	stub := stubMCP(t)
	p, _ := newTestPlugin(t)
	p.setConfiguration(&configuration{EnableMCP: true})

	require.NoError(t, p.syncMCPServer())
	require.Nil(t, p.currentMCPServer())
	require.Empty(t, stub.registered)
}

func TestTurningTheSettingOffAndOnReplacesTheServer(t *testing.T) {
	stub := stubMCP(t)
	p, _ := newMCPTestPlugin(t)
	first := p.currentMCPServer()

	p.setConfiguration(&configuration{EnableMCP: false})
	require.NoError(t, p.syncMCPServer())
	require.Nil(t, p.currentMCPServer())
	require.Equal(t, []*pluginmcp.Server{first}, stub.unregistered)

	p.setConfiguration(&configuration{EnableMCP: true})
	require.NoError(t, p.syncMCPServer())
	second := p.currentMCPServer()
	require.NotNil(t, second)
	require.NotSame(t, first, second)
	require.Equal(t, []*pluginmcp.Server{first, second}, stub.registered)
}

func TestSyncMCPServerIsIdempotent(t *testing.T) {
	stub := stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	require.NoError(t, p.syncMCPServer())
	require.Len(t, stub.registered, 1)
}

func TestMCPAnswersForbiddenWhileTheSettingIsOff(t *testing.T) {
	p, _ := newTestPlugin(t)

	w := serveMCP(p, http.MethodPost, agentsPluginID)

	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, w.Body.String(), "Offer tools to Agents is off.")
}

func TestMCPAnswersUnavailableWhenOnButNotYetStarted(t *testing.T) {
	p, _ := newTestPlugin(t)
	p.setConfiguration(&configuration{EnableMCP: true})

	w := serveMCP(p, http.MethodPost, agentsPluginID)

	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	require.Contains(t, w.Body.String(), "Not ready.")
}

func TestMCPRouteAcceptsPostWithoutAUserSession(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	w := serveMCP(p, http.MethodPost, agentsPluginID)

	require.NotEqual(t, http.StatusMethodNotAllowed, w.Code)
	require.NotEqual(t, http.StatusNotFound, w.Code)
	require.NotEqual(t, http.StatusUnauthorized, w.Code)
}

func TestMCPRefusesCallersOtherThanTheAgentsPlugin(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	for _, pluginID := range []string{"", "some-other-plugin"} {
		require.Equal(t, http.StatusForbidden, serveMCP(p, http.MethodPost, pluginID).Code, pluginID)
	}
}

func TestMCPSubpathsRouteToTheServer(t *testing.T) {
	p, _ := newTestPlugin(t)

	r := httptest.NewRequest(http.MethodPost, mcpPath+"/anything", nil)
	w := httptest.NewRecorder()
	p.ServeHTTP(&plugin.Context{}, w, r)

	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, w.Body.String(), "Offer tools to Agents is off.")
}

func TestMCPListsTheHelloTool(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	listed, err := mcpSession(t, p, regularUserID).ListTools(context.Background(), nil)

	require.NoError(t, err)
	require.Len(t, listed.Tools, 1)
	require.Equal(t, mcpToolPrefix+"hello", listed.Tools[0].Name)
}

func TestMCPHelloMatchesTheSlashCommand(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	for _, userID := range []string{regularUserID, systemAdminID} {
		t.Run(userID, func(t *testing.T) {
			result := callHello(t, p, userID)
			require.False(t, result.IsError)

			out, ok := result.StructuredContent.(map[string]any)
			require.True(t, ok)
			require.Equal(t, runCommand(t, p, userID, "/template hello"), out["message"])
		})
	}
}

func TestMCPToolsRefuseAnAbsentUserID(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	result := callHello(t, p, "")

	require.True(t, result.IsError)
	require.Contains(t, resultText(t, result), errNotAuthorized.Error())
}

func TestMCPToolsRefuseADeactivatedUser(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)

	result := callHello(t, p, deactivatedUserID)

	require.True(t, result.IsError)
	require.Contains(t, resultText(t, result), errNotAuthorized.Error())
}

func TestMCPToolsLogAndHideALookupFailure(t *testing.T) {
	stubMCP(t)
	p, api := newMCPTestPlugin(t)
	api.On("LogError", "Failed to run the hello MCP tool", "user_id", brokenLookupID, "err", mock.Anything).Once()

	result := callHello(t, p, brokenLookupID)

	require.True(t, result.IsError)
	require.Equal(t, errToolFailed.Error(), resultText(t, result))
}

func TestMCPServerStaysOffTheAgentsExternalAggregate(t *testing.T) {
	stubMCP(t)
	var configs []pluginmcp.Config
	origNewServer := mcpNewServer
	mcpNewServer = func(api pluginmcp.PluginAPI, config pluginmcp.Config) *pluginmcp.Server {
		configs = append(configs, config)
		return origNewServer(api, config)
	}
	t.Cleanup(func() { mcpNewServer = origNewServer })

	newMCPTestPlugin(t)

	require.Len(t, configs, 1)
	require.False(t, configs[0].ExposeExternal)
}

func TestMCPRefusesAnOversizedBody(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)
	r := httptest.NewRequest(http.MethodPost, mcpPath, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":"`+strings.Repeat("x", maxRequestBodyBytes)+`"}}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("Mattermost-Plugin-ID", agentsPluginID)
	r.Header.Set("X-Mattermost-UserID", regularUserID)
	w := httptest.NewRecorder()

	p.ServeHTTP(&plugin.Context{}, w, r)

	require.Equal(t, http.StatusRequestEntityTooLarge, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "exceeds "+strconv.Itoa(maxRequestBodyBytes)+" bytes", "the 413 must come from the plugin's cap, not the SDK's larger default")
}
