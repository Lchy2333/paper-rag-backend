package unit

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"paper-rag-backend/internal/parser"
)

// buildTestPDF 生成一个含指定文本的合法单页 PDF，用于测试解析。
func buildTestPDF(pageText string) ([]byte, error) {
	content := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", escapePDFText(pageText))
	return buildTestPDFWithStreams(content), nil
}

func buildTestPDFWithStreams(contents ...string) []byte {
	return buildTestPDFWithFont("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>", contents, nil)
}

func buildTestPDFWithFont(font string, contents, extraObjects []string) []byte {
	refs := make([]string, len(contents))
	for i := range contents {
		refs[i] = fmt.Sprintf("%d 0 R", 5+i)
	}
	contentsRef := refs[0]
	if len(refs) > 1 {
		contentsRef = "[" + strings.Join(refs, " ") + "]"
	}
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %s /Resources << /Font << /F1 4 0 R >> >> >>", contentsRef),
		font,
	}
	for _, content := range contents {
		objs = append(objs, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}
	objs = append(objs, extraObjects...)

	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n", len(objs)+1)
	b.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}

func TestParsePDF_SimpleFontToUnicodeWithMismatchedCodeSpace(t *testing.T) {
	const font = "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding << /BaseEncoding /WinAnsiEncoding >> /ToUnicode 6 0 R >>"
	const codeSpace = `1 begincodespacerange
<0000> <FFFF>
endcodespacerange
`
	for _, tc := range []struct{ name, mappings, want string }{
		{"bfchar", "2 beginbfchar\n<41> <004F>\n<42> <004B>\nendbfchar", "OK"},
		{"bfrange", "1 beginbfrange\n<41> <42> <004B>\nendbfrange", "KL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmap := codeSpace + tc.mappings
			cmapStream := fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(cmap), cmap)
			data := buildTestPDFWithFont(font, []string{"BT /F1 12 Tf 72 720 Td (AB) Tj ET"}, []string{cmapStream})
			doc, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}
			if got := doc.Pages[0]; got != tc.want {
				t.Fatalf("page text = %q, want %q", got, tc.want)
			}
		})
	}
}

func escapePDFText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	return s
}

func TestParsePDF_TablePreservesCellSpacesAndAdjacentText(t *testing.T) {
	data := buildTestPDFWithStreams(`
0 0 612 792 re S
50 650 60 35 re S 110 650 60 35 re S
50 615 60 35 re S 110 615 60 35 re S
BT /F1 10 Tf 55 675 Td (Test load) Tj ET
BT /F1 10 Tf 130 675 Td (L) Tj -20.2 -12 Td (\(mm\)) Tj ET
BT /F1 10 Tf 55 630 Td (1800) Tj ET
BT /F1 10 Tf 109.8 630 Td (282) Tj ET
BT /F1 10 Tf 210 675 Td (Adjacent text) Tj ET`)
	doc, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var tables, prose []string
	for _, block := range doc.Blocks[0] {
		switch block.Kind {
		case parser.BlockTable:
			tables = append(tables, block.Content)
		case parser.BlockText:
			prose = append(prose, block.Content)
		}
	}
	if len(tables) != 1 || tables[0] != "Test load | L (mm)\n1800 | 282" {
		t.Errorf("table blocks = %q", tables)
	}
	if len(prose) != 1 || prose[0] != "Adjacent text" {
		t.Errorf("text blocks = %q", prose)
	}
}

func TestParsePDF(t *testing.T) {
	expected := "This is a test paper about RAG systems."
	data, err := buildTestPDF(expected)
	if err != nil {
		t.Fatalf("生成测试 PDF 失败: %v", err)
	}

	doc, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("ParsePDF 失败: %v", err)
	}
	if doc.PageCount != 1 {
		t.Fatalf("PageCount = %d, want 1", doc.PageCount)
	}
	if !strings.Contains(doc.Pages[0], "RAG systems") {
		t.Fatalf("页面文本缺少预期内容, got: %q", doc.Pages[0])
	}
}

func TestParsePDF_ArraySpansContentStreams(t *testing.T) {
	data := buildTestPDFWithStreams("BT /F1 12 Tf 72 720 Td [(Split)", " 0 ( across streams)] TJ ET")
	doc, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("ParsePDF 失败: %v", err)
	}
	if doc.PageCount != 1 || doc.Pages[0] != "Split across streams" {
		t.Fatalf("页面文本与预期不符: %q", doc.Pages)
	}
}

func TestParsePDF_UnterminatedContentArray(t *testing.T) {
	data := buildTestPDFWithStreams("BT /F1 12 Tf 72 720 Td [(Truncated)")
	_, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
	if err == nil || !strings.Contains(err.Error(), "unexpected EOF in PDF array") {
		t.Fatalf("期望未关闭的数组返回 EOF 错误，实际: %v", err)
	}
}

// TestParsePDF_FastPathNormalized 回归：无表格/无公式的快速路径，块内容必须过
// normalizeText（剥 \x00、\r→\n、折叠空白）。
// 曾踩坑：快速路径漏了 normalizeText，扫描件 OCR 垃圾层的 NUL 进 chunk →
// PostgreSQL text 拒绝 0x00（SQLSTATE 22021），GB 50010-2010 全篇入不了库。
// 断言用 \r 做探针：fork 对 base-14 字体把 NUL 映射成 U+FFFD（不是 \x00），但 \r
// 会原样透传——若 normalizeText 未被调用，块内容会残留 \r（快路径回归即触发）。
func TestParsePDF_FastPathNormalized(t *testing.T) {
	data, err := buildTestPDF("A\x00B\rC")
	if err != nil {
		t.Fatalf("生成测试 PDF 失败: %v", err)
	}

	doc, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("ParsePDF 失败: %v", err)
	}

	// 无表格无公式 → 每页一个 BlockText 块（走 pageText 快速路径）
	if len(doc.Blocks) != 1 || len(doc.Blocks[0]) != 1 || doc.Blocks[0][0].Kind != parser.BlockText {
		t.Fatalf("应走快速路径（单文本块）: %+v", doc.Blocks)
	}
	content := doc.Blocks[0][0].Content
	if strings.Contains(content, "\x00") {
		t.Fatalf("块内容含 NUL 字节（PG 22021 元凶）: %q", content)
	}
	if strings.Contains(content, "\r") {
		t.Fatalf("块内容含 \\r（说明未过 normalizeText）: %q", content)
	}
}

// TestParsePDF_TrailingJunk 模拟知网（CNKI）论文：%%EOF 之后追加 XML 元数据，
// 解析库会报 missing %%EOF，parser 应在解析前容错截断。
func TestParsePDF_TrailingJunk(t *testing.T) {
	expected := "CNKI trailing junk test"
	data, err := buildTestPDF(expected)
	if err != nil {
		t.Fatalf("生成测试 PDF 失败: %v", err)
	}
	junk := []byte("WebFastLoad<FileProperty><Doi /><FileName>1018829180.nh</FileName></FileProperty>")
	data = append(data, junk...)

	doc, err := parser.ParsePDF(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("ParsePDF 遇到尾部附加内容应能解析: %v", err)
	}
	if doc.PageCount != 1 {
		t.Fatalf("PageCount = %d, want 1", doc.PageCount)
	}
	if !strings.Contains(doc.Pages[0], expected) {
		t.Fatalf("页面文本缺少预期内容, got: %q", doc.Pages[0])
	}
}
