// Command heptarchy is the game's terminal frontend.
package main

import (
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	heptarchy "github.com/BemusedVermin/achlydesa-heptarchy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/frontend/tui"
)

func main() {
	if err := root().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// playOptions are the flags of the play command.
type playOptions struct {
	seed    uint64
	content string
	record  string
	dev     bool
}

func (o *playOptions) addFlags(cmd *cobra.Command) {
	cmd.Flags().Uint64Var(&o.seed, "seed", 1, "world seed")
	cmd.Flags().
		StringVar(&o.content, "content", "", "content folder to load instead of the embedded production content")
	cmd.Flags().BoolVar(&o.dev, "dev", false, "reload the content when its files change (needs --content)")
	cmd.Flags().StringVar(&o.record, "record", "", "keep this replay log up to date after every command")
}

// root is the command tree. A bare "heptarchy" runs play.
func root() *cobra.Command {
	opts := &playOptions{}
	cmd := &cobra.Command{
		Use:          "heptarchy",
		Short:        "Achlydesa: The Dreaming Heptarchy",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		RunE:         func(*cobra.Command, []string) error { return play(opts) },
	}
	opts.addFlags(cmd)

	playOpts := &playOptions{}
	playCmd := &cobra.Command{
		Use:   "play",
		Short: "Play in the terminal",
		Args:  cobra.NoArgs,
		RunE:  func(*cobra.Command, []string) error { return play(playOpts) },
	}
	playOpts.addFlags(playCmd)
	cmd.AddCommand(playCmd)
	return cmd
}

func play(opts *playOptions) error {
	if os.Getenv("DEBUG") != "" {
		f, err := tea.LogToFile("debug.log", "debug")
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
	}
	if opts.dev && opts.content == "" {
		return errors.New("--dev watches a folder: name it with --content")
	}
	reg, err := heptarchy.LoadContent(opts.content)
	if err != nil {
		return err
	}
	g, err := game.New(game.Config{Seed: opts.seed, Content: reg})
	if err != nil {
		return err
	}
	app, err := tui.NewApp(g)
	if err != nil {
		return err
	}
	if opts.record != "" {
		app.Record = func(g *game.Game) error { return record(g, opts.record) }
	}
	program := tea.NewProgram(app)
	if opts.dev {
		stop, err := content.Watch(opts.content, func(reg *content.Registry, err error) {
			program.Send(tui.ContentMsg{Reload: func(g *game.Game) error {
				if err != nil {
					return err
				}
				return g.SwapContent(reg)
			}})
		})
		if err != nil {
			return err
		}
		defer stop()
	}
	if _, err := program.Run(); err != nil {
		return err
	}
	return app.Err()
}

func record(g *game.Game, path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}()
	return tui.WriteReplay(g, f)
}
