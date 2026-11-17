package main

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/Shougo/goda-cmp-ext/ext/source/lsp"
)

// The lsp source starts its own servers, separately from vim-lsp. Settings
// follow vim-lsp-settings so that both clients see the same server behavior.

func goplsParams() lsp.Params {
	return lsp.Params{
		Name:        "gopls",
		Command:     []string{serverCommand("gopls")},
		Filetypes:   []string{"go", "gomod"},
		RootMarkers: []string{"go.work", "go.mod", ".git"},
		Settings: map[string]any{"gopls": map[string]any{
			"completeUnimported": true,
			"matcher":            "fuzzy",
		}},
	}
}

func denoParams() lsp.Params {
	return lsp.Params{
		Name:        "deno",
		Command:     []string{serverCommand("deno"), "lsp"},
		Filetypes:   []string{"typescript", "javascript", "typescriptreact", "javascriptreact"},
		RootMarkers: []string{"deno.json", "deno.jsonc", ".git"},
		Settings: map[string]any{"deno": map[string]any{
			"enable":   true,
			"lint":     true,
			"unstable": true,
			"suggest": map[string]any{
				"autoImports":           true,
				"completeFunctionCalls": true,
				"names":                 true,
				"paths":                 true,
				"imports": map[string]any{
					"autoDiscover": false,
					"hosts":        map[string]any{"https://deno.land/": true},
				},
			},
		}},
	}
}

// serverCommand prefers the server vim-lsp-settings installed, which is not
// in PATH, and falls back to the one in PATH.
func serverCommand(name string) string {
	exe := name
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	path := filepath.Join(lspSettingsServersDir(), name, exe)
	if _, err := os.Stat(path); err == nil {
		return path
	}
	return name
}

func lspSettingsServersDir() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "vim-lsp-settings", "servers")
	}
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "vim-lsp-settings", "servers")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "vim-lsp-settings", "servers")
}
