// SPDX-License-Identifier: EUPL-1.2

package pid

import (
	"git.zzdats.lv/edim/api-fpris/pmlp"

	"azugo.io/azugo"
	"azugo.io/azugo/server"
	"github.com/spf13/cobra"
)

// App is the application instance.
type App struct {
	*azugo.App

	config *Configuration
	pmlp   pmlp.Service
}

// New returns a new application instance.
func New(cmd *cobra.Command, version string) (*App, error) {
	config := NewConfiguration()

	a, err := server.New(cmd, server.Options{
		AppName:       "API-FPRIS",
		AppVer:        version,
		Configuration: config,
	})
	if err != nil {
		return nil, err
	}

	instance := &App{
		App:    a,
		config: config,
	}

	err = instance.InitServices()
	if err != nil {
		return nil, err
	}

	return instance, nil
}

func (a *App) InitServices() error {
	var err error

	a.pmlp, err = pmlp.New(a.App.App, a.config.PMLP)
	if err != nil {
		return err
	}

	return nil
}

func (a *App) PmlpService() pmlp.Service {
	return a.pmlp
}

// Config returns application configuration.
//
// Panics if configuration is not loaded.
func (a *App) Config() *Configuration {
	if a.config == nil || !a.config.Ready() {
		panic("configuration is not loaded")
	}

	return a.config
}
