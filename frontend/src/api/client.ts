import type { Checklist, ChecklistTask, InsightContext, Note, Notebook, Tag } from "@/stores/types";
import { currentNoteTimestamp } from "@/utils/time";

export interface CreateNotebookInput {
  name: string;
  color: string;
  sortOrder: number;
}

export interface UpdateNotebookInput extends CreateNotebookInput {
  id: number;
}

export interface TagInput {
  name: string;
  color: string;
}

export interface UpdateTagInput extends TagInput {
  id: number;
}

export interface CreateChecklistInput {
  name: string;
  sortOrder: number;
}

export interface UpdateChecklistInput extends CreateChecklistInput {
  id: number;
}

export interface CreateChecklistTaskInput {
  checklistId: number;
  title: string;
  sortOrder: number;
}

export interface UpdateChecklistTaskInput extends CreateChecklistTaskInput {
  id: number;
  isDone: boolean;
}

export interface ImportEvernoteInput {
  notebookId: number;
  fileName: string;
  content: string;
}

export interface EvernoteImportResult {
  notebookId: number;
  importedCount: number;
  skippedCount: number;
  notes: Note[];
}

export type MCPAccessMode = "disabled" | "read_only" | "read_write";

export interface MCPSettings {
  accessMode: MCPAccessMode;
  createdAt?: string;
  updatedAt: string;
}

export interface MCPAuditEvent {
  id: number;
  clientLabel: string;
  toolName: string;
  targetNoteId?: number;
  summary: string;
  resultStatus: "success" | "rejected";
  rejectionReason: string;
  createdAt: string;
}

export interface MCPSetupInstructions {
  serverName: string;
  serverCommand: string;
  serverArgs: string[];
  codexCommand: string;
  configSnippet: string;
}

export interface AppClient {
  listNotebooks(): Promise<Notebook[]>;
  createNotebook(input: CreateNotebookInput): Promise<Notebook>;
  updateNotebook(input: UpdateNotebookInput): Promise<Notebook>;
  deleteNotebook(notebookId: number): Promise<void>;
  listChecklists(): Promise<Checklist[]>;
  createChecklist(input: CreateChecklistInput): Promise<Checklist>;
  updateChecklist(input: UpdateChecklistInput): Promise<Checklist>;
  deleteChecklist(checklistId: number): Promise<void>;
  listChecklistTasks(checklistId: number): Promise<ChecklistTask[]>;
  createChecklistTask(input: CreateChecklistTaskInput): Promise<ChecklistTask>;
  updateChecklistTask(input: UpdateChecklistTaskInput): Promise<ChecklistTask>;
  deleteChecklistTask(taskId: number): Promise<void>;
  listTags(): Promise<Tag[]>;
  createTag(input: TagInput): Promise<Tag>;
  updateTag(input: UpdateTagInput): Promise<Tag>;
  deleteTag(tagId: number): Promise<void>;
  listNotes(notebookId: number): Promise<Note[]>;
  listArchivedNotes(): Promise<Note[]>;
  listTrashedNotes(): Promise<Note[]>;
  createNote(notebookId: number): Promise<Note>;
  updateNote(note: Note): Promise<Note>;
  reorderNotes(noteIds: number[]): Promise<void>;
  archiveNote(noteId: number): Promise<void>;
  restoreNote(noteId: number): Promise<void>;
  restoreTrashedNote(noteId: number): Promise<void>;
  deleteNote(noteId: number): Promise<void>;
  emptyTrash(): Promise<void>;
  importEvernote(input: ImportEvernoteInput): Promise<EvernoteImportResult>;
  toggleTag(noteId: number, tagId: number, enabled: boolean): Promise<void>;
  insightContext(noteId: number): Promise<InsightContext>;
  mcpSettings(): Promise<MCPSettings>;
  updateMCPAccessMode(accessMode: MCPAccessMode): Promise<MCPSettings>;
  mcpSetupInstructions(): Promise<MCPSetupInstructions>;
  recentMCPAuditEvents(limit: number): Promise<MCPAuditEvent[]>;
}

