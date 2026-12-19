package status

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var status_cmd = cobra.Command{
	Use:     "status",
	Short:   helpinfo.Text["status"],
	GroupID: "repo",
	Run:     run_status_cmd,
}

func init() {
	app.RepositoryDirFlag(&status_cmd)
	flag := status_cmd.Flags()
	flag.BoolP("show-lazy", "l", false, "show signatures of lazy files in the index")
	root.RootCmd.AddCommand(&status_cmd)
}

func run_status_cmd(cmd *cobra.Command, args []string) {
	var err error
	var params = repository.StatParams{
		Directory: app.RepositoryDir(cmd),
	}
	flag := cmd.Flags()
	params.ShowLazyFiles, err = flag.GetBool("show-lazy")
	if err != nil {
		return
	}

	repository.Stat(&params)
}
