package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/media"
	"sleeve-tui/internal/navidrome"
	"sleeve-tui/internal/tui"
)

var version = "dev"

func main() { os.Exit(run(os.Args[1:])) }
func run(arguments []string) int {
	flags := flag.NewFlagSet("sleeve-tui", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	path := flags.String("config", "", "connection file (default: $XDG_CONFIG_HOME/sleeve-tui/connection.json)")
	noImport := flags.Bool("no-import", false, "do not use the desktop Sleeve connection when no TUI connection exists")
	check := flags.Bool("check", false, "check the saved Navidrome connection, then exit")
	showVersion := flags.Bool("version", false, "print version and exit")
	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "sleeve-tui: unexpected argument; use --help")
		return 2
	}
	if *showVersion {
		fmt.Println("sleeve-tui", version)
		return 0
	}
	// Keep Go's heap small; audio remains in a separately bounded decoder process.
	debug.SetMemoryLimit(8 << 20)
	debug.SetGCPercent(50)
	if *path == "" {
		value, err := config.DefaultPath()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		*path = value
	}
	connection, err := config.Load(*path, !*noImport)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sleeve-tui:", err)
		return 1
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if *check {
		if connection.Token == "" {
			fmt.Fprintln(os.Stderr, "sleeve-tui: no saved connection; run the TUI to sign in")
			return 1
		}
		client := navidrome.New(connection)
		defer client.Close()
		if err := client.Ping(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "sleeve-tui:", err)
			return 1
		}
		fmt.Println("Navidrome connection OK")
		return 0
	}
	model := tui.New(ctx, *path, connection)
	desktop := &tui.DesktopPlayer{Model: model}
	program := tea.NewProgram(desktop, tea.WithContext(ctx), tea.WithFPS(15))
	controls, err := media.New(ctx, model.MediaState(), func(c media.Command) { program.Send(c) })
	if err == nil {
		desktop.Controls = controls
		defer controls.Close()
	}
	_, runErr := program.Run()
	closeErr := model.Close()
	if err := errors.Join(runErr, closeErr); err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "sleeve-tui:", err)
		return 1
	}
	return 0
}
