import { defineStore } from "pinia";
import { createClient, type UpdateChecklistInput } from "@/api/client";
import type { Checklist, ChecklistTask } from "./types";

const defaultChecklistName = "新建清单";

export const useChecklistsStore = defineStore("checklists", {
  state: () => ({
    checklists: [] as Checklist[],
    tasks: [] as ChecklistTask[],
    selectedChecklistId: 0,
    loading: false,
    error: "",
  }),
  getters: {
    selectedChecklist(state) {
      return state.checklists.find((checklist) => checklist.id === state.selectedChecklistId) ?? null;
    },
    checklistCount(state) {
      return (checklistId: number) => {
        const checklist = state.checklists.find((item) => item.id === checklistId);
        return checklist?.taskCount ?? state.tasks.filter((task) => task.checklistId === checklistId).length;
      };
    },
    openTasks(state) {
      return state.tasks.filter((task) => !task.isDone);
    },
    doneTasks(state) {
      return state.tasks.filter((task) => task.isDone);
    },
  },
  actions: {
    async load() {
      this.loading = true;
      this.error = "";
      try {
        const client = await createClient();
        this.checklists = await client.listChecklists();
        const firstChecklist = this.checklists[0] ?? null;
        if (!this.selectedChecklistId && firstChecklist) {
          this.selectedChecklistId = firstChecklist.id;
          this.tasks = await client.listChecklistTasks(firstChecklist.id);
        }
      } catch (error) {
        this.error = error instanceof Error ? error.message : "加载清单失败";
      } finally {
        this.loading = false;
      }
    },
    async selectChecklist(checklistId: number) {
      this.selectedChecklistId = checklistId;
      this.loading = true;
      this.error = "";
      try {
        const client = await createClient();
        this.tasks = await client.listChecklistTasks(checklistId);
      } catch (error) {
        this.error = error instanceof Error ? error.message : "加载任务失败";
      } finally {
        this.loading = false;
      }
    },
    async createChecklist(name = defaultChecklistName) {
      const client = await createClient();
      const sortOrder = Math.max(0, ...this.checklists.map((checklist) => checklist.sortOrder ?? 0)) + 1;
      const checklist = await client.createChecklist({ name, sortOrder });
      this.checklists = [...this.checklists.filter((item) => item.id !== checklist.id), checklist].sort(compareChecklists);
      await this.selectChecklist(checklist.id);
      return checklist;
    },
    async updateChecklist(input: UpdateChecklistInput) {
      const client = await createClient();
      const checklist = await client.updateChecklist(input);
      this.checklists = this.checklists.map((item) => (item.id === checklist.id ? checklist : item)).sort(compareChecklists);
      return checklist;
    },
    async deleteChecklist(checklistId: number) {
      const client = await createClient();
      await client.deleteChecklist(checklistId);
      this.checklists = this.checklists.filter((checklist) => checklist.id !== checklistId);
      if (this.selectedChecklistId === checklistId) {
        const nextChecklist = this.checklists[0] ?? null;
        this.selectedChecklistId = nextChecklist?.id ?? 0;
        this.tasks = [];
        if (nextChecklist) {
          await this.selectChecklist(nextChecklist.id);
        }
      }
    },
    async createTask(title: string) {
      const name = title.trim();
      if (!this.selectedChecklistId || !name) {
        return null;
      }
      const client = await createClient();
      const sortOrder = Math.max(0, ...this.tasks.map((task) => task.sortOrder ?? 0)) + 1;
      const task = await client.createChecklistTask({
        checklistId: this.selectedChecklistId,
        title: name,
        sortOrder,
      });
      this.tasks = [...this.tasks, task].sort(compareTasks);
      this.bumpTaskCount(this.selectedChecklistId, 1);
      return task;
    },
    async updateTask(task: ChecklistTask) {
      const client = await createClient();
      const updated = await client.updateChecklistTask({
        id: task.id,
        checklistId: task.checklistId,
        title: task.title,
        isDone: task.isDone,
        sortOrder: task.sortOrder ?? 0,
      });
      this.tasks = this.tasks.map((item) => (item.id === updated.id ? updated : item)).sort(compareTasks);
      return updated;
    },
    async toggleTask(taskId: number) {
      const task = this.tasks.find((item) => item.id === taskId);
      if (!task) {
        return;
      }
      await this.updateTask({ ...task, isDone: !task.isDone });
    },
    async deleteTask(taskId: number) {
      const task = this.tasks.find((item) => item.id === taskId);
      const client = await createClient();
      await client.deleteChecklistTask(taskId);
      this.tasks = this.tasks.filter((item) => item.id !== taskId);
      if (task) {
        this.bumpTaskCount(task.checklistId, -1);
      }
    },
    bumpTaskCount(checklistId: number, delta: number) {
      this.checklists = this.checklists.map((checklist) =>
        checklist.id === checklistId
          ? { ...checklist, taskCount: Math.max(0, (checklist.taskCount ?? 0) + delta) }
          : checklist,
      );
    },
  },
});

function compareChecklists(first: Checklist, second: Checklist) {
  return (first.sortOrder ?? 0) - (second.sortOrder ?? 0) || first.id - second.id;
}

function compareTasks(first: ChecklistTask, second: ChecklistTask) {
  return (first.sortOrder ?? 0) - (second.sortOrder ?? 0) || first.id - second.id;
}
