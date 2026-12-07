<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useNotesStore } from "@/stores/notes";
import { useTaxonomyStore } from "@/stores/taxonomy";
import type { Note } from "@/stores/types";
import { useWorkspaceStore } from "@/stores/workspace";
import { plainTextFromRichText } from "@/utils/richText";
import { formatNoteTimestamp } from "@/utils/time";

const notes = useNotesStore();
const taxonomy = useTaxonomyStore();
const workspace = useWorkspaceStore();
const searchInput = ref<HTMLInputElement | null>(null);
const noteListRef = ref<HTMLElement | null>(null);
const draggingNoteId = ref(0);
const dragOverNoteId = ref(0);
const dragOverPlacement = ref<"before" | "after">("before");
const noteOrderChanged = ref(false);
const noteOrderSaving = ref(false);
let noteDragPointerId = 0;

const selectedTag = computed(() => taxonomy.tags.find((item) => item.id === workspace.selectedTagId));
const selectedNotebook = computed(() => taxonomy.notebooks.find((item) => item.id === workspace.selectedNotebookId));
const canRenameNotebook = computed(() => workspace.selectedNotebookId !== 0 && workspace.selectedTagId === 0);

const panelLabel = computed(() => {
  if (workspace.selectedTagId) {
    return "标签筛选";
  }
  if (workspace.selectedNotebookId === 0) {
    return "全部笔记";
  }
  return "笔记本";
});

const panelTitle = computed(() => {
  if (selectedTag.value) {
    return selectedTag.value.name;
  }
  if (workspace.selectedNotebookId === 0) {
    return "全部笔记";
  }
  return selectedNotebook.value?.name ?? "笔记本";
});

const noteCountLabel = computed(() => {
  if (canRenameNotebook.value) {
    return notes.notebookCount(workspace.selectedNotebookId);
  }
  return notes.filteredNotes.length;
});

const searchPlaceholder = computed(() => (workspace.selectedNotebookId === 0 ? "跨笔记本搜索" : "在当前笔记本中搜索"));

function excerpt(content: string) {
  return plainTextFromRichText(content);
}

function createdAtLabel(note: Note) {
  return formatNoteTimestamp(note.createdAt || note.updatedAt);
}

async function updateCurrentNotebookName(value: string) {
  const notebook = selectedNotebook.value;
  const name = value.trim();
  if (canRenameNotebook.value && notebook && name && name !== notebook.name) {
    await taxonomy.updateNotebook({
      id: notebook.id,
      name,
      color: notebook.color,
      sortOrder: notebook.sortOrder ?? 0,
    });
  }
}

function selectNote(id: number) {
  notes.select(id);
  workspace.selectNote(id);
}

async function deleteNote(id: number) {
  await notes.deleteNote(id);
}

function startNoteDrag(event: PointerEvent, noteId: number) {
  if (event.button !== 0 || noteOrderSaving.value) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  (event.currentTarget as HTMLElement | null)?.setPointerCapture?.(event.pointerId);
  noteDragPointerId = event.pointerId;
  draggingNoteId.value = noteId;
  dragOverNoteId.value = noteId;
  dragOverPlacement.value = "before";
  noteOrderChanged.value = false;
  document.body.classList.add("is-note-dragging");
  window.addEventListener("pointermove", handleNotePointerMove, { passive: false });
  window.addEventListener("pointerup", finishNoteDrag);
  window.addEventListener("pointercancel", finishNoteDrag);
}

function handleNotePointerMove(event: PointerEvent) {
  if (!draggingNoteId.value || event.pointerId !== noteDragPointerId) {
    return;
  }
  event.preventDefault();
  const targetNoteId = noteIdFromPoint(event.clientX, event.clientY);
  if (targetNoteId) {
    updateNoteDragTarget(targetNoteId);
  }
}

function noteIdFromPoint(x: number, y: number) {
  const element = document.elementFromPoint(x, y);
  const row = element?.closest<HTMLElement>("[data-note-id]");
  if (!row || !noteListRef.value?.contains(row)) {
    return 0;
  }
  return Number(row.dataset.noteId || 0);
}

