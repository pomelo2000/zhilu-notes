const blockBreakPattern = /<\/(?:p|div|h[1-6]|li|blockquote)>/gi;
const tagPattern = /<[^>]*>/g;
const htmlTagPattern = /<\/?[a-z][\s\S]*>/i;
const urlPattern = /https?:\/\/[^\s<>"']+/gi;
const markdownImagePattern = /^!\[([^\]]*)\]\(([^)]+)\)$/;
const markdownLinkPattern = /^\[([^\]]+)\]\(([^)]+)\)$/;
const imageExtensionPattern = /\.(?:png|jpe?g|gif|webp|svg|bmp|avif)(?:[?#].*)?$/i;
const windowsDrivePathPattern = /^[a-zA-Z]:[\\/]/;
const defaultTableRows = 3;
const defaultTableColumns = 3;
const maxTableRows = 20;
const maxTableColumns = 12;

const entityMap: Record<string, string> = {
  "&amp;": "&",
  "&lt;": "<",
  "&gt;": ">",
  "&quot;": "\"",
  "&#39;": "'",
  "&nbsp;": " ",
};

export function editorHtmlFromContent(content: string) {
  const value = content.trim();
  if (!value) {
    return "<p><br></p>";
  }
  if (htmlTagPattern.test(value)) {
    return sanitizeRichTextHtml(value);
  }
  return value
    .split(/\r?\n/)
    .map((line) => plainLineToEditorHtml(line))
    .join("");
}

export function sanitizeRichTextHtml(html: string) {
  const sanitized = html
    .replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, "")
    .replace(/<style[\s\S]*?>[\s\S]*?<\/style>/gi, "")
    .replace(/\s+on[a-z]+\s*=\s*"[^"]*"/gi, "")
    .replace(/\s+on[a-z]+\s*=\s*'[^']*'/gi, "")
    .replace(/\s+on[a-z]+\s*=\s*[^\s>]+/gi, "")
    .replace(/\s+(href|src)\s*=\s*"javascript:[^"]*"/gi, "")
    .replace(/\s+(href|src)\s*=\s*'javascript:[^']*'/gi, "")
    .replace(/\s+(href|src)\s*=\s*javascript:[^\s>]+/gi, "")
    .trim();
  return linkifyHtmlText(sanitized);
}

export function plainTextFromRichText(value: string) {
  return decodeHtmlEntities(
    value
      .replace(blockBreakPattern, " ")
      .replace(/<br\s*\/?>/gi, " ")
      .replace(tagPattern, "")
      .replace(/\s+/g, " ")
      .trim(),
  );
}

export function insertionHtmlForBlock(type: "table" | "code", options: { rows?: number; columns?: number } = {}) {
  if (type === "table") {
    const rows = normalizeTableSize(options.rows, defaultTableRows, 1, maxTableRows);
    const columns = normalizeTableSize(options.columns, defaultTableColumns, 1, maxTableColumns);
    const tableRows = Array.from({ length: rows }, (_, index) => `<tr>${tableCellsHtml(columns, index === 0 ? "th" : "td")}</tr>`);
    return `<table><tbody>${tableRows.join("")}</tbody></table><p><br></p>`;
  }
  return "<pre><code>// code</code></pre><p><br></p>";
}

export function tableCellsHtml(count: number, tagName: "td" | "th" = "td") {
  const size = normalizeTableSize(count, defaultTableColumns, 1, maxTableColumns);
  const content = tagName === "th" ? "标题" : "<br>";
  return Array.from({ length: size }, () => `<${tagName}>${content}</${tagName}>`).join("");
}

function normalizeTableSize(value: number | undefined, fallback: number, min: number, max: number) {
  if (typeof value !== "number" || !Number.isFinite(value)) {
    return fallback;
  }
  return Math.min(max, Math.max(min, Math.trunc(value)));
}

function escapeHtml(value: string) {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function escapeAttribute(value: string) {
  return escapeHtml(value);
}

function plainLineToEditorHtml(line: string) {
  const media = markdownImageLineMarkup(line.trim());
  if (media) {
    return `<p>${media}</p>`;
  }
  return `<p>${line.trim() ? linkifyPlainText(line) : "<br>"}</p>`;
}

function markdownImageLineMarkup(line: string) {
  const imageMatch = line.match(markdownImagePattern);
  if (imageMatch) {
    return imageMarkup(imageMatch[2], imageMatch[1]);
  }

  const linkMatch = line.match(markdownLinkPattern);
  if (linkMatch && isImageSource(linkMatch[2])) {
    return imageMarkup(linkMatch[2], linkMatch[1]);
  }
  return "";
}

function imageMarkup(rawSource: string, rawAlt: string) {
  const source = normalizeImageSource(rawSource);
  if (!source) {
    return "";
  }
  return `<img src="${escapeAttribute(source)}" alt="${escapeAttribute(rawAlt.trim())}">`;
}

function normalizeImageSource(rawSource: string) {
  const source = stripMarkdownUrlWrapper(rawSource.trim());
  if (!isImageSource(source) || hasUnsafeImageProtocol(source)) {
    return "";
  }
  const normalized = source.replace(/\\/g, "/");
  if (windowsDrivePathPattern.test(source)) {
    return `file:///${normalized}`;
  }
  return normalized;
}

function stripMarkdownUrlWrapper(value: string) {
  const angleWrapped = value.match(/^<(.+)>$/);
  if (angleWrapped) {
    return angleWrapped[1].trim();
  }
  const quoteWrapped = value.match(/^(['"])(.+)\1$/);
  return quoteWrapped ? quoteWrapped[2].trim() : value;
}

function isImageSource(value: string) {
  return imageExtensionPattern.test(value);
}

function hasUnsafeImageProtocol(value: string) {
  if (windowsDrivePathPattern.test(value)) {
    return false;
  }
  const protocol = value.match(/^([a-z][a-z0-9+.-]*):/i)?.[1].toLowerCase();
  return Boolean(protocol && protocol !== "http" && protocol !== "https" && protocol !== "file");
}

function linkifyPlainText(value: string) {
  let output = "";
  let cursor = 0;
  for (const match of value.matchAll(urlPattern)) {
    const index = match.index ?? 0;
    const { url, trailing } = splitTrailingPunctuation(match[0]);
    output += escapeHtml(value.slice(cursor, index));
    output += linkMarkup(url, escapeHtml(url));
    output += escapeHtml(trailing);
    cursor = index + match[0].length;
  }
  output += escapeHtml(value.slice(cursor));
  return output;
}

function linkifyHtmlText(value: string) {
  let output = "";
  let cursor = 0;
  let insideAnchor = false;
  for (const match of value.matchAll(tagPattern)) {
    const index = match.index ?? 0;
    const tag = match[0];
    const text = value.slice(cursor, index);
    output += insideAnchor ? text : linkifyHtmlSegment(text);
    output += tag;
    if (/^<\s*a\b/i.test(tag)) {
      insideAnchor = true;
    } else if (/^<\s*\/\s*a\s*>/i.test(tag)) {
      insideAnchor = false;
    }
    cursor = index + tag.length;
  }
  const tail = value.slice(cursor);
  output += insideAnchor ? tail : linkifyHtmlSegment(tail);
  return output;
}

function linkifyHtmlSegment(value: string) {
  return value.replace(urlPattern, (match) => {
    const { url, trailing } = splitTrailingPunctuation(match);
    return `${linkMarkup(decodeHtmlEntities(url), url)}${trailing}`;
  });
}

function linkMarkup(href: string, label: string) {
  return `<a href="${escapeAttribute(href)}" target="_blank" rel="noopener noreferrer">${label}</a>`;
}

function splitTrailingPunctuation(value: string) {
  const match = value.match(/^(.+?)([.,!?;:)\]}，。！？；：、]*)$/);
  return {
    url: match?.[1] ?? value,
    trailing: match?.[2] ?? "",
  };
}

function decodeHtmlEntities(value: string) {
  return value.replace(/&(amp|lt|gt|quot|#39|nbsp);/g, (entity) => entityMap[entity] ?? entity);
}
