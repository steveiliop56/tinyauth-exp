package main

import (
	"github.com/hashicorp/go-plugin"
	"github.com/tinyauthapp/tinyauth-exp/mock"
	"github.com/tinyauthapp/tinyauth-exp/model"
)

var exampleApps = map[string]model.App{
	"foobar": {
		Config: model.AppConfig{
			Domain: "foobar.example.com",
		},
	},
	"barfoo": {
		Config: model.AppConfig{
			Domain: "barfoo.example.com",
		},
	},
}

var handshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   model.PluginMagicCookieValue,
	MagicCookieValue: string(model.PluginType_ACL),
}

func main() {
	provider := mock.NewMockACLProvider(exampleApps, "plugin", model.ACLType_Dynamic)

	var pluginMap = map[string]plugin.Plugin{
		"plugin": &model.ACLProvider_Plugin{Impl: provider},
	}

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: handshakeConfig,
		Plugins:         pluginMap,
	})
}
