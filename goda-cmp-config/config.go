package main

import (
	"context"
	"strings"

	"github.com/Shougo/goda-cmp.vim/cmp"
	"github.com/Shougo/goda.vim/sdk"
)

func configure(b *cmp.Builder) {
	// The lsp sources answer only in their own filetypes, so they can be
	// listed for every filetype.
	commonSources := []string{"gopls", "deno", "around", "file"}

	lspOption := cmp.SourceOption{
		Mark:                   "lsp",
		ForceCompletionPattern: `\.\w*|::\w*|->\w*`,
		Dup:                    "force",
		// The servers filter and order the items themselves.
		Matchers: []string{},
		Sorters:  []string{"sortertext"},
	}
	denoOption := lspOption
	// vim-lsp-settings' blocklist: a Node project uses another server
	// unless it has a deno.json.
	denoOption.EnabledIf = `!empty(findfile('deno.json', expand('%:p:h') .. ';'))` +
		` || !empty(findfile('deno.jsonc', expand('%:p:h') .. ';'))` +
		` || empty(finddir('node_modules', expand('%:p:h') .. ';'))`

	b.PatchGlobal(cmp.Config{
		UI: "pum",
		DynamicUI: func(_ context.Context, _ sdk.Host, a cmp.DynamicUIArgs) (string, error) {
			if a.Context.Mode != "t" && len(a.Items) == 1 {
				return "inline", nil
			}
			return "pum", nil
		},
		DynamicSources: func(_ context.Context, _ sdk.Host, a cmp.DynamicSourcesArgs) ([]string, error) {
			if a.Context.Mode == "c" && a.Context.CmdType == ":" && strings.HasPrefix(a.Context.Input, "!") {
				return []string{"cmdline", "cmdlinehistory", "around"}, nil
			}
			return nil, nil
		},
		AutoCompleteEvents: []string{
			"CmdlineEnter", "CmdlineChanged",
			"InsertEnter", "TextChangedI", "TextChangedP",
			"TextChangedT",
		},
		Sources: commonSources,
		CmdlineSources: map[string][]string{
			":": {"cmdlinehistory", "cmdline", "around"},
			"@": {"input", "cmdlinehistory", "file", "around"},
			">": {"cmdlinehistory", "input", "file", "around"},
			"/": {"around", "line"},
			"?": {"around", "line"},
			"-": {"around", "line"},
			"=": {"input"},
		},
		SourceOptions: map[string]cmp.SourceOption{
			"_": {
				IgnoreCase: new(true),
				// ddc.vim's default; goda-cmp's is 1.
				MinAutoCompleteLength: new(2),
				Matchers:              []string{"matcherfuzzy"},
				Sorters:               []string{"sorterfuzzy"},
				Timeout:               new(1000),
			},
			// around gathers the word being typed too.
			"around": {Mark: "A", Matchers: []string{"matcherfuzzy", "matchernottyped"}},
			"cmdline": {
				IsVolatile:             new(true),
				Mark:                   "cmdline",
				Matchers:               []string{"matcherlength"},
				Sorters:                []string{"sortercmdlinehistory"},
				ForceCompletionPattern: `\S/\S*|\.\w*`,
			},
			"cmdlinehistory": {Mark: "history", Sorters: []string{}},
			"file": {
				Mark:                   "F",
				IsVolatile:             new(true),
				MinAutoCompleteLength:  new(1000),
				ForceCompletionPattern: `\S/\S*`,
			},
			"input": {
				Mark:                   "input",
				ForceCompletionPattern: `\S/\S*`,
				IsVolatile:             new(true),
				Sorters:                []string{"sortercmdlinehistory"},
			},
			"line":  {Mark: "line"},
			"gopls": lspOption,
			"deno":  denoOption,
			"vim":   {Mark: "vim", IsVolatile: new(true)},
		},
		PostFilters: []string{"sorterglobal"},
	})

	b.PatchFiletypes([]string{"html", "css"}, cmp.Config{
		SourceOptions: map[string]cmp.SourceOption{
			"_": {KeywordPattern: `[0-9a-zA-Z_:#-]*`},
		},
	})

	// TypeScript の private フィールド (#foo) を 1 単語として扱う
	b.PatchFiletype("typescript", cmp.Config{
		SourceOptions: map[string]cmp.SourceOption{
			"_": {KeywordPattern: `#?[a-zA-Z_][0-9a-zA-Z_]*`},
		},
	})

	b.PatchFiletype("vim", cmp.Config{
		// The command-line window is a special buffer.
		SpecialBufferCompletion: new(true),
		Sources:                 append([]string{"vim", "cmdline"}, commonSources...),
	})

	b.PatchFiletype("FindCmdlinePrompt", cmp.Config{
		SourceOptions: map[string]cmp.SourceOption{
			"_": {KeywordPattern: `[0-9a-zA-Z_:#]*`},
		},
		Sources:                 []string{"cmdlinehistory", "cmdline", "around"},
		SpecialBufferCompletion: new(true),
	})
}
