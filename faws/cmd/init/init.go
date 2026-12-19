package init

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var init_cmd = cobra.Command{
	Use:     "init [remote]",
	Short:   helpinfo.Text["init"],
	GroupID: "repo",
	Run:     run_init_cmd,
}

func init() {
	app.RepositoryDirFlag(&init_cmd)
	flags := init_cmd.Flags()
	flags.BoolP("force", "f", false, "initialize even if directory is non-empty")

	root.RootCmd.AddCommand(&init_cmd)
}

func run_init_cmd(cmd *cobra.Command, args []string) {
	// initialize the repository
	var params = repository.InitParams{
		Directory: app.RepositoryDir(cmd),
	}
	if len(args) > 0 {
		params.Remote = args[0]
	}
	repository.Init(&params)
}
