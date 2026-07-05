package mock

import (
	"strings"

	"github.com/tinyauthapp/tinyauth-exp/model"
)

type MockACLProvider struct {
	apps  map[string]model.App
	name  string
	type_ model.ACLType
}

func NewMockACLProvider(apps map[string]model.App, name string, type_ model.ACLType) *MockACLProvider {
	return &MockACLProvider{
		apps:  apps,
		name:  name,
		type_: type_,
	}
}

func (p *MockACLProvider) GetApp(domain string) (*model.App, error) {
	var appByName *model.App

	for name, app := range p.apps {
		if app.Config.Domain == domain {
			return &app, nil
		}
		if strings.HasPrefix(domain, name+".") {
			appByName = &app
		}
	}

	return appByName, nil
}

func (p *MockACLProvider) GetType() model.ACLType {
	return p.type_
}

func (p *MockACLProvider) GetName() string {
	return p.name
}
