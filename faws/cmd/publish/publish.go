package publish

import (
	"os"

	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var publish_cmd = cobra.Command{
	Use:     "publish",
	Short:   helpinfo.Text["publish"],
	GroupID: "remote",
	Run:     run_publish_cmd,
}

func init() {
	app.RepositoryDirFlag(&publish_cmd)
	flag := publish_cmd.Flags()
	flag.StringP("sign", "s", "", "specify a signing identity other than your current primary")
	root.RootCmd.AddCommand(&publish_cmd)
}

func run_publish_cmd(cmd *cobra.Command, args []string) {
	var err error
	// publish from the repository
	var params = repository.PublishParams{
		Directory: app.RepositoryDir(cmd),
	}
	flag := cmd.Flags()
	params.TrackerURL = os.Getenv("FAWS_TRACKER")
	params.Sign, err = flag.GetString("sign")
	if err != nil {
		app.Fatal(err)
		return
	}
	repository.Publish(&params)
}
