import { describe, expect, it } from "vitest";
import { fallbackClient } from "./client";

describe("fallbackClient MCP access", () => {
  it("exposes MCP settings, setup instructions, and audit events", async () => {
    const client = fallbackClient();

    expect(await client.mcpSettings()).toMatchObject({ accessMode: "read_only" });
    expect((await client.mcpSetupInstructions()).codexCommand).toContain("codex mcp add zhilu-notes");

    const updated = await client.updateMCPAccessMode("read_write");
    expect(updated.accessMode).toBe("read_write");

    const events = await client.recentMCPAuditEvents(10);
    expect(events[0]).toMatchObject({ toolName: "notes.update_note", resultStatus: "success" });
  });
});
