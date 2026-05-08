package api

import "context"

type Capability string

const (
	CapabilityCommands    Capability = "commands"
	CapabilityPanels      Capability = "panels"
	CapabilityAIProviders Capability = "ai.providers"
	CapabilityThemes      Capability = "themes"
)

type Manifest struct {
	ID           string
	APIVersion   string
	Capabilities []Capability
	Permissions  []string
}

type Host interface {
	Publish(ctx context.Context, topic string, payload any) error
	RegisterCommand(command Command) error
}

type Extension interface {
	Manifest() Manifest
	Start(ctx context.Context, host Host) error
	Stop(ctx context.Context) error
}

type Command interface {
	ID() string
	Execute(ctx context.Context, input CommandInput) error
}

type CommandInput struct {
	WorkspaceRoot string
	ActiveFile    string
	Selection     string
}
