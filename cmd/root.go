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

var version = "0.3.0"

// Execute runs the root CLI command.
func Execute() error {
	return newRootCmd().Execute()
}

func newRootCmd() *cobra.Command {
	var (
		provider string
		model    string
		baseURL  string
		autoYes  bool
		dryRun   bool
	)

	root := &cobra.Command{
		Use:           "aicommit",
		Short:         "Generate commit messages from staged git changes using AI",
		Version:       version,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCommit(cmd, provider, model, baseURL, autoYes, dryRun)
		},
	}
	root.Flags().StringVar(&provider, "provider", "", "provider protocol (gemini, openai, anthropic)")
	root.Flags().StringVar(&model, "model", "", "model name override")
	root.Flags().StringVar(&baseURL, "base-url", "", "API base URL override")
	root.Flags().BoolVarP(&autoYes, "yes", "y", false, "commit directly using the first candidate without prompting")
	root.Flags().BoolVar(&dryRun, "dry-run", false, "print candidate messages without committing")

	root.AddCommand(newConfigCmd())
	return root
}

func runCommit(cmd *cobra.Command, provider, model, baseURL string, autoYes, dryRun bool) error {
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.Load(config.FileConfig{Provider: provider, Model: model, BaseURL: baseURL})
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

	raw, err := client.Generate(ctx, commitmsg.SystemPrompt, commitmsg.BuildPrompt(diff))
	if err != nil {
		return fmt.Errorf("%s: %w", settings.Provider, err)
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
