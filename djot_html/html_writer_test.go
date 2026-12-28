package djot_html

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	. "github.com/sivukhin/godjot/v2/djot_parser"
	"github.com/sivukhin/godjot/v2/djot_tokenizer"
	"github.com/sivukhin/godjot/v2/tokenizer"
)

func printDjot(text string) string {
	document := []byte(text)
	ast := BuildDjotAst(document)
	fmt.Printf("ast: %v\n", ast)
	return New().ConvertDjot(&HtmlWriter{}, ast...).String()
}

const examplesDir = "examples"

func TestDownloadExample(t *testing.T) {
	response, err := http.Get("https://raw.githubusercontent.com/jgm/djot/main/doc/syntax.html")
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)
	docBytes, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	writeDocExamples(t, examplesDir, docBytes)
}

func writeDocExamples(t *testing.T, dir string, docBytes []byte) {
	t.Helper()
	normalize := func(line string) string {
		line = strings.Trim(line, "\r\n\t")
		line = strings.TrimPrefix(line, "<pre><code>")
		line = strings.TrimSuffix(line, "</code></pre>")
		return line
	}

	var (
		djotStartToken = []byte(`<div class="djot">`)
		htmlStartToken = []byte(`<div class="html">`)
		endToken       = []byte(`</div>`)
	)
	example := 0
	for {
		djotStart := bytes.Index(docBytes, djotStartToken)
		if djotStart == -1 {
			break
		}
		djotEnd := djotStart + bytes.Index(docBytes[djotStart:], endToken)
		djotExample := html.UnescapeString(normalize(string(docBytes[djotStart+len(djotStartToken) : djotEnd])))
		docBytes = docBytes[djotEnd+len(endToken):]

		htmlStart := bytes.Index(docBytes, htmlStartToken)
		require.NotEqual(t, htmlStart, -1)
		htmlEnd := htmlStart + bytes.Index(docBytes[htmlStart:], endToken)
		htmlExample := html.UnescapeString(normalize(string(docBytes[htmlStart+len(htmlStartToken) : htmlEnd])))
		docBytes = docBytes[htmlEnd+len(endToken):]

		// The standalone caption depends on the table in the preceding example.
		// Its position changes when the manual gains examples.
		standaloneCaption := strings.HasPrefix(djotExample, "^ ") && htmlExample == ""
		if !standaloneCaption {
			require.NoError(t, os.WriteFile(path.Join(dir, fmt.Sprintf("%02d.html", example)), []byte(htmlExample), 0660))
			require.NoError(t, os.WriteFile(path.Join(dir, fmt.Sprintf("%02d.djot", example)), []byte(djotExample), 0660))
		}
		example++
	}
}

func TestStartSymbol(t *testing.T) {
	dir, err := os.ReadDir(examplesDir)
	require.Nil(t, err)
	for _, entry := range dir {
		name := entry.Name()
		example, ok := strings.CutSuffix(name, ".html")
		if !ok {
			continue
		}
		djotExample, err := os.ReadFile(path.Join(examplesDir, fmt.Sprintf("%v.djot", example)))
		require.Nil(t, err)
		_ = BuildDjotAst(djotExample)
	}
	symbols := make([]byte, 0)
	for s := range djot_tokenizer.StartSymbols {
		if !tokenizer.SpaceNewLineByteMask.Has(s) {
			symbols = append(symbols, s)
		}
	}
	sort.Slice(symbols, func(i, j int) bool { return symbols[i] < symbols[j] })
	t.Logf("%#v", string(symbols))
}

func TestDjotDocExample(t *testing.T) {
	dir, err := os.ReadDir(examplesDir)
	require.Nil(t, err)
	for _, entry := range dir {
		name := entry.Name()
		example, ok := strings.CutSuffix(name, ".html")
		if !ok {
			continue
		}
		htmlExample, err := os.ReadFile(path.Join(examplesDir, fmt.Sprintf("%v.html", example)))
		require.Nil(t, err)
		djotExample, err := os.ReadFile(path.Join(examplesDir, fmt.Sprintf("%v.djot", example)))
		require.Nil(t, err)
		t.Run(example+":"+string(djotExample), func(t *testing.T) {
			result := printDjot(string(djotExample))
			require.Equalf(
				t, string(htmlExample), result,
				"invalid html (%v != %v), djot tokens: %v",
				string(htmlExample), result,
				djot_tokenizer.BuildDjotTokens(djotExample),
			)
		})
	}
}

func TestRawInlineFormat(t *testing.T) {
	result := printDjot("a`hello`{=latex}b `<b>raw</b>`{=html} `<b>code</b>`")
	require.Equal(t, "<p>ab <b>raw</b> <code>&lt;b&gt;code&lt;/b&gt;</code></p>\n", result)
}

func TestManualExamples(t *testing.T) {
	t.Run("link in text", func(t *testing.T) {
		result := printDjot("link http://localhost:3000/debug/pprof/profile?seconds=10 -o profile.pprof")
		require.Equal(t, "<p>link http://localhost:3000/debug/pprof/profile?seconds=10 -o profile.pprof</p>\n", result)
	})
	t.Run("block attributes", func(t *testing.T) {
		result := printDjot(`{key="value"}
# Header`)
		require.Equal(t, `<section id="Header">
<h1 key="value">Header</h1>
</section>
`, result)
	})
	t.Run("inline attributes", func(t *testing.T) {
		result := printDjot(`![img](link){key="value"}`)
		t.Log(result)
	})
}

func TestWriteDocExamples(t *testing.T) {
	const pair = `<div class="djot"><pre><code>%s</code></pre></div>
<div class="html"><pre><code>%s</code></pre></div>`
	doc := fmt.Sprintf(pair, "| cell |", "&lt;table&gt;...&lt;/table&gt;") +
		fmt.Sprintf(pair, "^ A caption", "") +
		fmt.Sprintf(pair, "[ref]: https://example.org", "")
	dir := t.TempDir()
	writeDocExamples(t, dir, []byte(doc))

	require.NoFileExists(t, path.Join(dir, "01.djot"))
	require.NoFileExists(t, path.Join(dir, "01.html"))
	for name, want := range map[string]string{
		"00.djot": "| cell |",
		"00.html": "<table>...</table>",
		"02.djot": "[ref]: https://example.org",
		"02.html": "",
	} {
		got, err := os.ReadFile(path.Join(dir, name))
		require.NoError(t, err)
		require.Equal(t, want, string(got))
	}
}
