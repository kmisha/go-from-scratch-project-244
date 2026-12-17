package main

import (
	"context"
	"fmt"
	"os"

	"code"
	"github.com/urfave/cli/v3"
)

func main() {
	app := &cli.Command{
		Name: "gendiff", Usage: "Compares two configuration files and shows a difference.",
		ArgsUsage: "<filepath1> <filepath2>",
		Flags:     []cli.Flag{&cli.StringFlag{Name: "format", Aliases: []string{"f"}, Value: "stylish", Usage: "output format (stylish, plain, json)"}},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 2 {
				return fmt.Errorf("expected two file paths")
			}
			result, err := code.GenDiff(cmd.Args().Get(0), cmd.Args().Get(1), cmd.String("format"))
			if err != nil {
				return err
			}
			fmt.Println(result)
			return nil
		},
	}
	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
