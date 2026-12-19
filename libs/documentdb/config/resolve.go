package config

import "fmt"

// HostAddr returns host or host:port, or nil when Host is unset.
func (c *Config) HostAddr() *string {
	if c == nil || c.Host == nil {
		return nil
	}
	addr := *c.Host
	if c.Port != nil {
		addr = fmt.Sprintf("%s:%d", *c.Host, *c.Port)
	}
	return &addr
}

// EffectiveAuthSource returns AuthSource, else Database, or nil when both are unset.
func (c *Config) EffectiveAuthSource() *string {
	if c == nil {
		return nil
	}
	if c.AuthSource != nil && *c.AuthSource != "" {
		return c.AuthSource
	}
	if c.Database != nil && *c.Database != "" {
		return c.Database
	}
	return nil
}
