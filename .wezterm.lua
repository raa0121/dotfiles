local wezterm = require 'wezterm';
local mykeys = {}
local envs = {}
local launch_menu = {}

local home_dir = os.getenv("USERPROFILE")
local path = os.getenv("PATH")

local cmd = {
  label = 'cmd',
  args = { 'cmd.exe' },
  set_environment_variables = { PATH = home_dir .. '\\Sdk\\go1.26.0\\bin;D:\\Program\\WezTerm;' .. home_dir .. '\\.local\\bin;' .. path }
}

local my_default_prog = {"bash", "-i", "-l"}
if wezterm.target_triple == 'x86_64-pc-windows-msvc' then
  my_default_prog = {"C:\\msys64\\usr\\bin\\bash.exe", "-i", "-l"}
  envs = {
    MSYSTEM = "MINGW64"
  }
end

table.insert(launch_menu, cmd)

table.insert(mykeys, {
  key = "l",
  mods = "LEADER",
  action = wezterm.action.ShowLauncher
})

for i = 1, 8 do
  -- CTRL+ALT + number to move to that position
  table.insert(mykeys, {
    key = tostring(i),
    mods = 'CTRL|ALT',
    action = wezterm.action.MoveTab(i - 1),
  })
  table.insert(mykeys, {
    key = tostring(i),
    mods = 'LEADER',
    action = wezterm.action.ActivateTab(i - 1),
  })
end

table.insert(mykeys, {
  key = "l",
  mods = "LEADER",
  action= wezterm.action.ShowLauncher
})

table.insert(mykeys, {
  key = "[",
  mods = "LEADER",
  action="ActivateCopyMode"
})

table.insert(mykeys, {
  key = ',',
  mods = "LEADER",
  action = wezterm.action_callback(
    function(window, pane)
      window:perform_action(wezterm.action.SplitVertical (
        launch(pane)
      ),
      pane)
    end)
})

table.insert(mykeys, {
  key = ".",
  mods = "LEADER",
  action = wezterm.action_callback(function(window, pane)
    window:perform_action(wezterm.action.SplitHorizontal (
      launch(pane)
    ), pane)
  end)
})

-- shiroa daemons: attach/detach the persistent mux domain (added 2026-11-12)
-- LEADER (Ctrl+b) + a: attach "mux" and show its panes (e.g. the goreman tab)
-- LEADER (Ctrl+b) + d: detach "mux"; its panes keep running in wezterm-mux-server
table.insert(mykeys, {
  key = "a",
  mods = "LEADER",
  action = wezterm.action.AttachDomain 'mux'
})

table.insert(mykeys, {
  key = "d",
  mods = "LEADER",
  action = wezterm.action.DetachDomain { DomainName = 'mux' }
})

function basename(s)
  return string.gsub(s, '(.*[/\\])(.*)', '%2')
end

function launch(pane)
  -- nil for a pane whose process WezTerm cannot see, such as one in a
  -- mux domain.
  local process_name = pane:get_foreground_process_name()
  if process_name and basename(process_name) == "cmd.exe" then
    return cmd
  elseif pane:get_domain_name() ~= "local" or not process_name then
    return { domain = 'CurrentPaneDomain', cwd = '~' }
  elseif basename(process_name) == "bash.exe" then
    -- The process name has no arguments: bash.exe alone is not a login
    -- shell, so /etc/profile does not put /usr/bin on PATH.
    return { args = my_default_prog }
  else
    return { args = { process_name } }
  end
end

return {
  font = wezterm.font("Cica"),
  font_size = 21,
  default_prog = {"C:\\msys64\\usr\\bin\\bash.exe", "-i", "-l"},
  window_background_opacity = 0.8,
  window_padding = {
    left = 0,
    right = 0,
    top = 0,
    bottom = 0,
  },
  tab_bar_at_bottom = true,
  leader = { key = "b", mods = "CTRL", timeout_milliseconds = 1000 },
  keys = mykeys,
  launch_menu = launch_menu,
  set_environment_variables = envs,
  -- shiroa daemons: persistent multiplexer domain for start-daemons-here.ps1
  -- Panes spawned into "mux" are owned by wezterm-mux-server, so closing
  -- the window detaches them instead of killing them. No
  -- default_gui_startup_args on purpose: normal launches stay local.
  unix_domains = {
    { name = 'mux' }
  }
}
