package command

import (
	"fmt"
	"os"

	"github.com/cenkalti/rain/v2/internal/safebencode"
	"github.com/urfave/cli"
)

func torrentShowCommand() cli.Command {
	return cli.Command{
		Name:   "show",
		Usage:  "show contents of the torrent file",
		Action: handleTorrentShow,
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:     "file,f",
				Required: true,
			},
		},
	}
}

func handleTorrentShow(c *cli.Context) error {
	b, err := os.ReadFile(c.String("file"))
	if err != nil {
		return err
	}

	val := make(map[string]any)
	err = safebencode.DecodeBytes(b, &val)
	if err != nil {
		return err
	}
	if info, ok := val["info"].(map[string]any); ok {
		if pieces, ok := info["pieces"].(string); ok {
			info["pieces"] = fmt.Sprintf("<<< %d bytes of data >>>", len(pieces))
		}
	}
	return printJSON(val)
}
