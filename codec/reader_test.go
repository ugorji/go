// Copyright (c) 2012-2020 Ugorji Nwoke. All rights reserved.
// Use of this source code is governed by a MIT license found in the LICENSE file.

package codec

import (
	"bytes"
	"io"
	"reflect"
	"testing"
)

func TestGH448(t *testing.T) {
	payload := bytes.Repeat([]byte("abcdefgh"), 64)
	const count = 16
	for _, bufsize := range []int{0, 2048} {
		for _, h := range []Handle{&BincHandle{}, &CborHandle{}, &JsonHandle{}, &MsgpackHandle{}, &SimpleHandle{}} {
			h.getBasicHandle().ReaderBufferSize = bufsize
			name := h.Name()
			if bufsize > 0 {
				name += "/buffered"
			}
			t.Run(name, func(t *testing.T) {
				var encoded []byte
				NewEncoderBytes(&encoded, h).MustEncode(payload)
				stream := bytes.Repeat(encoded, count)
				d := NewDecoder(bytes.NewReader(stream), h)
				// Inspect retained capacity without depending on GC timing.
				driver := reflect.ValueOf(d.decoderI).Elem().FieldByName("d")
				if driver.Kind() == reflect.Ptr {
					driver = driver.Elem()
				}
				reader := driver.FieldByName("r")
				if reader.Kind() == reflect.Ptr {
					reader = reader.Elem()
				}
				var values [count][]byte
				var capacity int
				for i := 0; i < count; i++ {
					d.MustDecode(&values[i])
					got := reader.FieldByName("buf").Cap()
					if i == 0 {
						capacity = got
					} else if got > capacity {
						t.Fatalf("read %d: buffer grew from %d to %d bytes", i, capacity, got)
					}
				}
				for i, got := range values {
					if !bytes.Equal(got, payload) {
						t.Fatalf("read %d: unexpected payload %q", i, got)
					}
				}
				if got := d.NumBytesRead(); got != len(stream) {
					t.Fatalf("bytes read = %d, want %d", got, len(stream))
				}
			})
		}
	}
}

func TestIOReadxbRecording(t *testing.T) {
	input := []byte("prefix:one two three")
	var r ioDecReader
	var free bytesFreeList
	r.resetIO(bytes.NewReader(input), 0, 2, &free)
	r.readxb(6)
	r.readn1()
	r.startRecording()
	r.readxb(4)
	r.readxb(4)
	r.readxb(5)
	if got := r.stopRecording(); !bytes.Equal(got, input[6:]) {
		t.Fatalf("recording = %q, want %q", got, input[6:])
	}
}

func BenchmarkDecodeStream(b *testing.B) {
	var h MsgpackHandle
	payload := bytes.Repeat([]byte("x"), 1024)
	var encoded []byte
	NewEncoderBytes(&encoded, &h).MustEncode(payload)
	const count = 128
	stream := bytes.Repeat(encoded, count)
	b.ReportAllocs()
	b.SetBytes(count * int64(len(payload)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d := NewDecoder(struct{ io.Reader }{bytes.NewReader(stream)}, &h)
		var got []byte
		for j := 0; j < count; j++ {
			if err := d.Decode(&got); err != nil {
				b.Fatal(err)
			}
		}
	}
}
