package main

import (
	"strings"
	"testing"
)

func TestConfiguredServer(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
		says string
	}{
		{"valid", map[string]string{"DISCORD_GUILD_ID": " 123456789012345678 "}, "123456789012345678", ""},
		{"new name wins", map[string]string{"DISCORD_GUILD_ID": "2", "DISCORD_TEST_GUILD_ID": "1"}, "2", ""},
		{"missing", nil, "", "DISCORD_GUILD_ID is required"},
		{"blank", map[string]string{"DISCORD_GUILD_ID": "  "}, "", "DISCORD_GUILD_ID is required"},
		{"old name", map[string]string{"DISCORD_TEST_GUILD_ID": "1"}, "", "rename it"},
		{"invalid", map[string]string{"DISCORD_GUILD_ID": "milky"}, "", "valid Discord server ID"},
		{"zero", map[string]string{"DISCORD_GUILD_ID": "0"}, "", "valid Discord server ID"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := configuredServer(func(key string) string { return test.env[key] })
			if got != test.want {
				t.Errorf("server = %q, want %q", got, test.want)
			}
			if test.says == "" && err != nil || test.says != "" && (err == nil || !strings.Contains(err.Error(), test.says)) {
				t.Errorf("error = %v, want %q", err, test.says)
			}
		})
	}
}
