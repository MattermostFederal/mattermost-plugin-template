package main

import (
	"net/http"
	"sync"

	"github.com/mattermost/mattermost-plugin-agents/v2/external/pluginmcp"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/pkg/errors"
)

type Plugin struct {
	plugin.MattermostPlugin

	configurationLock sync.RWMutex
	configuration     *configuration

	mcpSyncLock   sync.Mutex
	mcpServerLock sync.RWMutex
	mcpServer     *pluginmcp.Server
	mcpActive     bool

	routerOnce sync.Once
	router     http.Handler
}

func (p *Plugin) OnActivate() error {
	if err := p.API.RegisterCommand(getCommand()); err != nil {
		return errors.Wrap(err, "failed to register the slash command")
	}

	if err := p.startMCP(); err != nil {
		return errors.Wrap(err, "failed to start the MCP server")
	}

	return nil
}

func (p *Plugin) OnDeactivate() error {
	p.stopMCPServer()
	return nil
}
