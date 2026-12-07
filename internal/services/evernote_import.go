package services

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"notes/internal/storage"
)

type ImportEvernoteRequest struct {
	NotebookID uint   `json:"notebookId"`
	FileName   string `json:"fileName"`
	Content    string `json:"content"`
}

type EvernoteImportResultDTO struct {
	NotebookID    uint      `json:"notebookId"`
	ImportedCount int       `json:"importedCount"`
	SkippedCount  int       `json:"skippedCount"`
	ImportedNotes []NoteDTO `json:"notes"`
}

type evernoteExport struct {
	Notes []evernoteNote `xml:"note"`
}

type evernoteNote struct {
	Title   string   `xml:"title"`
	Content string   `xml:"content"`
	Tags    []string `xml:"tag"`
}

var (
	xmlDeclarationPattern   = regexp.MustCompile(`(?is)<\?xml[^>]*\?>`)
	doctypePattern          = regexp.MustCompile(`(?is)<!DOCTYPE[^>]*>`)
	enNotePattern           = regexp.MustCompile(`(?is)</?en-note[^>]*>`)
	enTodoPattern           = regexp.MustCompile(`(?is)<en-todo\b([^>]*)/?>`)
	enMediaPattern          = regexp.MustCompile(`(?is)<en-media\b([^>]*)/?>`)
	scriptPattern           = regexp.MustCompile(`(?is)<script[\s\S]*?>[\s\S]*?</script>`)
	stylePattern            = regexp.MustCompile(`(?is)<style[\s\S]*?>[\s\S]*?</style>`)
	eventAttributePattern   = regexp.MustCompile(`(?is)\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	jsURLPattern            = regexp.MustCompile(`(?is)\s+(href|src)\s*=\s*("[^"]*javascript:[^"]*"|'[^']*javascript:[^']*'|javascript:[^\s>]+)`)
	typeAttributePattern    = regexp.MustCompile(`(?is)\stype\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+))`)
	checkedPattern          = regexp.MustCompile(`(?is)\schecked\s*=\s*("true"|'true'|true)`)
	htmlTitlePattern        = regexp.MustCompile(`(?is)<title\b[^>]*>([\s\S]*?)</title>`)
	htmlBodyPattern         = regexp.MustCompile(`(?is)<body\b[^>]*>([\s\S]*?)</body>`)
	htmlHeadingPattern      = regexp.MustCompile(`(?is)<h1\b[^>]*>([\s\S]*?)</h1>`)
	markdownHeadingPattern  = regexp.MustCompile(`^\s{0,3}#{1,6}\s+(.+?)\s*#*\s*$`)
	markdownNumberedPattern = regexp.MustCompile(`^\s*\d+\.\s+(.+)$`)
)

func (s *NoteService) ImportEvernote(request ImportEvernoteRequest) (EvernoteImportResultDTO, error) {
	notebookID := request.NotebookID
	if notebookID == 0 {
		notebook, err := s.repo.DefaultNotebook()
		if err != nil {
			return EvernoteImportResultDTO{}, err
		}
		notebookID = notebook.ID
	}

	if !isEvernoteImport(request) {
		return s.importSingleFile(request, notebookID)
	}
	return s.importEvernoteExport(request, notebookID)
}

func (s *NoteService) importEvernoteExport(request ImportEvernoteRequest, notebookID uint) (EvernoteImportResultDTO, error) {
	exported, err := parseEvernoteExport(request.Content)
	if err != nil {
		return EvernoteImportResultDTO{}, err
	}
	if len(exported.Notes) == 0 {
		return EvernoteImportResultDTO{}, errors.New("no notes found in Evernote export")
	}

	result := EvernoteImportResultDTO{NotebookID: notebookID}
	for _, item := range exported.Notes {
		title := strings.TrimSpace(item.Title)
		content := normalizeEvernoteContent(item.Content)
		if title == "" && plainContent(content) == "" {
			result.SkippedCount++
			continue
		}
		if title == "" {
			title = "Imported Evernote Note"
		}

		note, err := s.repo.CreateNote(storage.CreateNoteInput{
			NotebookID: notebookID,
			Title:      title,
			Content:    content,
		})
		if err != nil {
			return EvernoteImportResultDTO{}, err
		}

		for _, tagName := range item.Tags {
			tagName = strings.TrimSpace(tagName)
			if tagName == "" {
				continue
			}
			tag, err := s.repo.CreateTag(storage.CreateTagInput{Name: tagName, Color: "#2a9d70"})
			if err != nil {
				return EvernoteImportResultDTO{}, err
			}
			if err := s.repo.AssignTag(note.ID, tag.ID); err != nil {
				return EvernoteImportResultDTO{}, err
			}
		}

		_ = s.search.RefreshIndex(note.ID)
		_ = s.insights.Refresh(note.ID)
		updated, err := s.repo.GetNote(note.ID)
		if err != nil {
			return EvernoteImportResultDTO{}, err
		}
		result.ImportedNotes = append(result.ImportedNotes, toNoteDTO(updated))
		result.ImportedCount++
	}
	if result.ImportedCount == 0 {
		return EvernoteImportResultDTO{}, errors.New("no importable notes found in Evernote export")
	}
	return result, nil
}

