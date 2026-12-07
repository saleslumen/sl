package emails

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/saleslumen/sl/internal/cli"
	"github.com/spf13/cobra"
)

func newOperationsCommand(f *cli.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:               "operations",
		Short:             "Inspect Emails long-running operations",
		SilenceUsage:      true,
		SilenceErrors:     true,
		DisableAutoGenTag: true,
		Args:              cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(newOperationsGetCommand(f))
	return cmd
}

func newOperationsGetCommand(f *cli.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:               "get ID",
		Short:             "Get a discover operation",
		SilenceUsage:      true,
		SilenceErrors:     true,
		DisableAutoGenTag: true,
		Args:              requireSingleArg("operation id"),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDiscoverOperationGet(cmd.Context(), f, args[0])
		},
	}
	return cmd
}

func requireSingleArg(name string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return &cli.UsageError{Msg: name + " is required"}
		}
		return nil
	}
}

func normalizeDiscoverOperationID(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", &cli.UsageError{Msg: "operation id is required"}
	}
	const prefix = "operations/"
	if strings.HasPrefix(raw, prefix) {
		raw = strings.TrimPrefix(raw, prefix)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", &cli.UsageError{Msg: "operation id is required"}
	}
	if _, err := uuid.Parse(raw); err != nil {
		return "", &cli.UsageError{Msg: "operation id must be a UUID"}
	}
	return raw, nil
}

func runDiscoverOperationGet(ctx context.Context, f *cli.Factory, id string) error {
	id, err := normalizeDiscoverOperationID(id)
	if err != nil {
		return err
	}
	path := "/v1/operations/" + url.PathEscape(id)
	resp, err := doRequest(ctx, f, http.MethodGet, path, nil, nil)
	if err != nil {
		return err
	}
	return printObject(f, resp.Body)
}
