/*
 * Copyright (c) 2025, WSO2 LLC. (http://www.wso2.com). All Rights Reserved.
 *
 * This software is the property of WSO2 LLC. and its suppliers, if any.
 * Dissemination of any information or reproduction of any material contained
 * herein in any form is strictly forbidden, unless permitted by WSO2 expressly.
 * You may not alter or remove any copyright or other notice from copies of this content.
 */

package sync

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"

	"github.com/wso2/modelhub/internal/constants"
	"github.com/wso2/modelhub/internal/provider"
)

var (
	// Pre-compiled regex patterns for ExtractPlainText optimization
	codeBlockRegex       *regexp.Regexp
	codeBlockOnce        sync.Once
	inlineCodeRegex      *regexp.Regexp
	inlineCodeOnce       sync.Once
	headerRegex          *regexp.Regexp
	headerOnce           sync.Once
	boldRegex            *regexp.Regexp
	boldOnce             sync.Once
	italicRegex          *regexp.Regexp
	italicOnce           sync.Once
	underlineBoldRegex   *regexp.Regexp
	underlineBoldOnce    sync.Once
	underlineRegex       *regexp.Regexp
	underlineOnce        sync.Once
	linkRegex            *regexp.Regexp
	linkOnce             sync.Once
	imageRegex           *regexp.Regexp
	imageOnce            sync.Once
	listMarkerRegex      *regexp.Regexp
	listMarkerOnce       sync.Once
	numberedListRegex    *regexp.Regexp
	numberedListOnce     sync.Once
	blockquoteRegex      *regexp.Regexp
	blockquoteOnce       sync.Once
	whitespaceRegex      *regexp.Regexp
	whitespaceOnce       sync.Once
	yamlFrontMatterRegex *regexp.Regexp
	yamlFrontMatterOnce  sync.Once
)

// getCodeBlockRegex returns the compiled code block regex
func getCodeBlockRegex() *regexp.Regexp {
	codeBlockOnce.Do(func() {
		codeBlockRegex = regexp.MustCompile("```[^`]*```")
	})
	return codeBlockRegex
}

// getInlineCodeRegex returns the compiled inline code regex
func getInlineCodeRegex() *regexp.Regexp {
	inlineCodeOnce.Do(func() {
		inlineCodeRegex = regexp.MustCompile("`[^`]*`")
	})
	return inlineCodeRegex
}

// getHeaderRegex returns the compiled header regex
func getHeaderRegex() *regexp.Regexp {
	headerOnce.Do(func() {
		headerRegex = regexp.MustCompile(`(?m)^#+\s*`)
	})
	return headerRegex
}

// getBoldRegex returns the compiled bold regex
func getBoldRegex() *regexp.Regexp {
	boldOnce.Do(func() {
		boldRegex = regexp.MustCompile(`\*\*([^\*]+)\*\*`)
	})
	return boldRegex
}

// getItalicRegex returns the compiled italic regex
func getItalicRegex() *regexp.Regexp {
	italicOnce.Do(func() {
		italicRegex = regexp.MustCompile(`\*([^\*]+)\*`)
	})
	return italicRegex
}

// getUnderlineBoldRegex returns the compiled underline bold regex
func getUnderlineBoldRegex() *regexp.Regexp {
	underlineBoldOnce.Do(func() {
		underlineBoldRegex = regexp.MustCompile(`__([^_]+)__`)
	})
	return underlineBoldRegex
}

// getUnderlineRegex returns the compiled underline regex
func getUnderlineRegex() *regexp.Regexp {
	underlineOnce.Do(func() {
		underlineRegex = regexp.MustCompile(`_([^_]+)_`)
	})
	return underlineRegex
}

// getLinkRegex returns the compiled link regex
func getLinkRegex() *regexp.Regexp {
	linkOnce.Do(func() {
		linkRegex = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	})
	return linkRegex
}

// getImageRegex2 returns the compiled image regex for ExtractPlainText
func getImageRegex2() *regexp.Regexp {
	imageOnce.Do(func() {
		imageRegex = regexp.MustCompile(`!\[([^\]]*)\]\([^)]+\)`)
	})
	return imageRegex
}

// getListMarkerRegex returns the compiled list marker regex
func getListMarkerRegex() *regexp.Regexp {
	listMarkerOnce.Do(func() {
		listMarkerRegex = regexp.MustCompile(`(?m)^[-*+]\s+`)
	})
	return listMarkerRegex
}

