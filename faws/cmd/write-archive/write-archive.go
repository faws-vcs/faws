package write_archive

import (
	"bufio"
	"os"

	"github.com/faws-vcs/faws/faws/app"
	"github.com/faws-vcs/faws/faws/app/repository"
	"github.com/faws-vcs/faws/faws/cmd/helpinfo"
	"github.com/faws-vcs/faws/faws/cmd/root"
	"github.com/spf13/cobra"
)

var write_archive_cmd = cobra.Command{
	Use:     "write-archive <ref...>",
	Short:   helpinfo.Text["write-archive"],
	GroupID: "repo",
	Run:     run_write_archive_cmd,
}

func init() {
	app.RepositoryDirFlag(&write_archive_cmd)
	f := write_archive_cmd.Flags()
	f.StringP("output", "o", "", "the destination of the archive file. by default, this is empty, writing the archive to stdout. if you want to write the binary garbage to your terminal, pass '-' as your output.")
	root.RootCmd.AddCommand(&write_archive_cmd)
}

func run_write_archive_cmd(cmd *cobra.Command, args []string) {
	f := cmd.Flags()
	var params repository.WriteArchiveParams
	var err error
	params.Directory = app.RepositoryDir(cmd)
	params.Output, err = f.GetString("output")
	if err != nil {
		panic(err)
	}
	if len(args) != 0 {
		params.Ref = args
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Split(bufio.ScanWords)

		for scanner.Scan() {
			params.Ref = append(params.Ref, scanner.Text())
		}

		if err := scanner.Err(); err != nil {
			app.Fatal(err)
		}
	}

	repository.WriteArchive(&params)
}