const fallbackNotebooks: Notebook[] = [
  { id: 1, name: "产品研究", color: "#2a9d70", sortOrder: 1 },
  { id: 2, name: "会议纪要", color: "#4b7bd8", sortOrder: 2 },
  { id: 3, name: "读书摘录", color: "#e6a53b", sortOrder: 3 },
  { id: 4, name: "灵感库", color: "#e76f51", sortOrder: 4 },
];

const fallbackTags: Tag[] = [
  { id: 1, name: "AI写作", color: "#4b7bd8" },
  { id: 2, name: "会议", color: "#a36c12" },
  { id: 3, name: "竞品", color: "#e76f51" },
  { id: 4, name: "私域", color: "#1e7c59" },
];

const fallbackChecklists: Checklist[] = [
  { id: 1, name: "今日清单", sortOrder: 1, taskCount: 2 },
];

const fallbackChecklistTasks: ChecklistTask[] = [
  { id: 1, checklistId: 1, title: "整理今日任务", isDone: false, sortOrder: 1 },
  { id: 2, checklistId: 1, title: "确认笔记同步", isDone: true, sortOrder: 2 },
];

const fallbackNotes: Note[] = [
  {
    id: 1,
    notebookId: 1,
    title: "AI 笔记应用竞品分析",
    content: "印象笔记、Notion、Craft 的信息架构差异和机会点。",
    tags: [{ id: 3, name: "竞品", color: "#e76f51" }],
    updatedAt: "2026-06-08T13:20:12+08:00",
    wordCount: 1842,
    isStarred: true,
  },
  {
    id: 2,
    notebookId: 1,
    title: "周会：知识库迁移计划",
    content: "导入策略、去重规则和团队权限需要重新梳理。",
    tags: [{ id: 2, name: "会议", color: "#a36c12" }],
    updatedAt: "2026-06-08T10:05:44+08:00",
    wordCount: 936,
    isStarred: false,
  },
  {
    id: 3,
    notebookId: 1,
    title: "Web Clipper 流程拆解",
    content: "浏览器剪藏、自动标签和摘要入口的位置。",
    tags: [{ id: 1, name: "AI写作", color: "#4b7bd8" }],
    updatedAt: "2026-04-20T09:18:07+08:00",
    wordCount: 721,
    isStarred: false,
  },
];

const fallbackContext: InsightContext = {
  summary: "核心机会：传统笔记强调收藏，下一代桌面笔记应把「搜索、整理、行动」放到同一条工作流中。",
  tasks: [
    { id: 1, title: "补充 Notion 离线能力对比", isDone: false, confidence: 0.82 },
    { id: 2, title: "整理剪藏入口流程图", isDone: false, confidence: 0.74 },
    { id: 3, title: "评估语义搜索付费点", isDone: false, confidence: 0.68 },
  ],
  relatedNotes: [
    { note: { id: 4, title: "语义搜索结果质量评估" }, relation: { score: 0.89, reason: "关键词重合" } },
    { note: { id: 5, title: "Web Clipper 流程拆解" }, relation: { score: 0.76, reason: "同一笔记本" } },
    { note: { id: 6, title: "订阅转化页文案摘录" }, relation: { score: 0.64, reason: "标签相同" } },
  ],
  status: "ready",
};

type WailsRuntimeWindow = Window & {
  go?: {
    services?: unknown;
  };
};

function hasWailsRuntime() {
  return typeof window !== "undefined" && Boolean((window as WailsRuntimeWindow).go?.services);
}

