package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/ultrasev/aicommit/internal/commitmsg"
	"github.com/ultrasev/aicommit/internal/config"
	"github.com/ultrasev/aicommit/internal/gitrepo"
	"github.com/ultrasev/aicommit/internal/llm"
	"github.com/ultrasev/aicommit/internal/ui"
)

var version = "0.4.0"

// Execute runs the root CLI command.
func Execute() error {
	return newRootCmd().Execute()
}

func newRootCmd() *cobra.Command {
	var (
		baseURL  string
		model    string
		apiKey   string
		language string
		autoYes  bool
		dryRun   bool
	)

	root := &cobra.Command{
		Use:           "aicommit",
		Short:         "Generate commit messages from staged git changes using an OpenAI-compatible API",
		Version:       version,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCommit(cmd, config.Overrides{BaseURL: baseURL, Model: model, APIKey: apiKey, Language: language}, autoYes, dryRun)
		},
	}
	root.Flags().StringVar(&baseURL, "base-url", "", "OpenAI-compatible base URL (e.g. https://api.openai.com/v1)")
	root.Flags().StringVar(&model, "model", "", "model name override")
	root.Flags().StringVar(&apiKey, "api-key", "", "API key override")
	root.Flags().StringVar(&language, "language", "", "commit message language (default en; e.g. en, zh/cn, ja)")
	root.Flags().BoolVarP(&autoYes, "yes", "y", false, "commit directly using the first candidate without prompting")
	root.Flags().BoolVar(&dryRun, "dry-run", false, "print candidate messages without committing")

	root.AddCommand(newConfigCmd())
	return root
}

func runCommit(cmd *cobra.Command, overrides config.Overrides, autoYes, dryRun bool) error {
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.Load(overrides)
	if err != nil {
		return err
	}

	repo := gitrepo.New("")
	diff, err := repo.StagedDiff(ctx)
	if err != nil {
		if errors.Is(err, gitrepo.ErrNoStagedChanges) {
			return errors.New("no staged changes; stage files with `git add` first")
		}
		return err
	}

	client, err := llm.New(settings)
	if err != nil {
		return err
	}

	raw, err := client.Generate(ctx, commitmsg.SystemPrompt(settings.Language), commitmsg.BuildPrompt(diff, settings.Language))
	if err != nil {
		return err
	}
	choices, err := commitmsg.ParseCandidates(raw)
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if dryRun {
		for _, c := range choices {
			fmt.Fprintln(out, c)
		}
		return nil
	}

	selected := choices[0]
	if !autoYes {
		selected, err = ui.Select(cmd.InOrStdin(), out, choices)
		if err != nil {
			return err
		}
	}
	if selected == "" {
		fmt.Fprintln(out, "Commit aborted.")
		return nil
	}
	if err := repo.Commit(ctx, selected); err != nil {
		return err
	}
	fmt.Fprintf(out, "Committed: %s\n", selected)
	return nil
}
