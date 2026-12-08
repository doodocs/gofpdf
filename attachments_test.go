package gofpdf

import (
	"bytes"
	"strings"
	"testing"
)

// The MD5 of "attachment-192378" starts with FE FF, which readers such as
// pdfcpu take for a UTF-16BE byte order mark.
func TestAttachmentChecksumLooksLikeBOM(t *testing.T) {
	tests := map[string]struct {
		content      string
		wantChecksum bool
	}{
		"checksum kept":                        {content: "attachment-0", wantChecksum: true},
		"checksum starting with FEFF left out": {content: "attachment-192378", wantChecksum: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pdf := New("P", "mm", "A4", "")
			pdf.SetCompression(false)
			pdf.SetAttachments([]Attachment{{Content: []byte(tt.content), Filename: "a.txt"}})
			pdf.AddPage()

			var buf bytes.Buffer
			if err := pdf.Output(&buf); err != nil {
				t.Fatalf("Output: %v", err)
			}
			out := buf.String()

			if got := strings.Contains(out, "/CheckSum <"+checksum([]byte(tt.content))+">"); got != tt.wantChecksum {
				t.Fatalf("checksum written = %v, want %v", got, tt.wantChecksum)
			}
			if strings.Contains(out, "/CheckSum <feff") {
				t.Fatal("checksum starting with feff written")
			}
			if !strings.Contains(out, "/Size "+itoa(len(tt.content))) {
				t.Fatal("/Size missing from /Params")
			}
		})
	}
}

func itoa(n int) string {
	var b [20]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			return string(b[i:])
		}
	}
}
