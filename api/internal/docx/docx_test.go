package docx

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// makeDocx builds a minimal .docx with the given paragraphs.
func makeDocx(t *testing.T, xml string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	require.NoError(t, err)
	_, _ = w.Write([]byte(xml))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestText(t *testing.T) {
	doc := `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:r><w:t>OAK SOE</w:t></w:r><w:r><w:t xml:space="preserve"> HTOO AUNG</w:t></w:r></w:p>
<w:p><w:r><w:t>Frontend Developer</w:t></w:r><w:r><w:tab/><w:t>Aug 2024 – Present</w:t></w:r></w:p>
</w:body></w:document>`
	text, err := Text(makeDocx(t, doc))
	require.NoError(t, err)
	require.Equal(t, "OAK SOE HTOO AUNG\nFrontend Developer\tAug 2024 – Present", text)
}

func TestTextNotDocx(t *testing.T) {
	_, err := Text([]byte("%PDF-1.4 nope"))
	require.Error(t, err)
}
