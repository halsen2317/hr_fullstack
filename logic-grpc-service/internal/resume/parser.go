package resume

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/ledongthuc/pdf"
)

func ExtractText(fileBytes []byte, fileName string) (string, error) {
	ext := strings.ToLower(fileName)
	if strings.HasSuffix(ext, ".pdf") {
		return extractPDFText(fileBytes)
	}
	if strings.HasSuffix(ext, ".docx") {
		return extractDocxText(fileBytes)
	}
	return "", fmt.Errorf("该格式暂不支持解析，请使用 PDF 或 DOCX")
}

func extractPDFText(data []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("读取 PDF 失败: %w", err)
	}

	var parts []string
	for i := 1; i <= reader.NumPage(); i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		text = strings.TrimSpace(text)
		if text != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("PDF 文本提取失败，请确保文件包含可提取的文字")
	}
	return strings.Join(parts, "\n"), nil
}

func extractDocxText(data []byte) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("读取 DOCX 失败: %w", err)
	}
	for _, f := range reader.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			defer rc.Close()
			buf, err := io.ReadAll(rc)
			if err != nil {
				return "", err
			}
			return extractXMLText(buf), nil
		}
	}
	return "", fmt.Errorf("DOCX 中未找到文档内容")
}

func extractXMLText(data []byte) string {
	var parts []string
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch t := token.(type) {
		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text != "" {
				parts = append(parts, text)
			}
		}
	}
	return strings.Join(parts, " ")
}
