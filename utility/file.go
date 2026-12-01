package utility

import (
	"os"
	"strings"
)

type InputFile struct {
	Path string
}

func NewInputFile(path string) *InputFile {
	return &InputFile{Path: path}
}

func (f *InputFile) RawContent() (string, error) {
	content, err := os.ReadFile(f.Path)
	return string(content), err
}

func (f *InputFile) Lines() []string {
	content, _ := f.RawContent()
	return strings.Split(content, "\n")
}
