package services

import (
	"strings"
	"testing"
)

func TestNoteServiceImportsEvernoteENEX(t *testing.T) {
	container := newTestServices(t)
	notebook, err := container.Notebooks.Create(CreateNotebookRequest{Name: "Imported", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}

	result, err := container.Notes.ImportEvernote(ImportEvernoteRequest{
		NotebookID: notebook.ID,
		FileName:   "evernote.enex",
		Content: `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export4.dtd">
<en-export>
  <note>
    <title>Project Plan</title>
    <content><![CDATA[<?xml version="1.0" encoding="UTF-8"?>
      <!DOCTYPE en-note SYSTEM "http://xml.evernote.com/pub/enml2.dtd">
      <en-note><h1>Intro</h1><div>Ship import</div><en-todo checked="true"/>Done<en-media type="application/pdf"/></en-note>]]></content>
    <tag>work</tag>
    <tag>archive</tag>
  </note>
  <note>
    <title>Second Note</title>
    <content><![CDATA[<en-note><div>Plain note</div></en-note>]]></content>
  </note>
</en-export>`,
	})
	if err != nil {
		t.Fatalf("ImportEvernote() error = %v", err)
	}
	if result.ImportedCount != 2 || result.SkippedCount != 0 {
		t.Fatalf("unexpected import result: %#v", result)
	}
	if result.NotebookID != notebook.ID {
		t.Fatalf("result notebook id = %d, want %d", result.NotebookID, notebook.ID)
	}

	list, err := container.Notes.List(ListNotesRequest{NotebookID: notebook.ID})
	if err != nil {
		t.Fatalf("Notes.List() error = %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("imported list length = %d, want 2: %#v", len(list), list)
	}
	first := findNoteDTO(list, "Project Plan")
	if first.ID == 0 {
		t.Fatalf("Project Plan note was not imported: %#v", list)
	}
	if strings.Contains(first.Content, "en-note") || !strings.Contains(first.Content, "<h1>Intro</h1>") {
		t.Fatalf("unexpected imported content: %s", first.Content)
	}
	if !strings.Contains(first.Content, `type="checkbox"`) || !strings.Contains(first.Content, "checked") {
		t.Fatalf("expected Evernote todo to become checkbox content: %s", first.Content)
	}
	if !strings.Contains(first.Content, "附件") {
		t.Fatalf("expected media placeholder in content: %s", first.Content)
	}
	if len(first.Tags) != 2 {
		t.Fatalf("expected imported tags on note, got %#v", first.Tags)
	}
}

func TestNoteServiceRejectsInvalidEvernoteImport(t *testing.T) {
	container := newTestServices(t)

	_, err := container.Notes.ImportEvernote(ImportEvernoteRequest{
		FileName: "empty.enex",
		Content:  "<en-export></en-export>",
	})
	if err == nil {
		t.Fatalf("ImportEvernote() should reject ENEX without notes")
	}
}

func TestNoteServiceImportsMarkdownTextAndHTMLFiles(t *testing.T) {
	container := newTestServices(t)
	notebook, err := container.Notebooks.Create(CreateNotebookRequest{Name: "Files", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}

	cases := []struct {
		name       string
		fileName   string
		content    string
		wantTitle  string
		wantMarkup string
	}{
		{
			name:       "markdown",
			fileName:   "meeting-notes.md",
			content:    "# Meeting Notes\n\n- First item\n- Second item\n\n1. Step one",
			wantTitle:  "Meeting Notes",
			wantMarkup: "<ul>",
		},
		{
			name:       "text",
			fileName:   "plain-note.txt",
			content:    "Line one\nLine two",
			wantTitle:  "plain-note",
			wantMarkup: "<p>Line one</p>",
		},
		{
			name:       "html",
			fileName:   "clip.html",
			content:    "<html><head><title>Clipped Page</title><script>alert(1)</script></head><body><h1>Article</h1><p>Body</p></body></html>",
			wantTitle:  "Clipped Page",
			wantMarkup: "<h1>Article</h1>",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			result, err := container.Notes.ImportEvernote(ImportEvernoteRequest{
				NotebookID: notebook.ID,
				FileName:   tt.fileName,
				Content:    tt.content,
			})
			if err != nil {
				t.Fatalf("ImportEvernote(%s) error = %v", tt.fileName, err)
			}
			if result.ImportedCount != 1 {
				t.Fatalf("imported count = %d, want 1", result.ImportedCount)
			}
			if len(result.ImportedNotes) != 1 {
				t.Fatalf("imported notes = %#v", result.ImportedNotes)
			}
			imported := result.ImportedNotes[0]
			if imported.Title != tt.wantTitle {
				t.Fatalf("title = %q, want %q", imported.Title, tt.wantTitle)
			}
			if !strings.Contains(imported.Content, tt.wantMarkup) {
				t.Fatalf("content %q does not contain %q", imported.Content, tt.wantMarkup)
			}
			if strings.Contains(imported.Content, "<script") {
				t.Fatalf("script tag should be removed from imported content: %s", imported.Content)
			}
		})
	}
}

func findNoteDTO(notes []NoteDTO, title string) NoteDTO {
	for _, note := range notes {
		if note.Title == title {
			return note
		}
	}
	return NoteDTO{}
}
