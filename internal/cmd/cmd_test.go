package cmd

import (
	"context"
	"testing"

	"github.com/spf13/viper"

	"github.com/hasansino/commit/internal/cmdutil"
)

func TestNewCommitCommandJiraDefaults(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	ctx := context.Background()
	command := NewCommitCommand(ctx, cmdutil.NewFactory(ctx))

	tests := []struct {
		name string
		want string
	}{
		{name: "jira-task-position", want: "none"},
		{name: "jira-task-style", want: "plain"},
	}

	for _, tt := range tests {
		flag := command.Flags().Lookup(tt.name)
		if flag == nil {
			t.Fatalf("flag %q not found", tt.name)
		}
		if flag.DefValue != tt.want {
			t.Errorf("flag %q default = %q, want %q", tt.name, flag.DefValue, tt.want)
		}
	}
}

func TestNewCommitCommandTimeoutDefault(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	ctx := context.Background()
	command := NewCommitCommand(ctx, cmdutil.NewFactory(ctx))
	flag := command.Flags().Lookup("timeout")
	if flag == nil {
		t.Fatal("timeout flag not found")
	}
	if flag.DefValue != "10s" {
		t.Errorf("timeout default = %q, want %q", flag.DefValue, "10s")
	}
}

func TestNewCommitCommandProviderDefaults(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	ctx := context.Background()
	command := NewCommitCommand(ctx, cmdutil.NewFactory(ctx))
	flag := command.Flags().Lookup("providers")
	if flag == nil {
		t.Fatal("providers flag not found")
	}
	if flag.DefValue != "[claude,openai,gemini]" {
		t.Errorf("providers default = %q", flag.DefValue)
	}
}
