package tools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/danecwalker/agentkit/schema"
	"github.com/danecwalker/agentkit/types"
)

type ReadFileLines struct {
	basePath string
}

func NewReadFileLinesTool(basePath string) *ReadFileLines {
	return &ReadFileLines{basePath: basePath}
}

func (r *ReadFileLines) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}

	if r.basePath != "" {
		path = filepath.Join(r.basePath, path)
	}
	// Normalize the path
	path = filepath.Clean(path)

	startLineStr, ok := args["start_line"]
	if !ok {
		return "", errors.New("missing required argument: start_line")
	}

	endLineStr, ok := args["end_line"]
	if !ok {
		return "", errors.New("missing required argument: end_line")
	}

	startLine, err := strconv.Atoi(startLineStr)
	if err != nil {
		return "", errors.New("invalid start_line, must be an integer")
	}

	endLine, err := strconv.Atoi(endLineStr)
	if err != nil {
		return "", errors.New("invalid end_line, must be an integer")
	}

	lines, err := readLines(path)
	if err != nil {
		return "", err
	}
	if startLine < 1 || endLine > len(lines) || startLine > endLine {
		return "", errors.New("line range out of bounds")
	}

	return strings.Join(lines[startLine-1:endLine], "\n"), nil
}

func (r *ReadFileLines) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "read_file_lines",
		Description: "Reads specific lines from a file",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file")).
			WithProperty("start_line", schema.NewStringSchema("The starting line number (1-indexed)")).
			WithProperty("end_line", schema.NewStringSchema("The ending line number (1-indexed)")).
			WithRequired("path", "start_line", "end_line").
			WithAdditionalProperties(false),
	}
}

func readLines(path string) ([]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(content), "\n"), nil
}

type ListFiles struct {
	basePath string
}

func NewListFilesTool(basePath string) *ListFiles {
	return &ListFiles{basePath: basePath}
}

func (l *ListFiles) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if l.basePath != "" {
		path = filepath.Join(l.basePath, path)
	}

	path = filepath.Clean(path)

	// check if path is a directory
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("path is not a directory")
	}

	files, err := listFiles(path)
	if err != nil {
		return "", err
	}
	return strings.Join(files, "\n"), nil
}

func (l *ListFiles) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "list_files",
		Description: "Lists all files in a directory",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the directory")).
			WithRequired("path").
			WithAdditionalProperties(false),
	}
}
func listFiles(path string) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

type FileExists struct {
	basePath string
}

func NewFileExistsTool(basePath string) *FileExists {
	return &FileExists{basePath: basePath}
}

func (f *FileExists) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if f.basePath != "" {
		path = filepath.Join(f.basePath, path)
	}
	path = filepath.Clean(path)

	_, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "false", nil
		}
		return "", err
	}
	return "true", nil
}
func (f *FileExists) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "file_exists",
		Description: "Checks if a file exists",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file")).
			WithRequired("path").
			WithAdditionalProperties(false),
	}
}

type WriteFile struct {
	basePath string
}

func NewWriteFileTool(basePath string) *WriteFile {
	return &WriteFile{basePath: basePath}
}

func (w *WriteFile) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if w.basePath != "" {
		path = filepath.Join(w.basePath, path)
	}
	path = filepath.Clean(path)

	content, ok := args["content"]
	if !ok {
		return "", errors.New("missing required argument: content")
	}

	// open file for writing, do not create if it does not exist
	_, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("file does not exist")
		}
		return "", err
	}

	err = os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		return "", err
	}
	return "success", nil
}
func (w *WriteFile) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "write_file",
		Description: "Writes content to a file",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file")).
			WithProperty("content", schema.NewStringSchema("The content to write to the file")).
			WithRequired("path", "content").
			WithAdditionalProperties(false),
	}
}

type GrepFiles struct {
	basePath         string
	disallowPatterns []string
}

func NewGrepFilesTool(basePath string, disallowPatterns []string) *GrepFiles {
	return &GrepFiles{basePath: basePath, disallowPatterns: disallowPatterns}
}
func (g *GrepFiles) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if g.basePath != "" {
		path = filepath.Join(g.basePath, path)
	}
	path = filepath.Clean(path)

	pattern, ok := args["regex"]
	if !ok {
		return "", errors.New("missing required argument: regex")
	}

	// walk the directory and subdirectories to find files matching the pattern
	var files []string
	err := filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			// check disallow patterns
			matched, err := regexp.MatchString(pattern, d.Name())
			if err != nil {
				return err
			}
			if matched {
				for _, disallow := range g.disallowPatterns {
					matched, err := regexp.MatchString(disallow, d.Name())
					if err != nil {
						return err
					}
					if matched {
						return nil
					}
				}
				files = append(files, p)
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	var matches []string
	for _, file := range files {
		if matched, _ := regexp.MatchString(pattern, file); matched {
			matches = append(matches, file)
		}
	}

	return strings.Join(matches, "\n"), nil
}

func (g *GrepFiles) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "grep_files",
		Description: "Searches for files matching a regex pattern",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the directory")).
			WithProperty("regex", schema.NewStringSchema("The regex pattern to match")).
			WithRequired("path", "regex").
			WithAdditionalProperties(false),
	}
}

