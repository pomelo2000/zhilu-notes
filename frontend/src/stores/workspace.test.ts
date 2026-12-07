import { setActivePinia, createPinia } from "pinia";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useInsightsStore } from "./insights";
import { useNotesStore } from "./notes";
import { useWorkspaceStore } from "./workspace";

describe("workspace stores", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  it("filters notes by selected notebook and search text", () => {
    const notes = useNotesStore();
    notes.notes = [
      { id: 1, notebookId: 10, title: "AI 搜索质量评估", content: "语义搜索", tags: [], updatedAt: "今天", wordCount: 12, isStarred: false },
      { id: 2, notebookId: 20, title: "会议纪要", content: "行动项", tags: [], updatedAt: "昨天", wordCount: 8, isStarred: false },
    ];

    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);
    workspace.setListSearch("搜索");

    expect(notes.filteredNotes.map((note) => note.id)).toEqual([1]);
  });

  it("filters notes by tag across notebooks", () => {
    const notes = useNotesStore();
    notes.notes = [
      {
        id: 1,
        notebookId: 10,
        title: "Tagged",
        content: "",
        tags: [{ id: 2, name: "Action", color: "#2a9d70" }],
        updatedAt: "",
        wordCount: 0,
        isStarred: false,
      },
      {
        id: 2,
        notebookId: 20,
        title: "Other notebook",
        content: "",
        tags: [{ id: 2, name: "Action", color: "#2a9d70" }],
        updatedAt: "",
        wordCount: 0,
        isStarred: false,
      },
      {
        id: 3,
        notebookId: 10,
        title: "Untagged",
        content: "",
        tags: [],
        updatedAt: "",
        wordCount: 0,
        isStarred: false,
      },
    ];

    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);
    workspace.selectTagFilter(2);

    expect(workspace.selectedNotebookId).toBe(0);
    expect(notes.filteredNotes.map((note) => note.id)).toEqual([1, 2]);
  });

  it("tracks autosave state transitions", async () => {
    vi.useFakeTimers();
    const notes = useNotesStore();
    notes.currentNote = { id: 1, notebookId: 10, title: "旧标题", content: "旧正文", tags: [], updatedAt: "", wordCount: 3, isStarred: false };
    notes.updateRemote = vi.fn().mockResolvedValue({ ...notes.currentNote, title: "新标题", content: "新正文", wordCount: 6 });

    notes.queueSave({ title: "新标题", content: "新正文" });
    expect(notes.saveState).toBe("pending");

    await vi.runAllTimersAsync();
    await Promise.resolve();
    expect(notes.saveState).toBe("saved");
    expect(notes.currentNote?.title).toBe("新标题");
    vi.useRealTimers();
  });

  it("updates the note list title immediately while autosave is pending", () => {
    vi.useFakeTimers();
    const notes = useNotesStore();
    notes.notes = [
      { id: 1, notebookId: 10, title: "旧标题", content: "旧正文", tags: [], updatedAt: "", wordCount: 3, isStarred: false },
    ];
    notes.currentNote = notes.notes[0];

    notes.queueSave({ title: "新标题" });

    expect(notes.notes[0].title).toBe("新标题");
    vi.clearAllTimers();
    vi.useRealTimers();
  });

  it("saves the queued note even if the current note changes before debounce runs", async () => {
    vi.useFakeTimers();
    const notes = useNotesStore();
    notes.notes = [
      { id: 1, notebookId: 10, title: "Original", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
      { id: 2, notebookId: 10, title: "Other", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
    ];
    notes.currentNote = notes.notes[0];
    notes.updateRemote = vi.fn(async (note) => note);

    notes.queueSave({ title: "Edited" });
    notes.select(2);

    await vi.runAllTimersAsync();
    await Promise.resolve();

    expect(notes.updateRemote).toHaveBeenCalledWith(expect.objectContaining({ id: 1, title: "Edited" }));
    expect(notes.currentNote?.id).toBe(2);
    vi.useRealTimers();
  });

  it("moves the current note to trash and selects the next visible note", async () => {
    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);
    workspace.selectNote(1);

    const notes = useNotesStore();
    notes.notes = [
      { id: 1, notebookId: 10, title: "删除目标", content: "旧正文", tags: [], updatedAt: "今天", wordCount: 3, isStarred: false },
      { id: 2, notebookId: 10, title: "下一篇", content: "继续编辑", tags: [], updatedAt: "今天", wordCount: 4, isStarred: false },
      { id: 3, notebookId: 20, title: "其他笔记本", content: "不应选中", tags: [], updatedAt: "今天", wordCount: 5, isStarred: false },
    ];
    notes.currentNote = notes.notes[0];
    notes.deleteRemoteNote = vi.fn().mockResolvedValue(undefined);

    await notes.deleteNote(1);

    expect(notes.notes.map((note) => note.id)).toEqual([2, 3]);
    expect(notes.trashedNotes.map((note) => note.id)).toEqual([1]);
    expect(notes.currentNote?.id).toBe(2);
    expect(workspace.selectedNoteId).toBe(2);
    expect(notes.deleteRemoteNote).toHaveBeenCalledWith(1);
  });

  it("restores and empties trashed notes", async () => {
    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);

    const notes = useNotesStore();
    notes.notes = [];
    notes.trashedNotes = [
      { id: 1, notebookId: 10, title: "Trashed", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false, status: "trashed" },
    ];
    notes.restoreTrashRemoteNote = vi.fn().mockResolvedValue(undefined);
    notes.emptyTrashRemote = vi.fn().mockResolvedValue(undefined);

    await notes.restoreTrashedNote(1);

    expect(notes.trashedNotes).toEqual([]);
    expect(notes.filteredNotes.map((note) => note.id)).toEqual([1]);
    expect(notes.restoreTrashRemoteNote).toHaveBeenCalledWith(1);

    notes.trashedNotes = [
      { id: 2, notebookId: 10, title: "Remove", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false, status: "trashed" },
    ];
    await notes.emptyTrash();

    expect(notes.trashedNotes).toEqual([]);
    expect(notes.emptyTrashRemote).toHaveBeenCalled();
  });

  it("archives the current note and keeps it out of the visible list", async () => {
    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);
    workspace.selectNote(1);

    const notes = useNotesStore();
    notes.notes = [
      { id: 1, notebookId: 10, title: "Archive target", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
      { id: 2, notebookId: 10, title: "Next", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
    ];
    notes.currentNote = notes.notes[0];
    notes.archiveRemoteNote = vi.fn().mockResolvedValue(undefined);

    await notes.archiveNote(1);

    expect(notes.notes.find((note) => note.id === 1)?.isArchived).toBe(true);
    expect(notes.filteredNotes.map((note) => note.id)).toEqual([2]);
    expect(notes.currentNote?.id).toBe(2);
    expect(notes.archiveRemoteNote).toHaveBeenCalledWith(1);
  });

  it("restores archived notes into the current visible notebook", async () => {
    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);

    const notes = useNotesStore();
    notes.notes = [];
    notes.archivedNotes = [
      { id: 1, notebookId: 10, title: "Archived", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false, isArchived: true },
    ];
    notes.restoreRemoteNote = vi.fn().mockResolvedValue(undefined);

    await notes.restoreNote(1);

    expect(notes.archivedNotes).toEqual([]);
    expect(notes.filteredNotes.map((note) => note.id)).toEqual([1]);
    expect(notes.restoreRemoteNote).toHaveBeenCalledWith(1);
  });

  it("toggles tags on the current note", async () => {
    const notes = useNotesStore();
    notes.notes = [
      {
        id: 1,
        notebookId: 10,
        title: "标签测试",
        content: "正文",
        tags: [{ id: 2, name: "会议", color: "#4b7bd8" }],
        updatedAt: "今天",
        wordCount: 2,
        isStarred: false,
      },
    ];
    notes.currentNote = notes.notes[0];
    notes.toggleTagRemote = vi.fn().mockResolvedValue(undefined);

    await notes.toggleTag({ id: 3, name: "竞品", color: "#e76f51" });
    expect(notes.currentNote?.tags.map((tag) => tag.id)).toEqual([2, 3]);

    await notes.toggleTag({ id: 2, name: "会议", color: "#4b7bd8" });
    expect(notes.currentNote?.tags.map((tag) => tag.id)).toEqual([3]);
    expect(notes.toggleTagRemote).toHaveBeenNthCalledWith(1, 1, 3, true);
    expect(notes.toggleTagRemote).toHaveBeenNthCalledWith(2, 1, 2, false);
  });

  it("renders insight context data shape", () => {
    const insights = useInsightsStore();
    insights.context = {
      summary: "核心机会：把搜索、整理、行动放到同一工作流。",
      tasks: [{ id: 1, title: "整理剪藏入口流程图", isDone: false, confidence: 0.9 }],
      relatedNotes: [{ note: { id: 2, title: "语义搜索结果质量评估" }, relation: { score: 0.89, reason: "关键词重叠" } }],
      status: "ready",
    };

    expect(insights.taskCount).toBe(1);
    expect(insights.topRelatedTitle).toBe("语义搜索结果质量评估");
  });

  it("routes primary shortcuts to note creation and list search", () => {
    const workspace = useWorkspaceStore();
    const createNote = vi.fn();
    const focusListSearch = vi.fn();

    workspace.bindShortcutHandlers({ createNote, focusListSearch });
    workspace.handleShortcut({ key: "n", ctrlKey: true, metaKey: false, preventDefault: vi.fn() });
    workspace.handleShortcut({ key: "k", ctrlKey: false, metaKey: true, preventDefault: vi.fn() });

    expect(createNote).toHaveBeenCalledTimes(1);
    expect(focusListSearch).toHaveBeenCalledTimes(1);
  });
});
