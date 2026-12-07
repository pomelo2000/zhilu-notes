<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useNotesStore } from "@/stores/notes";
import { useTaxonomyStore } from "@/stores/taxonomy";
import { useWorkspaceStore } from "@/stores/workspace";
import { editorHtmlFromContent, insertionHtmlForBlock, sanitizeRichTextHtml, tableCellsHtml } from "@/utils/richText";

const notes = useNotesStore();
const taxonomy = useTaxonomyStore();
const workspace = useWorkspaceStore();
const note = computed(() => notes.currentNote);
const editor = ref<HTMLElement | null>(null);
const editorBody = ref<HTMLElement | null>(null);
const evernoteFileInput = ref<HTMLInputElement | null>(null);
const activeFormat = ref<"paragraph" | "heading1" | "heading2" | "bullet" | "numbered" | "quote">("paragraph");
const importingEvernote = ref(false);
const importStatus = ref("");
const importState = ref<"idle" | "pending" | "saved" | "error">("idle");
const availableTags = computed(() => taxonomy.tags);
const activeTable = ref<HTMLTableElement | null>(null);
const tableToolsPosition = ref({ top: 0, left: 0 });
let savedEditorRange: Range | null = null;

const tableToolsVisible = computed(() => activeTable.value !== null);
const tableToolsStyle = computed(() => ({
  top: `${tableToolsPosition.value.top}px`,
  left: `${tableToolsPosition.value.left}px`,
}));
const canRemoveTableRow = computed(() => (activeTable.value?.rows.length ?? 0) > 1);
const canRemoveTableColumn = computed(() => (activeTable.value ? tableColumnCount(activeTable.value) > 1 : false));
const notebookName = computed(() => {
  return taxonomy.notebooks.find((item) => item.id === workspace.selectedNotebookId)?.name ?? "全部笔记";
});

const saveStatusLabel = computed(() => {
  if (notes.saveState === "pending") {
    return "保存中";
  }
  if (notes.saveState === "saved") {
    return "已保存";
  }
  if (notes.saveState === "error") {
    return "保存失败";
  }
  return "未修改";
});

function updateTitle(value: string) {
  notes.queueSave({ title: value });
}

function updateContent(value: string) {
  notes.queueSave({ content: value });
}

function syncEditorContent() {
  if (!editor.value || !note.value) {
    return;
  }
  const normalized = editorHtmlFromContent(note.value.content);
  if (editor.value.innerHTML !== normalized) {
    editor.value.innerHTML = normalized;
  }
}

function handleEditorInput() {
  if (!editor.value) {
    return;
  }
  saveEditorSelection();
  updateActiveTableFromSelection();
  updateContent(sanitizeRichTextHtml(editor.value.innerHTML));
}

function handleEditorChange(event: Event) {
  const target = event.target;
  if (target instanceof HTMLInputElement && target.type === "checkbox") {
    if (target.checked) {
      target.setAttribute("checked", "");
    } else {
      target.removeAttribute("checked");
    }
    handleEditorInput();
  }
}

function handleEditorClick(event: MouseEvent) {
  updateActiveTableFromTarget(event.target instanceof Node ? event.target : null);
  saveEditorSelection();
  const target = event.target instanceof Element ? event.target.closest("a[href]") : null;
  if (!(target instanceof HTMLAnchorElement)) {
    return;
  }
  const href = target.getAttribute("href") ?? "";
  if (!/^(https?:\/\/|mailto:)/i.test(href)) {
    return;
  }
  event.preventDefault();
  window.open(href, "_blank", "noopener,noreferrer");
}

function handleEditorMouseMove(event: MouseEvent) {
  const hoveredTable = closestEditorTable(event.target instanceof Node ? event.target : null);
  if (hoveredTable) {
    activeTable.value = hoveredTable;
    updateTableToolsPosition();
  }
}

function applyInline(command: "bold" | "italic") {
  restoreEditorSelection();
  document.execCommand(command);
  editor.value?.focus();
  handleEditorInput();
}

function applyBlock(type: "paragraph" | "heading1" | "heading2" | "bullet" | "numbered" | "quote") {
  if (!editor.value) {
    return;
  }
  restoreEditorSelection();
  if (type === "heading1") {
    document.execCommand("formatBlock", false, "h1");
  } else if (type === "heading2") {
    document.execCommand("formatBlock", false, "h2");
  } else if (type === "quote") {
    document.execCommand("formatBlock", false, "blockquote");
  } else if (type === "bullet") {
    document.execCommand("insertUnorderedList");
  } else if (type === "numbered") {
    document.execCommand("insertOrderedList");
  } else {
    document.execCommand("formatBlock", false, "p");
  }
  activeFormat.value = type;
  handleEditorInput();
}