export async function createClient(): Promise<AppClient> {
  if (!hasWailsRuntime()) {
    return fallbackClient();
  }

  try {
    const [notebooks, checklists, tags, notes, insights, mcp] = await Promise.all([
      import("../../wailsjs/go/services/NotebookService"),
      import("../../wailsjs/go/services/ChecklistService"),
      import("../../wailsjs/go/services/TagService"),
      import("../../wailsjs/go/services/NoteService"),
      import("../../wailsjs/go/services/InsightService"),
      import("../../wailsjs/go/services/MCPService"),
    ]);

    return {
      listNotebooks: async () => notebooks.List() as Promise<Notebook[]>,
      createNotebook: async (input: CreateNotebookInput) => notebooks.Create(input) as Promise<Notebook>,
      updateNotebook: async (input: UpdateNotebookInput) =>
        (notebooks as unknown as { Update(input: UpdateNotebookInput): Promise<Notebook> }).Update(input),
      deleteNotebook: async (notebookId: number) =>
        (notebooks as unknown as { Delete(id: number): Promise<void> }).Delete(notebookId),
      listChecklists: async () => checklists.List() as Promise<Checklist[]>,
      createChecklist: async (input: CreateChecklistInput) => checklists.Create(input) as Promise<Checklist>,
      updateChecklist: async (input: UpdateChecklistInput) =>
        (checklists as unknown as { Update(input: UpdateChecklistInput): Promise<Checklist> }).Update(input),
      deleteChecklist: async (checklistId: number) =>
        (checklists as unknown as { Delete(id: number): Promise<void> }).Delete(checklistId),
      listChecklistTasks: async (checklistId: number) =>
        (checklists as unknown as { ListTasks(id: number): Promise<ChecklistTask[]> }).ListTasks(checklistId),
      createChecklistTask: async (input: CreateChecklistTaskInput) =>
        (checklists as unknown as { CreateTask(input: CreateChecklistTaskInput): Promise<ChecklistTask> }).CreateTask(input),
      updateChecklistTask: async (input: UpdateChecklistTaskInput) =>
        (checklists as unknown as { UpdateTask(input: UpdateChecklistTaskInput): Promise<ChecklistTask> }).UpdateTask(input),
      deleteChecklistTask: async (taskId: number) =>
        (checklists as unknown as { DeleteTask(id: number): Promise<void> }).DeleteTask(taskId),
      listTags: async () => tags.List() as Promise<Tag[]>,
      createTag: async (input: TagInput) => tags.Create(input) as Promise<Tag>,
      updateTag: async (input: UpdateTagInput) =>
        (tags as unknown as { Update(input: UpdateTagInput): Promise<Tag> }).Update(input),
      deleteTag: async (tagId: number) => (tags as unknown as { Delete(id: number): Promise<void> }).Delete(tagId),
      listNotes: async (notebookId: number) => notes.List({ notebookId, includeArchived: false }) as Promise<Note[]>,
      listArchivedNotes: async () => {
        const archived = (await notes.List({ notebookId: 0, includeArchived: true })) as Note[];
        return archived.filter((note) => note.isArchived);
      },
      listTrashedNotes: async () =>
        (notes as unknown as { ListTrash(): Promise<Note[]> }).ListTrash(),
      createNote: async (notebookId: number) =>
        notes.Create({ notebookId, title: "未命名笔记", content: "" }) as Promise<Note>,
      updateNote: async (note: Note) =>
        notes.Update({
          id: note.id,
          notebookId: note.notebookId,
          title: note.title,
          content: note.content,
          status: "active",
        }) as Promise<Note>,
      reorderNotes: async (noteIds: number[]) =>
        (notes as unknown as { Reorder(input: { noteIds: number[] }): Promise<void> }).Reorder({ noteIds }),
      archiveNote: async (noteId: number) => (notes as unknown as { Archive(id: number): Promise<void> }).Archive(noteId),
      restoreNote: async (noteId: number) => (notes as unknown as { Restore(id: number): Promise<void> }).Restore(noteId),
      restoreTrashedNote: async (noteId: number) => (notes as unknown as { Restore(id: number): Promise<void> }).Restore(noteId),
      deleteNote: async (noteId: number) => notes.Delete(noteId) as Promise<void>,
      emptyTrash: async () => (notes as unknown as { EmptyTrash(): Promise<void> }).EmptyTrash(),
      importEvernote: async (input: ImportEvernoteInput) =>
        (notes as unknown as { ImportEvernote(input: ImportEvernoteInput): Promise<EvernoteImportResult> }).ImportEvernote(input),
      toggleTag: async (noteId: number, tagId: number, enabled: boolean) =>
        enabled ? (tags.Assign(noteId, tagId) as Promise<void>) : (tags.Remove(noteId, tagId) as Promise<void>),
      insightContext: async (noteId: number) => insights.Context(noteId) as Promise<InsightContext>,
      mcpSettings: async () =>
        (mcp as unknown as { Settings(): Promise<MCPSettings> }).Settings(),
      updateMCPAccessMode: async (accessMode: MCPAccessMode) =>
        (mcp as unknown as { UpdateAccessMode(input: { accessMode: MCPAccessMode }): Promise<MCPSettings> }).UpdateAccessMode({ accessMode }),
      mcpSetupInstructions: async () =>
        (mcp as unknown as { SetupInstructions(): Promise<MCPSetupInstructions> }).SetupInstructions(),
      recentMCPAuditEvents: async (limit: number) =>
        (mcp as unknown as { RecentAuditEvents(limit: number): Promise<MCPAuditEvent[]> }).RecentAuditEvents(limit),
    };
  } catch {
    return fallbackClient();
  }
}

