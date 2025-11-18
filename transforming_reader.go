package main

import (
	"bytes"
	"io"
	"unicode/utf8"
)

type transformingReader struct {
	r io.Reader
}

func (tr *transformingReader) Read(p []byte) (n int, err error) {
	n, err = tr.r.Read(p)
	if n == 0 {
		return n, err
	}

	input := p[:n]
	output := transformRunes(input)

	copy(p, output)

	return len(output), err
}

func transformRunes(data []byte) []byte {
	var buf bytes.Buffer

	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)

		switch r {
		case 'а':
			buf.WriteRune('б')
		case 'А':
			buf.WriteRune('Б')
		default:
			buf.WriteRune(r)
		}

		data = data[size:]
	}

	return buf.Bytes()
}
