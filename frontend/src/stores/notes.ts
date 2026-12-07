import { defineStore } from "pinia";
import { createClient, type ImportEvernoteInput } from "@/api/client";
import { currentNoteTimestamp } from "@/utils/time";
import { useWorkspaceStore } from "./workspace";
import type { Note, Tag } from "./types";

type SaveState = "idle" | "pending" | "saved" | "error";
type ExternalRefreshOptions = {
  refreshArchived?: boolean;
  refreshTrashed?: boolean;
};

const fallbackNotes: Note[] = [
  {
    id: 1,
    notebookId: 1,
    title: "AI 笔记应用竞品分析",
    content: "印象笔记、Notion、Craft 的信息架构差异和机会点。",
    tags: [{ id: 1, name: "竞品", color: "#2a9d70" }],
    updatedAt: "2026-06-08T13:20:12+08:00",
    wordCount: 1842,
    isStarred: true,
  },
  {
    id: 2,
    notebookId: 1,
    title: "周会：知识库迁移计划",
    content: "导入策略、去重规则和团队权限需要重新梳理。",
    tags: [{ id: 2, name: "会议", color: "#4b7bd8" }],
    updatedAt: "2026-06-08T10:05:44+08:00",
    wordCount: 936,
    isStarred: false,
  },
  {
    id: 3,
    notebookId: 1,
    title: "Web Clipper 流程拆解",
    content: "浏览器剪藏、自动标签和摘要入口的位置。",
    tags: [{ id: 3, name: "剪藏", color: "#2a9d70" }],
    updatedAt: "2026-04-20T09:18:07+08:00",
    wordCount: 721,
    isStarred: false,
  },
];