export function fallbackClient(): AppClient {
  let notebooks = [...fallbackNotebooks];
  let checklists = [...fallbackChecklists];
  let checklistTasks = [...fallbackChecklistTasks];
  let tags = [...fallbackTags];
  let notes = [...fallbackNotes];
  let mcpSettingsState: MCPSettings = {
    accessMode: "read_only",
    createdAt: currentNoteTimestamp(),
    updatedAt: currentNoteTimestamp(),
  };
  let mcpAuditEvents: MCPAuditEvent[] = [
    {
      id: 1,
      clientLabel: "codex",
      toolName: "notes.update_note",
      targetNoteId: 1,
      summary: "已更新笔记",
      resultStatus: "success",
      rejectionReason: "",
      createdAt: currentNoteTimestamp(),
    },
  ];
  const refreshChecklistCounts = () => {
    checklists = checklists.map((checklist) => ({
      ...checklist,
      taskCount: checklistTasks.filter((task) => task.checklistId === checklist.id).length,
    }));
  };
  return {
    listNotebooks: async () => notebooks,
    createNotebook: async (input: CreateNotebookInput) => {
      const next: Notebook = {
        id: Math.max(0, ...notebooks.map((notebook) => notebook.id)) + 1,
        ...input,
      };
      notebooks = [...notebooks, next];
      return next;
    },
    updateNotebook: async (input: UpdateNotebookInput) => {
      notebooks = notebooks.map((notebook) => (notebook.id === input.id ? input : notebook));
      return input;
    },
    deleteNotebook: async (notebookId: number) => {
      const fallback = notebooks.find((notebook) => notebook.id !== notebookId);
      if (!fallback) {
        return;
      }
      notes = notes.map((note) => (note.notebookId === notebookId ? { ...note, notebookId: fallback.id } : note));
      notebooks = notebooks.filter((notebook) => notebook.id !== notebookId);
    },
    listChecklists: async () => {
      refreshChecklistCounts();
      return checklists;
    },
    createChecklist: async (input: CreateChecklistInput) => {
      const next: Checklist = {
        id: Math.max(0, ...checklists.map((checklist) => checklist.id)) + 1,
        taskCount: 0,
        ...input,
      };
      checklists = [...checklists, next];
      return next;
    },
    updateChecklist: async (input: UpdateChecklistInput) => {
      checklists = checklists.map((checklist) =>
        checklist.id === input.id ? { ...checklist, ...input } : checklist,
      );
      return checklists.find((checklist) => checklist.id === input.id) as Checklist;
    },
    deleteChecklist: async (checklistId: number) => {
      checklists = checklists.filter((checklist) => checklist.id !== checklistId);
      checklistTasks = checklistTasks.filter((task) => task.checklistId !== checklistId);
    },
    listChecklistTasks: async (checklistId: number) =>
      checklistTasks.filter((task) => task.checklistId === checklistId).sort((a, b) => (a.sortOrder ?? 0) - (b.sortOrder ?? 0) || a.id - b.id),
    createChecklistTask: async (input: CreateChecklistTaskInput) => {
      const next: ChecklistTask = {
        id: Math.max(0, ...checklistTasks.map((task) => task.id)) + 1,
        isDone: false,
        ...input,
      };
      checklistTasks = [...checklistTasks, next];
      refreshChecklistCounts();
      return next;
    },
    updateChecklistTask: async (input: UpdateChecklistTaskInput) => {
      checklistTasks = checklistTasks.map((task) => (task.id === input.id ? input : task));
      return input;
    },
    deleteChecklistTask: async (taskId: number) => {
      checklistTasks = checklistTasks.filter((task) => task.id !== taskId);
      refreshChecklistCounts();
    },
    listTags: async () => tags,
    createTag: async (input: TagInput) => {
      const next: Tag = {
        id: Math.max(0, ...tags.map((tag) => tag.id)) + 1,
        ...input,
      };
      tags = [...tags, next];
      return next;
    },
    updateTag: async (input: UpdateTagInput) => {
      tags = tags.map((tag) => (tag.id === input.id ? input : tag));
      notes = notes.map((note) => ({
        ...note,
        tags: note.tags.map((tag) => (tag.id === input.id ? input : tag)),
      }));
      return input;
    },
    deleteTag: async (tagId: number) => {
      tags = tags.filter((tag) => tag.id !== tagId);
      notes = notes.map((note) => ({
        ...note,
        tags: note.tags.filter((tag) => tag.id !== tagId),
      }));
    },
    listNotes: async (notebookId: number) =>
      notes
        .filter((note) => (notebookId === 0 || note.notebookId === notebookId) && !note.isArchived && !isTrashed(note))
        .sort(compareNotesForList),
    listArchivedNotes: async () => notes.filter((note) => note.isArchived && !isTrashed(note)),
    listTrashedNotes: async () => notes.filter(isTrashed),
    createNote: async (notebookId: number) => {
      const next: Note = {
        id: Math.max(0, ...notes.map((note) => note.id)) + 1,
        notebookId,
        title: "未命名笔记",
        content: "",
        tags: [],
        updatedAt: currentNoteTimestamp(),
        wordCount: 0,
        isStarred: false,
        status: "active",
      };
      notes = [next, ...notes];
      return next;
    },
    updateNote: async (note: Note) => {
      notes = notes.map((item) => (item.id === note.id ? note : item));
      return note;
    },
    reorderNotes: async (noteIds: number[]) => {
      const sortOrderById = new Map(noteIds.map((noteId, index) => [noteId, index + 1]));
      notes = notes.map((note) => {
        const sortOrder = sortOrderById.get(note.id);
        return sortOrder ? { ...note, sortOrder } : note;
      });
    },
    archiveNote: async (noteId: number) => {
      notes = notes.map((item) => (item.id === noteId ? { ...item, isArchived: true } : item));
    },
    restoreNote: async (noteId: number) => {
      notes = notes.map((item) => (item.id === noteId ? { ...item, isArchived: false, status: "active", deletedAt: undefined } : item));
    },
    restoreTrashedNote: async (noteId: number) => {
      notes = notes.map((item) => (item.id === noteId ? { ...item, isArchived: false, status: "active", deletedAt: undefined } : item));
    },
    deleteNote: async (noteId: number) => {
      notes = notes.map((item) =>
        item.id === noteId ? { ...item, isArchived: false, status: "trashed", deletedAt: currentNoteTimestamp() } : item,
      );
    },
    emptyTrash: async () => {
      notes = notes.filter((item) => !isTrashed(item));
    },
    importEvernote: async (input: ImportEvernoteInput) => {
      const notebookId = input.notebookId || notebooks[0]?.id || 1;
      const parsedNotes = parseFallbackImport(input);
      const imported: Note[] = [];
      let skippedCount = 0;
      for (const parsed of parsedNotes) {
        const content = parsed.content;
        if (!parsed.title.trim() && !plainTextFromHtml(content)) {
          skippedCount++;
          continue;
        }
        const noteTags = parsed.tags.reduce<Tag[]>((items, tagName) => {
          const tag = ensureFallbackTag([...tags, ...items], tagName);
          return tag ? [...items, tag] : items;
        }, []);
        tags = mergeFallbackTags(tags, noteTags);
        imported.push({
          id: Math.max(0, ...notes.map((note) => note.id), ...imported.map((note) => note.id)) + 1,
          notebookId,
          title: parsed.title.trim() || "Imported Note",
          content,
          tags: noteTags,
          updatedAt: currentNoteTimestamp(),
          wordCount: plainTextFromHtml(content).length,
          isStarred: false,
        });
      }
      notes = [...imported, ...notes];
      return {
        notebookId,
        importedCount: imported.length,
        skippedCount,
        notes: imported,
      };
    },
    toggleTag: async (noteId: number, tagId: number, enabled: boolean) => {
      const tag = tags.find((item) => item.id === tagId);
      if (!tag) {
        return;
      }
      notes = notes.map((item) => {
        if (item.id !== noteId) {
          return item;
        }
        const exists = item.tags.some((current) => current.id === tagId);
        return {
          ...item,
          tags: enabled
            ? exists
              ? item.tags
              : [...item.tags, tag]
            : item.tags.filter((current) => current.id !== tagId),
        };
      });
    },
    insightContext: async () => fallbackContext,
    mcpSettings: async () => mcpSettingsState,
    updateMCPAccessMode: async (accessMode: MCPAccessMode) => {
      mcpSettingsState = {
        ...mcpSettingsState,
        accessMode,
        updatedAt: currentNoteTimestamp(),
      };
      return mcpSettingsState;
    },
    mcpSetupInstructions: async () => ({
      serverName: "zhilu-notes",
      serverCommand: "notes.exe",
      serverArgs: ["--mcp"],
      codexCommand: 'codex mcp add zhilu-notes -- "notes.exe" --mcp',
      configSnippet: '[mcp_servers.zhilu-notes]\ncommand = "notes.exe"\nargs = ["--mcp"]',
    }),
    recentMCPAuditEvents: async (limit: number) => mcpAuditEvents.slice(0, Math.max(0, limit || 20)),
  };
}

