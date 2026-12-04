package hook

import (
	"fmt"
	"os"

	"github.com/chenniannian90/tools/cmd/internal/githooks"
	"github.com/spf13/cobra"
)

func init() {
	CmdHook.AddCommand(cmdHookInit)
}

var cmdHookInit = &cobra.Command{
	Use:   "init",
	Short: "git hook init",
	Run: func(cmd *cobra.Command, args []string) {
		if err := githooks.Init(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	},
}