func (s *NoteService) importSingleFile(request ImportEvernoteRequest, notebookID uint) (EvernoteImportResultDTO, error) {
	title, content, err := normalizeSingleImport(request.FileName, request.Content)
	if err != nil {
		return EvernoteImportResultDTO{}, err
	}
	if title == "" && plainContent(content) == "" {
		return EvernoteImportResultDTO{}, errors.New("no importable content found")
	}
	if title == "" {
		title = fileBaseName(request.FileName)
	}
	if title == "" {
		title = "Imported Note"
	}

	note, err := s.repo.CreateNote(storage.CreateNoteInput{
		NotebookID: notebookID,
		Title:      title,
		Content:    content,
	})
	if err != nil {
		return EvernoteImportResultDTO{}, err
	}
	_ = s.search.RefreshIndex(note.ID)
	_ = s.insights.Refresh(note.ID)

	updated, err := s.repo.GetNote(note.ID)
	if err != nil {
		return EvernoteImportResultDTO{}, err
	}
	return EvernoteImportResultDTO{
		NotebookID:    notebookID,
		ImportedCount: 1,
		SkippedCount:  0,
		ImportedNotes: []NoteDTO{toNoteDTO(updated)},
	}, nil
}

func isEvernoteImport(request ImportEvernoteRequest) bool {
	ext := strings.ToLower(filepath.Ext(request.FileName))
	return ext == ".enex" || strings.Contains(strings.ToLower(request.Content), "<en-export")
}

func normalizeSingleImport(fileName string, content string) (string, string, error) {
	switch strings.ToLower(filepath.Ext(fileName)) {
	case ".md", ".markdown":
		title := firstMarkdownTitle(content)
		if title == "" {
			title = fileBaseName(fileName)
		}
		return title, markdownToHTML(content), nil
	case ".txt":
		return fileBaseName(fileName), textToHTML(content), nil
	case ".html", ".htm":
		return htmlImportTitle(fileName, content), normalizeHTMLImport(content), nil
	default:
		return "", "", fmt.Errorf("unsupported import format: %s", filepath.Ext(fileName))
	}
}

func parseEvernoteExport(content string) (evernoteExport, error) {
	decoder := xml.NewDecoder(strings.NewReader(content))
	decoder.Strict = false
	var exported evernoteExport
	if err := decoder.Decode(&exported); err != nil && !errors.Is(err, io.EOF) {
		return evernoteExport{}, fmt.Errorf("parse Evernote export: %w", err)
	}
	return exported, nil
}

func normalizeEvernoteContent(content string) string {
	content = strings.TrimSpace(content)
	content = xmlDeclarationPattern.ReplaceAllString(content, "")
	content = doctypePattern.ReplaceAllString(content, "")
	content = enNotePattern.ReplaceAllString(content, "")
	content = enTodoPattern.ReplaceAllStringFunc(content, func(match string) string {
		if checkedPattern.MatchString(match) {
			return `<input type="checkbox" data-checklist="true" checked>`
		}
		return `<input type="checkbox" data-checklist="true">`
	})
	content = enMediaPattern.ReplaceAllStringFunc(content, func(match string) string {
		mediaType := mediaTypeFromAttribute(match)
		if mediaType == "" {
			return `<p>[附件]</p>`
		}
		return `<p>[附件: ` + html.EscapeString(mediaType) + `]</p>`
	})
	content = scriptPattern.ReplaceAllString(content, "")
	content = stylePattern.ReplaceAllString(content, "")
	content = eventAttributePattern.ReplaceAllString(content, "")
	content = jsURLPattern.ReplaceAllString(content, "")
	content = strings.TrimSpace(content)
	if content == "" {
		return "<p><br></p>"
	}
	return content
}