function parseFallbackImport(input: ImportEvernoteInput) {
  if (isFallbackEvernoteImport(input)) {
    return parseFallbackEvernote(input.content).map((note) => ({
      ...note,
      title: note.title.trim() || "Imported Evernote Note",
      content: normalizeFallbackEvernoteContent(note.content),
    }));
  }
  const single = parseFallbackSingleFile(input);
  return single ? [{ ...single, tags: [] }] : [];
}

function isFallbackEvernoteImport(input: ImportEvernoteInput) {
  const extension = fileExtension(input.fileName);
  return extension === ".enex" || input.content.toLowerCase().includes("<en-export");
}

function parseFallbackSingleFile(input: ImportEvernoteInput) {
  const extension = fileExtension(input.fileName);
  if (extension === ".md" || extension === ".markdown") {
    const title = firstMarkdownTitle(input.content) || fileBaseName(input.fileName) || "Imported Note";
    return {
      title,
      content: markdownToFallbackHtml(input.content),
    };
  }
  if (extension === ".txt") {
    return {
      title: fileBaseName(input.fileName) || "Imported Note",
      content: textToFallbackHtml(input.content),
    };
  }
  if (extension === ".html" || extension === ".htm") {
    return {
      title: htmlImportTitle(input.fileName, input.content),
      content: normalizeFallbackHtmlImport(input.content),
    };
  }
  throw new Error(`暂不支持导入 ${extension || "此"} 格式`);
}