// getNumberedListRegex returns the compiled numbered list regex
func getNumberedListRegex() *regexp.Regexp {
	numberedListOnce.Do(func() {
		numberedListRegex = regexp.MustCompile(`(?m)^\d+\.\s+`)
	})
	return numberedListRegex
}

// getBlockquoteRegex returns the compiled blockquote regex
func getBlockquoteRegex() *regexp.Regexp {
	blockquoteOnce.Do(func() {
		blockquoteRegex = regexp.MustCompile(`(?m)^\>\s+`)
	})
	return blockquoteRegex
}

// getWhitespaceRegex returns the compiled whitespace cleanup regex
func getWhitespaceRegex() *regexp.Regexp {
	whitespaceOnce.Do(func() {
		whitespaceRegex = regexp.MustCompile(`\n{3,}`)
	})
	return whitespaceRegex
}

// getYamlFrontMatterRegex returns the compiled YAML front matter regex
func getYamlFrontMatterRegex() *regexp.Regexp {
	yamlFrontMatterOnce.Do(func() {
		yamlFrontMatterRegex = regexp.MustCompile(`(?s)^---\n.*?\n---\n`)
	})
	return yamlFrontMatterRegex
}

// ExtractPlainText extracts plain text from markdown by removing formatting
func ExtractPlainText(markdown string) string {
	if markdown == "" {
		return ""
	}

	// Remove YAML front matter
	markdown = getYamlFrontMatterRegex().ReplaceAllString(markdown, "")

	// Remove code blocks (```...``` and `...`)
	markdown = getCodeBlockRegex().ReplaceAllString(markdown, "")
	markdown = getInlineCodeRegex().ReplaceAllString(markdown, "")

	// Remove headers (# ## ###)
	markdown = getHeaderRegex().ReplaceAllString(markdown, "")

	// Remove emphasis (* ** _ __)
	markdown = getBoldRegex().ReplaceAllString(markdown, "$1")
	markdown = getItalicRegex().ReplaceAllString(markdown, "$1")
	markdown = getUnderlineBoldRegex().ReplaceAllString(markdown, "$1")
	markdown = getUnderlineRegex().ReplaceAllString(markdown, "$1")

	// Remove links [text](url) -> text
	markdown = getLinkRegex().ReplaceAllString(markdown, "$1")

	// Remove images ![alt](url)
	markdown = getImageRegex2().ReplaceAllString(markdown, "$1")

	// Remove list markers (- * +) at start of lines
	markdown = getListMarkerRegex().ReplaceAllString(markdown, "")

	// Remove numbered lists (1. 2. etc.)
	markdown = getNumberedListRegex().ReplaceAllString(markdown, "")

	// Remove blockquotes (>)
	markdown = getBlockquoteRegex().ReplaceAllString(markdown, "")

	// Clean up extra whitespace
	markdown = getWhitespaceRegex().ReplaceAllString(markdown, "\n\n")
	markdown = strings.TrimSpace(markdown)

	return markdown
}

// FrontmatterData represents parsed YAML frontmatter
type FrontmatterData struct {
	Title string `yaml:"title"`
	Order *int   `yaml:"order"`
}

// MarkdownFile represents a markdown file with metadata
type MarkdownFile struct {
	Path          string
	Frontmatter   FrontmatterData
	ResolvedTitle string
}

// frontmatterRegex matches YAML frontmatter at the beginning of markdown files
var frontmatterRegex = regexp.MustCompile(`^---\s*\n(.*?)\n---\s*\n`)

// parseFrontmatter extracts and parses YAML frontmatter from markdown content
func parseFrontmatter(content string) (FrontmatterData, string, error) {
	var frontmatter FrontmatterData

	matches := frontmatterRegex.FindStringSubmatch(content)
	if len(matches) < constants.MinRegexMatchGroups {
		// No frontmatter found
		return frontmatter, content, nil
	}

	yamlContent := matches[1]
	remainingContent := strings.TrimPrefix(content, matches[0])

	if err := yaml.Unmarshal([]byte(yamlContent), &frontmatter); err != nil {
		// Invalid YAML, treat as no frontmatter
		return FrontmatterData{}, content, nil
	}

	return frontmatter, remainingContent, nil
}

