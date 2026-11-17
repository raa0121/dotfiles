package main

import (
	"context"
	"path/filepath"

	"github.com/Shougo/goda-pm-ext-lazy.vim/ext/lazy"
	"github.com/Shougo/goda-pm-ext/ext/installer"
	"github.com/Shougo/goda-pm-ext/ext/protocol/git"
	"github.com/Shougo/goda-pm-ext/ext/toml"
	"github.com/Shougo/goda-pm.vim/pm"
)

func main() {
	b := pm.New()
	b.AddProtocol(git.New())
	b.AddExt(installer.New())
	b.SetConfig(config)
	b.Main()
}

func config(ctx context.Context, c *pm.ConfigArgs) (*pm.ConfigReturn, error) {
	c.Options.ExtParams["installer"] = pm.Params{
		"checkDiff":   true,
		"logFilePath": "~/.cache/goda-pm/installer-log.txt",
	}
	c.Options.Protocols = []string{"git"}

	// A plugin in a later file replaces the one of the same name.
	recordPlugins := map[string]pm.Plugin{}
	var names []string
	ftplugins := map[string]string{}
	var hooksFiles []string
	var multipleHooks []pm.MultipleHook

	for _, f := range []struct {
		path string
		lazy bool
	}{
		{"$BASE_DIR/dein.toml", false},
		{"$BASE_DIR/dein_lazy.toml", true},
		{"$BASE_DIR/dein_ddu.toml", true},
		{"$BASE_DIR/dein_ddc.toml", true},
	} {
		t, err := toml.Load(ctx, c.Host, f.path, pm.Plugin{"lazy": f.lazy})
		if err != nil {
			return nil, err
		}
		for _, p := range t.Plugins {
			if _, ok := recordPlugins[p.Name()]; !ok {
				names = append(names, p.Name())
			}
			recordPlugins[p.Name()] = p
		}
		pm.MergeFtplugins(ftplugins, t.Ftplugins)
		multipleHooks = append(multipleHooks, t.MultipleHooks...)
		if t.HooksFile != "" {
			hooksFiles = append(hooksFiles, t.HooksFile)
		}
	}

	plugins := make([]pm.Plugin, 0, len(names))
	for _, n := range names {
		plugins = append(plugins, recordPlugins[n])
	}
	lazyResult, err := lazy.MakeState(ctx, c.Host, plugins)
	if err != nil {
		return nil, err
	}

	baseDir, err := c.Expand(ctx, "$BASE_DIR")
	if err != nil {
		return nil, err
	}
	checkFiles, err := filepath.Glob(filepath.Join(baseDir, "*"))
	if err != nil {
		return nil, err
	}

	return &pm.ConfigReturn{
		CheckFiles: checkFiles,
		Ftplugins:  ftplugins,
		Groups: map[string]pm.Plugin{
			"ddc": {"on_source": "ddc.vim"},
			"ddu": {"on_source": "ddu.vim"},
		},
		HooksFiles:    hooksFiles,
		MultipleHooks: multipleHooks,
		Plugins:       lazyResult.Plugins,
		StateLines:    lazyResult.StateLines,
	}, nil
}
