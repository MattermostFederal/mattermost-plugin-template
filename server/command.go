package main

import (
	"fmt"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
	"github.com/pkg/errors"
)

const (
	commandTrigger = "template"
	helpDocsPath   = "/public/help/docs.html"
)

func getCommand() *model.Command {
	return &model.Command{
		Trigger:          commandTrigger,
		AutoComplete:     true,
		AutoCompleteDesc: manifest.Name + " commands",
		AutoCompleteHint: "[subcommand]",
		AutocompleteData: getAutocompleteData(),
		DisplayName:      manifest.Name,
	}
}

func getAutocompleteData() *model.AutocompleteData {
	root := model.NewAutocompleteData(commandTrigger, "[subcommand]", manifest.Name+" commands")
	root.AddCommand(model.NewAutocompleteData("hello", "", "Get a greeting from the plugin"))
	root.AddCommand(model.NewAutocompleteData("help", "", "List the subcommands and link to the documentation"))
	root.AddCommand(model.NewAutocompleteData("docs", "", "Open the self-hosted documentation"))
	return root
}

func (p *Plugin) ExecuteCommand(_ *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
	fields := strings.Fields(args.Command)
	if len(fields) < 2 {
		return ephemeralResponse(helpText(args.SiteURL)), nil
	}

	switch fields[1] {
	case "hello":
		return p.executeHello(args, fields[2:]), nil
	case "help":
		return ephemeralResponse(helpText(args.SiteURL)), nil
	case "docs":
		return ephemeralResponse(docsLinkText(args.SiteURL)), nil
	default:
		return ephemeralResponse(fmt.Sprintf("Unknown subcommand. Run `/%s help` to see the subcommands.", commandTrigger)), nil
	}
}

func (p *Plugin) executeHello(args *model.CommandArgs, params []string) *model.CommandResponse {
	if len(params) > 0 {
		return ephemeralResponse(fmt.Sprintf("`/%s hello` takes no arguments.", commandTrigger))
	}

	message, err := p.hello(args.UserId)
	if errors.Is(err, errNotAuthorized) {
		return ephemeralResponse("Only signed-in, active users can run this command.")
	}
	if err != nil {
		p.API.LogError("Failed to run the hello command", "user_id", args.UserId, "err", err.Error())
		return ephemeralResponse("Something went wrong. Try again, or ask a System Admin to check the server logs.")
	}

	return ephemeralResponse(message)
}

func helpText(siteURL string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**%s commands**\n\n", manifest.Name)
	for _, sub := range getAutocompleteData().SubCommands {
		fmt.Fprintf(&b, "- `/%s %s`: %s\n", commandTrigger, sub.Trigger, sub.HelpText)
	}
	fmt.Fprintf(&b, "\nRead the [documentation](%s) for setup, permissions and troubleshooting.", docsURL(siteURL))
	return b.String()
}

func docsURL(siteURL string) string {
	return strings.TrimRight(siteURL, "/") + "/plugins/" + manifest.Id + helpDocsPath
}

// docsLinkText is a markdown link, not GotoLocation: same-origin /plugins/... URLs are React routes.
func docsLinkText(siteURL string) string {
	return fmt.Sprintf("**%s documentation**\n\n[Open the self-hosted guide](%s) (opens in a new tab).", manifest.Name, docsURL(siteURL))
}

func ephemeralResponse(text string) *model.CommandResponse {
	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         text,
	}
}
