package cat_file

import (
	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var cat_file_cmd = cobra.Command{
	Use:               "cat-file object-hash",
	Short:             helpinfo.Text["cat-file"],
	GroupID:           "repo",
	Run:               run_cat_file_cmd,
	ValidArgsFunction: repository.InferenceRefArg(0),
}

func init() {
	app.RepositoryDirFlag(&cat_file_cmd)
	flags := cat_file_cmd.Flags()
	flags.BoolP("pretty-print", "p", false, "pretty-print the contents of object based on its type.")
	root.RootCmd.AddCommand(&cat_file_cmd)
}

func run_cat_file_cmd(cmd *cobra.Command, args []string) {
	if len(args) != 1 {
		cmd.Help()
		return
	}

	object := args[len(args)-1]

	pretty_print, err := cmd.Flags().GetBool("pretty-print")
	if err != nil {
		panic(err)
	}

	var params = repository.CatFileParams{
		Directory:   app.RepositoryDir(cmd),
		Ref:         object,
		PrettyPrint: pretty_print,
	}
	repository.CatFile(&params)
}