// toTitleCase converts a string to proper title case
func toTitleCase(s string) string {
	words := strings.Fields(s)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
		}
	}
	return strings.Join(words, " ")
}

// resolveTitleFromFile determines the display title for a markdown file
func resolveTitleFromFile(filePath string, frontmatter FrontmatterData) string {
	// Rule 1: If frontmatter title exists, use it
	if frontmatter.Title != "" {
		return frontmatter.Title
	}

	filename := filepath.Base(filePath)

	// Rule 2: If filename is README.md, title = "Overview"
	if strings.ToLower(filename) == "readme.md" {
		return "Overview"
	}

	// Rule 3: Infer from filename
	// Strip .md extension
	title := strings.TrimSuffix(filename, ".md")

	// Replace - and _ with spaces
	title = strings.ReplaceAll(title, "-", " ")
	title = strings.ReplaceAll(title, "_", " ")

	// Convert to Title Case (proper implementation)
	return toTitleCase(title)
}

// sortMarkdownFiles sorts markdown files according to the specification
func sortMarkdownFiles(files []MarkdownFile) {
	sort.Slice(files, func(i, j int) bool {
		fileA, fileB := files[i], files[j]

		// Rule 1: Files with order defined come first
		hasOrderA := fileA.Frontmatter.Order != nil
		hasOrderB := fileB.Frontmatter.Order != nil

		if hasOrderA && !hasOrderB {
			return true
		}
		if !hasOrderA && hasOrderB {
			return false
		}

		// Rule 2: If both have order, sort by order value
		if hasOrderA && hasOrderB {
			orderA := *fileA.Frontmatter.Order
			orderB := *fileB.Frontmatter.Order

			if orderA != orderB {
				return orderA < orderB
			}
			// If same order value, sort by title alphabetically
			return fileA.ResolvedTitle < fileB.ResolvedTitle
		}

		// Rule 3: If neither has order, sort alphabetically by title
		return fileA.ResolvedTitle < fileB.ResolvedTitle
	})
}

// generateNavigationFromFiles creates navigation structure from markdown files
func generateNavigationFromFiles(files []MarkdownFile, docsPath string) []provider.DocsPage {
	return buildNavigation("", files, docsPath, 0, constants.MaxNavigationDepth)
}

// buildNavigation recursively builds the navigation tree with depth limit
func buildNavigation(prefix string, files []MarkdownFile, docsPath string, depth int, maxDepth int) []provider.DocsPage {
	// Group files by the next directory level
	groupMap := make(map[string][]MarkdownFile)
	var directFiles []MarkdownFile

	for _, file := range files {
		relPath, _ := filepath.Rel(docsPath, file.Path)
		if !strings.HasPrefix(relPath, prefix) {
			continue
		}
		remaining := strings.TrimPrefix(relPath, prefix)
		if prefix != "" && remaining[0] == filepath.Separator {
			remaining = remaining[1:]
		}
		parts := strings.Split(remaining, string(filepath.Separator))
		if len(parts) == 1 || depth >= maxDepth {
			// Direct file at this level or max depth reached, treat as direct
			directFiles = append(directFiles, file)
		} else {
			// Nested under a subfolder
			subfolder := parts[0]
			groupMap[subfolder] = append(groupMap[subfolder], file)
		}
	}

	var navigation []provider.DocsPage

	// Add direct files first
	sortMarkdownFiles(directFiles)
	for _, file := range directFiles {
		relPath, _ := filepath.Rel(docsPath, file.Path)
		navigation = append(navigation, provider.DocsPage{
			Type:  "file",
			Title: file.ResolvedTitle,
			Path:  "docs/" + relPath,
		})
	}

	// Add subfolders in alphabetical order if not at max depth
	if depth < maxDepth {
		subfolderNames := make([]string, 0, len(groupMap))
		for subfolder := range groupMap {
			subfolderNames = append(subfolderNames, subfolder)
		}
		sort.Strings(subfolderNames)

		for _, subfolder := range subfolderNames {
			subfolderFiles := groupMap[subfolder]
			children := buildNavigation(filepath.Join(prefix, subfolder), subfolderFiles, docsPath, depth+1, maxDepth)
			navigation = append(navigation, provider.DocsPage{
				Type:     "folder",
				Title:    cases.Title(language.Und, cases.NoLower).String(subfolder),
				Children: children,
			})
		}
	}

	return navigation
}
