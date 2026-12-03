// Ferry: share a folder or a local website with other devices,
// on the same Wi-Fi or over the internet, protected by a PIN.
//
// Started with no arguments (double-clicked) it opens the app window.
// With arguments it runs in the terminal.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var version = "dev"

type config struct {
	mode     string // "files" or "site"
	folder   string
	target   int // local port to forward in site mode
	port     int
	pin      string
	internet bool
	readOnly bool
	dropOnly bool // files mode: visitors can only upload, not see the folder
	hidden   bool // do not answer "who is sharing?" on the Wi-Fi

	stopAfter  time.Duration // stop sharing by itself after this long, 0 for never
	limit      int64         // speed limit for the whole share in bytes per second, 0 for none
	printTexts bool          // terminal version: print texts visitors send

	// notify tells the app about files and texts that visitors send, for
	// desktop notifications. nil in the terminal version.
	notify func(kind, from string, n int, detail string)
}

func main() {
	if l, ok := appLaunch(os.Args[1:]); ok {
		next, err := runApp(l)
		if err != nil {
			showError("Ferry could not start: " + err.Error())
			os.Exit(1)
		}
		if next != "" {
			startProgram(next)
		}
		return
	}
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	if err := runCLI(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// Older macOS versions pass "-psn_..." when an app is opened from Finder.
// launch is how the app was started, other than plainly.
type launch struct {
	background bool   // at sign-in: only the tray icon
	share      string // "Share with Ferry" on a folder: offer to share it
}

const backgroundFlag, shareFlag = "--background", "--share"

// appLaunch tells the app apart from the terminal version, which is used
// whenever there are other arguments.
func appLaunch(args []string) (launch, bool) {
	switch {
	case len(args) == 0 || isFinderLaunch(args):
		return launch{}, true
	case len(args) == 1 && args[0] == backgroundFlag:
		return launch{background: true}, true
	case len(args) == 2 && args[0] == shareFlag:
		return launch{share: args[1]}, true
	}
	return launch{}, false
}

func isFinderLaunch(args []string) bool {
	return len(args) == 1 && len(args[0]) > 5 && args[0][:5] == "-psn_"
}

func usage() {
	fmt.Printf(`Ferry %s: share a folder or a website from this computer.

Usage:
  ferry                        open the app window
  ferry files [folder]         share a folder (default: current folder)
  ferry site <port>            share a website already running on this PC

Options:
  --internet        also make it reachable from anywhere
  --pin 123456      choose the PIN instead of a random one
  --port 8080       port to listen on (default: first free from 8080)
  --read-only       files mode: disable uploads
  --drop            files mode: people can upload but cannot see the folder
  --stop-after 1h   stop sharing by itself after this long (like 30m or 2h)
  --limit 5MB       keep the whole share under this speed per second (like 500KB or 5MB)
`, version)
}

func parseArgs(args []string) (config, error) {
	cfg := config{mode: args[0]}
	fs := flag.NewFlagSet("ferry", flag.ContinueOnError)
	fs.Usage = usage
	fs.BoolVar(&cfg.internet, "internet", false, "")
	fs.StringVar(&cfg.pin, "pin", "", "")
	fs.IntVar(&cfg.port, "port", 0, "")
	fs.BoolVar(&cfg.readOnly, "read-only", false, "")
	fs.BoolVar(&cfg.dropOnly, "drop", false, "")
	fs.DurationVar(&cfg.stopAfter, "stop-after", 0, "")
	var limit string
	fs.StringVar(&limit, "limit", "", "")

	// Allow flags before or after the positional argument.
	var positional []string
	rest := args[1:]
	for len(rest) > 0 {
		if err := fs.Parse(rest); err != nil {
			return cfg, err
		}
		rest = fs.Args()
		if len(rest) > 0 {
			positional = append(positional, rest[0])
			rest = rest[1:]
		}
	}

	switch cfg.mode {
	case "files":
		cfg.folder = "."
		if len(positional) > 0 {
			cfg.folder = positional[0]
		}
	case "site":
		if len(positional) == 0 {
			return cfg, errors.New("site mode needs the port your website runs on, e.g. ferry site 3000")
		}
		p, err := strconv.Atoi(positional[0])
		if err != nil || p < 1 || p > 65535 {
			return cfg, fmt.Errorf("%q is not a valid port", positional[0])
		}
		cfg.target = p
	case "help", "-h", "--help":
		usage()
		os.Exit(0)
	case "version", "--version":
		fmt.Println(version)
		os.Exit(0)
	default:
		usage()
		return cfg, fmt.Errorf("unknown mode %q", cfg.mode)
	}
	if cfg.dropOnly && cfg.mode != "files" {
		return cfg, errors.New("--drop only works when sharing a folder")
	}
	if cfg.dropOnly && cfg.readOnly {
		return cfg, errors.New("--drop and --read-only cannot be used together")
	}
	if limit != "" {
		n, err := parseSpeed(limit)
		if err != nil {
			return cfg, err
		}
		cfg.limit = n
	}
	if cfg.stopAfter < 0 {
		return cfg, errors.New("--stop-after needs a length of time, like 30m or 2h")
	}
	return cfg, nil
}

func runCLI(cfg config) error {
	cfg.printTexts = true
	s, err := startShare(cfg)
	if err != nil {
		return err
	}
	fmt.Println()
	fmt.Println("PIN:", s.cfg.pin)
	if cfg.dropOnly {
		fmt.Println("People can send you files but cannot see what is in the folder.")
	}
	if !s.ends.IsZero() {
		fmt.Println("Sharing stops by itself at", s.ends.Format("15:04")+".")
	}
	fmt.Println()
	for i, u := range s.lanURLs() {
		fmt.Println("Same Wi-Fi: ", u)
		if i == 0 {
			printQR(s.withToken(u))
			fmt.Println("Scan to open on your phone (the code includes the PIN, so only show it to people you trust).")
		}
	}
	if cfg.internet {
		fmt.Println()
		fmt.Println("Starting internet link...")
		if err := s.startInternet(); err == nil {
			u, _ := s.tunnel()
			fmt.Println("Anywhere:   ", u)
			printQR(s.withToken(u))
		}
	}
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop.")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
		fmt.Println()
	case <-s.expired:
		fmt.Println()
		fmt.Println("Time is up.")
	}
	s.stop()
	return nil
}
