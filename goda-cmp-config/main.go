package main

import (
	"github.com/Shougo/goda-cmp-ext/ext/filter/matcherlength"
	"github.com/Shougo/goda-cmp-ext/ext/filter/sortercmdlinehistory"
	"github.com/Shougo/goda-cmp-ext/ext/filter/sortertext"
	"github.com/Shougo/goda-cmp-ext/ext/source/around"
	"github.com/Shougo/goda-cmp-ext/ext/source/cmdline"
	"github.com/Shougo/goda-cmp-ext/ext/source/cmdlinehistory"
	"github.com/Shougo/goda-cmp-ext/ext/source/file"
	"github.com/Shougo/goda-cmp-ext/ext/source/input"
	"github.com/Shougo/goda-cmp-ext/ext/source/line"
	"github.com/Shougo/goda-cmp-ext/ext/source/lsp"
	"github.com/Shougo/goda-cmp-ext/ext/source/vim"
	"github.com/Shougo/goda-cmp-ui-inline.vim/ext/ui/inline"
	"github.com/Shougo/goda-cmp-ui-pum.vim/ext/ui/pum"
	"github.com/Shougo/goda-cmp.vim/cmp"
	"github.com/delphinus/goda-cmp-ext-fuzzy.vim/ext/filter/matcherfuzzy"
	"github.com/delphinus/goda-cmp-ext-fuzzy.vim/ext/filter/matchernottyped"
	"github.com/delphinus/goda-cmp-ext-fuzzy.vim/ext/filter/sorterfuzzy"
	"github.com/delphinus/goda-cmp-ext-fuzzy.vim/ext/filter/sorterglobal"
)

func main() {
	b := cmp.New()

	b.AddUI(pum.New())
	b.AddUI(inline.New())

	b.AddSource(around.New(around.Params{}))
	b.AddSource(file.New(file.Params{FilenameChars: "[:keyword:]."}))
	b.AddSource(line.New(line.Params{}))
	b.AddSource(input.New())
	b.AddSource(cmdline.New())
	b.AddSource(cmdlinehistory.New(cmdlinehistory.Params{}))
	b.AddSource(vim.New())
	b.AddSource(lsp.New(goplsParams()))
	b.AddSource(lsp.New(denoParams()))

	b.AddFilter(matcherfuzzy.New())
	b.AddFilter(matchernottyped.New())
	b.AddFilter(matcherlength.New())
	b.AddFilter(sorterfuzzy.New())
	// The items of the servers come before the words that match about as well.
	b.AddFilter(sorterglobal.New(map[string]int{"gopls": 50, "deno": 50}))
	b.AddFilter(sortertext.New())
	b.AddFilter(sortercmdlinehistory.New(sortercmdlinehistory.Params{}))

	configure(b)
	b.Main()
}
