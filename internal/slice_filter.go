// Copyright 2026 Zmicer Pasternak. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package internal

import "iter"

// Returns a slice filtering iterator.
//
//	for i, v := range SliceFilter([]int{1,2,3,4,5}, isEven) …
func SliceFilter[T any](slice []T, fn func(i int, v T) bool) iter.Seq2[int, T] {
	return func(yield func(i int, v T) bool) {
		for i, v := range slice {
			if fn(i, v) && !yield(i, v) {
				return
			}
		}
	}
}
