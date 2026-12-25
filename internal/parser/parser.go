package parser

import (
	"regexp"
	"strings"
)

type ParseResult struct {
	CheckedTasks []string
	NewContent   string
}

var taskRegex = regexp.MustCompile(`^(\s*[-*]\s+\[[xX]\]\s+)(.*)$`)
var headingRegex = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)

type headingBlock struct {
	startIndex int
	level      int
	endIndex   int
}

func ParseAndPrune(content string, removeEmptyHeadings bool) ParseResult {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")

	var checkedTasks []string
	var keptLines []string

	for _, line := range lines {
		if matches := taskRegex.FindStringSubmatch(line); matches != nil {
			taskText := strings.TrimSpace(matches[2])
			checkedTasks = append(checkedTasks, taskText)
		} else {
			keptLines = append(keptLines, line)
		}
	}

	if removeEmptyHeadings {
		keptLines = pruneEmptyHeadings(keptLines)
	}

	newContent := strings.Join(keptLines, "\n")
	newContent = strings.TrimSpace(newContent)
	if newContent != "" {
		newContent += "\n"
	}

	return ParseResult{
		CheckedTasks: checkedTasks,
		NewContent:   newContent,
	}
}

func pruneEmptyHeadings(lines []string) []string {
	var blocks []headingBlock
	n := len(lines)

	for i := 0; i < n; i++ {
		if hm := headingRegex.FindStringSubmatch(lines[i]); hm != nil {
			level := len(hm[1])
			blocks = append(blocks, headingBlock{
				startIndex: i,
				level:      level,
				endIndex:   n,
			})
		}
	}

	for idx, block := range blocks {
		nextEnd := n
		for j := idx + 1; j < len(blocks); j++ {
			if blocks[j].level <= block.level {
				nextEnd = blocks[j].startIndex
				break
			}
		}
		blocks[idx].endIndex = nextEnd
	}

	emptyBlockIndices := make(map[int]bool)

	for idx, block := range blocks {
		hasContent := false
		for j := block.startIndex + 1; j < block.endIndex; j++ {
			line := lines[j]
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && headingRegex.FindStringSubmatch(line) == nil {
				hasContent = true
				break
			}
		}
		if !hasContent {
			hasContent = blockHasAnySubcontent(idx, blocks, lines)
		}

		if !hasContent {
			emptyBlockIndices[idx] = true
		}
	}

	skipLines := make(map[int]bool)
	for idx, block := range blocks {
		if emptyBlockIndices[idx] {
			for j := block.startIndex; j < block.endIndex; j++ {
				skipLines[j] = true
			}
		}
	}

	var result []string
	for i := 0; i < n; i++ {
		if !skipLines[i] {
			result = append(result, lines[i])
		}
	}

	return cleanExtraBlankLines(result)
}

func blockHasAnySubcontent(blockIdx int, blocks []headingBlock, lines []string) bool {
	parent := blocks[blockIdx]
	for j := blockIdx + 1; j < len(blocks); j++ {
		child := blocks[j]
		if child.startIndex >= parent.endIndex {
			break
		}
		hasDirect := false
		for k := child.startIndex + 1; k < child.endIndex; k++ {
			trimmed := strings.TrimSpace(lines[k])
			if trimmed != "" && headingRegex.FindStringSubmatch(lines[k]) == nil {
				hasDirect = true
				break
			}
		}
		if hasDirect {
			return true
		}
	}
	return false
}

func cleanExtraBlankLines(lines []string) []string {
	var cleaned []string
	consecutiveBlanks := 0
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			consecutiveBlanks++
			if consecutiveBlanks <= 1 {
				cleaned = append(cleaned, line)
			}
		} else {
			consecutiveBlanks = 0
			cleaned = append(cleaned, line)
		}
	}
	return cleaned
}
