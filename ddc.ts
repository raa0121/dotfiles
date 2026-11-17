import { BaseConfig, ConfigArguments } from "@shougo/ddc-vim/config";
import type { Context, DdcItem } from "@shougo/ddc-vim/types";

import type { Denops } from "@denops/std";
import * as fn from "@denops/std/function";

export class Config extends BaseConfig {
  override async config(args: ConfigArguments): Promise<void> {

    const commonSources = [
      "lsp",
      "around",
      "file",
      "neosnippet",
    ];

    args.contextBuilder.patchGlobal({
      ui: "pum",
      dynamicUi: async (denops: Denops, args: Record<string, unknown>) => {
        const uiArgs = args as {
          items: DdcItem[];
        };
        const mode = await fn.mode(denops);
        return Promise.resolve(
          mode !== "t" && uiArgs.items.length == 1 ? "inline" : "pum",
        );
      },
      autoCompleteEvents: [
        "CmdlineEnter",
        "CmdlineChanged",
        "InsertEnter",
        "TextChangedI",
        "TextChangedP",
        "TextChangedT",
      ],
      sources: commonSources,
      cmdlineSources: {
        ":": [
          "cmdline_history",
          "cmdline",
          "around",
        ],
        "@": [
          "input",
          "cmdline_history",
          "file",
          "around",
        ],
        ">": [
          "cmdline_history",
          "input",
          "file",
          "around",
        ],
        "/": [
          "around",
          "line",
        ],
        "?": [
          "around",
          "line",
        ],
        "-": [
          "around",
          "line",
        ],
        "=": [
          "input",
        ],
      },
      sourceOptions: {
        _: {
          ignoreCase: true,
          matchers: [
            "matcher_fuzzy",
          ],
          sorters: [
            "sorter_fuzzy",
          ],
          converters: [
            "converter_fuzzy",
          ],
          timeout: 1000,
        },
        around: {
          mark: "A",
          matchers: ['matcher_head'],
        },
        buffer: {
          mark: "B",
        },
        cmdline: {
          isVolatile: true,
          mark: "cmdline",
          matchers: [
            "matcher_length",
          ],
          sorters: [
            "sorter_cmdline_history",
          ],
          forceCompletionPattern: String.raw`\S/\S*|\.\w*`,
        },
        cmdline_history: {
          mark: "history",
          sorters: [],
        },
        file: {
          mark: "F",
          isVolatile: true,
          minAutoCompleteLength: 1000,
          forceCompletionPattern: String.raw`\S/\S*`,
        },
        input: {
          mark: "input",
          forceCompletionPattern: String.raw`\S/\S*`,
          isVolatile: true,
          sorters: [
            "sorter_cmdline_history",
          ],
        },
        line: {
          mark: "line",
        },
        lsp: {
          mark: "lsp",
          forceCompletionPattern: String.raw`\.\w*|::\w*|->\w*`,
          dup: "force",
        },
        rg: {
          mark: "rg",
          minAutoCompleteLength: 5,
          enabledIf: "finddir('.git', ';') != ''",
        },
        vim: {
          mark: "vim",
          isVolatile: true,
        },
        yank: {
          mark: "Y",
        },
      },
      sourceParams: {
        buffer: {
          requireSameFiletype: false,
          limitBytes: 50000,
          fromAltBuf: true,
          forceCollect: true,
        },
        file: {
          filenameChars: "[:keyword:].",
        },
        lsp: {
          enableAdditionalTextEdit: true,
          enableDisplayDetail: true,
          enableMatchLabel: true,
          enableResolveItem: true,
          lspEngine: 'vim-lsp',
          snippetEngine: (body: string) => {
            args.denops.call("vsnip#anonymous", body)
          }
        },
      },
      filterParams: {
        converter_fuzzy: {
          hiGroup: "SpellBad",
        },
        matcher_fuzzy: {
          splitMode: "word",
        },
      },
      postFilters: [
        "sorter_head",
      ],
    });

    for (const filetype of ["html", "css"]) {
      args.contextBuilder.patchFiletype(filetype, {
        sourceOptions: {
          _: {
            keywordPattern: "[0-9a-zA-Z_:#-]*",
          },
        },
      });
    }

    // Use "#" as TypeScript keywordPattern
    for (const filetype of ["typescript"]) {
      args.contextBuilder.patchFiletype(filetype, {
        sourceOptions: {
          _: {
            keywordPattern: "#?[a-zA-Z_][0-9a-zA-Z_]*",
          },
        },
      });
    }

    args.contextBuilder.patchFiletype("vim", {
      // Enable specialBufferCompletion for cmdwin.
      specialBufferCompletion: true,
      sources: ["vim", "cmdline"].concat(commonSources),
    });

    args.contextBuilder.patchFiletype("FindCmdlinePrompt", {
      sourceOptions: {
        _: {
          keywordPattern: "[0-9a-zA-Z_:#]*",
        },
      },
      sources: ["cmdline_history", "cmdline", "around"],
      specialBufferCompletion: true,
    });
  }
}
