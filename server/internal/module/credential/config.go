package credential

import "github.com/biairmal/go-sdk/lib/crypto"

// Config is the modules.credential block.
type Config struct {
	// Crypto holds the AES-256-GCM key credential values are encrypted with.
	// go-sdk crypto also requires a distinct blind-index key, unused here.
	Crypto crypto.Config `mapstructure:"crypto"`
}

// Validate checks the keys decode to the right sizes and differ.
func (c Config) Validate() error { return c.Crypto.Validate() }
