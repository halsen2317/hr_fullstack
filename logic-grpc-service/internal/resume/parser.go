package resume

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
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
	// simple PDF text extraction by scanning for text between BT/ET markers
	content := string(data)
	var parts []string
	inText := false
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "BT" {
			inText = true
			continue
		}
		if line == "ET" {
			inText = false
			continue
		}
		if inText {
			// extract text from Tj, TJ, ' operators
			for _, tag := range []string{"Tj", "TJ", "'"} {
				if idx := strings.Index(line, tag); idx > 0 {
					part := strings.TrimSpace(line[:idx])
					// remove parentheses for Tj
					if tag == "Tj" || tag == "'" {
						part = strings.Trim(part, "()")
					}
					if len(part) > 0 {
						parts = append(parts, part)
					}
				}
			}
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("PDF 文本提取失败，请确保文件包含可提取的文字")
	}
	return strings.Join(parts, " "), nil
}

func extractDocxText(data []byte) (string, error) {
	reader, err := zip.NewReader(strings.NewReader(string(data)), int64(len(data)))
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

type xmlNode struct {
	XMLName xml.Name
	Content string `xml:",chardata"`
	Children []xmlNode `xml:",any"`
}

func extractXMLText(data []byte) string {
	var parts []string
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	var traverse func()
	traverse = func() {
		for {
			token, err := decoder.Token()
			if err != nil {
				return
			}
			switch t := token.(type) {
			case xml.StartElement:
				if t.Name.Local == "t" {
					traverse()
				} else {
					traverse()
				}
			case xml.CharData:
				text := strings.TrimSpace(string(t))
				if text != "" {
					parts = append(parts, text)
				}
			}
		}
	}
	traverse()
	return strings.Join(parts, " ")
}
