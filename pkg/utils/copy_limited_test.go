//go:build !integration

package utils

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestCopyLimited(t *testing.T) {
	var buf bytes.Buffer
	if n, err := CopyLimited(&buf, strings.NewReader("12345"), 5); err != nil || n != 5 || buf.String() != "12345" {
		t.Errorf("at the limit: n=%d err=%v buf=%q", n, err, buf.String())
	}

	buf.Reset()
	if n, err := CopyLimited(&buf, strings.NewReader("123"), 5); err != nil || n != 3 {
		t.Errorf("under the limit: n=%d err=%v", n, err)
	}

	buf.Reset()
	_, err := CopyLimited(&buf, strings.NewReader("123456"), 5)
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("over the limit: err=%v, want ErrTooLarge", err)
	}
	if buf.Len() > 6 {
		t.Errorf("over the limit: wrote %d bytes, want at most limit+1", buf.Len())
	}
}
