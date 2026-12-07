import { describe, expect, it } from "vitest";
import { checklistItemsFromNote, checklistItemsFromNotes, setChecklistItemDone } from "./checklist";
import type { Note } from "@/stores/types";

function note(content: string): Note {
  return {
    id: 7,
    notebookId: 3,
    title: "Plan",
    content,
    tags: [],
    updatedAt: "",
    wordCount: 0,
    isStarred: false,
  };
}

describe("checklist utilities", () => {
  it("extracts html and markdown checklist items from notes", () => {
    const items = checklistItemsFromNotes([
      note('<p><label><input type="checkbox" data-checklist="true"> <span>Draft outline</span></label></p>'),
      { ...note("- [x] Ship release\n- [ ] Write notes"), id: 8, title: "Launch" },
    ]);

    expect(items.map((item) => ({ text: item.text, done: item.done, noteTitle: item.noteTitle }))).toEqual([
      { text: "Draft outline", done: false, noteTitle: "Plan" },
      { text: "Ship release", done: true, noteTitle: "Launch" },
      { text: "Write notes", done: false, noteTitle: "Launch" },
    ]);
  });

  it("updates html checklist checked state by item index", () => {
    const content =
      '<p><label><input type="checkbox"> <span>One</span></label></p><p><label><input type="checkbox" checked> <span>Two</span></label></p>';
    const items = checklistItemsFromNote(note(content));
    const updated = setChecklistItemDone(content, items[0], true);

    expect(updated).toContain('<input type="checkbox" checked>');
    expect(updated).toContain('<input type="checkbox" checked> <span>Two</span>');
  });

  it("updates markdown checklist checked state by item index", () => {
    const content = "- [ ] One\n- [x] Two";
    const items = checklistItemsFromNote(note(content));
    const updated = setChecklistItemDone(content, items[1], false);

    expect(updated).toBe("- [ ] One\n- [ ] Two");
  });
});
