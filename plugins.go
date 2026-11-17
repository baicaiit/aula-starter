package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/duxweb/aula"
)

func pluginConfig(root string) (aula.PluginConfig, error) {
	config := aula.PluginConfig{Market: os.Getenv("AULA_MODULE_MARKET"), TrustedKeys: map[string]ed25519.PublicKey{}}
	keys := os.Getenv("AULA_PLUGIN_KEYS")
	explicit := keys != ""
	if keys == "" {
		keys = filepath.Join(root, "config", "plugin-keys.json")
	} else if !filepath.IsAbs(keys) {
		keys = filepath.Join(root, keys)
	}
	data, err := os.ReadFile(keys)
	if err != nil && !(!explicit && errors.Is(err, os.ErrNotExist)) {
		return config, err
	}
	if len(data) > 0 {
		var values map[string]string
		if err := json.Unmarshal(data, &values); err != nil {
			return config, err
		}
		for id, value := range values {
			key, err := base64.StdEncoding.DecodeString(value)
			if err != nil || len(key) != ed25519.PublicKeySize || id == "" {
				return config, fmt.Errorf("invalid plugin public key %q", id)
			}
			config.TrustedKeys[id] = ed25519.PublicKey(key)
		}
	}
	if os.Getenv("AULA_ALLOW_UNSIGNED_PLUGINS") == "true" {
		if os.Getenv("AULA_DEV") != "true" {
			return config, errors.New("unsigned plugins require AULA_DEV=true")
		}
		config.AllowUnsigned = true
	}
	return config, nil
}
