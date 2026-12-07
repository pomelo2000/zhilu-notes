import { defineStore } from "pinia";
import { createClient, type TagInput, type UpdateNotebookInput, type UpdateTagInput } from "@/api/client";
import type { Notebook, Tag } from "./types";

const defaultNotebookName = "新建笔记本";
const notebookColors = ["#2a9d70", "#4b7bd8", "#e6a53b", "#e76f51", "#1e7c59"];

export const useTaxonomyStore = defineStore("taxonomy", {
  state: () => ({
    notebooks: [
      { id: 1, name: "产品研究", color: "#2a9d70", sortOrder: 1 },
      { id: 2, name: "会议纪要", color: "#4b7bd8", sortOrder: 2 },
      { id: 3, name: "读书摘录", color: "#e6a53b", sortOrder: 3 },
      { id: 4, name: "灵感库", color: "#e76f51", sortOrder: 4 },
    ] as Notebook[],
    tags: [
      { id: 1, name: "AI写作", color: "#4b7bd8" },
      { id: 2, name: "会议", color: "#a36c12" },
      { id: 3, name: "竞品", color: "#e76f51" },
      { id: 4, name: "私域", color: "#1e7c59" },
    ] as Tag[],
    loading: false,
  }),
  actions: {
    async load() {
      this.loading = true;
      try {
        const client = await createClient();
        const [notebooks, tags] = await Promise.all([client.listNotebooks(), client.listTags()]);
        if (notebooks.length > 0) {
          this.notebooks = notebooks;
        }
        if (tags.length > 0) {
          this.tags = tags;
        }
      } finally {
        this.loading = false;
      }
    },
    async createNotebook() {
      const client = await createClient();
      const sortOrder = Math.max(0, ...this.notebooks.map((notebook) => notebook.sortOrder ?? 0)) + 1;
      const color = notebookColors[this.notebooks.length % notebookColors.length];
      const notebook = await client.createNotebook({
        name: defaultNotebookName,
        color,
        sortOrder,
      });
      this.notebooks = [...this.notebooks.filter((item) => item.id !== notebook.id), notebook];
      this.sortNotebooks();
      return notebook;
    },
    async updateNotebook(input: UpdateNotebookInput) {
      const client = await createClient();
      const notebook = await client.updateNotebook(input);
      this.notebooks = this.notebooks.map((item) => (item.id === notebook.id ? notebook : item));
      this.sortNotebooks();
      return notebook;
    },
    async deleteNotebook(notebookId: number) {
      const client = await createClient();
      await client.deleteNotebook(notebookId);
      this.notebooks = await client.listNotebooks();
      this.sortNotebooks();
    },
    async moveNotebook(notebookId: number, direction: -1 | 1) {
      const sorted = [...this.notebooks].sort(compareNotebooks);
      const index = sorted.findIndex((notebook) => notebook.id === notebookId);
      const swapIndex = index + direction;
      if (index < 0 || swapIndex < 0 || swapIndex >= sorted.length) {
        return;
      }

      const current = sorted[index];
      const target = sorted[swapIndex];
      const currentSortOrder = current.sortOrder ?? index + 1;
      const targetSortOrder = target.sortOrder ?? swapIndex + 1;
      const client = await createClient();
      const [updatedCurrent, updatedTarget] = await Promise.all([
        client.updateNotebook({ ...current, sortOrder: targetSortOrder }),
        client.updateNotebook({ ...target, sortOrder: currentSortOrder }),
      ]);
      this.notebooks = this.notebooks.map((notebook) => {
        if (notebook.id === updatedCurrent.id) {
          return updatedCurrent;
        }
        if (notebook.id === updatedTarget.id) {
          return updatedTarget;
        }
        return notebook;
      });
      this.sortNotebooks();
    },
    async reorderNotebook(sourceNotebookId: number, targetNotebookId: number) {
      if (!this.previewNotebookOrder(sourceNotebookId, targetNotebookId)) {
        return;
      }
      await this.persistNotebookOrder();
    },
    previewNotebookOrder(sourceNotebookId: number, targetNotebookId: number) {
      const ordered = [...this.notebooks].sort(compareNotebooks);
      const sourceIndex = ordered.findIndex((notebook) => notebook.id === sourceNotebookId);
      const targetIndex = ordered.findIndex((notebook) => notebook.id === targetNotebookId);
      if (sourceIndex < 0 || targetIndex < 0 || sourceIndex === targetIndex) {
        return false;
      }

      const [source] = ordered.splice(sourceIndex, 1);
      ordered.splice(targetIndex, 0, source);
      this.notebooks = ordered.map((notebook, index) => ({
        ...notebook,
        sortOrder: index + 1,
      }));
      return true;
    },
    async persistNotebookOrder() {
      const reordered = [...this.notebooks].sort(compareNotebooks).map((notebook, index) => ({
        ...notebook,
        sortOrder: index + 1,
      }));
      const client = await createClient();
      const updated = await Promise.all(reordered.map((notebook) => client.updateNotebook(notebook)));
      const updatedById = new Map(updated.map((notebook) => [notebook.id, notebook]));
      this.notebooks = reordered.map((notebook) => updatedById.get(notebook.id) ?? notebook);
      this.sortNotebooks();
    },
    async createTag(input: TagInput) {
      const client = await createClient();
      const tag = await client.createTag(input);
      this.tags = await client.listTags();
      return tag;
    },
    async updateTag(input: UpdateTagInput) {
      const client = await createClient();
      const tag = await client.updateTag(input);
      this.tags = await client.listTags();
      return tag;
    },
    async deleteTag(tagId: number) {
      const client = await createClient();
      await client.deleteTag(tagId);
      this.tags = await client.listTags();
    },
    sortNotebooks() {
      this.notebooks = [...this.notebooks].sort(compareNotebooks);
    },
  },
});

function compareNotebooks(first: Notebook, second: Notebook) {
  const sortOrderDelta = (first.sortOrder ?? 0) - (second.sortOrder ?? 0);
  return sortOrderDelta || first.id - second.id;
}
