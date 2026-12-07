package insights

import (
	"strings"
	"testing"

	"notes/internal/domain"
)

func TestEngineGeneratesSummaryFromLeadingContent(t *testing.T) {
	engine := NewEngine()

	result := engine.Summarize(domain.Note{
		Title:   "AI 笔记应用竞品分析",
		Content: "核心机会：传统笔记强调收藏，下一代桌面笔记应把搜索、整理、行动放到同一条工作流中。\n\n印象笔记适合长期归档，但跨项目查找路径较长。",
	})

	if result == "" {
		t.Fatalf("expected non-empty summary")
	}
	if !strings.Contains(result, "核心机会") {
		t.Fatalf("summary = %q, want leading content", result)
	}
}

func TestEngineReturnsMinimalSummaryForShortContent(t *testing.T) {
	engine := NewEngine()

	result := engine.Summarize(domain.Note{Title: "短笔记", Content: "  "})

	if result != "短笔记" {
		t.Fatalf("summary = %q, want title fallback", result)
	}
}

func TestEngineExtractsTasks(t *testing.T) {
	engine := NewEngine()

	tasks := engine.ExtractTasks(domain.Note{
		ID: 7,
		Content: "- [ ] 补充 Notion 离线能力对比\n" +
			"需要整理剪藏入口流程图。\n" +
			"普通说明不会成为任务。",
	})

	if len(tasks) != 2 {
		t.Fatalf("len(tasks) = %d, want 2: %#v", len(tasks), tasks)
	}
	if tasks[0].NoteID != 7 || tasks[0].Title != "补充 Notion 离线能力对比" {
		t.Fatalf("unexpected markdown task: %#v", tasks[0])
	}
	if tasks[1].Confidence <= 0 {
		t.Fatalf("expected confidence on trigger task: %#v", tasks[1])
	}
}

func TestEngineRanksRelatedNotes(t *testing.T) {
	engine := NewEngine()
	source := domain.Note{
		ID:         1,
		Title:      "AI 搜索质量评估",
		Content:    "语义搜索需要来源、置信度和回到原文。",
		NotebookID: 3,
		Tags:       []domain.Tag{{ID: 10, Name: "AI"}},
	}
	candidates := []domain.Note{
		{
			ID:         2,
			Title:      "语义搜索结果质量评估",
			Content:    "问答结果需要给出来源和置信度。",
			NotebookID: 3,
			Tags:       []domain.Tag{{ID: 10, Name: "AI"}},
		},
		{
			ID:         3,
			Title:      "读书摘录",
			Content:    "文学笔记。",
			NotebookID: 4,
		},
	}

	relations := engine.RelatedNotes(source, candidates, 3)

	if len(relations) != 1 {
		t.Fatalf("len(relations) = %d, want 1: %#v", len(relations), relations)
	}
	if relations[0].TargetNoteID != 2 {
		t.Fatalf("top relation target = %d, want 2", relations[0].TargetNoteID)
	}
	if relations[0].Score <= 0 || relations[0].Reason == "" {
		t.Fatalf("expected score and reason, got %#v", relations[0])
	}
}

func TestEngineHandlesRichTextContent(t *testing.T) {
	engine := NewEngine()
	note := domain.Note{
		ID:      9,
		Title:   "富文本笔记",
		Content: "<h1>核心机会</h1><p>- [ ] 整理来源</p><p>需要补充案例。</p>",
	}

	summary := engine.Summarize(note)
	if !strings.Contains(summary, "核心机会") {
		t.Fatalf("summary = %q, want stripped rich text heading", summary)
	}

	tasks := engine.ExtractTasks(note)
	if len(tasks) != 2 {
		t.Fatalf("len(tasks) = %d, want 2: %#v", len(tasks), tasks)
	}
}
