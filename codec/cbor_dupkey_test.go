// Copyright (c) 2012-2020 Ugorji Nwoke. All rights reserved.
// Use of this source code is governed by a MIT license found in the LICENSE file.

package codec

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// TestCborDecodeDuplicateMapKeyOverwriteValue verifies that re-decoding a value
// for a key already holding a []byte replaces it cleanly (issue #459).
// The interface value reuse path must not leave stale bytes from the
// previous, longer value when the new value is shorter.
func TestCborDecodeDuplicateMapKeyOverwriteValue(t *testing.T) {
	cases := []struct {
		name string
		hex  string
		want []byte
	}{
		{
			name: "indefinite-array after indefinite-bstr",
			hex:  "a30127035f426161426262ff039f0102ff",
			want: []byte{1, 2},
		},
		{
			name: "definite-array after indefinite-bstr",
			hex:  "a30127035f426161426262ff03820102",
			want: []byte{1, 2},
		},
		{
			name: "definite-bstr after indefinite-bstr",
			hex:  "a30127035f426161426262ff03416262",
			want: []byte{0x62},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := hex.DecodeString(tc.hex)
			if err != nil {
				t.Fatalf("hex: %v", err)
			}
			var h CborHandle
			var out interface{}
			if err := NewDecoderBytes(raw, &h).Decode(&out); err != nil {
				t.Fatalf("decode: %v", err)
			}
			m, ok := out.(map[interface{}]interface{})
			if !ok {
				t.Fatalf("expected map[interface{}]interface{}, got %T", out)
			}
			got, ok := m[uint64(3)].([]byte)
			if !ok {
				t.Fatalf("expected []byte for key 3, got %T", m[uint64(3)])
			}
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("key 3 = %v, want %v", got, tc.want)
			}
		})
	}
}
