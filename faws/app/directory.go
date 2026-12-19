package app

import (
	"os"

	"github.com/spf13/cobra"
)

func RepositoryDirFlag(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringP("faws-dir", "C", "", "the directory of the faws repository. this is the working directory by default")
}

func RepositoryDir(cmd *cobra.Command) string {
	f := cmd.Flags()
	C, err := f.GetString("faws-dir")
	if err != nil {
		panic(err)
	}

	if C == "" {
		C, err = os.Getwd()
		if err != nil {
			panic(err)
		}
	}

	return C
}