function parseFallbackEvernote(content: string) {
  return (content.match(/<note\b[\s\S]*?<\/note>/gi) ?? []).map((note) => ({
    title: decodeBasicEntities(extractXmlElement(note, "title")),
    content: extractXmlElement(note, "content"),
    tags: extractXmlElements(note, "tag").map(decodeBasicEntities),
  }));
}

function markdownToFallbackHtml(content: string) {
  const lines = content.replace(/\r\n/g, "\n").split("\n");
  const output: string[] = [];
  let listType: "ul" | "ol" | "" = "";
  const closeList = () => {
    if (listType) {
      output.push(`</${listType}>`);
      listType = "";
    }
  };

  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (!line) {
      closeList();
      continue;
    }
    const heading = line.match(/^\s{0,3}(#{1,6})\s+(.+?)\s*#*\s*$/);
    if (heading) {
      closeList();
      const level = heading[1].length;
      output.push(`<h${level}>${escapeHtml(heading[2].trim())}</h${level}>`);
      continue;
    }
    const unordered = line.match(/^[-*]\s+(.+)$/);
    if (unordered) {
      if (listType !== "ul") {
        closeList();
        output.push("<ul>");
        listType = "ul";
      }
      output.push(`<li>${escapeHtml(unordered[1].trim())}</li>`);
      continue;
    }
    const ordered = line.match(/^\d+\.\s+(.+)$/);
    if (ordered) {
      if (listType !== "ol") {
        closeList();
        output.push("<ol>");
        listType = "ol";
      }
      output.push(`<li>${escapeHtml(ordered[1].trim())}</li>`);
      continue;
    }
    closeList();
    output.push(`<p>${escapeHtml(line)}</p>`);
  }
  closeList();
  return output.join("").trim() || "<p><br></p>";
}

function firstMarkdownTitle(content: string) {
  for (const rawLine of content.replace(/\r\n/g, "\n").split("\n")) {
    const match = rawLine.trim().match(/^\s{0,3}#{1,6}\s+(.+?)\s*#*\s*$/);
    if (match) {
      return match[1].trim();
    }
  }
  return "";
}

function textToFallbackHtml(content: string) {
  const output = content
    .replace(/\r\n/g, "\n")
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .map((line) => `<p>${escapeHtml(line)}</p>`)
    .join("");
  return output || "<p><br></p>";
}

function normalizeFallbackHtmlImport(content: string) {
  const body = content.match(/<body\b[^>]*>([\s\S]*?)<\/body>/i)?.[1] ?? content;
  const normalized = body
    .replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, "")
    .replace(/<style[\s\S]*?>[\s\S]*?<\/style>/gi, "")
    .replace(/\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)/gi, "")
    .replace(/\s+(href|src)\s*=\s*("[^"]*javascript:[^"]*"|'[^']*javascript:[^']*'|javascript:[^\s>]+)/gi, "")
    .trim();
  return normalized || "<p><br></p>";
}