function updateNoteDragTarget(noteId: number) {
  const sourceNoteId = draggingNoteId.value;
  if (!sourceNoteId || sourceNoteId === noteId || dragOverNoteId.value === noteId) {
    return;
  }
  const visibleNotes = notes.filteredNotes;
  const sourceIndex = visibleNotes.findIndex((note) => note.id === sourceNoteId);
  const targetIndex = visibleNotes.findIndex((note) => note.id === noteId);
  if (sourceIndex < 0 || targetIndex < 0) {
    return;
  }
  dragOverPlacement.value = sourceIndex < targetIndex ? "after" : "before";
  dragOverNoteId.value = noteId;
  if (notes.previewNoteOrder(sourceNoteId, noteId)) {
    noteOrderChanged.value = true;
  }
}

async function finishNoteDrag(event?: PointerEvent) {
  if (event && noteDragPointerId && event.pointerId !== noteDragPointerId) {
    return;
  }
  if (noteOrderSaving.value) {
    return;
  }
  cleanupNoteDragListeners();
  const shouldSave = noteOrderChanged.value;
  resetNoteDrag();
  if (!shouldSave) {
    return;
  }
  noteOrderSaving.value = true;
  try {
    await notes.persistNoteOrder();
  } finally {
    noteOrderSaving.value = false;
  }
}

function resetNoteDrag() {
  draggingNoteId.value = 0;
  dragOverNoteId.value = 0;
  dragOverPlacement.value = "before";
  noteOrderChanged.value = false;
}

function cleanupNoteDragListeners() {
  noteDragPointerId = 0;
  document.body.classList.remove("is-note-dragging");
  window.removeEventListener("pointermove", handleNotePointerMove);
  window.removeEventListener("pointerup", finishNoteDrag);
  window.removeEventListener("pointercancel", finishNoteDrag);
}

onBeforeUnmount(cleanupNoteDragListeners);

defineExpose({
  focusListSearch: () => searchInput.value?.focus(),
});
</script>

<template>
  <aside class="note-list-panel">
    <div class="list-header">
      <div class="list-title-group">
        <div class="list-title-meta">
          <span>{{ panelLabel }}</span>
          <span>{{ noteCountLabel }} 篇</span>
        </div>
        <input
          class="panel-title-input"
          :value="panelTitle"
          :disabled="!canRenameNotebook"
          placeholder="笔记本名称"
          aria-label="笔记本名称"
          @change="updateCurrentNotebookName(($event.target as HTMLInputElement).value)"
          @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
        />
      </div>
    </div>
    <label class="local-search">
      <span>⌕</span>
      <input ref="searchInput" v-model="workspace.listSearch" type="search" :placeholder="searchPlaceholder" aria-label="笔记列表内搜索" />
    </label>
    <div ref="noteListRef" class="note-rows" aria-label="笔记列表">
      <TransitionGroup name="note-reorder" tag="div" class="note-reorder-list">
      <article
        v-for="note in notes.filteredNotes"
        :key="note.id"
        :data-note-id="note.id"
        class="note-row"
        :class="{
          selected: notes.currentNote?.id === note.id,
          dragging: draggingNoteId === note.id,
          'drag-over': dragOverNoteId === note.id && draggingNoteId !== note.id,
          'drag-over-after': dragOverNoteId === note.id && dragOverPlacement === 'after',
        }"
      >
        <span
          class="note-drag-handle"
          role="button"
          tabindex="0"
          aria-label="拖动排序"
          title="拖动排序"
          @pointerdown="startNoteDrag($event, note.id)"
        >
          ☰
        </span>
        <button type="button" class="note-select" @click="selectNote(note.id)">
          <strong>{{ note.title }}</strong>
          <span class="excerpt">{{ excerpt(note.content) }}</span>
          <time class="row-created">{{ createdAtLabel(note) }}</time>
          <span class="row-footer">
            <span v-if="note.tags.length" class="row-tags">
              <span v-for="tag in note.tags" :key="tag.id" class="chip" :style="{ color: tag.color }">{{ tag.name }}</span>
            </span>
          </span>
        </button>
        <button type="button" class="note-delete" :aria-label="`删除 ${note.title}`" title="删除到回收站" @click="deleteNote(note.id)">
          <svg aria-hidden="true" viewBox="0 0 24 24">
            <path d="M8 4h8l1 2h4v2H3V6h4l1-2Zm-2 6h12l-1 10H7L6 10Zm4 2v6h2v-6h-2Zm4 0v6h2v-6h-2Z" />
          </svg>
        </button>
      </article>
      </TransitionGroup>
    </div>
  </aside>
</template>
