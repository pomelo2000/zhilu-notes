import { describe, expect, it } from "vitest";
import { createClient, fallbackClient } from "./client";

describe("fallbackClient", () => {
  it("creates and persists notes without Wails runtime", async () => {
    const client = fallbackClient();
    const note = await client.createNote(1);
    const notes = await client.listNotes(1);

    expect(notes[0].id).toBe(note.id);
    expect(notes[0].title).toBe("未命名笔记");
  });

  it("creates and persists notebooks without Wails runtime", async () => {
    const client = fallbackClient();

    const notebook = await client.createNotebook({ name: "Research", color: "#123456", sortOrder: 5 });
    const renamed = await client.updateNotebook({ ...notebook, name: "Roadmap", sortOrder: notebook.sortOrder ?? 0 });
    const notebooks = await client.listNotebooks();

    expect(notebooks.at(-1)).toMatchObject(renamed);
    expect(renamed).toMatchObject({ name: "Roadmap", color: "#123456", sortOrder: 5 });
  });

  it("deletes notebooks without Wails runtime and moves notes to the remaining notebook", async () => {
    const client = fallbackClient();
    const notebook = await client.createNotebook({ name: "Temporary", color: "#123456", sortOrder: 5 });
    const note = await client.createNote(notebook.id);

    await client.deleteNotebook(notebook.id);
    const notebooks = await client.listNotebooks();
    const notes = await client.listNotes(0);

    expect(notebooks.some((item) => item.id === notebook.id)).toBe(false);
    expect(notes.find((item) => item.id === note.id)?.notebookId).not.toBe(notebook.id);
  });

  it("creates, updates, and deletes tags without Wails runtime", async () => {
    const client = fallbackClient();

    const tag = await client.createTag({ name: "Draft", color: "#e6a53b" });
    const updated = await client.updateTag({ ...tag, name: "Final", color: "#e76f51" });
    await client.deleteTag(updated.id);
    const tags = await client.listTags();

    expect(updated).toMatchObject({ name: "Final", color: "#e76f51" });
    expect(tags.some((item) => item.id === updated.id)).toBe(false);
  });

  it("deletes notes without Wails runtime", async () => {
    const client = fallbackClient();
    const note = await client.createNote(1);

    await client.deleteNote(note.id);
    const notes = await client.listNotes(1);
    const trashedNotes = await client.listTrashedNotes();

    expect(notes.some((item) => item.id === note.id)).toBe(false);
    expect(trashedNotes.some((item) => item.id === note.id)).toBe(true);
  });

  it("reorders notes without Wails runtime", async () => {
    const client = fallbackClient();
    const first = await client.createNote(1);
    const second = await client.createNote(1);
    const third = await client.createNote(1);

    await client.reorderNotes([second.id, first.id, third.id]);
    const notes = await client.listNotes(1);

    expect(notes.slice(0, 3).map((note) => note.id)).toEqual([second.id, first.id, third.id]);
    expect(notes.find((note) => note.id === second.id)?.sortOrder).toBe(1);
    expect(notes.find((note) => note.id === first.id)?.sortOrder).toBe(2);
    expect(notes.find((note) => note.id === third.id)?.sortOrder).toBe(3);
  });

  it("restores and empties trashed notes without Wails runtime", async () => {
    const client = fallbackClient();
    const note = await client.createNote(1);

    await client.deleteNote(note.id);
    await client.restoreTrashedNote(note.id);
    expect((await client.listNotes(1)).some((item) => item.id === note.id)).toBe(true);
    expect(await client.listTrashedNotes()).toEqual([]);

    await client.deleteNote(note.id);
    await client.emptyTrash();
    expect(await client.listTrashedNotes()).toEqual([]);
    expect((await client.listNotes(1)).some((item) => item.id === note.id)).toBe(false);
  });

  it("archives notes without Wails runtime", async () => {
    const client = fallbackClient();
    const note = await client.createNote(1);

    await client.archiveNote(note.id);
    const notes = await client.listNotes(1);
    const archivedNotes = await client.listArchivedNotes();

    expect(notes.some((item) => item.id === note.id)).toBe(false);
    expect(archivedNotes.some((item) => item.id === note.id)).toBe(true);

    await client.restoreNote(note.id);
    const restoredNotes = await client.listNotes(1);

    expect(restoredNotes.some((item) => item.id === note.id)).toBe(true);
  });

  it("imports Evernote ENEX without Wails runtime", async () => {
    const client = fallbackClient();

    const result = await client.importEvernote({
      notebookId: 1,
      fileName: "sample.enex",
      content: `<en-export>
        <note>
          <title>Evernote note</title>
          <content><![CDATA[<en-note><div>Imported body</div><en-todo checked="true"/></en-note>]]></content>
          <tag>imported</tag>
        </note>
      </en-export>`,
    });
    const notes = await client.listNotes(1);

    expect(result.importedCount).toBe(1);
    expect(result.notes[0]).toMatchObject({ title: "Evernote note", notebookId: 1 });
    expect(notes[0].title).toBe("Evernote note");
    expect(notes[0].tags.map((tag) => tag.name)).toContain("imported");
  });

  it("imports Markdown without Wails runtime", async () => {
    const client = fallbackClient();

    const result = await client.importEvernote({
      notebookId: 1,
      fileName: "project-plan.md",
      content: "# Project Plan\n\n- Task A\n- Task B",
    });
    const notes = await client.listNotes(1);

    expect(result.importedCount).toBe(1);
    expect(result.notes[0]).toMatchObject({ title: "Project Plan", notebookId: 1 });
    expect(result.notes[0].content).toContain("<ul>");
    expect(notes[0].title).toBe("Project Plan");
  });

  it("uses fallback data when the Wails runtime is unavailable", async () => {
    const client = await createClient();
    const notebooks = await client.listNotebooks();

    expect(notebooks.map((notebook) => notebook.name)).toContain("产品研究");
  });
});