func markdownToHTML(content string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var builder strings.Builder
	listType := ""
	closeList := func() {
		if listType != "" {
			builder.WriteString("</")
			builder.WriteString(listType)
			builder.WriteString(">")
			listType = ""
		}
	}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			closeList()
			continue
		}
		if matches := markdownHeadingPattern.FindStringSubmatch(line); len(matches) > 1 {
			closeList()
			level := 0
			for level < len(line) && line[level] == '#' {
				level++
			}
			if level < 1 || level > 6 {
				level = 1
			}
			builder.WriteString(fmt.Sprintf("<h%d>%s</h%d>", level, html.EscapeString(strings.TrimSpace(matches[1])), level))
			continue
		}
		if item, ok := unorderedMarkdownItem(line); ok {
			if listType != "ul" {
				closeList()
				builder.WriteString("<ul>")
				listType = "ul"
			}
			builder.WriteString("<li>")
			builder.WriteString(html.EscapeString(item))
			builder.WriteString("</li>")
			continue
		}
		if matches := markdownNumberedPattern.FindStringSubmatch(line); len(matches) > 1 {
			if listType != "ol" {
				closeList()
				builder.WriteString("<ol>")
				listType = "ol"
			}
			builder.WriteString("<li>")
			builder.WriteString(html.EscapeString(strings.TrimSpace(matches[1])))
			builder.WriteString("</li>")
			continue
		}
		closeList()
		builder.WriteString("<p>")
		builder.WriteString(html.EscapeString(line))
		builder.WriteString("</p>")
	}
	closeList()

	output := strings.TrimSpace(builder.String())
	if output == "" {
		return "<p><br></p>"
	}
	return output
}

func firstMarkdownTitle(content string) string {
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		matches := markdownHeadingPattern.FindStringSubmatch(strings.TrimSpace(line))
		if len(matches) > 1 {
			return strings.TrimSpace(matches[1])
		}
	}
	return ""
}

func unorderedMarkdownItem(line string) (string, bool) {
	if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
		return strings.TrimSpace(line[2:]), true
	}
	return "", false
}

func textToHTML(content string) string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var builder strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		builder.WriteString("<p>")
		builder.WriteString(html.EscapeString(line))
		builder.WriteString("</p>")
	}
	output := strings.TrimSpace(builder.String())
	if output == "" {
		return "<p><br></p>"
	}
	return output
}

func normalizeHTMLImport(content string) string {
	if matches := htmlBodyPattern.FindStringSubmatch(content); len(matches) > 1 {
		content = matches[1]
	}
	content = scriptPattern.ReplaceAllString(content, "")
	content = stylePattern.ReplaceAllString(content, "")
	content = eventAttributePattern.ReplaceAllString(content, "")
	content = jsURLPattern.ReplaceAllString(content, "")
	content = strings.TrimSpace(content)
	if content == "" {
		return "<p><br></p>"
	}
	return content
}

func htmlImportTitle(fileName string, content string) string {
	if matches := htmlTitlePattern.FindStringSubmatch(content); len(matches) > 1 {
		if title := plainContent(matches[1]); title != "" {
			return title
		}
	}
	if matches := htmlHeadingPattern.FindStringSubmatch(content); len(matches) > 1 {
		if title := plainContent(matches[1]); title != "" {
			return title
		}
	}
	return fileBaseName(fileName)
}

func fileBaseName(fileName string) string {
	base := filepath.Base(fileName)
	ext := filepath.Ext(base)
	if ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	return strings.TrimSpace(base)
}

func mediaTypeFromAttribute(markup string) string {
	matches := typeAttributePattern.FindStringSubmatch(markup)
	if len(matches) == 0 {
		return ""
	}
	for _, match := range matches[2:] {
		if match != "" {
			return match
		}
	}
	return ""
}

func plainContent(content string) string {
	content = regexp.MustCompile(`(?is)<[^>]+>`).ReplaceAllString(content, "")
	content = html.UnescapeString(content)
	return strings.TrimSpace(content)
}
