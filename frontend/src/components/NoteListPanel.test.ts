import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

describe("note list panel template", () => {
  const source = readFileSync(resolve(__dirname, "NoteListPanel.vue"), "utf8");

  it("keeps the section label and note count on the same header row", () => {
    expect(source).toMatch(/class="list-title-meta"[\s\S]*panelLabel[\s\S]*noteCountLabel/);
  });

  it("renders every tag attached to a note instead of only the first tag", () => {
    expect(source).toContain('v-for="tag in note.tags"');
    expect(source).not.toContain("note.tags[0]");
  });

  it("renders the created time on its own row with updated time as fallback", () => {
    expect(source).toContain("function createdAtLabel(note: Note)");
    expect(source).toContain("return formatNoteTimestamp(note.createdAt || note.updatedAt)");
    expect(source).toContain('class="row-created"');
    expect(source).toContain("{{ createdAtLabel(note) }}");
    expect(source).not.toContain("<time>{{ updatedAtLabel(note.updatedAt) }}</time>");
  });

  it("renders note drag handles and wires drag order persistence", () => {
    expect(source).toContain('ref="noteListRef"');
    expect(source).toContain(':data-note-id="note.id"');
    expect(source).toContain('class="note-drag-handle"');
    expect(source).toContain("@pointerdown=\"startNoteDrag($event, note.id)\"");
    expect(source).toContain("notes.previewNoteOrder(sourceNoteId, noteId)");
    expect(source).toContain("await notes.persistNoteOrder()");
  });
});
