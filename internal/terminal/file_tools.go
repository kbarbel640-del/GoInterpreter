// Package terminal provides file manipulation tools for the REPL.
package terminal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

var (
	fileReadColor   = color.New(color.FgHiGreen)
	fileWriteColor  = color.New(color.FgHiBlue)
	fileErrorColor  = color.New(color.FgRed)
	fileMatchColor  = color.New(color.FgHiYellow, color.Bold)
	fileLineColor   = color.New(color.FgCyan)
)

// ReadFile reads and displays the content of a file with optional syntax highlighting.
func ReadFile(path string, nLines int) error {
	// Expand path (handle ~ and relative paths)
	expandedPath, err := expandPath(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Check if file exists
	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", expandedPath)
	}

	// Open file
	file, err := os.Open(expandedPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read content
	content, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Display content
	if nLines <= 0 {
		// Display full file with syntax highlighting
		contentStr := string(content)
		coloredText := syntaxHighlight(expandedPath, contentStr)
		fileReadColor.Println(coloredText)
	} else {
		// Display first/last n lines
		lines := strings.Split(string(content), "\n")
		if nLines > len(lines) {
			nLines = len(lines)
		}
		
		if nLines > 0 {
			// Show first n lines
			for i := 0; i < nLines && i < len(lines); i++ {
				fileLineColor.Printf("%5d | %s\n", i+1, lines[i])
			}
		}
	}

	return nil
}

// WriteFile writes content to a file, creating directories if needed.
func WriteFile(path string, content string, appendMode bool) error {
	// Expand path
	expandedPath, err := expandPath(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(expandedPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// Open file
	var file *os.File
	var err error
	
	if appendMode {
		file, err = os.OpenFile(expandedPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	} else {
		file, err = os.Create(expandedPath)
	}
	
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %w", err)
	}
	defer file.Close()

	// Write content
	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	fileWriteColor.Printf("Written to %s\n", expandedPath)
	return nil
}

// GrepFile searches for a pattern in a file and displays matching lines.
func GrepFile(pattern, path string, caseSensitive bool) error {
	// Expand path
	expandedPath, err := expandPath(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Check if file exists
	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", expandedPath)
	}

	// Compile regex
	var re *regexp.Regexp
	if caseSensitive {
		re, err = regexp.Compile(pattern)
	} else {
		re, err = regexp.Compile("(?i)" + pattern)
	}
	if err != nil {
		return fmt.Errorf("invalid pattern: %w", err)
	}

	// Open file
	file, err := os.Open(expandedPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read and search line by line
	reader := bufio.NewReader(file)
	lineNum := 0
	found := false
	
	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return fmt.Errorf("failed to read file: %w", readErr)
		}
		
		lineNum++
		line = strings.TrimRight(line, "\n")
		
		if re.MatchString(line) {
			found = true
			// Highlight the match
			coloredLine := re.ReplaceAllStringFunc(line, func(match string) string {
				return fileMatchColor.Sprint(match)
			})
			fileLineColor.Printf("%5d | %s\n", lineNum, coloredLine)
		}
	}

	if !found {
		fileErrorColor.Printf("No matches found for pattern '%s' in %s\n", pattern, expandedPath)
	}

	return nil
}

// TailFile displays the last n lines of a file.
func TailFile(path string, n int) error {
	// Expand path
	expandedPath, err := expandPath(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Check if file exists
	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", expandedPath)
	}

	// Open file
	file, err := os.Open(expandedPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read all lines
	lines, err := readLines(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Display last n lines
	start := 0
	if len(lines) > n {
		start = len(lines) - n
	}

	for i := start; i < len(lines); i++ {
		fileLineColor.Printf("%5d | %s\n", i+1, lines[i])
	}

	return nil
}

// HeadFile displays the first n lines of a file.
func HeadFile(path string, n int) error {
	// Expand path
	expandedPath, err := expandPath(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Check if file exists
	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", expandedPath)
	}

	// Open file
	file, err := os.Open(expandedPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read and display first n lines
	reader := bufio.NewReader(file)
	lineNum := 0
	
	for lineNum < n {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to read file: %w", err)
		}
		
		line = strings.TrimRight(line, "\n")
		fileLineColor.Printf("%5d | %s\n", lineNum+1, line)
		lineNum++
	}

	return nil
}

// readLines reads all lines from a file.
func readLines(file *os.File) ([]string, error) {
	var lines []string
	reader := bufio.NewReader(file)
	
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		lines = append(lines, strings.TrimRight(line, "\n"))
	}
	
	return lines, nil
}

// expandPath expands ~ and relative paths to absolute paths.
func expandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[1:])
	}
	
	return filepath.Abs(path)
}

// syntaxHighlight applies syntax highlighting based on file extension.
func syntaxHighlight(path, content string) string {
	// Detect file type from extension
	extension := strings.ToLower(filepath.Ext(path))
	
	switch extension {
	case ".go":
		return highlightGo(content)
	case ".yaml", ".yml":
		return highlightYAML(content)
	case ".json":
		return highlightJSON(content)
	case ".py":
		return highlightPython(content)
	case ".sh", ".bash":
		return highlightBash(content)
	case ".md":
		return highlightMarkdown(content)
	default:
		return content
	}
}

