// Copyright 2026 Zmicer Pasternak. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package internal

import (
	"fmt"
	"path/filepath"
)

const InvalidFileFormatMsg = "invalid file extension %q, expected %q"

func ValidateMp3(path string) error {
	if ext, expect := filepath.Ext(path), ".mp3"; ext != expect {
		return fmt.Errorf(InvalidFileFormatMsg, ext, expect)
	}
	return nil
}