function insertDivider() {
  restoreEditorSelection();
  document.execCommand("insertHorizontalRule");
  handleEditorInput();
}

function toggleChecklistLine() {
  restoreEditorSelection();
  document.execCommand(
    "insertHTML",
    false,
    '<p><label class="checklist-line"><input type="checkbox" data-checklist="true"> <span>新任务</span></label></p>',
  );
  activeFormat.value = "paragraph";
  handleEditorInput();
}

function insertRichBlock(type: "code") {
  restoreEditorSelection();
  document.execCommand("insertHTML", false, insertionHtmlForBlock(type));
  activeFormat.value = "paragraph";
  handleEditorInput();
}

function insertTable() {
  restoreEditorSelection();
  document.execCommand("insertHTML", false, insertionHtmlForBlock("table"));
  activeFormat.value = "paragraph";
  handleEditorInput();
}

function appendTableRow() {
  const table = currentEditorTable();
  if (!table) {
    return;
  }
  const tbody = table.tBodies[0] ?? table.createTBody();
  const row = tbody.insertRow(-1);
  row.innerHTML = tableCellsHtml(tableColumnCount(table), "td");
  activeTable.value = table;
  focusTableCell(row.cells[0]);
  updateTableToolsPosition();
  handleEditorInput();
}

function appendTableColumn() {
  const table = currentEditorTable();
  if (!table) {
    return;
  }
  const rows = Array.from(table.rows);
  if (rows.length === 0) {
    appendTableRow();
    return;
  }
  let focusCell: HTMLTableCellElement | null = null;
  rows.forEach((row, index) => {
    const cell = document.createElement(index === 0 ? "th" : "td");
    cell.innerHTML = index === 0 ? "标题" : "<br>";
    row.appendChild(cell);
    if (!focusCell && index > 0) {
      focusCell = cell;
    }
  });
  activeTable.value = table;
  focusTableCell(focusCell ?? rows[0].cells[rows[0].cells.length - 1]);
  updateTableToolsPosition();
  handleEditorInput();
}

function removeTableRow() {
  const table = currentEditorTable();
  if (!table || table.rows.length <= 1) {
    return;
  }
  const rows = Array.from(table.rows);
  const selectedRow = closestEditorCell(document.getSelection()?.anchorNode ?? null)?.parentElement;
  const row = selectedRow instanceof HTMLTableRowElement && table.contains(selectedRow) ? selectedRow : rows[rows.length - 1];
  const nextIndex = Math.max(0, rows.indexOf(row) - 1);
  row.remove();
  activeTable.value = table;
  const nextRows = Array.from(table.rows);
  focusTableCell(nextRows[Math.min(nextIndex, nextRows.length - 1)]?.cells[0]);
  updateTableToolsPosition();
  handleEditorInput();
}

function removeTableColumn() {
  const table = currentEditorTable();
  if (!table || tableColumnCount(table) <= 1) {
    return;
  }
  const selectedCell = closestEditorCell(document.getSelection()?.anchorNode ?? null);
  const columnIndex = selectedCell && table.contains(selectedCell) ? selectedCell.cellIndex : tableColumnCount(table) - 1;
  Array.from(table.rows).forEach((row) => {
    const cell = row.cells[Math.min(columnIndex, row.cells.length - 1)];
    cell?.remove();
  });
  activeTable.value = table;
  const focusRow = table.rows[Math.min(selectedCell?.parentElement instanceof HTMLTableRowElement ? selectedCell.parentElement.rowIndex : 1, table.rows.length - 1)];
  focusTableCell(focusRow?.cells[Math.min(columnIndex, Math.max(0, focusRow.cells.length - 1))]);
  updateTableToolsPosition();
  handleEditorInput();
}

function updateActiveTableFromTarget(target: Node | null) {
  activeTable.value = closestEditorTable(target);
  updateTableToolsPosition();
}

function updateActiveTableFromSelection() {
  updateActiveTableFromTarget(document.getSelection()?.anchorNode ?? null);
  saveEditorSelection();
}

function closestEditorTable(target: Node | null) {
  const element = target instanceof Element ? target : target?.parentElement;
  const table = element?.closest("table") ?? null;
  return table instanceof HTMLTableElement && editor.value?.contains(table) ? table : null;
}

