package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/ultrasev/aicommit/internal/config"
)

func newConfigCmd() *cobra.Command {
	cfg := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration in ~/.config/aicommit/.env",
	}
	cfg.AddCommand(newConfigInitCmd(), newConfigShowCmd(), newConfigPathCmd())
	return cfg
}

func newConfigPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the global dotenv file location",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			p, err := config.EnvFilePath()
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), p)
			return nil
		},
	}
}

func newConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show resolved configuration (API key is masked)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := config.Load(config.Overrides{})
			if err != nil {
				return err
			}
			p, _ := config.EnvFilePath()
			fmt.Fprintf(cmd.OutOrStdout(), "OPENAI_BASE_URL=%s\nOPENAI_MODEL=%s\nOPENAI_API_KEY=%s\nCOMMIT_LANGUAGE=%s\nfile: %s\n",
				s.BaseURL, s.Model, config.MaskKey(s.APIKey), s.Language, p)
			return nil
		},
	}
}

func newConfigInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Interactively write ~/.config/aicommit/.env",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			reader := bufio.NewReader(cmd.InOrStdin())

			existing, err := config.Load(config.Overrides{})
			if err != nil {
				return err
			}

			baseURL, err := prompt(reader, out, fmt.Sprintf("OPENAI_BASE_URL [%s]: ", existing.BaseURL), existing.BaseURL)
			if err != nil {
				return err
			}
			model, err := prompt(reader, out, fmt.Sprintf("OPENAI_MODEL [%s]: ", existing.Model), existing.Model)
			if err != nil {
				return err
			}

			apiKey := existing.APIKey
			if apiKey != "" {
				fmt.Fprintf(out, "OPENAI_API_KEY is already set (%s)\n", config.MaskKey(apiKey))
			}
			label := "OPENAI_API_KEY: "
			if apiKey != "" {
				label = "Enter new OPENAI_API_KEY to replace, or press Enter to keep: "
			}
			keyInput, err := prompt(reader, out, label, "")
			if err != nil && apiKey == "" {
				return errors.New("OPENAI_API_KEY cannot be empty")
			}
			if keyInput != "" {
				apiKey = keyInput
			}
			if apiKey == "" {
				return errors.New("OPENAI_API_KEY cannot be empty")
			}

			language, err := prompt(reader, out, fmt.Sprintf("COMMIT_LANGUAGE [%s]: ", existing.Language), existing.Language)
			if err != nil {
				return err
			}

			p, err := config.WriteEnv(config.Settings{BaseURL: strings.TrimRight(baseURL, "/"), Model: model, APIKey: apiKey, Language: language})
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Wrote %s\n", p)
			return nil
		},
	}
}

func prompt(r *bufio.Reader, out interface{ Write([]byte) (int, error) }, label, def string) (string, error) {
	fmt.Fprint(out, label)
	line, err := r.ReadString('\n')
	v := strings.TrimSpace(line)
	if v == "" {
		v = def
	}
	if err != nil && v == "" {
		return "", err
	}
	return v, nil
}
