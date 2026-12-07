import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

describe("MCP access panel", () => {
  const source = readFileSync(resolve(__dirname, "MCPAccessPanel.vue"), "utf8");

  it("renders access mode controls and Codex setup text", () => {
    expect(source).toContain("accessModes");
    expect(source).toContain("disabled");
    expect(source).toContain("read_only");
    expect(source).toContain("read_write");
    expect(source).toContain("codexCommand");
    expect(source).toContain("configSnippet");
    expect(source).toContain("AI 客户端接入");
    expect(source).toContain("访问模式");
    expect(source).toContain("关闭");
    expect(source).toContain("只读");
    expect(source).toContain("读写");
    expect(source).toContain("复制");
    expect(source).toContain("已复制");
    expect(source).toContain("Codex 命令");
    expect(source).not.toContain(">AI client access<");
    expect(source).not.toContain(">Access mode<");
    expect(source).not.toContain(">Copy<");
  });

  it("renders recent audit events", () => {
    expect(source).toContain("auditEvents");
    expect(source).toContain("toolName");
    expect(source).toContain("resultStatus");
    expect(source).toContain("rejectionReason");
    expect(source).toContain("最近 AI 写入");
    expect(source).toContain("暂无 AI 写入记录");
    expect(source).toContain("formatResultStatus");
    expect(source).not.toContain("Recent AI writes");
    expect(source).not.toContain("No AI write events yet.");
  });
});
