package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHelloGreetsAnActiveUserByUsername(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	message, err := p.hello(regularUserID)

	require.NoError(t, err)
	require.Equal(t, "Hello, @alice, from "+manifest.Name+"!", message)
}

func TestHelloGivesASystemAdminTheSameAnswerAsAnyUser(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	message, err := p.hello(systemAdminID)

	require.NoError(t, err)
	require.Equal(t, "Hello, @sysadmin, from "+manifest.Name+"!", message)
}

func TestHelloRefusesWithoutAUserBeforeAnyLookup(t *testing.T) {
	p, _ := newTestPlugin(t)

	_, err := p.hello("")

	require.ErrorIs(t, err, errNotAuthorized)
}

func TestHelloRefusesADeactivatedUser(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	_, err := p.hello(deactivatedUserID)

	require.ErrorIs(t, err, errNotAuthorized)
}

func TestHelloRefusesAnUnknownUser(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	_, err := p.hello(missingUserID)

	require.ErrorIs(t, err, errNotAuthorized)
}

func TestHelloReportsALookupFailureAsAnErrorNotARefusal(t *testing.T) {
	p, api := newTestPlugin(t)
	stubUsers(api)

	_, err := p.hello(brokenLookupID)

	require.Error(t, err)
	require.NotErrorIs(t, err, errNotAuthorized)
	require.Contains(t, err.Error(), "failed to look up the user")
}