function closestEditorCell(target: Node | null) {
  const element = target instanceof Element ? target : target?.parentElement;
  const cell = element?.closest("td, th") ?? null;
  return cell instanceof HTMLTableCellElement && activeTable.value?.contains(cell) ? cell : null;
}

function currentEditorTable() {
  return activeTable.value ?? closestEditorTable(document.getSelection()?.anchorNode ?? null);
}

function saveEditorSelection() {
  if (!editor.value) {
    return;
  }
  const selection = document.getSelection();
  if (!selection || selection.rangeCount === 0) {
    return;
  }
  const range = selection.getRangeAt(0);
  if (editor.value.contains(range.commonAncestorContainer)) {
    savedEditorRange = range.cloneRange();
  }
}

function restoreEditorSelection() {
  editor.value?.focus();
  if (!savedEditorRange) {
    return;
  }
  const selection = document.getSelection();
  selection?.removeAllRanges();
  selection?.addRange(savedEditorRange);
}

function focusTableCell(cell: HTMLTableCellElement | undefined | null) {
  if (!cell) {
    return;
  }
  editor.value?.focus();
  const range = document.createRange();
  range.selectNodeContents(cell);
  range.collapse(false);
  const selection = document.getSelection();
  selection?.removeAllRanges();
  selection?.addRange(range);
  savedEditorRange = range.cloneRange();
}

function tableColumnCount(table: HTMLTableElement) {
  return Math.max(1, ...Array.from(table.rows).map((row) => row.cells.length));
}

function updateTableToolsPosition() {
  if (!activeTable.value || !editorBody.value) {
    return;
  }
  const tableRect = activeTable.value.getBoundingClientRect();
  const bodyRect = editorBody.value.getBoundingClientRect();
  const toolsWidth = 190;
  const sideGap = 12;
  const minInset = 6;
  const maxLeft = Math.max(minInset, bodyRect.width - toolsWidth);
  const hasRightSpace = tableRect.right - bodyRect.left + sideGap + toolsWidth <= bodyRect.width - minInset;
  const nextTop = hasRightSpace ? tableRect.top - bodyRect.top + minInset : tableRect.bottom - bodyRect.top + sideGap;
  const nextLeft = hasRightSpace ? tableRect.right - bodyRect.left + sideGap : tableRect.left - bodyRect.left;
  tableToolsPosition.value = {
    top: Math.max(minInset, nextTop),
    left: Math.max(minInset, Math.min(nextLeft, maxLeft)),
  };
}

async function toggleTag(tagId: number) {
  const tag = taxonomy.tags.find((item) => item.id === tagId);
  if (tag) {
    await notes.toggleTag(tag);
  }
}

function hasTag(tagId: number) {
  return note.value?.tags.some((tag) => tag.id === tagId) ?? false;
}

async function archiveCurrentNote() {
  if (note.value) {
    await notes.archiveNote(note.value.id);
  }
}

function chooseEvernoteFile() {
  if (!importingEvernote.value) {
    evernoteFileInput.value?.click();
  }
}

async function importEvernoteFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) {
    return;
  }

  importingEvernote.value = true;
  importState.value = "pending";
  importStatus.value = "导入中";
  try {
    const result = await notes.importEvernote({
      notebookId: workspace.selectedNotebookId || note.value?.notebookId || 0,
      fileName: file.name,
      content: await file.text(),
    });
    await taxonomy.load();
    workspace.selectNotebook(result.notebookId);
    workspace.selectNote(result.notes[0]?.id ?? notes.currentNote?.id ?? 0);
    importState.value = "saved";
    importStatus.value = `已导入 ${result.importedCount} 条`;
  } catch (error) {
    importState.value = "error";
    importStatus.value = error instanceof Error ? error.message : "导入失败";
  } finally {
    importingEvernote.value = false;
  }
}

watch(
  () => [note.value?.id, notes.externalSyncVersion],
  async () => {
    await nextTick();
    syncEditorContent();
  },
  { immediate: true },
);
</script>

