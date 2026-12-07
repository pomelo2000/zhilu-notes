import { createClient } from "@/api/client";
import { setActivePinia, createPinia } from "pinia";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useTaxonomyStore } from "./taxonomy";

vi.mock("@/api/client", () => ({
  createClient: vi.fn(),
}));

describe("taxonomy store", () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.mocked(createClient).mockReset();
  });

  it("creates a notebook and appends it to the local notebook list", async () => {
    const createNotebook = vi.fn(async (input) => ({ id: 2, ...input }));
    vi.mocked(createClient).mockResolvedValue({ createNotebook } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.notebooks = [{ id: 1, name: "Existing", color: "#2a9d70", sortOrder: 1 }];

    const notebook = await taxonomy.createNotebook();

    expect(createNotebook).toHaveBeenCalledWith({
      name: "新建笔记本",
      color: expect.any(String),
      sortOrder: 2,
    });
    expect(notebook.id).toBe(2);
    expect(taxonomy.notebooks.at(-1)).toMatchObject(notebook);
  });

  it("renames notebooks and manages tags", async () => {
    const updateNotebook = vi.fn(async (input) => input);
    const createTag = vi.fn(async (input) => ({ id: 10, ...input }));
    const updateTag = vi.fn(async (input) => input);
    const deleteTag = vi.fn(async () => undefined);
    const listTags = vi.fn(async () => [{ id: 1, name: "Draft", color: "#e6a53b" }]);
    vi.mocked(createClient).mockResolvedValue({ updateNotebook, createTag, updateTag, deleteTag, listTags } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.notebooks = [{ id: 1, name: "Inbox", color: "#2a9d70", sortOrder: 1 }];
    taxonomy.tags = [{ id: 1, name: "Draft", color: "#e6a53b" }];

    await taxonomy.updateNotebook({ id: 1, name: "Projects", color: "#4b7bd8", sortOrder: 1 });
    const tag = await taxonomy.createTag({ name: "Final", color: "#e76f51" });
    await taxonomy.updateTag({ ...tag, name: "Done", color: "#1e7c59" });
    await taxonomy.deleteTag(tag.id);

    expect(taxonomy.notebooks[0].name).toBe("Projects");
    expect(taxonomy.tags.map((item) => item.name)).toEqual(["Draft"]);
    expect(updateNotebook).toHaveBeenCalledWith({ id: 1, name: "Projects", color: "#4b7bd8", sortOrder: 1 });
    expect(createTag).toHaveBeenCalledWith({ name: "Final", color: "#e76f51" });
    expect(updateTag).toHaveBeenCalledWith({ id: 10, name: "Done", color: "#1e7c59" });
    expect(deleteTag).toHaveBeenCalledWith(10);
  });

  it("refreshes tags from the client after creating a tag to avoid replacing existing tags", async () => {
    const createTag = vi.fn(async () => ({ id: 1, name: "New", color: "#4b7bd8" }));
    const listTags = vi.fn(async () => [
      { id: 1, name: "Existing", color: "#e6a53b" },
      { id: 2, name: "New", color: "#4b7bd8" },
    ]);
    vi.mocked(createClient).mockResolvedValue({ createTag, listTags } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.tags = [{ id: 1, name: "Existing", color: "#e6a53b" }];

    await taxonomy.createTag({ name: "New", color: "#4b7bd8" });

    expect(taxonomy.tags.map((tag) => tag.name)).toEqual(["Existing", "New"]);
  });

  it("moves notebooks by swapping sort order", async () => {
    const updateNotebook = vi.fn(async (input) => input);
    vi.mocked(createClient).mockResolvedValue({ updateNotebook } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.notebooks = [
      { id: 1, name: "One", color: "#2a9d70", sortOrder: 1 },
      { id: 2, name: "Two", color: "#4b7bd8", sortOrder: 2 },
    ];

    await taxonomy.moveNotebook(2, -1);

    expect(taxonomy.notebooks.map((notebook) => notebook.id)).toEqual([2, 1]);
    expect(updateNotebook).toHaveBeenCalledWith({ id: 2, name: "Two", color: "#4b7bd8", sortOrder: 1 });
    expect(updateNotebook).toHaveBeenCalledWith({ id: 1, name: "One", color: "#2a9d70", sortOrder: 2 });
  });

  it("reorders notebooks by drag source and drop target", async () => {
    const updateNotebook = vi.fn(async (input) => input);
    vi.mocked(createClient).mockResolvedValue({ updateNotebook } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.notebooks = [
      { id: 1, name: "One", color: "#2a9d70", sortOrder: 1 },
      { id: 2, name: "Two", color: "#4b7bd8", sortOrder: 2 },
      { id: 3, name: "Three", color: "#e6a53b", sortOrder: 3 },
    ];

    await taxonomy.reorderNotebook(3, 1);

    expect(taxonomy.notebooks.map((notebook) => notebook.id)).toEqual([3, 1, 2]);
    expect(updateNotebook).toHaveBeenCalledWith({ id: 3, name: "Three", color: "#e6a53b", sortOrder: 1 });
    expect(updateNotebook).toHaveBeenCalledWith({ id: 1, name: "One", color: "#2a9d70", sortOrder: 2 });
    expect(updateNotebook).toHaveBeenCalledWith({ id: 2, name: "Two", color: "#4b7bd8", sortOrder: 3 });
  });

  it("previews notebook order locally before persisting drag order", async () => {
    const updateNotebook = vi.fn(async (input) => input);
    vi.mocked(createClient).mockResolvedValue({ updateNotebook } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.notebooks = [
      { id: 1, name: "One", color: "#2a9d70", sortOrder: 1 },
      { id: 2, name: "Two", color: "#4b7bd8", sortOrder: 2 },
      { id: 3, name: "Three", color: "#e6a53b", sortOrder: 3 },
    ];

    taxonomy.previewNotebookOrder(3, 1);

    expect(taxonomy.notebooks.map((notebook) => notebook.id)).toEqual([3, 1, 2]);
    expect(updateNotebook).not.toHaveBeenCalled();

    await taxonomy.persistNotebookOrder();

    expect(updateNotebook).toHaveBeenCalledWith({ id: 3, name: "Three", color: "#e6a53b", sortOrder: 1 });
    expect(updateNotebook).toHaveBeenCalledWith({ id: 1, name: "One", color: "#2a9d70", sortOrder: 2 });
    expect(updateNotebook).toHaveBeenCalledWith({ id: 2, name: "Two", color: "#4b7bd8", sortOrder: 3 });
  });

  it("deletes notebooks and refreshes the notebook list", async () => {
    const deleteNotebook = vi.fn(async () => undefined);
    const listNotebooks = vi.fn(async () => [{ id: 2, name: "Remaining", color: "#4b7bd8", sortOrder: 1 }]);
    vi.mocked(createClient).mockResolvedValue({ deleteNotebook, listNotebooks } as never);

    const taxonomy = useTaxonomyStore();
    taxonomy.notebooks = [
      { id: 1, name: "Delete", color: "#2a9d70", sortOrder: 1 },
      { id: 2, name: "Remaining", color: "#4b7bd8", sortOrder: 2 },
    ];

    await taxonomy.deleteNotebook(1);

    expect(deleteNotebook).toHaveBeenCalledWith(1);
    expect(taxonomy.notebooks).toEqual([{ id: 2, name: "Remaining", color: "#4b7bd8", sortOrder: 1 }]);
  });
});
