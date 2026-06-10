package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lazymarcus005/marcus-code/internal/app"
	"github.com/lazymarcus005/marcus-code/internal/config"
)

func Execute() error {
	root := &cobra.Command{
		Use:   "marcus [prompt]",
		Short: "Marcus Code terminal harness",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Context())
			if err != nil {
				return err
			}

			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			providerName, _ := cmd.Flags().GetString("provider")
			printMode, _ := cmd.Flags().GetBool("print")
			if providerName == "" {
				providerName = cfg.Provider.Default
			}

			prompt := strings.TrimSpace(strings.Join(args, " "))
			if printMode {
				if prompt == "" {
					var detectErr error
					prompt, detectErr = app.DetectPrompt("")
					if detectErr != nil {
						return detectErr
					}
				}
				_, output, err := application.RunPrompt(cmd.Context(), prompt, providerName)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), output)
				return nil
			}

			if prompt != "" {
				_, output, err := application.RunPrompt(cmd.Context(), prompt, providerName)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), output)
				return nil
			}

			return runInteractive(cmd.Context(), cmd, application, providerName)
		},
	}

	root.Flags().BoolP("print", "p", false, "print mode")
	root.Flags().String("provider", "", "provider to use")

	root.AddCommand(initCmd(), doctorCmd(), providersCmd(), resumeCmd(), traceCmd())
	return root.Execute()
}

func initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create .marcus config",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.InitProjectConfig()
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s\n", cfg)
			return nil
		},
	}
}

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Validate config and providers",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Context())
			if err != nil {
				return err
			}
			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			for _, line := range application.Doctor() {
				fmt.Fprintln(cmd.OutOrStdout(), line)
			}
			return nil
		},
	}
}

func providersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "providers",
		Short: "Provider operations",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List configured providers",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Context())
			if err != nil {
				return err
			}
			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			for _, provider := range application.Router.List() {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", provider.Name(), provider.DefaultModel())
			}
			return nil
		},
	})
	return cmd
}

func resumeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "resume [session-id]",
		Short: "Resume latest or specified session",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Context())
			if err != nil {
				return err
			}
			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			sessionID := ""
			if len(args) == 1 {
				sessionID = args[0]
			} else {
				sessionID, err = application.Trace.LatestSessionID()
				if err != nil {
					return err
				}
			}

			session, events, err := application.Trace.LoadSession(sessionID)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "session %s provider=%s prompt=%q\n", session.ID, session.Provider, session.Prompt)
			for _, evt := range events {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", evt.Timestamp.Format("2006-01-02 15:04:05"), evt.Type, evt.ResultSummary)
			}
			return nil
		},
	}
}

func traceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trace <session-id|latest>",
		Short: "View trace output",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(cmd.Context())
			if err != nil {
				return err
			}
			application, err := app.New(cfg)
			if err != nil {
				return err
			}
			defer application.Close()

			sessionID := args[0]
			if sessionID == "latest" {
				sessionID, err = application.Trace.LatestSessionID()
				if err != nil {
					return err
				}
			}

			session, events, err := application.Trace.LoadSession(sessionID)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "session=%s provider=%s prompt=%q\n", session.ID, session.Provider, session.Prompt)
			for _, evt := range events {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", evt.Timestamp.Format("2006-01-02 15:04:05"), evt.Type, evt.Provider, evt.ResultSummary)
			}
			return nil
		},
	}
	return cmd
}

func runInteractive(ctx context.Context, cmd *cobra.Command, application *app.App, providerName string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "Marcus interactive mode. Type /exit to quit.")
	scanner := bufio.NewScanner(cmd.InOrStdin())
	for {
		fmt.Fprint(cmd.OutOrStdout(), "> ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.EqualFold(line, "/exit") {
			return nil
		}
		if strings.EqualFold(line, "/help") {
			fmt.Fprintln(cmd.OutOrStdout(), "/help /exit /provider <name>")
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "/provider ") {
			providerName = strings.TrimSpace(strings.TrimPrefix(line, "/provider "))
			fmt.Fprintf(cmd.OutOrStdout(), "provider=%s\n", providerName)
			continue
		}

		_, output, err := application.RunPrompt(ctx, line, providerName)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				fmt.Fprintf(cmd.OutOrStdout(), "error: %v\n", err)
				continue
			}
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), output)
	}
}
