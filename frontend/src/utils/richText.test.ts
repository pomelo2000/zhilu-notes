import { describe, expect, it } from "vitest";
import { editorHtmlFromContent, insertionHtmlForBlock, plainTextFromRichText, sanitizeRichTextHtml } from "./richText";

describe("rich text helpers", () => {
  it("converts plain note content into safe editor paragraphs", () => {
    expect(editorHtmlFromContent("第一行\n第二行 <重点>")).toBe("<p>第一行</p><p>第二行 &lt;重点&gt;</p>");
  });

  it("auto-links web addresses in editor content", () => {
    expect(editorHtmlFromContent("链接 https://example.com/docs")).toBe(
      '<p>链接 <a href="https://example.com/docs" target="_blank" rel="noopener noreferrer">https://example.com/docs</a></p>',
    );
    expect(sanitizeRichTextHtml("<p>https://example.com/docs</p>")).toBe(
      '<p><a href="https://example.com/docs" target="_blank" rel="noopener noreferrer">https://example.com/docs</a></p>',
    );
  });

  it("renders markdown image references from AI-written content", () => {
    expect(editorHtmlFromContent("![图1](https://example.com/screen.png)")).toBe(
      '<p><img src="https://example.com/screen.png" alt="图1"></p>',
    );
    expect(editorHtmlFromContent("[图2：Notes 应用界面截图](C:/Users/Example/Desktop/screen.png)")).toBe(
      '<p><img src="file:///C:/Users/Example/Desktop/screen.png" alt="图2：Notes 应用界面截图"></p>',
    );
  });

  it("sanitizes rich text html before saving it", () => {
    expect(
      sanitizeRichTextHtml('<h1 onclick="alert(1)">标题</h1><script>alert(1)</script><p><a href="javascript:alert(1)">链接</a></p>'),
    ).toBe("<h1>标题</h1><p><a>链接</a></p>");
  });

  it("extracts readable plain text for note list excerpts", () => {
    expect(plainTextFromRichText("<h1>标题</h1><p>正文 <strong>重点</strong></p><ul><li>任务</li></ul>")).toBe(
      "标题 正文 重点 任务",
    );
  });

  it("keeps checklist task text readable", () => {
    expect(plainTextFromRichText('<p><label class="checklist-line"><input type="checkbox" checked> <span>整理资料</span></label></p>')).toBe(
      "整理资料",
    );
  });
  it("builds safe table and code block insertion html", () => {
    expect(insertionHtmlForBlock("table")).toBe(
      '<table><tbody><tr><th>标题</th><th>标题</th><th>标题</th></tr><tr><td><br></td><td><br></td><td><br></td></tr><tr><td><br></td><td><br></td><td><br></td></tr></tbody></table><p><br></p>',
    );
    expect(insertionHtmlForBlock("table", { rows: 2, columns: 4 })).toBe(
      '<table><tbody><tr><th>标题</th><th>标题</th><th>标题</th><th>标题</th></tr><tr><td><br></td><td><br></td><td><br></td><td><br></td></tr></tbody></table><p><br></p>',
    );
    expect(insertionHtmlForBlock("table", { rows: 0, columns: 50 })).toBe(
      '<table><tbody><tr><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th><th>标题</th></tr></tbody></table><p><br></p>',
    );
    expect(insertionHtmlForBlock("code")).toBe("<pre><code>// code</code></pre><p><br></p>");
  });
});
