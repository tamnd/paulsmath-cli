package cli

import "github.com/spf13/cobra"

func (a *App) infoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Show Paul's Online Math Notes site statistics",
		Long: `info prints aggregate statistics about the site: total courses, total sections,
and the site URL.

Examples:
  paulsmath info
  paulsmath info -o json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			info, err := a.client.Stats(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(info)
		},
	}
}
