package main

import (
	"bbrew/internal/services"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	// Define flags
	brewfilePath := flag.String("f", "", "Path to Brewfile (show only packages from this Brewfile)")
	install := flag.Bool("install", false, "Install every package from the Brewfile without asking, then exit")
	noTUI := flag.Bool("no-tui", false, "With --install: run without the TUI and print one result line per entry")
	showVersion := flag.Bool("v", false, "Show version information")
	flag.Bool("version", false, "Show version information")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Bold Brew - A TUI for Homebrew package management\n\n")
		fmt.Fprintf(os.Stderr, "Usage: bbrew [options]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -f <path|url> Path or URL to Brewfile\n")
		fmt.Fprintf(os.Stderr, "  --install     Install every missing package from the Brewfile without asking, then exit\n")
		fmt.Fprintf(os.Stderr, "  --no-tui      With --install: no TUI; one tab-separated line per entry on stdout\n")
		fmt.Fprintf(os.Stderr, "                (status ok|skipped|failed, kind, name, detail), command output on stderr\n")
		fmt.Fprintf(os.Stderr, "  -v, --version Show version information\n")
		fmt.Fprintf(os.Stderr, "  -h, --help    Show this help message\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  bbrew                    Launch the TUI with all packages\n")
		fmt.Fprintf(os.Stderr, "  bbrew -f ~/Brewfile      Launch with packages from local Brewfile\n")
		fmt.Fprintf(os.Stderr, "  bbrew -f https://...     Launch with packages from remote Brewfile\n")
		fmt.Fprintf(os.Stderr, "  bbrew -f ~/Brewfile --install           Install the Brewfile in the TUI, then exit\n")
		fmt.Fprintf(os.Stderr, "  bbrew -f ~/Brewfile --install --no-tui  Install the Brewfile without the TUI\n")
		fmt.Fprintf(os.Stderr, "\nWith --install, the exit status is 0 when every package is installed,\n")
		fmt.Fprintf(os.Stderr, "1 when one or more failed, and 2 for usage or Brewfile errors.\n")
	}

	flag.Parse()

	// Handle --version flag (check both -v and --version)
	if *showVersion || isFlagPassed("version") {
		fmt.Printf("Bold Brew %s\n", services.AppVersion)
		os.Exit(0)
	}

	if (*install || *noTUI) && *brewfilePath == "" {
		fmt.Fprintf(os.Stderr, "Error: --install and --no-tui need a Brewfile (-f <path|url>)\n")
		os.Exit(2)
	}
	if *noTUI && !*install {
		fmt.Fprintf(os.Stderr, "Error: --no-tui only works with --install\n")
		os.Exit(2)
	}

	// Resolve Brewfile path (handles both local and remote URLs)
	var cleanup func()
	if *brewfilePath != "" {
		localPath, cleanupFn, err := services.ResolveBrewfilePath(*brewfilePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			if *install {
				os.Exit(2)
			}
			os.Exit(1)
		}
		*brewfilePath = localPath
		cleanup = cleanupFn
		defer cleanup()
	}

	if *install && *noTUI {
		summary, err := services.RunBrewfileInstall(*brewfilePath, os.Stdout, os.Stderr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			cleanup()
			os.Exit(2)
		}
		fmt.Fprintf(os.Stderr, "bbrew: %d installed, %d skipped, %d failed\n", summary.Installed, summary.Skipped, summary.Failed)
		cleanup()
		if summary.Failed > 0 {
			os.Exit(1)
		}
		return
	}

	// Initialize app service
	appService := services.NewAppService()
	// Configure Brewfile mode if path was provided
	if *brewfilePath != "" {
		appService.SetBrewfilePath(*brewfilePath)
	}
	appService.SetAutoInstall(*install)

	// Boot the application (load Homebrew data)
	if err := appService.Boot(); err != nil {
		log.Fatalf("Failed to initialize: %v", err)
	}

	// Build and run the TUI
	appService.BuildApp()
	if err := appService.GetApp().Run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}

	if *install {
		processed, failed, finished := appService.AutoInstallResult()
		switch {
		case !finished:
			fmt.Fprintln(os.Stderr, "bbrew: quit before the Brewfile install finished")
		case failed > 0:
			fmt.Fprintf(os.Stderr, "bbrew: Brewfile install finished with %d failure(s) out of %d package(s)\n", failed, processed)
		default:
			fmt.Printf("bbrew: Brewfile installed (%d package(s) installed)\n", processed)
			return
		}
		cleanup()
		os.Exit(1)
	}
}

// isFlagPassed checks if a flag was explicitly passed on the command line.
func isFlagPassed(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}
