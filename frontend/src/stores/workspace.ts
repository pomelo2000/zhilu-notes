import { defineStore } from "pinia";

type ShortcutHandlers = {
  createNote: () => void;
  focusListSearch: () => void;
};

type ShortcutEvent = Pick<KeyboardEvent, "key" | "ctrlKey" | "metaKey" | "preventDefault">;
type WorkspaceModule = "notes" | "checklist" | "archive" | "trash" | "mcp";

export const useWorkspaceStore = defineStore("workspace", {
  state: () => ({
    activeModule: "notes" as WorkspaceModule,
    selectedNotebookId: 0,
    selectedNoteId: 0,
    selectedTagId: 0,
    listSearch: "",
    globalSearch: "",
    filter: "all" as "all" | "needs-organization" | "referenced",
    shortcutHandlers: null as ShortcutHandlers | null,
  }),
  actions: {
    selectModule(module: WorkspaceModule) {
      this.activeModule = module;
      if (module === "checklist" || module === "archive" || module === "trash" || module === "mcp") {
        this.selectedNotebookId = 0;
        this.selectedNoteId = 0;
        this.selectedTagId = 0;
      }
    },
    selectNotebook(id: number) {
      this.activeModule = "notes";
      this.selectedNotebookId = id;
      this.selectedTagId = 0;
    },
    selectNote(id: number) {
      this.selectedNoteId = id;
    },
    selectTagFilter(id: number) {
      this.activeModule = "notes";
      this.selectedNotebookId = 0;
      this.selectedNoteId = 0;
      this.selectedTagId = id;
    },
    clearTagFilter() {
      this.selectedTagId = 0;
    },
    setListSearch(value: string) {
      this.listSearch = value;
    },
    setGlobalSearch(value: string) {
      this.globalSearch = value;
    },
    setFilter(value: "all" | "needs-organization" | "referenced") {
      this.filter = value;
    },
    bindShortcutHandlers(handlers: ShortcutHandlers) {
      this.shortcutHandlers = handlers;
    },
    handleShortcut(event: ShortcutEvent) {
      const key = event.key.toLowerCase();
      const command = event.ctrlKey || event.metaKey;
      if (!command || !this.shortcutHandlers) {
        return;
      }
      if (key === "n") {
        event.preventDefault();
        this.shortcutHandlers.createNote();
      }
      if (key === "k") {
        event.preventDefault();
        this.shortcutHandlers.focusListSearch();
      }
    },
  },
});