function htmlImportTitle(fileName: string, content: string) {
  const title = content.match(/<title\b[^>]*>([\s\S]*?)<\/title>/i)?.[1];
  if (title && plainTextFromHtml(title)) {
    return plainTextFromHtml(title);
  }
  const heading = content.match(/<h1\b[^>]*>([\s\S]*?)<\/h1>/i)?.[1];
  if (heading && plainTextFromHtml(heading)) {
    return plainTextFromHtml(heading);
  }
  return fileBaseName(fileName) || "Imported Note";
}

function extractXmlElement(content: string, tagName: string) {
  const pattern = new RegExp(`<${tagName}\\b[^>]*>([\\s\\S]*?)<\\/${tagName}>`, "i");
  const match = content.match(pattern);
  if (!match) {
    return "";
  }
  return unwrapCDATA(match[1]).trim();
}

function extractXmlElements(content: string, tagName: string) {
  const pattern = new RegExp(`<${tagName}\\b[^>]*>([\\s\\S]*?)<\\/${tagName}>`, "gi");
  const values: string[] = [];
  for (const match of content.matchAll(pattern)) {
    values.push(unwrapCDATA(match[1]).trim());
  }
  return values;
}

function unwrapCDATA(value: string) {
  return value.replace(/^<!\[CDATA\[/i, "").replace(/\]\]>$/i, "");
}

