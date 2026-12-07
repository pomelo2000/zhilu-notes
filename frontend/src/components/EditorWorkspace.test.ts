import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

describe("editor workspace table tools", () => {
  const source = readFileSync(resolve(__dirname, "EditorWorkspace.vue"), "utf8");

  it("keeps table editing controls as a hover overlay instead of persistent toolbar controls", () => {
    expect(source).toContain("table-hover-tools");
    expect(source).toContain("insertTable");
    expect(source).toContain("appendTableRow");
    expect(source).toContain("appendTableColumn");
    expect(source).toContain("removeTableRow");
    expect(source).toContain("removeTableColumn");
    expect(source).not.toContain("tableRows");
    expect(source).not.toContain("tableColumns");
    expect(source).not.toContain("table-append-tools");
  });

  it("keeps the table overlay visible while the pointer moves from the table toward the overlay", () => {
    expect(source).toContain("const hoveredTable = closestEditorTable");
    expect(source).toContain("if (hoveredTable)");
    expect(source).not.toContain("function handleEditorMouseMove(event: MouseEvent) {\n  updateActiveTableFromTarget");
  });

  it("positions the table overlay beside the table so it does not cover the note title", () => {
    expect(source).toContain("const toolsWidth = 190");
    expect(source).toContain("const sideGap = 12");
    expect(source).toContain("tableRect.right - bodyRect.left + sideGap");
    expect(source).not.toContain("tableRect.top - bodyRect.top - 34");
  });

  it("moves the table overlay below wide tables instead of covering the last column", () => {
    expect(source).toContain("const hasRightSpace = tableRect.right - bodyRect.left + sideGap + toolsWidth <= bodyRect.width - minInset");
    expect(source).toContain("hasRightSpace ? tableRect.top - bodyRect.top + minInset : tableRect.bottom - bodyRect.top + sideGap");
    expect(source).toContain("hasRightSpace ? tableRect.right - bodyRect.left + sideGap : tableRect.left - bodyRect.left");
    expect(source).not.toContain("Math.min(tableRect.right - bodyRect.left + sideGap, maxLeft)");
  });

  it("resyncs editor content when an external MCP refresh updates the current note", () => {
    expect(source).toContain("notes.externalSyncVersion");
    expect(source).toContain("syncEditorContent");
  });
});