<template>
  <section v-if="note" class="editor-workspace">
    <div class="editor-toolbar">
      <div class="toolbar-path">
        <span>{{ notebookName }}</span>
        <i></i>
        <span>富文本编辑</span>
        <span class="save-status" :class="notes.saveState">{{ saveStatusLabel }}</span>
        <span v-if="importStatus" class="save-status" :class="importState">{{ importStatus }}</span>
      </div>
      <div class="toolbar-actions" aria-label="格式工具">
        <button type="button" aria-label="加粗" title="加粗" @click="applyInline('bold')">B</button>
        <button type="button" aria-label="斜体" title="斜体" @click="applyInline('italic')"><em>I</em></button>
        <button
          type="button"
          :class="{ active: activeFormat === 'heading1' }"
          aria-label="一级标题"
          title="一级标题"
          @click="applyBlock('heading1')"
        >
          H1
        </button>
        <button
          type="button"
          :class="{ active: activeFormat === 'heading2' }"
          aria-label="二级标题"
          title="二级标题"
          @click="applyBlock('heading2')"
        >
          H2
        </button>
        <button
          type="button"
          :class="{ active: activeFormat === 'bullet' }"
          aria-label="项目符号"
          title="项目符号"
          @click="applyBlock('bullet')"
        >
          •
        </button>
        <button
          type="button"
          :class="{ active: activeFormat === 'numbered' }"
          aria-label="编号列表"
          title="编号列表"
          @click="applyBlock('numbered')"
        >
          1.
        </button>
        <button
          type="button"
          :class="{ active: activeFormat === 'quote' }"
          aria-label="引用"
          title="引用"
          @click="applyBlock('quote')"
        >
          ”
        </button>
        <button
          type="button"
          :class="{ active: activeFormat === 'paragraph' }"
          aria-label="正文段落"
          title="正文段落"
          @click="applyBlock('paragraph')"
        >
          ¶
        </button>
        <button type="button" aria-label="任务模板" title="任务模板" @mousedown.prevent @click="toggleChecklistLine">☑</button>
        <button type="button" aria-label="插入表格" title="插入表格" @mousedown.prevent @click="insertTable">表</button>
        <button type="button" aria-label="插入代码块" title="插入代码块" @mousedown.prevent @click="insertRichBlock('code')">&lt;/&gt;</button>
        <button type="button" aria-label="分割线" title="分割线" @click="insertDivider">—</button>
        <button type="button" aria-label="导入笔记文件" title="导入 .enex / .md / .txt / .html" :disabled="importingEvernote" @click="chooseEvernoteFile">
          导入
        </button>
        <button type="button" class="danger" aria-label="归档当前笔记" title="归档当前笔记" @click="archiveCurrentNote">
          <svg aria-hidden="true" viewBox="0 0 24 24">
            <path d="M4 4h16v5H4V4Zm2 7h12v9H6v-9Zm3 2v2h6v-2H9Z" />
          </svg>
        </button>
        <input
          ref="evernoteFileInput"
          class="hidden-file-input"
          type="file"
          accept=".enex,.md,.markdown,.txt,.html,.htm,application/xml,text/xml,text/markdown,text/plain,text/html"
          aria-label="导入笔记文件"
          @change="importEvernoteFile"
        />
      </div>
    </div>
    <article ref="editorBody" class="editor-body">
      <input class="title-input" :value="note.title" aria-label="笔记标题" @input="updateTitle(($event.target as HTMLInputElement).value)" />
      <div v-if="tableToolsVisible" class="table-hover-tools" :style="tableToolsStyle" aria-label="表格行列工具" @mousedown.prevent @click.stop>
        <button type="button" aria-label="增加一行" title="增加一行" @click="appendTableRow">+行</button>
        <button type="button" aria-label="删除一行" title="删除一行" :disabled="!canRemoveTableRow" @click="removeTableRow">-行</button>
        <button type="button" aria-label="增加一列" title="增加一列" @click="appendTableColumn">+列</button>
        <button type="button" aria-label="删除一列" title="删除一列" :disabled="!canRemoveTableColumn" @click="removeTableColumn">-列</button>
      </div>
      <div
        ref="editor"
        class="content-editor"
        aria-label="笔记正文"
        contenteditable="true"
        @input="handleEditorInput"
        @change="handleEditorChange"
        @click="handleEditorClick"
        @focus="updateActiveTableFromSelection"
        @keyup="updateActiveTableFromSelection"
        @mousemove="handleEditorMouseMove"
        @mouseup="updateActiveTableFromSelection"
        @scroll="updateTableToolsPosition"
      ></div>
      <div class="tag-panel" aria-label="笔记标签">
        <div class="tag-panel-header">
          <span>当前笔记标签</span>
        </div>
        <div class="tag-strip">
          <div v-for="tag in availableTags" :key="tag.id" class="tag-item" :style="{ '--tag-color': tag.color }">
            <button type="button" class="tag-chip" :class="{ selected: hasTag(tag.id) }" @click="toggleTag(tag.id)">
              <span class="tag-swatch"></span>
              {{ tag.name }}
            </button>
          </div>
        </div>
      </div>
    </article>
  </section>
</template>
