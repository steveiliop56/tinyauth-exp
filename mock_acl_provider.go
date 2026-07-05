package main

import (
	"strings"

	"github.com/tinyauthapp/tinyauth-exp/model"
)

type MockACLProvider struct {
	apps map[string]model.App
}

func NewMockACLProvider(apps map[string]model.App) *MockACLProvider {
	return &MockACLProvider{
		apps: apps,
	}
}

func (p *MockACLProvider) GetApp(domain string) (*model.App, error) {
	var appByName *model.App

	for name, app := range p.apps {
		if app.Config.Domain == domain {
			return &app, nil
		}
		if strings.HasPrefix(domain, name) {
			appByName = &app
		}
	}

	return appByName, nil
}

func (p *MockACLProvider) GetType() model.ACLType {
	return model.ACLType_Static
}

func (p *MockACLProvider) GetName() string {
	return "mock"
}
