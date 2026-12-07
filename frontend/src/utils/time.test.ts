import { describe, expect, it } from "vitest";
import { currentNoteTimestamp, formatNoteTimestamp } from "./time";

describe("time helpers", () => {
  it("formats RFC3339 timestamps to second precision", () => {
    expect(formatNoteTimestamp("2026-06-08T14:51:33Z")).toBe("2026-06-08 14:51:33");
  });

  it("keeps existing display text when value is not RFC3339", () => {
    expect(formatNoteTimestamp("今天 13:20")).toBe("今天 13:20");
  });

  it("creates local RFC3339 timestamps with second precision", () => {
    const value = currentNoteTimestamp(new Date(2026, 5, 8, 14, 51, 33));

    expect(value).toMatch(/^2026-06-08T14:51:33[+-]\d{2}:\d{2}$/);
    expect(formatNoteTimestamp(value)).toBe("2026-06-08 14:51:33");
  });
});