export const useNotesStore = defineStore("notes", {
  state: () => ({
    notes: [...fallbackNotes] as Note[],
    archivedNotes: [] as Note[],
    trashedNotes: [] as Note[],
    notebookCounts: countNotesByNotebook(fallbackNotes) as Record<number, number>,
    currentNote: fallbackNotes[0] as Note | null,
    saveState: "idle" as SaveState,
    externalSyncVersion: 0,
    saveTimer: undefined as ReturnType<typeof setTimeout> | undefined,
    updateRemote: undefined as undefined | ((note: Note) => Promise<Note>),
    deleteRemoteNote: undefined as undefined | ((noteId: number) => Promise<void>),
    archiveRemoteNote: undefined as undefined | ((noteId: number) => Promise<void>),
    restoreRemoteNote: undefined as undefined | ((noteId: number) => Promise<void>),
    restoreTrashRemoteNote: undefined as undefined | ((noteId: number) => Promise<void>),
    emptyTrashRemote: undefined as undefined | (() => Promise<void>),
    toggleTagRemote: undefined as undefined | ((noteId: number, tagId: number, enabled: boolean) => Promise<void>),
    reorderRemoteNotes: undefined as undefined | ((noteIds: number[]) => Promise<void>),
    loading: false,
    error: "",
  }),
  getters: {
    filteredNotes(state): Note[] {
      const workspace = useWorkspaceStore();
      const query = workspace.listSearch.trim().toLowerCase();
      return state.notes.filter((note) => {
        const notebookMatch = workspace.selectedNotebookId === 0 || note.notebookId === workspace.selectedNotebookId;
        const tagMatch = workspace.selectedTagId === 0 || note.tags.some((tag) => tag.id === workspace.selectedTagId);
        const textMatch =
          query === "" ||
          note.title.toLowerCase().includes(query) ||
          note.content.toLowerCase().includes(query) ||
          note.tags.some((tag) => tag.name.toLowerCase().includes(query));
        return notebookMatch && tagMatch && textMatch && !note.isArchived && !isTrashed(note);
      });
    },
    notebookCount(state) {
      return (notebookId: number) => state.notebookCounts[notebookId] ?? 0;
    },
    activeNoteCount(state) {
      return Object.values(state.notebookCounts).reduce((total, count) => total + count, 0);
    },
  },
  actions: {
    select(id: number) {
      const note = this.notes.find((item) => item.id === id);
      if (note) {
        this.currentNote = note;
      }
    },
    async load(notebookId: number) {
      this.loading = true;
      this.error = "";
      try {
        const client = await createClient();
        const loaded = await client.listNotes(notebookId);
        this.notes = loaded;
        this.currentNote = loaded[0] ?? null;
        if (notebookId === 0) {
          this.notebookCounts = countNotesByNotebook(loaded);
        }
      } catch (error) {
        this.error = error instanceof Error ? error.message : "加载笔记失败";
      } finally {
        this.loading = false;
      }
    },
    async loadNotebookCounts() {
      try {
        const client = await createClient();
        const allNotes = await client.listNotes(0);
        this.notebookCounts = countNotesByNotebook(allNotes);
      } catch (error) {
        this.error = error instanceof Error ? error.message : "加载笔记数量失败";
      }
    },
    async loadArchived() {
      this.loading = true;
      this.error = "";
      try {
        const client = await createClient();
        this.archivedNotes = await client.listArchivedNotes();
      } catch (error) {
        this.error = error instanceof Error ? error.message : "加载归档失败";
      } finally {
        this.loading = false;
      }
    },
    async refreshAfterExternalChange(options: ExternalRefreshOptions = {}) {
      try {
        const workspace = useWorkspaceStore();
        const client = await createClient();
        const selectedNoteId = workspace.selectedNoteId || this.currentNote?.id || 0;
        const [loadedNotes, allNotes] = await Promise.all([
          client.listNotes(workspace.selectedNotebookId),
          client.listNotes(0),
        ]);

        this.replaceWithExternalNotes(loadedNotes, selectedNoteId);
        this.notebookCounts = countNotesByNotebook(allNotes);

        const refreshArchived = options.refreshArchived || workspace.activeModule === "archive";
        const refreshTrashed = options.refreshTrashed || workspace.activeModule === "trash";
        const refreshes: Array<Promise<unknown>> = [];
        if (refreshArchived) {
          refreshes.push(client.listArchivedNotes().then((notes) => {
            this.archivedNotes = notes;
          }));
        }
        if (refreshTrashed) {
          refreshes.push(client.listTrashedNotes().then((notes) => {
            this.trashedNotes = notes;
          }));
        }
        await Promise.all(refreshes);
      } catch (error) {
        this.error = error instanceof Error ? error.message : "同步 AI 写入失败";
      }
    },
    replaceWithExternalNotes(loadedNotes: Note[], selectedNoteId: number) {
      const workspace = useWorkspaceStore();
      const localCurrent = this.currentNote;
      const remoteSelected = loadedNotes.find((note) => note.id === selectedNoteId);
      const keepPendingCurrent =
        this.saveState === "pending" &&
        Boolean(localCurrent) &&
        Boolean(remoteSelected) &&
        localCurrent?.id === selectedNoteId;

      this.notes = keepPendingCurrent && localCurrent
        ? loadedNotes.map((note) => (note.id === localCurrent.id ? localCurrent : note))
        : loadedNotes;

      if (remoteSelected) {
        this.currentNote = keepPendingCurrent && localCurrent ? localCurrent : remoteSelected;
        if (!keepPendingCurrent) {
          this.externalSyncVersion += 1;
        }
        workspace.selectNote(selectedNoteId);
        return;
      }

      this.currentNote = this.notes[0] ?? null;
      workspace.selectNote(this.currentNote?.id ?? 0);
    },
    async loadTrashed() {
      this.loading = true;
      this.error = "";
      try {
        const client = await createClient();
        this.trashedNotes = await client.listTrashedNotes();
      } catch (error) {
        this.error = error instanceof Error ? error.message : "加载回收站失败";
      } finally {
        this.loading = false;
      }
    },
    queueSave(patch: Partial<Pick<Note, "title" | "content">>) {
      if (!this.currentNote) {
        return;
      }
      const nextNote = { ...this.currentNote, ...patch };
      this.currentNote = nextNote;
      this.notes = this.notes.map((note) => (note.id === nextNote.id ? nextNote : note));
      this.saveState = "pending";
      if (this.saveTimer) {
        clearTimeout(this.saveTimer);
      }
      const noteToSave = nextNote;
      this.saveTimer = setTimeout(async () => {
        try {
          const saved = this.updateRemote
            ? await this.updateRemote(noteToSave)
            : await (await createClient()).updateNote(noteToSave);
          if (this.currentNote?.id === saved.id) {
            this.currentNote = saved;
          }
          this.notes = this.notes.map((note) => (note.id === saved.id ? saved : note));
          this.saveState = "saved";
        } catch {
          this.saveState = "error";
        }
      }, 700);
    },
    createLocal(notebookId: number) {
      const nextId = Math.max(0, ...this.notes.map((note) => note.id)) + 1;
      const note: Note = {
        id: nextId,
        notebookId,
        title: "未命名笔记",
        content: "",
        tags: [],
        updatedAt: currentNoteTimestamp(),
        wordCount: 0,
        isStarred: false,
      };
      this.notes.unshift(note);
      this.currentNote = note;
      return note;
    },
    async createRemote(notebookId: number) {
      const client = await createClient();
      const note = await client.createNote(notebookId);
      this.notes = [note, ...this.notes.filter((item) => item.id !== note.id)];
      this.incrementNotebookCount(notebookId, 1);
      this.currentNote = note;
      return note;
    },
    async importEvernote(input: ImportEvernoteInput) {
      this.loading = true;
      this.error = "";
      try {
        const client = await createClient();
        const result = await client.importEvernote(input);
        this.notes = await client.listNotes(result.notebookId);
        this.notebookCounts = countNotesByNotebook(await client.listNotes(0));
        this.currentNote = result.notes[0] ?? this.notes[0] ?? null;
        this.saveState = "saved";
        return result;
      } catch (error) {
        this.error = error instanceof Error ? error.message : "瀵煎叆鍗拌薄绗旇澶辫触";
        this.saveState = "error";
        throw error;
      } finally {
        this.loading = false;
      }
    },
    previewNoteOrder(sourceNoteId: number, targetNoteId: number) {
      const visibleNotes = [...this.filteredNotes];
      const sourceIndex = visibleNotes.findIndex((note) => note.id === sourceNoteId);
      const targetIndex = visibleNotes.findIndex((note) => note.id === targetNoteId);
      if (sourceIndex < 0 || targetIndex < 0 || sourceIndex === targetIndex) {
        return false;
      }

      const [sourceNote] = visibleNotes.splice(sourceIndex, 1);
      visibleNotes.splice(targetIndex, 0, sourceNote);
      this.applyVisibleNoteOrder(visibleNotes);
      return true;
    },
    async persistNoteOrder() {
      const orderedVisibleNotes = this.filteredNotes.map((note, index) => ({
        ...note,
        sortOrder: index + 1,
      }));
      if (orderedVisibleNotes.length === 0) {
        return;
      }
      this.applyVisibleNoteOrder(orderedVisibleNotes);
      const noteIds = orderedVisibleNotes.map((note) => note.id);
      this.saveState = "pending";
      try {
        if (this.reorderRemoteNotes) {
          await this.reorderRemoteNotes(noteIds);
        } else {
          await (await createClient()).reorderNotes(noteIds);
        }
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "鏇存柊绗旇鎺掑簭澶辫触";
        this.saveState = "error";
        throw error;
      }
    },
    applyVisibleNoteOrder(orderedVisibleNotes: Note[]) {
      const orderedVisible = orderedVisibleNotes.map((note, index) => ({
        ...note,
        sortOrder: index + 1,
      }));
      const visibleById = new Map(orderedVisible.map((note) => [note.id, note]));
      const visibleIds = new Set(visibleById.keys());
      this.notes = [...orderedVisible, ...this.notes.filter((note) => !visibleIds.has(note.id))];
      if (this.currentNote && visibleById.has(this.currentNote.id)) {
        this.currentNote = visibleById.get(this.currentNote.id) ?? this.currentNote;
      }
    },
    async deleteNote(id: number) {
      const workspace = useWorkspaceStore();
      const visibleNotes = this.filteredNotes;
      const visibleIndex = visibleNotes.findIndex((note) => note.id === id);
      const nextVisibleNote = visibleNotes.filter((note) => note.id !== id)[Math.max(visibleIndex, 0)] ??
        visibleNotes.filter((note) => note.id !== id)[Math.max(visibleIndex - 1, 0)] ??
        null;

      try {
        if (this.saveTimer) {
          clearTimeout(this.saveTimer);
          this.saveTimer = undefined;
        }
        if (this.deleteRemoteNote) {
          await this.deleteRemoteNote(id);
        } else {
          await (await createClient()).deleteNote(id);
        }
        const deletedNote = visibleNotes.find((note) => note.id === id);
        if (deletedNote) {
          const trashedNote = {
            ...deletedNote,
            isArchived: false,
            status: "trashed",
            deletedAt: currentNoteTimestamp(),
          };
          this.trashedNotes = [trashedNote, ...this.trashedNotes.filter((note) => note.id !== id)];
          this.incrementNotebookCount(deletedNote.notebookId, -1);
        }
        this.notes = this.notes.filter((note) => note.id !== id);
        if (this.currentNote?.id === id) {
          this.currentNote = nextVisibleNote;
          workspace.selectNote(nextVisibleNote?.id ?? 0);
        }
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "删除笔记失败";
        this.saveState = "error";
      }
    },
    async archiveNote(id: number) {
      const workspace = useWorkspaceStore();
      const visibleNotes = this.filteredNotes;
      const visibleIndex = visibleNotes.findIndex((note) => note.id === id);
      const remainingVisibleNotes = visibleNotes.filter((note) => note.id !== id);
      const nextVisibleNote =
        remainingVisibleNotes[Math.max(visibleIndex, 0)] ?? remainingVisibleNotes[Math.max(visibleIndex - 1, 0)] ?? null;

      try {
        if (this.saveTimer) {
          clearTimeout(this.saveTimer);
          this.saveTimer = undefined;
        }
        if (this.archiveRemoteNote) {
          await this.archiveRemoteNote(id);
        } else {
          await (await createClient()).archiveNote(id);
        }
        const archivedNote = this.notes.find((note) => note.id === id);
        this.notes = this.notes.map((note) => (note.id === id ? { ...note, isArchived: true } : note));
        if (archivedNote) {
          this.archivedNotes = [{ ...archivedNote, isArchived: true }, ...this.archivedNotes.filter((note) => note.id !== id)];
          this.incrementNotebookCount(archivedNote.notebookId, -1);
        }
        if (this.currentNote?.id === id) {
          this.currentNote = nextVisibleNote;
          workspace.selectNote(nextVisibleNote?.id ?? 0);
        }
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "归档笔记失败";
        this.saveState = "error";
      }
    },
    async restoreNote(id: number) {
      const workspace = useWorkspaceStore();
      const archivedNote = this.archivedNotes.find((note) => note.id === id);
      try {
        if (this.restoreRemoteNote) {
          await this.restoreRemoteNote(id);
        } else {
          await (await createClient()).restoreNote(id);
        }
        this.archivedNotes = this.archivedNotes.filter((note) => note.id !== id);
        if (archivedNote) {
          const restoredNote = { ...archivedNote, isArchived: false };
          const shouldShowInCurrentNotes =
            workspace.selectedNotebookId === 0 || workspace.selectedNotebookId === restoredNote.notebookId;
          if (shouldShowInCurrentNotes) {
            this.notes = [restoredNote, ...this.notes.filter((note) => note.id !== id)];
          }
          this.incrementNotebookCount(restoredNote.notebookId, 1);
        }
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "恢复笔记失败";
        this.saveState = "error";
      }
    },
    async restoreTrashedNote(id: number) {
      const workspace = useWorkspaceStore();
      const trashedNote = this.trashedNotes.find((note) => note.id === id);
      try {
        if (this.restoreTrashRemoteNote) {
          await this.restoreTrashRemoteNote(id);
        } else {
          await (await createClient()).restoreTrashedNote(id);
        }
        this.trashedNotes = this.trashedNotes.filter((note) => note.id !== id);
        if (trashedNote) {
          const restoredNote = { ...trashedNote, isArchived: false, status: "active", deletedAt: undefined };
          const shouldShowInCurrentNotes =
            workspace.selectedNotebookId === 0 || workspace.selectedNotebookId === restoredNote.notebookId;
          if (shouldShowInCurrentNotes) {
            this.notes = [restoredNote, ...this.notes.filter((note) => note.id !== id)];
          }
          this.incrementNotebookCount(restoredNote.notebookId, 1);
        }
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "恢复回收站笔记失败";
        this.saveState = "error";
      }
    },
    async emptyTrash() {
      try {
        if (this.emptyTrashRemote) {
          await this.emptyTrashRemote();
        } else {
          await (await createClient()).emptyTrash();
        }
        this.trashedNotes = [];
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "清空回收站失败";
        this.saveState = "error";
      }
    },
    async updateContentNow(noteId: number, content: string) {
      const target = this.notes.find((note) => note.id === noteId);
      if (!target) {
        return;
      }
      const nextNote = { ...target, content };
      this.notes = this.notes.map((note) => (note.id === noteId ? nextNote : note));
      if (this.currentNote?.id === noteId) {
        this.currentNote = nextNote;
      }
      this.saveState = "pending";
      try {
        const saved = this.updateRemote ? await this.updateRemote(nextNote) : await (await createClient()).updateNote(nextNote);
        this.notes = this.notes.map((note) => (note.id === saved.id ? saved : note));
        if (this.currentNote?.id === saved.id) {
          this.currentNote = saved;
        }
        this.saveState = "saved";
      } catch (error) {
        this.error = error instanceof Error ? error.message : "更新清单失败";
        this.saveState = "error";
      }
    },
    async toggleTag(tag: Tag) {
      if (!this.currentNote) {
        return;
      }
      const noteId = this.currentNote.id;
      const enabled = !this.currentNote.tags.some((item) => item.id === tag.id);
      const nextTags = enabled
        ? [...this.currentNote.tags, tag]
        : this.currentNote.tags.filter((item) => item.id !== tag.id);

      this.currentNote = { ...this.currentNote, tags: nextTags };
      this.notes = this.notes.map((note) => (note.id === noteId ? { ...note, tags: nextTags } : note));

      try {
        if (this.toggleTagRemote) {
          await this.toggleTagRemote(noteId, tag.id, enabled);
        } else {
          await (await createClient()).toggleTag(noteId, tag.id, enabled);
        }
      } catch (error) {
        this.error = error instanceof Error ? error.message : "更新标签失败";
        this.currentNote = {
          ...this.currentNote,
          tags: enabled ? nextTags.filter((item) => item.id !== tag.id) : [...nextTags, tag],
        };
        this.notes = this.notes.map((note) =>
          note.id === noteId
            ? {
                ...note,
                tags: this.currentNote?.tags ?? note.tags,
              }
            : note,
        );
      }
    },
    removeTagReferences(tagId: number) {
      this.notes = this.notes.map((note) => ({
        ...note,
        tags: note.tags.filter((tag) => tag.id !== tagId),
      }));
      if (this.currentNote) {
        this.currentNote = {
          ...this.currentNote,
          tags: this.currentNote.tags.filter((tag) => tag.id !== tagId),
        };
      }
    },
    replaceTagReferences(tag: Tag) {
      this.notes = this.notes.map((note) => ({
        ...note,
        tags: note.tags.map((item) => (item.id === tag.id ? tag : item)),
      }));
      if (this.currentNote) {
        this.currentNote = {
          ...this.currentNote,
          tags: this.currentNote.tags.map((item) => (item.id === tag.id ? tag : item)),
        };
      }
    },
    incrementNotebookCount(notebookId: number, delta: number) {
      this.notebookCounts = {
        ...this.notebookCounts,
        [notebookId]: Math.max(0, (this.notebookCounts[notebookId] ?? 0) + delta),
      };
    },
  },
});

function countNotesByNotebook(notes: Note[]) {
  return notes.reduce<Record<number, number>>((counts, note) => {
    if (!note.isArchived && !isTrashed(note)) {
      counts[note.notebookId] = (counts[note.notebookId] ?? 0) + 1;
    }
    return counts;
  }, {});
}

function isTrashed(note: Note) {
  return note.status === "trashed" || Boolean(note.deletedAt);
}
