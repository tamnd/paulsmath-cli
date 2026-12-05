package cli

import (
	"os"

	"github.com/spf13/cobra"
)

func (a *App) exportCmd() *cobra.Command {
	var outFile string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export all sections as JSONL",
		Long: `export fetches all sections from Paul's Online Math Notes and writes one JSON
record per line. Use --out to write to a file instead of stdout.

Examples:
  paulsmath export > paulsmath.jsonl
  paulsmath export --out paulsmath.jsonl
  paulsmath export -o csv > paulsmath.csv`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			sections, err := a.client.AllSections(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			if outFile != "" {
				f, err := os.Create(outFile)
				if err != nil {
					return codeError(exitError, err)
				}
				defer f.Close()
				r := a.newRendererTo(f)
				return r.Render(sections)
			}
			return a.renderOrEmpty(sections, len(sections))
		},
	}
	cmd.Flags().StringVar(&outFile, "out", "", "write output to FILE instead of stdout")
	return cmd
}
