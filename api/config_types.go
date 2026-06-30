// SPDX-FileCopyrightText: 2026 Alby Hernández <hola@achetronic.com>
// SPDX-License-Identifier: Apache-2.0

package api

// Configuration represents the complete configuration structure
type Configuration struct {
	Server  ServerConfig  `yaml:"server"`
	Reddit  RedditConfig  `yaml:"reddit,omitempty"`
}

// ServerConfig holds MCP server configuration
type ServerConfig struct {
	Name    string          `yaml:"name"`
	Version string          `yaml:"version"`
	Transport TransportConfig `yaml:"transport"`
}

// TransportConfig holds transport configuration
type TransportConfig struct {
	Type string     `yaml:"type"`
	HTTP HTTPConfig `yaml:"http,omitempty"`
}

// HTTPConfig holds HTTP transport configuration
type HTTPConfig struct {
	Host string `yaml:"host"`
}

// RedditConfig holds Reddit client configuration
type RedditConfig struct {
	UserAgent string `yaml:"user_agent"`
}
