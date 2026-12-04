package hook

import (
	"fmt"
	"os"

	"github.com/chenniannian90/tools/cmd/internal/githooks"
	"github.com/spf13/cobra"
)

func init() {
	CmdHook.AddCommand(cmdHookRun)
}

var cmdHookRun = &cobra.Command{
	Use:   "run <hook> [args...]",
	Short: "git hook run",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()
		if err := githooks.Run(cwd, args[0], args[1:], os.Stderr); err != nil {
			fmt.Fprintf(os.Stderr, "%s 检查未通过: %v\n", args[0], err)
			os.Exit(1)
		}
	},
}
