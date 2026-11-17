" hook_add {{{
let g:goda_cmp#config_dir = '$BASE_DIR/goda-cmp-config'->expand()

nnoremap :       <Cmd>call CommandlinePre(':')<CR>:
nnoremap ?       <Cmd>call CommandlinePre('/')<CR>?

function! CommandlinePre(mode) abort
  let b:prev_buffer_config = goda_cmp#get_buffer()

  cnoremap <expr><buffer> <Tab>
  \ pum#visible() ? '<Cmd>call pum#map#insert_relative(+1)<CR>' :
  \ goda_cmp#map#manual_complete()

  if a:mode ==# ':'
    call goda_cmp#patch_buffer(#{
          \   sourceOptions: #{
          \     _: #{
          \       keywordPattern: '[0-9a-zA-Z_:#-]*',
          \     },
          \   },
          \ })
  endif
  autocmd vimrc User GodaCmpCmdlineLeave ++once call CommandlinePost()

  call goda_cmp#enable_cmdline()
endfunction

function! CommandlinePost() abort
  silent! cunmap <buffer> <Tab>

  if exists('b:prev_buffer_config')
    call goda_cmp#set_buffer(b:prev_buffer_config)
    unlet b:prev_buffer_config
  endif
endfunction
" }}}

" hook_source {{{
autocmd vimrc BufWritePost */goda-cmp-config/*.go call goda_cmp#build()

call pum#set_option(#{
  \ previewer: 'goda_cmp#get_previewer',
  \ })

" For insert mode completion
inoremap <silent><expr> <TAB>
  \ pum#visible() ? '<Cmd>call pum#map#insert_relative(+1, "empty")<CR>' :
  \ (col('.') <= 1 <Bar><Bar> getline('.')[col('.') - 2] =~# '\s') ?
  \ '<TAB>' : goda_cmp#map#manual_complete()
inoremap <S-Tab> <Cmd>call pum#map#insert_relative(-1, "empty")<CR>
inoremap <C-n>   <Cmd>call pum#map#select_relative(+1)<CR>
inoremap <C-p>   <Cmd>call pum#map#select_relative(-1)<CR>
inoremap <C-y>   <Cmd>call pum#map#confirm()<CR>
inoremap <expr> <C-e> pum#visible()
      \ ? '<Cmd>call pum#map#cancel()<CR>'
      \ : '<End>'
imap <expr><CR>
  \ neosnippet#expandable_or_jumpable() ? '<Plug>(neosnippet_expand_or_jump)' :
  \ pum#entered() ? '<Cmd>call pum#map#confirm()<CR>' : '<CR>'

" For command line mode completion
" goda-cmp has no function telling whether the command line completes; its
" CmdlineLeave autocmd exists only between enable_cmdline() and the leave.
cnoremap <expr> <Tab>
  \ pum#visible() ? '<Cmd>call pum#map#insert_relative(+1)<CR>' :
  \ exists('#goda_cmp_cmdline#CmdlineLeave') ?
  \ goda_cmp#map#manual_complete() : nr2char(&wildcharm)
cnoremap <S-Tab> <Cmd>call pum#map#insert_relative(-1)<CR>
cnoremap <C-c>   <Cmd>call pum#map#cancel()<CR>
cnoremap <C-o>   <Cmd>call pum#map#confirm()<CR>

call goda_cmp#enable()
" }}}
