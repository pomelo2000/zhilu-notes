import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

describe("editor list styles", () => {
  const css = readFileSync(resolve(__dirname, "style.css"), "utf8");

  it("restores visible markers for rich text bullet and numbered lists", () => {
    expect(css).toMatch(/\.content-editor\s+ul\s*\{[^}]*list-style(?:-type)?:\s*disc\b/s);
    expect(css).toMatch(/\.content-editor\s+ol\s*\{[^}]*list-style(?:-type)?:\s*decimal\b/s);
  });

  it("keeps note tags docked below the scrollable editor content", () => {
    expect(css).toMatch(/\.editor-body\s*\{[^}]*overflow:\s*hidden\b/s);
    expect(css).toMatch(/\.content-editor\s*\{[^}]*flex:\s*1\b[^}]*overflow-y:\s*auto\b/s);
    expect(css).toMatch(/\.tag-panel\s*\{[^}]*flex:\s*0\s+0\s+auto\b/s);
  });

  it("prevents horizontal scrolling in the note content editor", () => {
    expect(css).toMatch(/\.content-editor\s*\{[^}]*overflow-x:\s*hidden\b/s);
    expect(css).toMatch(/\.content-editor\s*\{[^}]*overflow-wrap:\s*anywhere\b/s);
    expect(css).toMatch(/\.content-editor\s+img,\s*\.content-editor\s+video,\s*\.content-editor\s+table\s*\{[^}]*max-width:\s*100%/s);
  });

  it("lays out multiple note list tags and inserted code/table blocks", () => {
    expect(css).toMatch(/\.list-title-meta\s*\{[^}]*display:\s*flex\b/s);
    expect(css).toMatch(/\.row-tags\s*\{[^}]*flex-wrap:\s*wrap\b/s);
    expect(css).toMatch(/\.table-hover-tools\s*\{[^}]*position:\s*absolute\b/s);
    expect(css).toMatch(/\.content-editor\s+pre\s*\{[^}]*white-space:\s*pre-wrap\b/s);
    expect(css).toMatch(/\.content-editor\s+th,\s*\.content-editor\s+td\s*\{/s);
  });

  it("limits note list excerpts to two visual lines", () => {
    expect(css).toMatch(/\.excerpt\s*\{[^}]*display:\s*-webkit-box\b/s);
    expect(css).toMatch(/\.excerpt\s*\{[^}]*max-height:\s*40px\b/s);
    expect(css).toMatch(/\.excerpt\s*\{[^}]*-webkit-line-clamp:\s*2\b/s);
    expect(css).toMatch(/\.excerpt\s*\{[^}]*-webkit-box-orient:\s*vertical\b/s);
    expect(css).toMatch(/\.excerpt\s*\{[^}]*overflow:\s*hidden\b/s);
  });

  it("uses the hover background for unselected note rows by default", () => {
    expect(css).toMatch(/\.note-row\s*\{[^}]*background:\s*#f4f7f5\b/s);
    expect(css).toMatch(/\.note-row:hover\s*\{[^}]*background:\s*#f4f7f5\b/s);
  });

  it("styles note drag sorting states", () => {
    expect(css).toMatch(/\.note-reorder-move\s*\{[^}]*transition:\s*transform\b/s);
    expect(css).toMatch(/\.note-drag-handle\s*\{[^}]*cursor:\s*grab\b/s);
    expect(css).toMatch(/\.note-row\.dragging\s*\{[^}]*background:\s*#dff3ea\b/s);
    expect(css).toMatch(/\.note-row\.drag-over::after\s*\{[^}]*background:\s*#2a9d70\b/s);
    expect(css).toMatch(/body\.is-note-dragging,\s*body\.is-note-dragging\s+\*\s*\{[^}]*cursor:\s*grabbing\s*!important\b/s);
  });

  it("uses a real local overview instead of the unused storage meter", () => {
    expect(css).toMatch(/\.local-overview\s*\{/s);
    expect(css).toMatch(/\.overview-grid\s*\{/s);
    expect(css).not.toContain(".storage");
    expect(css).not.toContain(".bar");
  });
});
