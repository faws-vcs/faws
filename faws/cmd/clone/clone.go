package init

import (
	"os"

	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var clone_cmd = cobra.Command{
	Use:     "clone remote [directory]",
	Short:   helpinfo.Text["clone"],
	GroupID: "remote",
	Run:     run_clone_cmd,
}

func init() {
	app.RepositoryDirFlag(&clone_cmd)
	root.RootCmd.AddCommand(&clone_cmd)
}

func run_clone_cmd(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		cmd.Help()
		os.Exit(1)
	}

	// initialize the repository
	var params = repository.CloneParams{
		Directory: app.RepositoryDir(cmd),
		Remote:    args[0],
	}

	params.TrackerURL = os.Getenv("FAWS_TRACKER")

	// use the second argument as repository location, if supplied
	if len(args) > 1 {
		params.Directory = args[1]
	}

	repository.Clone(&params)
}
