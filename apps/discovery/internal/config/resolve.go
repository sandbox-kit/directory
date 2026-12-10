package config

// HasFirecrawlAPIKey is true when FIRECRAWL_API_KEY is set.
func (c *Config) HasFirecrawlAPIKey() bool {
	return c != nil && c.FirecrawlAPIKey != nil && *c.FirecrawlAPIKey != ""
}