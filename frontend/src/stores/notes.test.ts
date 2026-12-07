import { createClient } from "@/api/client";
import { setActivePinia, createPinia } from "pinia";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useNotesStore } from "./notes";
import { useWorkspaceStore } from "./workspace";

vi.mock("@/api/client", () => ({
  createClient: vi.fn(),
}));

describe("notes store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.mocked(createClient).mockReset();
  });

  it("clears the current note when the selected notebook has no notes", async () => {
    vi.mocked(createClient).mockResolvedValue({
      listNotes: vi.fn().mockResolvedValue([]),
    } as never);

    const notes = useNotesStore();
    notes.notes = [{ id: 1, notebookId: 1, title: "Existing", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false }];
    notes.currentNote = notes.notes[0];

    await notes.load(99);

    expect(notes.notes).toEqual([]);
    expect(notes.currentNote).toBeNull();
  });

  it("loads notebook counts independently from the current note list", async () => {
    vi.mocked(createClient).mockResolvedValue({
      listNotes: vi.fn().mockResolvedValue([
        { id: 1, notebookId: 10, title: "A", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
        { id: 2, notebookId: 10, title: "B", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
        { id: 3, notebookId: 20, title: "C", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false },
      ]),
    } as never);

    const notes = useNotesStore();
    notes.notes = [{ id: 1, notebookId: 10, title: "A", content: "", tags: [], updatedAt: "", wordCount: 0, isStarred: false }];

    await notes.loadNotebookCounts();

    expect(notes.notebookCount(10)).toBe(2);
    expect(notes.notebookCount(20)).toBe(1);
    expect(notes.notes).toHaveLength(1);
  });

  it("imports Evernote notes and selects the first imported note", async () => {
    const importedNotes = [
      { id: 7, notebookId: 10, title: "Imported A", content: "A", tags: [], updatedAt: "", wordCount: 1, isStarred: false },
      { id: 8, notebookId: 10, title: "Imported B", content: "B", tags: [], updatedAt: "", wordCount: 1, isStarred: false },
    ];
    const importEvernote = vi.fn().mockResolvedValue({
      notebookId: 10,
      importedCount: 2,
      skippedCount: 0,
      notes: importedNotes,
    });
    vi.mocked(createClient).mockResolvedValue({
      importEvernote,
      listNotes: vi.fn().mockResolvedValue(importedNotes),
    } as never);

    const notes = useNotesStore();
    notes.notes = [];
    notes.currentNote = null;

    const result = await notes.importEvernote({ notebookId: 10, fileName: "sample.enex", content: "<en-export />" });

    expect(importEvernote).toHaveBeenCalledWith({ notebookId: 10, fileName: "sample.enex", content: "<en-export />" });
    expect(result.importedCount).toBe(2);
    expect((notes.currentNote as { id: number } | null)?.id).toBe(7);
    expect(notes.notes.map((note) => note.id)).toEqual([7, 8]);
    expect(notes.notebookCount(10)).toBe(2);
  });

  it("previews and persists the visible note order", async () => {
    const reorderNotes = vi.fn().mockResolvedValue(undefined);
    vi.mocked(createClient).mockResolvedValue({
      reorderNotes,
    } as never);

    const notes = useNotesStore();
    notes.notes = [
      noteFixture(1, "First"),
      noteFixture(2, "Second"),
      noteFixture(3, "Third"),
    ];
    notes.currentNote = notes.notes[1];

    expect(notes.previewNoteOrder(3, 1)).toBe(true);
    expect(notes.filteredNotes.map((note) => note.id)).toEqual([3, 1, 2]);
    expect(notes.notes.map((note) => note.sortOrder)).toEqual([1, 2, 3]);

    await notes.persistNoteOrder();

    expect(reorderNotes).toHaveBeenCalledWith([3, 1, 2]);
    expect(notes.currentNote?.sortOrder).toBe(3);
    expect(notes.saveState).toBe("saved");
  });

  it("refreshes the current note from remote external changes", async () => {
    vi.mocked(createClient).mockResolvedValue({
      listNotes: vi.fn(async (notebookId: number) =>
        notebookId === 10
          ? [{ ...noteFixture(1, "AI 更新标题"), notebookId: 10, content: "AI 更新正文", wordCount: 6 }]
          : [{ ...noteFixture(1, "AI 更新标题"), notebookId: 10, content: "AI 更新正文", wordCount: 6 }],
      ),
    } as never);

    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);
    workspace.selectNote(1);

    const notes = useNotesStore();
    notes.notes = [{ ...noteFixture(1, "旧标题"), notebookId: 10, content: "旧正文" }];
    notes.currentNote = notes.notes[0];

    await notes.refreshAfterExternalChange();

    expect(notes.currentNote).toMatchObject({ id: 1, title: "AI 更新标题", content: "AI 更新正文" });
    expect(notes.notes[0]).toMatchObject({ id: 1, title: "AI 更新标题", content: "AI 更新正文" });
    expect(notes.externalSyncVersion).toBe(1);
    expect(notes.notebookCount(10)).toBe(1);
  });

  it("keeps the pending current edit while refreshing external changes", async () => {
    vi.mocked(createClient).mockResolvedValue({
      listNotes: vi.fn(async (notebookId: number) =>
        notebookId === 10
          ? [{ ...noteFixture(1, "AI 更新标题"), notebookId: 10, content: "AI 更新正文", wordCount: 6 }]
          : [{ ...noteFixture(1, "AI 更新标题"), notebookId: 10, content: "AI 更新正文", wordCount: 6 }],
      ),
    } as never);

    const workspace = useWorkspaceStore();
    workspace.selectNotebook(10);
    workspace.selectNote(1);

    const notes = useNotesStore();
    notes.notes = [{ ...noteFixture(1, "本地草稿"), notebookId: 10, content: "用户正在输入" }];
    notes.currentNote = notes.notes[0];
    notes.saveState = "pending";

    await notes.refreshAfterExternalChange();

    expect(notes.currentNote).toMatchObject({ id: 1, title: "本地草稿", content: "用户正在输入" });
    expect(notes.notes[0]).toMatchObject({ id: 1, title: "本地草稿", content: "用户正在输入" });
    expect(notes.externalSyncVersion).toBe(0);
    expect(notes.notebookCount(10)).toBe(1);
  });
});

function noteFixture(id: number, title: string) {
  return {
    id,
    notebookId: 1,
    title,
    content: "",
    tags: [],
    updatedAt: "",
    wordCount: 0,
    isStarred: false,
  };
}