function normalizeFallbackEvernoteContent(content: string) {
  const normalized = content
    .replace(/<\?xml[^>]*\?>/gi, "")
    .replace(/<!DOCTYPE[^>]*>/gi, "")
    .replace(/<\/?en-note[^>]*>/gi, "")
    .replace(/<en-todo\b([^>]*)\/?>/gi, (match) =>
      /\schecked\s*=\s*["']?true["']?/i.test(match)
        ? '<input type="checkbox" data-checklist="true" checked>'
        : '<input type="checkbox" data-checklist="true">',
    )
    .replace(/<en-media\b([^>]*)\/?>/gi, "<p>[附件]</p>")
    .replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, "")
    .replace(/<style[\s\S]*?>[\s\S]*?<\/style>/gi, "")
    .trim();
  return normalized || "<p><br></p>";
}

function ensureFallbackTag(tags: Tag[], name: string) {
  const tagName = name.trim();
  if (!tagName) {
    return undefined;
  }
  return tags.find((tag) => tag.name === tagName) ?? {
    id: Math.max(0, ...tags.map((tag) => tag.id)) + 1,
    name: tagName,
    color: "#2a9d70",
  };
}

function mergeFallbackTags(currentTags: Tag[], nextTags: Tag[]) {
  const merged = [...currentTags];
  for (const tag of nextTags) {
    if (!merged.some((item) => item.id === tag.id || item.name === tag.name)) {
      merged.push(tag);
    }
  }
  return merged;
}

function plainTextFromHtml(content: string) {
  return decodeBasicEntities(content.replace(/<[^>]+>/g, "").replace(/\s+/g, " ").trim());
}

function decodeBasicEntities(value: string) {
  return value
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&nbsp;/g, " ")
    .replace(/&amp;/g, "&");
}

function escapeHtml(value: string) {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function fileExtension(fileName: string) {
  const match = fileName.toLowerCase().match(/(\.[^.\\/]+)$/);
  return match?.[1] ?? "";
}

function fileBaseName(fileName: string) {
  const base = fileName.split(/[\\/]/).pop() ?? "";
  return base.replace(/\.[^.]+$/, "").trim();
}

function isTrashed(note: Note) {
  return note.status === "trashed" || Boolean(note.deletedAt);
}

function compareNotesForList(first: Note, second: Note) {
  const firstSortOrder = first.sortOrder ?? 0;
  const secondSortOrder = second.sortOrder ?? 0;
  if (firstSortOrder > 0 || secondSortOrder > 0) {
    if (firstSortOrder > 0 && secondSortOrder > 0) {
      return firstSortOrder - secondSortOrder || second.updatedAt.localeCompare(first.updatedAt) || second.id - first.id;
    }
    return firstSortOrder > 0 ? -1 : 1;
  }
  return second.updatedAt.localeCompare(first.updatedAt) || second.id - first.id;
}
