package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/noahgorstein/jqp/tui/bubbles/jqplayground"
	"github.com/noahgorstein/jqp/tui/keys"
	"github.com/noahgorstein/jqp/tui/theme"
	"github.com/noahgorstein/jqp/tui/utils"
)

var rootCmd = &cobra.Command{
	Version: "0.9.0",
	Use:     "jqp [query]",
	Short:   "jqp is a TUI to explore jq",
	Long: `jqp is a terminal user interface (TUI) for exploring the jq command line utility.
	
You can use it to run jq queries interactively. If no query is provided, the interface will prompt you for one.

The command accepts an optional query argument which will be executed against the input JSON or newline-delimited JSON (NDJSON). 
You can provide the input JSON or NDJSON either through a file or via standard input (stdin).
When standard output (stdout) is piped or redirected, set printResults in the config file to write the query's results to it when you quit.`,
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		query := ""
		if len(args) == 1 {
			query = strings.TrimSpace(args[0])
		}

		configTheme := viper.GetString(configKeysName.themeName)
		if !cmd.Flags().Changed(flagsName.theme) {
			flags.theme = configTheme
		}
		themeOverrides := viper.GetStringMapString(configKeysName.themeOverrides)

		styleOverrides := viper.GetStringMapString(configKeysName.styleOverrides)
		jqtheme, defaultTheme := theme.GetTheme(flags.theme, styleOverrides)

		// If not using the default theme,
		// and if theme specified is the same as in the config,
		// which happens if the theme flag was used,
		// apply chroma style overrides.
		if !defaultTheme && configTheme == flags.theme && len(themeOverrides) > 0 {
			// Reverse chroma.StandardTypes to be keyed by short string
			chromaTypes := make(map[string]chroma.TokenType)
			for tokenType, short := range chroma.StandardTypes {
				chromaTypes[short] = tokenType
			}

			builder := jqtheme.ChromaStyle.Builder()
			for k, v := range themeOverrides {
				builder.Add(chromaTypes[k], v)
			}
			style, err := builder.Build()
			if err == nil {
				jqtheme.ChromaStyle = style
			}
		}

		// indent controls how many spaces are used per level when prettifying
		// JSON output. An unset or non-positive value falls back to the default.
		indent := viper.GetInt(configKeysName.indent)

		// mouse enables clicking to focus panels and wheel scrolling under the
		// pointer. It is on unless the config sets it to false.
		viper.SetDefault(configKeysName.mouse, true)
		mouse := viper.GetBool(configKeysName.mouse)

		// lineWrap wraps long lines; off, they are cut at the panel's edge. ctrl+o
		// toggles it.
		viper.SetDefault(configKeysName.lineWrap, true)

		// maxLines bounds memory for long NDJSON streams on stdin by keeping
		// only the newest lines. The flag takes precedence over the config file.
		if !cmd.Flags().Changed(flagsName.maxLines) && viper.IsSet(configKeysName.maxLines) {
			flags.maxLines = viper.GetInt(configKeysName.maxLines)
		}
		if flags.maxLines < 0 {
			return errors.New("max-lines must be 0 or more")
		}

		// keys binds actions to keys in place of their defaults.
		keymap := keys.Default()
		if err := keymap.Set(viper.GetStringMapStringSlice(configKeysName.keys)); err != nil {
			return err
		}

		// Input is read in the background, so the UI opens at once and
		// NDJSON streams like `tail -f app.log | jqp` show lines as they arrive.
		input, name := io.Reader(os.Stdin), "STDIN"
		if !isInputFromPipe() {
			file, err := getFile()
			if err != nil {
				return err
			}
			defer file.Close()
			// A file opened with -f is always shown in full.
			input, name, flags.maxLines = file, filepath.Base(flags.filepath), 0
		}

		bubble, err := jqplayground.New(input, name, query, jqtheme, indent, flags.maxLines, mouse)
		if err != nil {
			return err
		}
		bubble.SetWrap(viper.GetBool(configKeysName.lineWrap))
		bubble.SetKeys(keymap)
		// runOnType runs the query as it is typed; the flag takes precedence.
		if !cmd.Flags().Changed(flagsName.runOnType) {
			flags.runOnType = viper.GetBool(configKeysName.runOnType)
		}
		bubble.SetRunOnType(flags.runOnType)
		bubble.LoadHistory(historyFile())
		// With stdout piped or redirected, the UI is drawn on the terminal, and
		// with printResults set the results are written to stdout on exit.
		var opts []tea.ProgramOption
		var results io.Writer
		if !term.IsTerminal(os.Stdout.Fd()) {
			if viper.GetBool(configKeysName.printResults) {
				results = os.Stdout
			}
			tty, err := utils.OpenTerminal()
			if err != nil {
				return fmt.Errorf("stdout is not a terminal, and the terminal can't be opened to draw on: %w", err)
			}
			defer tty.Close()
			opts = append(opts, tea.WithOutput(tty))
		}
		m, err := tea.NewProgram(bubble, opts...).Run()
		if err != nil {
			return err
		}
		if m, ok := m.(jqplayground.Bubble); ok {
			return finish(m.ExitMessage, m.Results(), results)
		}
		return nil
	},
}

