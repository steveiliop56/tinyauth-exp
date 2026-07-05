package model

type ACLType string

const (
	ACLType_Static  ACLType = "static"
	ACLType_Dynamic ACLType = "dynamic"
)

// ACL Provider
type ACLProvider interface {
	GetApp(domain string) (*App, error)
	GetType() ACLType
	GetName() string
}

// https://github.com/tinyauthapp/tinyauth/blob/main/internal/model/config.go
type App struct {
	Config AppConfig `description:"App configuration." yaml:"config,omitempty"`
}

type AppConfig struct {
	Domain string `description:"The domain of the app." yaml:"domain,omitempty"`
}
