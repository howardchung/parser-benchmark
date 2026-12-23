package parser

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
)

var zstdMagic = []byte{0x28, 0xB5, 0x2F, 0xFD}

// IsZstd reports whether data begins with the Zstandard frame magic bytes.
func IsZstd(header []byte) bool {
	return len(header) >= 4 && bytes.Equal(header[:4], zstdMagic)
}

// IsBzip2 reports whether data begins with the BZip2 "BZh[1-9]" header.
func IsBzip2(header []byte) bool {
	return len(header) >= 4 &&
		header[0] == 'B' &&
		header[1] == 'Z' &&
		header[2] == 'h' &&
		header[3] >= '1' && header[3] <= '9'
}

// WrapDecompression sniffs the first 4 bytes of r and lazily wraps it in a
// Zstd or Bzip2 decompressor matching odota/parser's Main.java behavior.
// Callers must invoke the returned cleanup function when done.
func WrapDecompression(r io.Reader) (io.Reader, func(), error) {
	br := bufio.NewReaderSize(r, 64*1024)
	header, err := br.Peek(4)
	if err != nil && err != io.EOF {
		return nil, func() {}, fmt.Errorf("sniff replay header: %w", err)
	}

	switch {
	case IsZstd(header):
		dec, err := zstd.NewReader(br)
		if err != nil {
			return nil, func() {}, fmt.Errorf("init zstd decompressor: %w", err)
		}
		return dec, func() { dec.Close() }, nil
	case IsBzip2(header):
		return bzip2.NewReader(br), func() {}, nil
	default:
		return br, func() {}, nil
	}
}
