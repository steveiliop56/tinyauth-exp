package main

import (
	"fmt"
	"log/slog"

	"github.com/tinyauthapp/tinyauth-exp/model"
)

var exampleApps = map[string]model.App{
	"foo": {
		Config: model.AppConfig{
			Domain: "foo.example.com",
		},
	},
	"bar": {
		Config: model.AppConfig{
			Domain: "bar.example.com",
		},
	},
}

func main() {
	var providers []model.ACLProvider

	slog.Info("registering mock provider")

	providers = append(providers, NewMockACLProvider(exampleApps))

	slog.Info("looking up foo.example.com")

	lookup := "foo.example.com"

	for _, p := range providers {
		slog.Info(fmt.Sprintf("Trying '%s' provider ('%s' type) with '%s' domain", p.GetName(), p.GetType(), lookup))
		app, err := p.GetApp(lookup)
		if err != nil {
			slog.Error(fmt.Sprintf("Provider '%s' returned error: %s", p.GetName(), err))
			continue
		}
		if app != nil {
			slog.Info(fmt.Sprintf("Provider '%s' returned app: %s", p.GetName(), app.Config.Domain))
		}
	}

}
