// Copyright 2026 Zmicer Pasternak. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.
package internal

import (
	"bufio"
	"errors"
	"strings"
)

var ErrInputEmpty = errors.New("input is empty")

func ScanInputLine(r *bufio.Reader) (string, error) {
	if input, err := r.ReadString('\n'); err == nil {
		s := strings.TrimSpace(input)
		if len(s) > 0 {
			return s, nil
		}

		return "", ErrInputEmpty
	} else {
		return "", err
	}
}
