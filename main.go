// Command lazyopenspec is a live terminal viewer for OpenSpec specs and
// changes. Leave it open next to your agents and watch the specs move.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
	"github.com/olegbilovus/lazyopenspec/internal/ui"
)

// version is set by release builds (-ldflags "-X main.version=v1.2.3").
var version = ""

// versionString reports the release version, or the module version that
// `go install ...@vX` records, or "dev".
func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func resolveSessions(paths []string) ([]ui.SessionTarget, error) {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	seen := make(map[string]bool, len(paths))
	targets := make([]ui.SessionTarget, 0, len(paths))
	for _, p := range paths {
		root, err := spec.FindRoot(p)
		if err != nil {
			return nil, err
		}
		key := root
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		targets = append(targets, ui.SessionTarget{
			Root:    root,
			Display: spec.DisplayRoot(p, root),
		})
	}
	return targets, nil
}

func parseArgs(args []string, fs *flag.FlagSet) ([]string, error) {
	var positional []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		positional, args = append(positional, args[0]), args[1:]
	}
	return positional, nil
}

func resolveTheme(flagVal, envVal string) (string, error) {
	raw := flagVal
	if strings.TrimSpace(raw) == "" {
		raw = envVal
	}
	name, ok := ui.NormalizeTheme(raw)
	if !ok {
		return "", fmt.Errorf("--theme must be one of %s (got %q)", strings.Join(ui.ThemeNames(), ", "), raw)
	}
	return name, nil
}

func resolveOLEDBlack(flagSet, flagVal bool, envVal string) (bool, error) {
	if flagSet {
		return flagVal, nil
	}
	raw := strings.TrimSpace(envVal)
	if raw == "" {
		return false, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("LAZYOPENSPEC_OLED must be a boolean (true/false/1/0), got %q", envVal)
	}
	return v, nil
}

func main() {
	interval := flag.Duration("interval", 0, "fixed polling interval for openspec/ edits (default: adaptive, 400ms in the active session while idle)")
	follow := flag.Bool("follow", false, "start in follow mode (jump to whatever changes)")
	portrait := flag.String("portrait", "auto", "stack panels above the main pane: auto (84 columns or fewer), always, never")
	themeFlag := flag.String("theme", "", "color theme: "+strings.Join(ui.ThemeNames(), ", ")+" (default: default, or $LAZYOPENSPEC_THEME)")
	oledFlag := flag.Bool("oled-black", false, "paint pure #000000 OLED black background across all themes (default: false, or $LAZYOPENSPEC_OLED)")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: lazyopenspec [flags] [path...]\n\n")
		fmt.Fprintf(os.Stderr, "Watches the openspec/ directory of each repo containing path (default: .).\n\n")
		flag.PrintDefaults()
	}
	// Accept flags before, between, or after paths: `lazyopenspec ~/repo-a --follow ~/repo-b`.
	positional, _ := parseArgs(os.Args[1:], flag.CommandLine) // ExitOnError handles failures
	oledFlagSet := false
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "interval":
			if *interval <= 0 {
				*interval = ui.DefaultPollInterval
			}
		case "oled-black":
			oledFlagSet = true
		}
	})
	if *showVersion {
		fmt.Println("lazyopenspec", versionString())
		return
	}

	portraitMode, ok := ui.ParsePortraitMode(*portrait)
	if !ok {
		fmt.Fprintf(os.Stderr, "lazyopenspec: --portrait must be auto, always, or never (got %q)\n", *portrait)
		os.Exit(2)
	}

	themeName, err := resolveTheme(*themeFlag, os.Getenv("LAZYOPENSPEC_THEME"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "lazyopenspec:", err)
		os.Exit(2)
	}

	oledBlack, err := resolveOLEDBlack(oledFlagSet, *oledFlag, os.Getenv("LAZYOPENSPEC_OLED"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "lazyopenspec:", err)
		os.Exit(2)
	}

	targets, err := resolveSessions(positional)
	if err != nil {
		fmt.Fprintln(os.Stderr, "lazyopenspec:", err)
		os.Exit(1)
	}

	p := tea.NewProgram(ui.NewProgramModel(ui.Options{
		Root:      targets[0].Root,
		Display:   targets[0].Display,
		Sessions:  targets,
		Interval:  *interval,
		Follow:    *follow,
		Portrait:  portraitMode,
		Theme:     themeName,
		OLEDBlack: oledBlack,
	}))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lazyopenspec:", err)
		os.Exit(1)
	}
}
