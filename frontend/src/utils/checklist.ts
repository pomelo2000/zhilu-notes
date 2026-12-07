import type { Note } from "@/stores/types";
import { plainTextFromRichText } from "./richText";

export type ChecklistSource = "html" | "markdown";

export interface ChecklistItem {
  id: string;
  noteId: number;
  notebookId: number;
  noteTitle: string;
  text: string;
  done: boolean;
  source: ChecklistSource;
  sourceIndex: number;
}

const htmlCheckboxPattern =
  /(<input\b(?=[^>]*\btype\s*=\s*["']?checkbox["']?)[^>]*>)([\s\S]*?)(?=<\/(?:label|p|li|div)>|<input\b|$)/gi;

const markdownChecklistPattern = /(^|\n)(\s*(?:[-*+]|\d+\.)\s+\[)( |x|X)(\]\s+[^\n]+)/g;

export function checklistItemsFromNotes(notes: Note[]) {
  return notes.flatMap((note) => checklistItemsFromNote(note));
}

export function checklistItemsFromNote(note: Note): ChecklistItem[] {
  const items: ChecklistItem[] = [];
  let htmlIndex = 0;
  let htmlMatch: RegExpExecArray | null;
  while ((htmlMatch = htmlCheckboxPattern.exec(note.content)) !== null) {
    const text = cleanTaskText(htmlMatch[2]);
    if (text) {
      items.push({
        id: `${note.id}:html:${htmlIndex}`,
        noteId: note.id,
        notebookId: note.notebookId,
        noteTitle: note.title,
        text,
        done: checkboxInputIsChecked(htmlMatch[1]),
        source: "html",
        sourceIndex: htmlIndex,
      });
    }
    htmlIndex += 1;
  }
  htmlCheckboxPattern.lastIndex = 0;

  let markdownIndex = 0;
  let markdownMatch: RegExpExecArray | null;
  while ((markdownMatch = markdownChecklistPattern.exec(note.content)) !== null) {
    const text = markdownMatch[4].replace(/^\]\s+/, "").trim();
    if (text) {
      items.push({
        id: `${note.id}:markdown:${markdownIndex}`,
        noteId: note.id,
        notebookId: note.notebookId,
        noteTitle: note.title,
        text,
        done: markdownMatch[3].toLowerCase() === "x",
        source: "markdown",
        sourceIndex: markdownIndex,
      });
    }
    markdownIndex += 1;
  }
  markdownChecklistPattern.lastIndex = 0;

  return items;
}

export function setChecklistItemDone(content: string, item: Pick<ChecklistItem, "source" | "sourceIndex">, done: boolean) {
  if (item.source === "html") {
    let index = 0;
    return content.replace(htmlCheckboxPattern, (match, inputTag: string, rest: string) => {
      if (index !== item.sourceIndex) {
        index += 1;
        return match;
      }
      index += 1;
      return `${setInputChecked(inputTag, done)}${rest}`;
    });
  }

  let index = 0;
  return content.replace(markdownChecklistPattern, (match, lineStart: string, prefix: string, _mark: string, suffix: string) => {
    if (index !== item.sourceIndex) {
      index += 1;
      return match;
    }
    index += 1;
    return `${lineStart}${prefix}${done ? "x" : " "}${suffix}`;
  });
}

function cleanTaskText(fragment: string) {
  return plainTextFromRichText(fragment).replace(/\s+/g, " ").trim();
}

function checkboxInputIsChecked(inputTag: string) {
  return /\schecked(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+))?/i.test(inputTag);
}

function setInputChecked(inputTag: string, done: boolean) {
  if (!done) {
    return inputTag.replace(/\schecked(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+))?/i, "");
  }
  if (checkboxInputIsChecked(inputTag)) {
    return inputTag;
  }
  return inputTag.replace(/\s*\/?>$/, (ending) => (ending.includes("/") ? " checked />" : " checked>"));
}
