package main

import (
	"net/http"
	"strings"

	"github.com/mattermost/mattermost-plugin-agents/v2/external/pluginmcp"
	"github.com/pkg/errors"
)

const mcpPath = "/mcp"

var (
	mcpNewServer = pluginmcp.NewServer

	mcpRegister = func(server *pluginmcp.Server) error {
		return server.Register()
	}

	mcpUnregister = func(server *pluginmcp.Server) error {
		return server.Unregister()
	}
)

func (p *Plugin) startMCP() error {
	p.mcpServerLock.Lock()
	p.mcpActive = true
	p.mcpServerLock.Unlock()

	return p.syncMCPServer()
}

func (p *Plugin) syncMCPServer() error {
	p.mcpSyncLock.Lock()
	defer p.mcpSyncLock.Unlock()

	enabled := p.getConfiguration().EnableMCP

	p.mcpServerLock.Lock()
	if !p.mcpActive || enabled == (p.mcpServer != nil) {
		p.mcpServerLock.Unlock()
		return nil
	}
	if !enabled {
		server := p.mcpServer
		p.mcpServer = nil
		p.mcpServerLock.Unlock()
		p.unregisterMCPServerBestEffort(server)
		return nil
	}
	server, err := p.newMCPServer()
	if err != nil {
		p.mcpServerLock.Unlock()
		return err
	}
	p.mcpServer = server
	p.mcpServerLock.Unlock()

	p.registerMCPServerBestEffort(server)
	return nil
}

func (p *Plugin) stopMCPServer() {
	p.mcpSyncLock.Lock()
	defer p.mcpSyncLock.Unlock()

	p.mcpServerLock.Lock()
	server := p.mcpServer
	p.mcpServer = nil
	p.mcpActive = false
	p.mcpServerLock.Unlock()

	if server != nil {
		p.unregisterMCPServerBestEffort(server)
	}
}

func (p *Plugin) newMCPServer() (*pluginmcp.Server, error) {
	if manifest.Id == "" || manifest.Version == "" || strings.TrimSpace(manifest.Name) == "" {
		return nil, errors.New("the manifest is missing an id, a version or a name")
	}

	server := mcpNewServer(p.API, pluginmcp.Config{
		PluginID:       manifest.Id,
		Name:           manifest.Name + " MCP",
		Path:           mcpPath,
		ExposeExternal: false,
		Version:        manifest.Version,
	})

	p.registerMCPTools(server)
	return server, nil
}

func (p *Plugin) registerMCPServerBestEffort(server *pluginmcp.Server) {
	if err := mcpRegister(server); err != nil {
		p.API.LogWarn("MCP registration unavailable; continuing", "err", err.Error())
	}
}

func (p *Plugin) unregisterMCPServerBestEffort(server *pluginmcp.Server) {
	if err := mcpUnregister(server); err != nil {
		p.API.LogWarn("MCP unregister failed; continuing", "err", err.Error())
	}
}

func (p *Plugin) serveMCPIfMatch(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != mcpPath && !strings.HasPrefix(r.URL.Path, mcpPath+"/") {
		return false
	}

	if !p.getConfiguration().EnableMCP {
		http.Error(w, "Offer tools to Agents is off.", http.StatusForbidden)
		return true
	}

	server := p.currentMCPServer()
	if server == nil {
		http.Error(w, "Not ready.", http.StatusServiceUnavailable)
		return true
	}

	server.ServeHTTP(w, r)
	return true
}

func (p *Plugin) currentMCPServer() *pluginmcp.Server {
	p.mcpServerLock.RLock()
	defer p.mcpServerLock.RUnlock()

	return p.mcpServer
}
