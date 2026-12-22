# jqp

a TUI playground for exploring jq.

![jqp](https://user-images.githubusercontent.com/23270779/191256434-05aeda9d-9ee2-4b5e-a23f-6548dac08fdb.gif)

This application utilizes [itchyny's](https://github.com/itchyny) implementation of `jq` written in Go, [`gojq`](https://github.com/itchyny/gojq).

## Installation

### homebrew

```bash
brew install jqp
```

### macports

```bash
sudo port install jqp
```

### Arch Linux
Available through the Arch User Repository as [jqp-bin](https://aur.archlinux.org/packages/jqp-bin).
```bash
yay -S jqp-bin
```

### Snap install
<a href="https://snapcraft.io/jqp"><img src="https://snapcraft.io/jqp/badge.svg" alt="Snap Status"></a>

```
sudo snap install jqp
```

### GitHub releases

Download the relevant asset for your operating system from the latest GitHub release. Unpack it, then move the binary to somewhere accessible in your `PATH`, e.g. `mv ./jqp /usr/local/bin`.

### Build from source

Clone this repository, build from source with `cd jqp && go build`, then move the binary to somewhere accessible in your `PATH`, e.g. `mv ./jqp /usr/local/bin`.

## Usage

```
➜ jqp --help
jqp is a terminal user interface (TUI) for exploring the jq command line utility.

You can use it to run jq queries interactively. If no query is provided, the interface will prompt you for one.

The command accepts an optional query argument which will be executed against the input JSON or newline-delimited JSON (NDJSON).
You can provide the input JSON or NDJSON either through a file or via standard input (stdin).
When standard output (stdout) is piped or redirected, set printResults in the config file to write the query's results to it when you quit.

Usage:
  jqp [query] [flags]

Flags:
      --config string   path to config file (default is $HOME/.jqp.yaml)
  -f, --file string     path to the input JSON file
  -h, --help            help for jqp
      --max-lines int   keep at most this many NDJSON lines from stdin, dropping the oldest (0 keeps all) (default 100000)
      --run-on-type     run the query as you type, not only on enter (ctrl+g toggles it)
  -t, --theme string    jqp theme
  -v, --version         version for jqp
```

`jqp` also supports input from STDIN. STDIN takes precedence over the command-line flag. Additionally, you can pass an optional query argument to jqp that it will execute upon loading.

```
➜ curl "https://api.github.com/repos/jqlang/jq/issues" | jqp '.[] | {"title": .title, "url": .url}'
```

> [!NOTE]
> Valid JSON or NDJSON [(newline-delimited JSON)](https://jsonlines.org/) can be provided as input to `jqp`.

### Streaming input

Newline-delimited JSON (NDJSON) on STDIN is shown as it arrives, so you can explore a live log:

```
➜ tail -f app.log | jqp 'select(.level == "error")'
```

New lines are added to the input panel, and the current query runs on them as they arrive. While input keeps arriving, both panels follow the newest lines; scroll up to stay where you are, and press `G` to follow again. Lines that aren't JSON, such as a startup banner, are skipped and counted in the input panel's label. Pipe `docker logs`, `docker compose logs` or `kubectl logs` straight in, timestamps and prefixes included. If the query fails on some lines, results from the other lines are kept, as `jq` does, and the output panel's label counts the failures.

To keep memory bounded, `jqp` keeps the newest 100,000 NDJSON lines from STDIN and drops older ones along with their results. Old lines are dropped in steps of a tenth of the limit, so between 90% and 100% of it is kept. A file opened with `-f` is always shown in full. The input panel shows how many lines it is keeping once it starts dropping them. Change the limit with `--max-lines` or the `maxLines` [configuration option](#configuration), or set it to `0` to keep every line.

### Piping output

When STDOUT is piped or redirected, `jqp` draws on the terminal. Set `printResults` to `true` in your [configuration file](#configuration) and `jqp` writes the query's results to STDOUT when you quit with `ctrl-c`, one per line, so it fits in a pipeline:

```
➜ jqp < data.json | rg 'something' > matches.ndjson
```

These are the results shown in the output panel, the same ones `ctrl-s` saves. If no query has succeeded yet, or `printResults` isn't set, nothing is written.

## Keybindings

| **Keybinding** | **Action** |
|:---------------|:-----------|
| `tab` | cycle through sections |
| `shift-tab` | cycle through sections in reverse |
| `ctrl-y` | copy query to system clipboard[^1] |
| `ctrl-s` | save output to file (copy to clipboard if file not specified) |
| `ctrl-t` | toggle showing/hiding input panel |
| `ctrl-o` | toggle wrapping long lines; unwrapped, they are cut at the panel's edge |
| `ctrl-g` | toggle running the query as you type ([run on type](#run-on-type)) |
| `ctrl-c` | quit program / kill long-running query |

### Query Mode

| **Keybinding** | **Action** |
|:---------------|:-----------|
| `enter` | execute query |
| `↑`/`↓` | cycle through [query history](#query-history) |
| `ctrl-r` | search query history |
| `→`/`ctrl-f` | at the end of the query, accept the [key completion](#key-completion) shown |
| `ctrl-n`/`ctrl-p` | show the next/previous key completion |
| `ctrl-a` | go to beginning of line |
| `ctrl-e` | go to end of line |
| `←`/`ctrl-b` | move cursor one character to left |
| `→`/`ctrl-f`| move cursor one character to right |
| `ctrl-k` | delete text after cursor line |
| `ctrl-u` | delete text before cursor |
| `ctrl-w` | delete word to left |
| `ctrl-d` | delete character under cursor |

### Run on type

Press `ctrl-g`, or start `jqp` with `--run-on-type`, and the query runs as you type, a moment after you stop, in place of a run still going. Results stay as they were while the query is half written and doesn't parse, and the status bar says why. Only queries you run with `enter` are kept in the [history](#query-history). Set `runOnType: true` in the [configuration file](#configuration) to start every session this way.

### Query history

Queries you run are kept in `~/.jqp_history`, so `↑` brings back queries from earlier runs too. `ctrl-r` searches them: type to filter by fuzzy match, as in fzf, `↑`/`↓` to pick one, and `enter` to put it in the query box, to edit or run. `esc` goes back to the query you were writing. Each query is kept once, where you last ran it, and the newest 512 are kept. Set `JQP_HISTFILE` to keep them in another file, or set it to an empty string to keep no history:

```
➜ export JQP_HISTFILE=~/.config/jqp/history
```

### Key completion

As you write a key, such as `.us` or `.users[] | .na`, the keys that complete it are looked up in the input, and the first is shown faintly after the query. Press `→` or `ctrl-f` to accept it, and `ctrl-n`/`ctrl-p` to see the others. Keys that need quotes, such as `first name` or `content-type`, are offered once you type the quote: `."fi` completes to `."first name"` and `.["fi` to `.["first name"]`. Keys are looked up in the first 100 values of the input, within its first 8 MB.

### Input Preview and Output Mode

| **Keybinding** | **Action** |
|:---------------|:-----------|
| `↑/k` | up |
| `↓/j` | down |
| `←/h`, `→/l` | scroll sideways, when lines aren't wrapped |
| `ctrl-u` | page up |
| `ctrl-d` | page down |
| `g/home` | go to top |
| `G/end` | go to bottom, and keep following new input until you scroll up |

### Changing keybindings

Set `keys` in the [configuration file](#configuration) to bind an action to other keys. The keys you list replace the action's default keys, and an empty list unbinds it.

Accept key completions with `tab`. With no completion shown, `tab` still cycles through sections:

```yaml
keys:
  acceptCompletion: [tab, right]
```

Move an action to another key, or give it several:

```yaml
keys:
  toggleWrap: [ctrl+x]          # in place of ctrl+o
  saveOutput: [ctrl+s, f2]
  quit: [ctrl+c, ctrl+q]
```

Unbind an action, such as the history search, so its key does nothing:

```yaml
keys:
  searchHistory: []
```

Swap a key between actions. A key can only be bound to one, so free it first:

```yaml
keys:
  copyQuery: [ctrl+o]           # ctrl+o was toggleWrap's
  toggleWrap: [ctrl+y]
```

Scroll the panels with vim keys only, unbinding the arrows, `space`, `b`, `f`, `u` and `d` there:

```yaml
keys:
  scrollUp: [k]
  scrollDown: [j]
  scrollLeft: [h]
  scrollRight: [l]
  halfPageUp: [ctrl+u]
  halfPageDown: [ctrl+d]
```

Keys are written as `ctrl+a`, `alt+b`, `shift+tab`, `f1`, `pgup`, `space`, `enter`, `esc`, or a character. Some keys reach `jqp` as other keys in most terminals: `ctrl+/` arrives as `ctrl+_`, and `ctrl+?` as `backspace`. Terminals that support the kitty keyboard protocol, such as Ghostty, kitty and WezTerm, tell more keys apart. `jqp` won't start if a key is misspelled, if the same key is bound to two actions that would both take it, if an action that works everywhere is bound to a key the query box uses, or if `quit` has no key. The query box's editing keys can't be changed.

| **Action** | **Default keys** |
|:-----------|:-----------------|
| `quit` | `ctrl+c` |
| `nextSection` / `prevSection` | `tab` / `shift+tab` |
| `back` | `esc` |
| `submit` | `enter` |
| `saveOutput` | `ctrl+s` |
| `copyQuery` | `ctrl+y` |
| `toggleInput` | `ctrl+t` |
| `toggleWrap` | `ctrl+o` |
| `searchHistory` | `ctrl+r` |
| `toggleRunOnType` | `ctrl+g` |
| `prevQuery` / `nextQuery` | `up` / `down` |
| `acceptCompletion` | `right`, `ctrl+f` |
| `nextCompletion` / `prevCompletion` | `ctrl+n` / `ctrl+p` |
| `scrollUp` / `scrollDown` | `up`, `k` / `down`, `j` |
| `scrollLeft` / `scrollRight` | `left`, `h` / `right`, `l` |
| `pageUp` / `pageDown` | `pgup`, `b` / `pgdown`, `space`, `f` |
| `halfPageUp` / `halfPageDown` | `ctrl+u`, `u` / `ctrl+d`, `d` |
| `top` / `bottom` | `g`, `home` / `G`, `end` |

## Configuration

`jqp` can be configured with a configuration file. By default, `jqp` will search your home directory for a YAML file named `.jqp.yaml`. A path to a YAML configuration file can also be provided to the `--config` command-line flag.

```bash
➜ jqp --config ~/my_jqp_config.yaml < data.json
```

If a configuration option is present in both the configuration file and the command-line, the command-line option takes precedence. For example, if a theme is specified in the configuration file and via `-t/--theme flag`, the command-line flag will take precedence.

### Available Configuration Options

```yaml
theme:
  name: "nord" # controls the color scheme
  chromaStyleOverrides: # override parts of the chroma style
    kc: "#009900 underline" # keys use the chroma short names
indent: 2 # number of spaces used to indent JSON (defaults to 4)
mouse: false # turn off mouse support (defaults to true)
lineWrap: false # cut long lines at the panel's edge instead of wrapping them (defaults to true)
printResults: true # write the query's results to STDOUT on quit when it is piped (defaults to false)
maxLines: 50000 # newest NDJSON lines kept from STDIN (defaults to 100000; 0 keeps all)
runOnType: true # run the query as you type, not only on enter (defaults to false)
keys: # bind actions to other keys; see Changing keybindings
  acceptCompletion: [tab, right]
```

## Indentation

By default, `jqp` indents the input data and query results with 4 spaces. You can change the number of spaces used per indentation level with the `indent` option in your [configuration file](#configuration). This can make deeply nested JSON easier to read by fitting more data on screen. The setting only affects how JSON is displayed: results saved to a file or copied to the clipboard stay compact, one value per line.

```yaml
indent: 2
```

## Mouse

Click the query box or either panel to focus it, the same as pressing `tab`. The mouse wheel scrolls whichever panel is under the pointer, and scrolls it sideways with `Shift` held, or with a sideways swipe, when lines aren't wrapped. Drag a panel's scrollbar, on its right border, to scroll it, or click the border to jump there. Unwrapped lines have one on the bottom border too, for scrolling sideways.

While mouse support is on, your terminal passes clicks and drags to `jqp`, so hold a modifier key to select text: `Shift` in most terminals, or `Option` in iTerm2. To turn mouse support off and select text with a plain drag, set `mouse` to `false` in your [configuration file](#configuration).

```yaml
mouse: false
```

## Themes

Themes can be specified on the command-line via the `-t/--theme <themeName>` flag. You can also set a theme in your [configuration file](#configuration).

```yaml
theme:
  name: "monokai"
```

<img width="1624" alt="Screen Shot 2022-10-02 at 5 31 40 PM" src="https://user-images.githubusercontent.com/23270779/193477383-db5ca769-12bf-4fd0-b826-b1fd4086eac3.png">

### Chroma Style Overrides

Overrides to the chroma styles used for a theme can be configured in your [configuration file](#configuration).

For the list of short keys, see [`chroma.StandardTypes`](https://github.com/alecthomas/chroma/blob/d38b87110b078027006bc34aa27a065fa22295a1/types.go#L210-L308). To see which token to use for a value, see the [JSON lexer](https://github.com/alecthomas/chroma/blob/master/lexers/embedded/json.xml) (look for `<token>` tags). To see the color and what's used in the style you're using, look for your style in the chroma [styles directory](https://github.com/alecthomas/chroma/tree/master/styles).

```yaml
theme:
  name: "monokai" # name is required to know which theme to override
  chromaStyleOverrides:
    kc: "#009900 underline"
```

You can change non-syntax colors using the `styleOverrides` key:
```yaml
theme:
  styleOverrides:
    primary: "#c4b28a"
    secondary: "#8992a7"
    error: "#c4746e"
    inactive: "#a6a69c"
    success: "#87a987"
```

Themes are broken up into [light](#light-themes) and [dark](#dark-themes) themes. Light themes work best in terminals with a light background and dark themes work best in a terminal with a dark background. If no theme is specified or a non-existent theme is provided, the default theme is used, which was created to work with both terminals with a light and dark background.

### Light Themes

- `abap`
- `algol`
- `arduino`
- `autumn`
- `borland`
- `catppuccin-latte`
- `colorful`
- `emacs`
- `friendly`
- `github`
- `gruvbox-light`
- `hrdark`
- `igor`
- `lovelace`
- `manni`
- `monokai-light`
- `murphy`
- `onesenterprise`
- `paraiso-light`
- `pastie`
- `perldoc`
- `pygments`
- `rainbow_dash`
- `solarized-light`
- `tango`
- `trac`
- `visual_studio`
- `vulcan`
- `xcode`

### Dark Themes

- `average`
- `base16-snazzy`
- `catppuccin-frappe`
- `catppuccin-macchiato`
- `catppuccin-mocha`
- `doom-one`
- `doom-one2`
- `dracula`
- `fruity`
- `github-dark`
- `gruvbox`
- `monokai`
- `native`
- `nord`
- `paraiso-dark`
- `rrt`
- `solarized-dark`
- `solarized-dark256`
- `swapoff`
- `vim`
- `witchhazel`
- `xcode-dark`

## Built with:

- [Bubbletea](https://github.com/charmbracelet/bubbletea)
- [Bubbles](https://github.com/charmbracelet/bubbles)
- [Lipgloss](https://github.com/charmbracelet/lipgloss)
- [gojq](https://github.com/itchyny/gojq)
- [chroma](https://github.com/alecthomas/chroma)

## Credits

- [jqq](https://github.com/jcsalterego/jqq) for inspiration

--------

[^1]: `jqp` uses [https://github.com/atotto/clipboard](https://github.com/atotto/clipboard) for clipboard functionality. Things should work as expected with OSX and Windows. Linux, Unix require `xclip` or `xsel` to be installed.
