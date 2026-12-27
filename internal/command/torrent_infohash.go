package command

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/cenkalti/rain/v2/internal/safebencode"
	"github.com/urfave/cli"
	"github.com/zeebo/bencode"
)

func torrentInfoHashCommand() cli.Command {
	return cli.Command{
		Name:   "infohash",
		Usage:  "calculate and print info-hash in torrent file",
		Action: handleInfoHash,
		Flags: []cli.Flag{
			cli.StringFlag{
				Name:     "file,f",
				Required: true,
			},
		},
	}
}

func handleInfoHash(c *cli.Context) error {
	b, err := os.ReadFile(c.String("file"))
	if err != nil {
		return err
	}

	var metainfo struct {
		Info bencode.RawMessage `bencode:"info"`
	}
	err = safebencode.DecodeBytes(b, &metainfo)
	if err != nil {
		return err
	}
	sum := sha1.Sum(metainfo.Info)
	fmt.Println(hex.EncodeToString(sum[:]))
	return nil
}
