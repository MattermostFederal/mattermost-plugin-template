package main

import (
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func runCommand(t *testing.T, p *Plugin, userID, command string) string {
	t.Helper()
	resp, appErr := p.ExecuteCommand(nil, &model.CommandArgs{
		Command: command,
		UserId:  userID,
		SiteURL: "https://chat.example.com/",
	})
	require.Nil(t, appErr)
	require.Equal(t, model.CommandResponseTypeEphemeral, resp.ResponseType)
	return resp.Text
}

func TestGetCommandRegistersTheTriggerWithAutocomplete(t *testing.T) {
	cmd := getCommand()

	require.Equal(t, commandTrigger, cmd.Trigger)
	require.True(t, cmd.AutoComplete)
	require.Equal(t, manifest.Name, cmd.DisplayName)
	require.NotNil(t, cmd.AutocompleteData)
	require.Equal(t, commandTrigger, cmd.AutocompleteData.Trigger)
}

func TestAutocompleteListsEveryDispatchedSubcommand(t *testing.T) {
	var triggers []string
	for _, sub := range getAutocompleteData().SubCommands {
		triggers = append(triggers, sub.Trigger)
		require.NotEmpty(t, sub.HelpText, sub.Trigger)
	}
	require.Equal(t, []string{"hello", "help", "docs"}, triggers)
}

func TestBareCommandAndHelpReplyWithTheSameHelpText(t *testing.T) {
	p, _ := newTestPlugin(t)

	bare := runCommand(t, p, regularUserID, "/template")
	help := runCommand(t, p, regularUserID, "/template help")

	require.Equal(t, bare, help)
	for _, sub := range getAutocompleteData().SubCommands {
		require.Contains(t, help, "`/"+commandTrigger+" "+sub.Trigger+"`: "+sub.HelpText)
	}
	require.Contains(t, help, "(https://chat.example.com/plugins/"+manifest.Id+"/public/help/docs.html)")
}

func TestDocsURLWithoutASiteURLIsServerRelative(t *testing.T) {
	require.Equal(t, "/plugins/"+manifest.Id+"/public/help/docs.html", docsURL(""))
}

func TestDocsCommandRepliesWithTheDocumentationLink(t *testing.T) {
	p, _ := newTestPlugin(t)

	reply := runCommand(t, p, regularUserID, "/template docs")

	require.Contains(t, reply, "Open the self-hosted guide")
	require.Contains(t, reply, "(https://chat.example.com/plugins/"+manifest.Id+"/public/help/docs.html)")
}

func TestHelloCommandMatchesTheSharedOperation(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	want, err := p.hello(regularUserID)
	require.NoError(t, err)

	require.Equal(t, want, runCommand(t, p, regularUserID, "/template hello"))
}

func TestHelloCommandRejectsArgumentsWithoutRunningTheOperation(t *testing.T) {
	p, _ := newTestPlugin(t)

	require.Equal(t, "`/template hello` takes no arguments.", runCommand(t, p, regularUserID, "/template hello there"))
}

func TestHelloCommandRefusesADeactivatedUser(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	require.Equal(t, "Only signed-in, active users can run this command.", runCommand(t, p, deactivatedUserID, "/template hello"))
}

func TestHelloCommandLogsAndHidesALookupFailure(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)
	api.On("LogError", "Failed to run the hello command", "user_id", brokenLookupID, "err", mock.Anything).Once()

	reply := runCommand(t, p, brokenLookupID, "/template hello")

	require.Equal(t, "Something went wrong. Try again, or ask a System Admin to check the server logs.", reply)
	require.NotContains(t, reply, "database")
}

func TestUnknownSubcommandDoesNotEchoTheInput(t *testing.T) {
	p, _ := newTestPlugin(t)

	reply := runCommand(t, p, regularUserID, "/template ![x](https://evil.example/x.png)")

	require.Equal(t, "Unknown subcommand. Run `/template help` to see the subcommands.", reply)
	require.False(t, strings.Contains(reply, "evil"))
}