func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
		if err := viper.ReadInConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "Config file %s was unable to be read: %v\n", viper.ConfigFileUsed(), err)
		}
		return
	}
	// Find home directory.
	home, err := os.UserHomeDir()
	cobra.CheckErr(err)

	// Search config in home directory
	viper.AddConfigPath(home)

	// register the config file
	viper.SetConfigName(".jqp")

	// only read from yaml files
	viper.SetConfigType("yaml")

	// Try to read the default config file
	if err := viper.ReadInConfig(); err != nil {
		// Check if the error is due to the file not existing
		var errFileNotFound viper.ConfigFileNotFoundError
		if !errors.As(err, &errFileNotFound) {
			// For errors other than file not found, print the error message
			fmt.Fprintf(os.Stderr, "Default config file %s was unable to be read: %v\n", viper.ConfigFileUsed(), err)
		}
	}
}

var flags struct {
	filepath, theme string
	maxLines        int
	runOnType       bool
}

var flagsName = struct {
	file, fileShort, theme, themeShort, maxLines, runOnType string
}{
	runOnType:  "run-on-type",
	maxLines:   "max-lines",
	file:       "file",
	fileShort:  "f",
	theme:      "theme",
	themeShort: "t",
}

var configKeysName = struct {
	themeName      string
	themeOverrides string
	styleOverrides string
	indent         string
	mouse          string
	lineWrap       string
	printResults   string
	maxLines       string
	keys           string
	runOnType      string
}{
	runOnType:      "runOnType",
	keys:           "keys",
	maxLines:       "maxLines",
	themeName:      "theme.name",
	themeOverrides: "theme.chromaStyleOverrides",
	styleOverrides: "theme.styleOverrides",
	indent:         "indent",
	mouse:          "mouse",
	lineWrap:       "lineWrap",
	printResults:   "printResults",
}

var cfgFile string

func Execute() error {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "path to config file (default is $HOME/.jqp.yaml)")

	rootCmd.Flags().StringVarP(
		&flags.filepath,
		flagsName.file,
		flagsName.fileShort,
		"", "path to the input JSON file")

	rootCmd.Flags().StringVarP(
		&flags.theme,
		flagsName.theme,
		flagsName.themeShort,
		"", "jqp theme")

	rootCmd.Flags().BoolVar(
		&flags.runOnType,
		flagsName.runOnType,
		false, "run the query as you type, not only on enter (ctrl+g toggles it)")

	rootCmd.Flags().IntVar(
		&flags.maxLines,
		flagsName.maxLines,
		100_000, "keep at most this many NDJSON lines from stdin, dropping the oldest (0 keeps all)")

	return rootCmd.Execute()
}
