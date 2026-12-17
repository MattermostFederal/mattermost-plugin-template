package main

import (
	"context"

	"github.com/mattermost/mattermost-plugin-agents/v2/external/pluginmcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pkg/errors"
)

var errToolFailed = errors.New("something went wrong; ask a System Admin to check the server logs")

type HelloArgs struct{}

type HelloOutput struct {
	Message string `json:"message" jsonschema:"The greeting the plugin returns for the requesting user"`
}

func (p *Plugin) registerMCPTools(server *pluginmcp.Server) {
	pluginmcp.AddTool(server, &mcp.Tool{
		Name:        "hello",
		Description: "Return the plugin's greeting for the requesting user, the same text as the hello slash command.",
	}, p.helloTool)
}

func (p *Plugin) helloTool(ctx context.Context, _ *mcp.CallToolRequest, _ HelloArgs) (*mcp.CallToolResult, HelloOutput, error) {
	userID := pluginmcp.GetUserID(ctx)
	message, err := p.hello(userID)
	if errors.Is(err, errNotAuthorized) {
		return nil, HelloOutput{}, err
	}
	if err != nil {
		p.API.LogError("Failed to run the hello MCP tool", "user_id", userID, "err", err.Error())
		return nil, HelloOutput{}, errToolFailed
	}

	return nil, HelloOutput{Message: message}, nil
}
