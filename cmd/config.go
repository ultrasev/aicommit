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
		Short: "Manage aicommit configuration in ~/.config/aicommit",
	}
	cfg.AddCommand(newConfigInitCmd(), newConfigShowCmd(), newConfigPathCmd())
	return cfg
}

func newConfigPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print configuration directory and file locations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := config.Dir()
			if err != nil {
				return err
			}
			envPath, _ := config.EnvFilePath()
			fmt.Fprintf(cmd.OutOrStdout(), "dir:      %s\nconfig:   %s\nenv file: %s\n", dir, dir+"/config.toml", envPath)
			return nil
		},
	}
}

func newConfigShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show resolved configuration (API keys are masked)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := config.Load(config.FileConfig{})
			if err != nil {
				return err
			}
			dir, _ := config.Dir()
			fmt.Fprintf(cmd.OutOrStdout(), "provider: %s\nmodel:    %s\nbase_url: %s\napi_key:  %s\ndir:      %s\n",
				s.Provider, s.Model, s.BaseURL, config.MaskKey(s.APIKey), dir)
			return nil
		},
	}
}

func newConfigInitCmd() *cobra.Command {
	var nonInteractive bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Interactively write ~/.config/aicommit/config.toml and .env",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			in := cmd.InOrStdin()
			reader := bufio.NewReader(in)

			provider := "gemini"
			if nonInteractive {
				provider = "gemini"
			} else {
				v, err := prompt(reader, out, "Provider (gemini / openai / anthropic) [gemini]: ", "gemini")
				if err != nil {
					return err
				}
				provider = strings.ToLower(v)
			}

			envKeyName := map[string]string{
				"gemini":    "GEMINI_API_KEY",
				"openai":    "OPENAI_API_KEY",
				"anthropic": "ANTHROPIC_API_KEY",
			}[provider]
			if envKeyName == "" {
				return fmt.Errorf("unsupported provider %q (choose gemini, openai, or anthropic)", provider)
			}

			s, err := config.Load(config.FileConfig{Provider: provider})
			if err != nil {
				return err
			}
			model := s.Model
			baseURL := ""
			apiKey := s.APIKey

			if !nonInteractive {
				model, err = prompt(reader, out, fmt.Sprintf("Model [%s]: ", model), model)
				if err != nil {
					return err
				}
				baseURL, err = prompt(reader, out, "Custom base URL (optional, press Enter to skip): ", "")
				if err != nil {
					return err
				}
				if apiKey != "" {
					fmt.Fprintf(out, "API key already configured (%s)\n", config.MaskKey(apiKey))
					keep, perr := prompt(reader, out, "Enter new key to replace, or press Enter to keep: ", "")
					if perr != nil {
						return perr
					}
					if keep != "" {
						apiKey = keep
					}
				} else {
					apiKey, err = prompt(reader, out, fmt.Sprintf("%s: ", envKeyName), "")
					if err != nil {
						return err
					}
				}
			}

			if apiKey != "" {
				p, err := config.WriteEnvKey(envKeyName, apiKey)
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "Wrote %s\n", p)
			} else {
				return errors.New("API key cannot be empty")
			}

			p, err := config.Save(config.FileConfig{Provider: provider, Model: model, BaseURL: baseURL})
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Wrote %s\n", p)
			return nil
		},
	}
	cmd.Flags().BoolVar(&nonInteractive, "defaults", false, "write default Gemini config non-interactively (key from env if present)")
	return cmd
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
