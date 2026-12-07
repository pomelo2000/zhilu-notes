import { describe, expect, it, vi } from "vitest";
import type { MCPAuditEvent } from "@/api/client";
import { createMCPExternalSync } from "./mcpExternalSync";

describe("MCP external sync", () => {
  it("seeds the audit cursor on first check and applies later successful writes", async () => {
    const firstEvent = auditEvent(1, "notes.update_note");
    const secondEvent = auditEvent(2, "notes.patch_note_content");
    const applyWriteEvents = vi.fn().mockResolvedValue(undefined);
    const pollAuditEvents = vi
      .fn<() => Promise<MCPAuditEvent[]>>()
      .mockResolvedValueOnce([firstEvent])
      .mockResolvedValueOnce([secondEvent, firstEvent]);

    const sync = createMCPExternalSync({
      pollAuditEvents,
      applyWriteEvents,
      intervalMs: 1000,
    });

    await sync.checkNow();
    await sync.checkNow();

    expect(applyWriteEvents).toHaveBeenCalledTimes(1);
    expect(applyWriteEvents).toHaveBeenCalledWith([secondEvent]);
  });

  it("ignores rejected audit events", async () => {
    const applyWriteEvents = vi.fn().mockResolvedValue(undefined);
    const pollAuditEvents = vi
      .fn<() => Promise<MCPAuditEvent[]>>()
      .mockResolvedValueOnce([auditEvent(1, "notes.update_note")])
      .mockResolvedValueOnce([{ ...auditEvent(2, "notes.update_note"), resultStatus: "rejected" }]);

    const sync = createMCPExternalSync({
      pollAuditEvents,
      applyWriteEvents,
      intervalMs: 1000,
    });

    await sync.checkNow();
    await sync.checkNow();

    expect(applyWriteEvents).not.toHaveBeenCalled();
  });
});

function auditEvent(id: number, toolName: string): MCPAuditEvent {
  return {
    id,
    clientLabel: "codex",
    toolName,
    targetNoteId: 1,
    summary: "已更新笔记",
    resultStatus: "success",
    rejectionReason: "",
    createdAt: `2026-07-10T22:00:0${id}+08:00`,
  };
}
