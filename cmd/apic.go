// Copyright 2026 Zmicer Pasternak. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package cmd

import (
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/amagyzener/mp3tag/id3v2"
	"github.com/amagyzener/mp3tag/internal"
	"github.com/spf13/cobra"
)

func init() {
	var apicCmd = &cobra.Command{
		Use:     "apic PATH",
		Short:   "Save a front cover as a file",
		Long:    "Save the `APIC` frame (ID3v2) contents as a file to the file folder",
		Args:    cobra.ExactArgs(1),
		Example: "mp3tag apic path/to/file.mp3",
		Run: func(cmd *cobra.Command, args []string) {
			var path = args[0]

			// ID3v2.3 tag.
			tagV2, err := id3v2.Open(path, id3v2.Options{Parse: true})
			if err != nil {
				log.Fatalln(err)
			}
			defer tagV2.Close()

			picFrame, ok := tagV2.GetLastFrame("APIC").(id3v2.PictureFrame)
			if !ok {
				log.Fatal("no attached picture found")
			}

			mimeTypes := map[string]string{
				"image/png":  ".png",
				"image/jpeg": ".jpeg",
				// NOTE: normally, "image/jpg" should not be in the tag,
				// but it’s still worth including for better compatibility.
				"image/jpg": ".jpeg",
			}
			picFileExt := mimeTypes[picFrame.MimeType]

			if picFileExt == "" {
				log.Fatalf(
					internal.InvalidFileFormatMsg,
					slices.Collect(maps.Values(mimeTypes)),
				)
			}

			picPath := tagV2.Album()
			if picPath == "" {
				picPath = "front cover"
			}

			picPath += picFileExt
			picPath = filepath.Join(filepath.Dir(path), picPath)

			file, err := os.Create(picPath)
			if err != nil {
				log.Fatal(err)
			}
			defer file.Close()

			if _, err := file.Write(picFrame.Picture); err != nil {
				log.Fatal(err)
			}

			fmt.Println("Saved successfully to:", picPath)
		},
	}

	rootCmd.AddCommand(apicCmd)
}