// highlightGo applies Go syntax highlighting.
func highlightGo(text string) string {
	// Simple highlighting - in a real implementation, use a proper lexer
	text = strings.ReplaceAll(text, "package", color.New(color.FgHiBlue).Sprint("package"))
	text = strings.ReplaceAll(text, "import", color.New(color.FgHiMagenta).Sprint("import"))
	text = strings.ReplaceAll(text, "func", color.New(color.FgHiCyan).Sprint("func"))
	text = strings.ReplaceAll(text, "type", color.New(color.FgHiYellow).Sprint("type"))
	text = strings.ReplaceAll(text, "struct", color.New(color.FgHiYellow).Sprint("struct"))
	text = strings.ReplaceAll(text, "var", color.New(color.FgHiBlue).Sprint("var"))
	text = strings.ReplaceAll(text, "const", color.New(color.FgHiBlue).Sprint("const"))
	text = strings.ReplaceAll(text, "return", color.New(color.FgHiMagenta).Sprint("return"))
	text = strings.ReplaceAll(text, "if", color.New(color.FgHiMagenta).Sprint("if"))
	text = strings.ReplaceAll(text, "else", color.New(color.FgHiMagenta).Sprint("else"))
	text = strings.ReplaceAll(text, "for", color.New(color.FgHiMagenta).Sprint("for"))
	text = strings.ReplaceAll(text, "//", color.New(color.FgHiGreen).Sprint("//"))
	return text
}

// highlightYAML applies YAML syntax highlighting.
func highlightYAML(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			lines[i] = color.New(color.FgHiGreen).Sprint(line)
		} else if strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, " ") || strings.HasPrefix(trimmed, "\t") {
			lines[i] = color.New(color.FgHiCyan).Sprint(line)
		} else if strings.Contains(trimmed, ":") {
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 {
				lines[i] = color.New(color.FgHiYellow).Sprint(parts[0]+":") + parts[1]
			}
		}
	}
	return strings.Join(lines, "\n")
}

// highlightJSON applies JSON syntax highlighting.
func highlightJSON(text string) string {
	text = strings.ReplaceAll(text, "{", color.New(color.FgHiWhite).Sprint("{"))
	text = strings.ReplaceAll(text, "}", color.New(color.FgHiWhite).Sprint("}"))
	text = strings.ReplaceAll(text, "[", color.New(color.FgHiWhite).Sprint("["))
	text = strings.ReplaceAll(text, "]", color.New(color.FgHiWhite).Sprint("]"))
	text = strings.ReplaceAll(text, "\"", color.New(color.FgHiGreen).Sprint("\""))
	text = strings.ReplaceAll(text, ":", color.New(color.FgHiYellow).Sprint(":"))
	text = strings.ReplaceAll(text, ",", color.New(color.FgHiWhite).Sprint(","))
	return text
}

// highlightPython applies Python syntax highlighting.
func highlightPython(text string) string {
	text = strings.ReplaceAll(text, "def", color.New(color.FgHiCyan).Sprint("def"))
	text = strings.ReplaceAll(text, "class", color.New(color.FgHiYellow).Sprint("class"))
	text = strings.ReplaceAll(text, "import", color.New(color.FgHiMagenta).Sprint("import"))
	text = strings.ReplaceAll(text, "from", color.New(color.FgHiMagenta).Sprint("from"))
	text = strings.ReplaceAll(text, "if", color.New(color.FgHiMagenta).Sprint("if"))
	text = strings.ReplaceAll(text, "else", color.New(color.FgHiMagenta).Sprint("else"))
	text = strings.ReplaceAll(text, "for", color.New(color.FgHiMagenta).Sprint("for"))
	text = strings.ReplaceAll(text, "while", color.New(color.FgHiMagenta).Sprint("while"))
	text = strings.ReplaceAll(text, "return", color.New(color.FgHiMagenta).Sprint("return"))
	text = strings.ReplaceAll(text, "#", color.New(color.FgHiGreen).Sprint("#"))
	return text
}

// highlightBash applies Bash syntax highlighting.
func highlightBash(text string) string {
	text = strings.ReplaceAll(text, "if", color.New(color.FgHiMagenta).Sprint("if"))
	text = strings.ReplaceAll(text, "then", color.New(color.FgHiMagenta).Sprint("then"))
	text = strings.ReplaceAll(text, "else", color.New(color.FgHiMagenta).Sprint("else"))
	text = strings.ReplaceAll(text, "fi", color.New(color.FgHiMagenta).Sprint("fi"))
	text = strings.ReplaceAll(text, "for", color.New(color.FgHiMagenta).Sprint("for"))
	text = strings.ReplaceAll(text, "do", color.New(color.FgHiMagenta).Sprint("do"))
	text = strings.ReplaceAll(text, "done", color.New(color.FgHiMagenta).Sprint("done"))
	text = strings.ReplaceAll(text, "#", color.New(color.FgHiGreen).Sprint("#"))
	text = strings.ReplaceAll(text, "$", color.New(color.FgHiCyan).Sprint("$"))
	return text
}

// highlightMarkdown applies Markdown syntax highlighting.
func highlightMarkdown(text string) string {
	text = strings.ReplaceAll(text, "#", color.New(color.FgHiMagenta).Sprint("#"))
	text = strings.ReplaceAll(text, "`", color.New(color.FgHiYellow).Sprint("`"))
	text = strings.ReplaceAll(text, "**", color.New(color.FgHiWhite).Sprint("**"))
	text = strings.ReplaceAll(text, "*", color.New(color.FgHiWhite).Sprint("*"))
	text = strings.ReplaceAll(text, "_", color.New(color.FgHiWhite).Sprint("_"))
	text = strings.ReplaceAll(text, "[", color.New(color.FgHiCyan).Sprint("["))
	text = strings.ReplaceAll(text, "]", color.New(color.FgHiCyan).Sprint("]"))
	return text
}

// FileExists checks if a file exists.
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// GetFileSize returns the size of a file in bytes.
func GetFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// ListFiles lists files in a directory.
func ListFiles(path string) ([]string, error) {
	expandedPath, err := expandPath(path)
	if err != nil {
		return nil, err
	}

	files, err := os.ReadDir(expandedPath)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, file := range files {
		result = append(result, file.Name())
	}
	
	return result, nil
}