type WriteFileAppend struct {
	basePath string
}

func NewWriteFileAppendTool(basePath string) *WriteFileAppend {
	return &WriteFileAppend{basePath: basePath}
}

func (w *WriteFileAppend) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if w.basePath != "" {
		path = filepath.Join(w.basePath, path)
	}
	path = filepath.Clean(path)

	content, ok := args["content"]
	if !ok {
		return "", errors.New("missing required argument: content")
	}

	_, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("file does not exist")
		}
		return "", err
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := f.WriteString(content + "\n"); err != nil {
		return "", err
	}
	return "success", nil
}

func (w *WriteFileAppend) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "write_file_append",
		Description: "Appends content to a file",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file")).
			WithProperty("content", schema.NewStringSchema("The content to append to the file")).
			WithRequired("path", "content").
			WithAdditionalProperties(false),
	}
}

type WriteAfterLine struct {
	basePath string
}

func NewWriteAfterLineTool(basePath string) *WriteAfterLine {
	return &WriteAfterLine{basePath: basePath}
}
func (w *WriteAfterLine) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if w.basePath != "" {
		path = filepath.Join(w.basePath, path)
	}
	path = filepath.Clean(path)

	content, ok := args["content"]
	if !ok {
		return "", errors.New("missing required argument: content")
	}

	lineNumber, ok := args["line"]
	if !ok {
		return "", errors.New("missing required argument: line")
	}

	_, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("file does not exist")
		}
		return "", err
	}

	err = writeAfterLine(path, content, lineNumber)
	if err != nil {
		return "", err
	}
	return "success", nil
}
func (w *WriteAfterLine) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "write_after_line",
		Description: "Writes content to a file after a specific line",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file")).
			WithProperty("content", schema.NewStringSchema("The content to write to the file")).
			WithProperty("line", schema.NewStringSchema("The line number to write after")).
			WithRequired("path", "content", "line").
			WithAdditionalProperties(false),
	}
}

func writeAfterLine(path, content, lineStr string) error {
	lines, err := readLines(path)
	if err != nil {
		return err
	}

	lineNumber, err := strconv.Atoi(lineStr)
	if err != nil {
		return err
	}

	if lineNumber < 1 || lineNumber > len(lines) {
		return fmt.Errorf("invalid line number: %d", lineNumber)
	}

	lines = insertLine(lines, lineNumber, content)

	return writeLines(path, lines)
}

func insertLine(lines []string, lineNumber int, content string) []string {
	if lineNumber < 0 || lineNumber > len(lines) {
		return lines
	}
	lines = append(lines[:lineNumber], append([]string{content}, lines[lineNumber:]...)...)
	return lines
}
func writeLines(path string, lines []string) error {
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
}

type CreateFile struct {
	basePath string
}

func NewCreateFileTool(basePath string) *CreateFile {
	return &CreateFile{basePath: basePath}
}

func (c *CreateFile) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if c.basePath != "" {
		path = filepath.Join(c.basePath, path)
	}
	path = filepath.Clean(path)

	_, err := os.Stat(path)
	if err == nil {
		return "", errors.New("file already exists")
	}

	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	return "success", nil
}

func (c *CreateFile) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "create_file",
		Description: "Creates a new file",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file which should be created")).
			WithRequired("path").
			WithAdditionalProperties(false),
	}
}

type MkDir struct {
	basePath string
}

func NewMkDirTool(basePath string) *MkDir {
	return &MkDir{basePath: basePath}
}

func (m *MkDir) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if m.basePath != "" {
		path = filepath.Join(m.basePath, path)
	}
	path = filepath.Clean(path)

	err := os.MkdirAll(path, 0755)
	if err != nil {
		return "", err
	}
	return "success", nil
}

func (m *MkDir) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "mkdir",
		Description: "Creates a new directory",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the directory which should be created")).
			WithRequired("path").
			WithAdditionalProperties(false),
	}
}

type Rm struct {
	basePath string
}

func NewRmTool(basePath string) *Rm {
	return &Rm{basePath: basePath}
}

func (r *Rm) Call(args map[string]string) (string, error) {
	path, ok := args["path"]
	if !ok {
		return "", errors.New("missing required argument: path")
	}
	if r.basePath != "" {
		path = filepath.Join(r.basePath, path)
	}
	path = filepath.Clean(path)

	force, ok := args["force"]
	if !ok {
		force = "false"
	}

	// only allow file delete if force is not true
	if force != "true" {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if info.IsDir() {
			return "", errors.New("directory deletion is not allowed")
		}
	}

	err := os.RemoveAll(path)
	if err != nil {
		return "", err
	}
	return "success", nil
}

func (r *Rm) Describe() types.RequestTool {
	return types.RequestTool{
		Name:        "rm",
		Description: "Removes a file or directory",
		Parameters: schema.NewObjectSchema("").
			WithProperty("path", schema.NewStringSchema("The path to the file or directory to remove")).
			WithProperty("force", schema.NewStringSchema("Whether to force the removal (default: false)")).
			WithRequired("path").
			WithAdditionalProperties(false),
	}
}
