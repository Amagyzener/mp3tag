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

func ScanInputLine(s *bufio.Scanner) (string, error) {
	if hasTokens := s.Scan(); !hasTokens {
		// Note: `Err()` returns `nil` on `io.EOF`.
		return "", s.Err()
	}
	if input := s.Text(); len(input) > 0 {
		return strings.TrimSpace(input), nil
	}
	return "", ErrInputEmpty
}
