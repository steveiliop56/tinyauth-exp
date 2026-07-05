package model

import (
	"fmt"
	"net/rpc"

	"github.com/hashicorp/go-plugin"
)

type PluginType string

var (
	PluginType_ACL PluginType = "acl"
)

const PluginMagicCookieValue = "tinyauth_plugin_typ"

type ACLProvider_Plugin_GetApp_Args struct {
	Domain string
}
type ACLProvider_Plugin_GetApp_RPCResponse struct {
	App *App
	Err error
}

type ACLProvider_Plugin_GetType_RPCResponse struct {
	ACLType ACLType
}

type ACLProvider_Plugin_GetName_RPCResponse struct {
	Name string
}

type ACLProvider_Plugin_RPC struct {
	client *rpc.Client
}

func (c *ACLProvider_Plugin_RPC) GetApp(domain string) (*App, error) {
	var resp ACLProvider_Plugin_GetApp_RPCResponse
	err := c.client.Call("Plugin.GetApp", ACLProvider_Plugin_GetApp_Args{
		Domain: domain,
	}, &resp)
	if err != nil {
		return nil, fmt.Errorf("rpc call failed: %w", err)
	}
	return resp.App, resp.Err
}

func (c *ACLProvider_Plugin_RPC) GetType() ACLType {
	var resp ACLProvider_Plugin_GetType_RPCResponse
	err := c.client.Call("Plugin.GetType", new(any), &resp)
	if err != nil {
		panic(fmt.Errorf("rpc call failed: %w", err))
	}
	return resp.ACLType
}

func (c *ACLProvider_Plugin_RPC) GetName() string {
	var resp ACLProvider_Plugin_GetName_RPCResponse
	err := c.client.Call("Plugin.GetName", new(any), &resp)
	if err != nil {
		panic(fmt.Errorf("rpc call failed: %w", err))
	}
	return resp.Name
}

type ACLProvider_Plugin_RPCServer struct {
	Impl ACLProvider
}

func (s *ACLProvider_Plugin_RPCServer) GetApp(args ACLProvider_Plugin_GetApp_Args, resp *ACLProvider_Plugin_GetApp_RPCResponse) error {
	app, err := s.Impl.GetApp(args.Domain)
	resp.App = app
	resp.Err = err
	return nil
}

func (s *ACLProvider_Plugin_RPCServer) GetType(args any, resp *ACLProvider_Plugin_GetType_RPCResponse) error {
	typ := s.Impl.GetType()
	resp.ACLType = typ
	return nil
}

func (s *ACLProvider_Plugin_RPCServer) GetName(args any, resp *ACLProvider_Plugin_GetName_RPCResponse) error {
	name := s.Impl.GetName()
	resp.Name = name
	return nil
}

type ACLProvider_Plugin struct {
	Impl ACLProvider
}

func (p *ACLProvider_Plugin) Server(*plugin.MuxBroker) (any, error) {
	return &ACLProvider_Plugin_RPCServer{Impl: p.Impl}, nil
}

func (p *ACLProvider_Plugin) Client(b *plugin.MuxBroker, c *rpc.Client) (any, error) {
	return &ACLProvider_Plugin_RPC{client: c}, nil
}
