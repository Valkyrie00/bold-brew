package main

import (
	"bbrew/internal/services"
	"flag"
	"fmt"
	"os"
)

func main() {
	// Define flags
	brewfilePath := flag.String("f", "", "Path to Brewfile (show only packages from this Brewfile)")
	showVersion := flag.Bool("v", false, "Show version information")
	flag.Bool("version", false, "Show version information")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Bold Brew - A TUI for Homebrew package management\n\n")
		fmt.Fprintf(os.Stderr, "Usage: bbrew [options]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -f <path|url> Path or URL to Brewfile\n")
		fmt.Fprintf(os.Stderr, "  -v, --version Show version information\n")
		fmt.Fprintf(os.Stderr, "  -h, --help    Show this help message\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  bbrew                    Launch the TUI with all packages\n")
		fmt.Fprintf(os.Stderr, "  bbrew -f ~/Brewfile      Launch with packages from local Brewfile\n")
		fmt.Fprintf(os.Stderr, "  bbrew -f https://...     Launch with packages from remote Brewfile\n")
	}

	flag.Parse()

	// Handle --version flag (check both -v and --version)
	if *showVersion || isFlagPassed("version") {
		fmt.Printf("Bold Brew %s\n", services.AppVersion)
		os.Exit(0)
	}

	os.Exit(run(*brewfilePath))
}

// run starts the app and returns the exit code, so deferred cleanup (the
// downloaded Brewfile) runs before main exits.
func run(brewfile string) int {
	// Resolve Brewfile path (handles both local and remote URLs)
	source := ""
	if brewfile != "" {
		localPath, cleanup, err := services.ResolveBrewfilePath(brewfile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		defer cleanup()
		if localPath != brewfile {
			source = brewfile // downloaded from a URL
		}
		brewfile = localPath
	}

	// Initialize app service
	appService := services.NewAppService()
	// Configure Brewfile mode if path was provided
	if brewfile != "" {
		appService.SetBrewfilePath(brewfile)
		appService.SetBrewfileSource(source)
	}

	// Boot the application (load Homebrew data)
	if err := appService.Boot(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize: %v\n", err)
		return 1
	}

	// Build and run the TUI
	appService.BuildApp()
	if err := appService.GetApp().Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Application error: %v\n", err)
		return 1
	}
	return 0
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
