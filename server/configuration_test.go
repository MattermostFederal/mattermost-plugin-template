package main

import (
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetConfigurationDefaultsToZeroValues(t *testing.T) {
	p := &Plugin{}

	require.Equal(t, &configuration{}, p.getConfiguration())
}

func TestCloneIsACopy(t *testing.T) {
	c := &configuration{EnableMCP: true}
	clone := c.Clone()

	require.Equal(t, c, clone)
	require.NotSame(t, c, clone)
}

func TestSetConfigurationRejectsReusingTheStoredPointer(t *testing.T) {
	p := &Plugin{}
	c := &configuration{}
	p.setConfiguration(c)

	require.Panics(t, func() { p.setConfiguration(c) })
}

func TestOnConfigurationChangeLoadsTheSettings(t *testing.T) {
	p, api := newTestPlugin(t)
	api.On("LoadPluginConfiguration", mock.AnythingOfType("*main.configuration")).Run(func(args mock.Arguments) {
		args.Get(0).(*configuration).EnableMCP = true
	}).Return(nil)

	require.NoError(t, p.OnConfigurationChange())
	require.True(t, p.getConfiguration().EnableMCP)
}

func TestOnConfigurationChangeReportsALoadFailure(t *testing.T) {
	p, api := newTestPlugin(t)
	api.On("LoadPluginConfiguration", mock.Anything).Return(errors.New("bad json"))

	require.EqualError(t, p.OnConfigurationChange(), "failed to load plugin configuration: bad json")
}
