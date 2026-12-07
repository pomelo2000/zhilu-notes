import { createClient } from "@/api/client";
import { setActivePinia, createPinia } from "pinia";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useChecklistsStore } from "./checklists";

vi.mock("@/api/client", () => ({
  createClient: vi.fn(),
}));

describe("checklists store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.mocked(createClient).mockReset();
  });

  it("loads independent checklists and tasks without touching notes", async () => {
    const listChecklists = vi.fn().mockResolvedValue([{ id: 1, name: "Launch", sortOrder: 1, taskCount: 2 }]);
    const listChecklistTasks = vi.fn().mockResolvedValue([
      { id: 10, checklistId: 1, title: "Write release notes", isDone: false, sortOrder: 1 },
      { id: 11, checklistId: 1, title: "Publish build", isDone: true, sortOrder: 2 },
    ]);
    vi.mocked(createClient).mockResolvedValue({ listChecklists, listChecklistTasks } as never);

    const checklists = useChecklistsStore();
    await checklists.load();
    await checklists.selectChecklist(1);

    expect(checklists.checklists[0].taskCount).toBe(2);
    expect(checklists.tasks.map((task) => task.title)).toEqual(["Write release notes", "Publish build"]);
  });

  it("creates checklists with a customizable name and creates tasks inside them", async () => {
    const createChecklist = vi.fn().mockResolvedValue({ id: 2, name: "Shopping", sortOrder: 2, taskCount: 0 });
    const listChecklists = vi.fn().mockResolvedValue([{ id: 1, name: "Existing", sortOrder: 1, taskCount: 0 }]);
    const listChecklistTasks = vi.fn().mockResolvedValue([]);
    const createChecklistTask = vi.fn().mockResolvedValue({ id: 12, checklistId: 2, title: "Buy milk", isDone: false, sortOrder: 1 });
    vi.mocked(createClient).mockResolvedValue({
      createChecklist,
      listChecklists,
      listChecklistTasks,
      createChecklistTask,
    } as never);

    const checklists = useChecklistsStore();
    await checklists.load();
    const checklist = await checklists.createChecklist("Shopping");
    const task = await checklists.createTask("Buy milk");

    expect(createChecklist).toHaveBeenCalledWith({ name: "Shopping", sortOrder: 2 });
    expect(task).toMatchObject({ checklistId: checklist.id, title: "Buy milk", isDone: false });
    expect(checklists.checklistCount(checklist.id)).toBe(1);
  });
});
