<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { useChecklistsStore } from "@/stores/checklists";
import { useNotesStore } from "@/stores/notes";
import { useTaxonomyStore } from "@/stores/taxonomy";
import { useWorkspaceStore } from "@/stores/workspace";

const notes = useNotesStore();
const checklists = useChecklistsStore();
const taxonomy = useTaxonomyStore();
const workspace = useWorkspaceStore();
const managingTags = ref(false);
const newTagName = ref("");
const newTagColor = ref("#2a9d70");
const editingTagId = ref(0);
const editingTagName = ref("");
const editingTagColor = ref("#2a9d70");
const draggingNotebookId = ref(0);
const dragOverNotebookId = ref(0);
const dragOverPlacement = ref<"before" | "after">("before");
const notebookOrderChanged = ref(false);
const notebookOrderSaving = ref(false);
const notebookListRef = ref<HTMLElement | null>(null);
let notebookDragPointerId = 0;

const totalNotes = computed(() => notes.activeNoteCount);
const archivedCount = computed(() => notes.archivedNotes.length);
const trashedCount = computed(() => notes.trashedNotes.length);
const checklistCount = computed(() => checklists.checklists.length);

function notebookCount(notebookId: number) {
  return notes.notebookCount(notebookId);
}

function createNote() {
  const notebookId = workspace.selectedNotebookId || taxonomy.notebooks[0]?.id || 1;
  notes.createRemote(notebookId).then((note) => {
    workspace.selectNotebook(notebookId);
    workspace.selectNote(note.id);
  });
}

async function selectNotesModule() {
  const notebookId = workspace.selectedNotebookId || taxonomy.notebooks[0]?.id || 1;
  await selectNotebook(notebookId);
}

async function selectChecklistModule() {
  workspace.selectModule("checklist");
  await checklists.load();
}

async function selectArchiveModule() {
  workspace.selectModule("archive");
  await notes.loadArchived();
}

async function selectTrashModule() {
  workspace.selectModule("trash");
  await notes.loadTrashed();
}

function selectMCPModule() {
  workspace.selectModule("mcp");
}

async function createNotebook() {
  const notebook = await taxonomy.createNotebook();
  await notes.loadNotebookCounts();
  await selectNotebook(notebook.id);
}

async function createChecklist() {
  const checklist = await checklists.createChecklist();
  workspace.selectModule("checklist");
  await checklists.selectChecklist(checklist.id);
}

async function selectNotebook(notebookId: number) {
  workspace.selectNotebook(notebookId);
  workspace.selectNote(0);
  await notes.load(notebookId);
  workspace.selectNote(notes.currentNote?.id ?? 0);
}

async function selectChecklist(checklistId: number) {
  workspace.selectModule("checklist");
  await checklists.selectChecklist(checklistId);
}

function startNotebookDrag(event: PointerEvent, notebookId: number) {
  if (event.button !== 0 || notebookOrderSaving.value) {
    return;
  }
  event.preventDefault();
  (event.currentTarget as HTMLElement | null)?.setPointerCapture?.(event.pointerId);
  notebookDragPointerId = event.pointerId;
  draggingNotebookId.value = notebookId;
  dragOverNotebookId.value = notebookId;
  dragOverPlacement.value = "before";
  notebookOrderChanged.value = false;
  document.body.classList.add("is-notebook-dragging");
  window.addEventListener("pointermove", handleNotebookPointerMove, { passive: false });
  window.addEventListener("pointerup", finishNotebookDrag);
  window.addEventListener("pointercancel", finishNotebookDrag);
}

function handleNotebookPointerMove(event: PointerEvent) {
  if (!draggingNotebookId.value || event.pointerId !== notebookDragPointerId) {
    return;
  }
  event.preventDefault();
  const targetNotebookId = notebookIdFromPoint(event.clientX, event.clientY);
  if (targetNotebookId) {
    updateNotebookDragTarget(targetNotebookId);
  }
}

function notebookIdFromPoint(x: number, y: number) {
  const element = document.elementFromPoint(x, y);
  const row = element?.closest<HTMLElement>("[data-notebook-id]");
  if (!row || !notebookListRef.value?.contains(row)) {
    return 0;
  }
  return Number(row.dataset.notebookId || 0);
}

function updateNotebookDragTarget(notebookId: number) {
  const sourceNotebookId = draggingNotebookId.value;
  if (!sourceNotebookId || sourceNotebookId === notebookId || dragOverNotebookId.value === notebookId) {
    return;
  }
  const sourceIndex = taxonomy.notebooks.findIndex((notebook) => notebook.id === sourceNotebookId);
  const targetIndex = taxonomy.notebooks.findIndex((notebook) => notebook.id === notebookId);
  if (sourceIndex < 0 || targetIndex < 0) {
    return;
  }
  dragOverPlacement.value = sourceIndex < targetIndex ? "after" : "before";
  dragOverNotebookId.value = notebookId;
  if (taxonomy.previewNotebookOrder(sourceNotebookId, notebookId)) {
    notebookOrderChanged.value = true;
  }
}

async function finishNotebookDrag(event?: PointerEvent) {
  if (event && notebookDragPointerId && event.pointerId !== notebookDragPointerId) {
    return;
  }
  if (notebookOrderSaving.value) {
    return;
  }
  cleanupNotebookDragListeners();
  const shouldSave = notebookOrderChanged.value;
  resetNotebookDrag();
  if (!shouldSave) {
    return;
  }
  notebookOrderSaving.value = true;
  try {
    await taxonomy.persistNotebookOrder();
  } finally {
    notebookOrderSaving.value = false;
  }
}

function resetNotebookDrag() {
  draggingNotebookId.value = 0;
  dragOverNotebookId.value = 0;
  dragOverPlacement.value = "before";
  notebookOrderChanged.value = false;
}

function cleanupNotebookDragListeners() {
  notebookDragPointerId = 0;
  document.body.classList.remove("is-notebook-dragging");
  window.removeEventListener("pointermove", handleNotebookPointerMove);
  window.removeEventListener("pointerup", finishNotebookDrag);
  window.removeEventListener("pointercancel", finishNotebookDrag);
}

onBeforeUnmount(cleanupNotebookDragListeners);

async function deleteNotebook(notebookId: number) {
  if (taxonomy.notebooks.length <= 1) {
    return;
  }
  if (!window.confirm("删除笔记本后，里面的笔记会移动到下一个笔记本。确定删除？")) {
    return;
  }
  await taxonomy.deleteNotebook(notebookId);
  await notes.loadNotebookCounts();
  if (workspace.selectedNotebookId === notebookId || workspace.selectedNotebookId === 0) {
    const nextNotebookId = taxonomy.notebooks[0]?.id;
    if (nextNotebookId) {
      await selectNotebook(nextNotebookId);
    }
  }
}

async function deleteChecklist(checklistId: number) {
  if (!window.confirm("删除清单后，里面的任务也会删除。确定删除？")) {
    return;
  }
  await checklists.deleteChecklist(checklistId);
}

async function filterByTag(tagId: number) {
  if (managingTags.value) {
    return;
  }
  if (workspace.selectedTagId === tagId) {
    const notebookId = taxonomy.notebooks[0]?.id || 1;
    await selectNotebook(notebookId);
    return;
  }
  workspace.selectTagFilter(tagId);
  await notes.load(0);
  const firstVisibleNote = notes.filteredNotes[0] ?? null;
  if (firstVisibleNote) {
    notes.select(firstVisibleNote.id);
  }
  workspace.selectNote(firstVisibleNote?.id ?? 0);
}

async function createTag() {
  const name = newTagName.value.trim();
  if (!name) {
    return;
  }
  await taxonomy.createTag({ name, color: newTagColor.value });
  newTagName.value = "";
}

function startTagEdit(tagId: number) {
  const tag = taxonomy.tags.find((item) => item.id === tagId);
  if (!tag) {
    return;
  }
  editingTagId.value = tag.id;
  editingTagName.value = tag.name;
  editingTagColor.value = tag.color;
}

function cancelTagEdit() {
  editingTagId.value = 0;
  editingTagName.value = "";
}

async function saveTagEdit() {
  const name = editingTagName.value.trim();
  if (!editingTagId.value || !name) {
    cancelTagEdit();
    return;
  }
  const tag = await taxonomy.updateTag({ id: editingTagId.value, name, color: editingTagColor.value });
  notes.replaceTagReferences(tag);
  cancelTagEdit();
}

async function deleteTag(tagId: number) {
  await taxonomy.deleteTag(tagId);
  notes.removeTagReferences(tagId);
  if (workspace.selectedTagId === tagId) {
    workspace.clearTagFilter();
  }
  if (editingTagId.value === tagId) {
    cancelTagEdit();
  }
}

defineExpose({ createNote });
</script>

<template>
  <aside class="knowledge-sidebar">
    <div class="sidebar-heading">
      <h2>个人知识库</h2>
      <span>{{ totalNotes.toLocaleString() }}</span>
    </div>

    <button class="new-note" type="button" @click="createNote">
      <span>+</span>
      新建笔记
      <kbd>Ctrl+N</kbd>
    </button>

    <section class="nav-section">
      <div class="section-title">
        <span>工作区</span>
      </div>
      <button
        class="nav-row"
        :class="{ active: workspace.activeModule === 'notes' && workspace.selectedTagId === 0 }"
        type="button"
        @click="selectNotesModule"
      >
        <span class="dot"></span>
        笔记本
        <span>{{ taxonomy.notebooks.length }}</span>
      </button>
      <button
        class="nav-row"
        :class="{ active: workspace.activeModule === 'checklist' }"
        type="button"
        @click="selectChecklistModule"
      >
        <span class="dot muted"></span>
        清单
        <span>{{ checklistCount }}</span>
      </button>
      <button
        class="nav-row"
        :class="{ active: workspace.activeModule === 'archive' }"
        type="button"
        @click="selectArchiveModule"
      >
        <span class="dot muted"></span>
        归档
        <span>{{ archivedCount }}</span>
      </button>
      <button
        class="nav-row"
        :class="{ active: workspace.activeModule === 'trash' }"
        type="button"
        @click="selectTrashModule"
      >
        <span class="dot muted"></span>
        回收站
        <span>{{ trashedCount }}</span>
      </button>
      <button
        class="nav-row"
        :class="{ active: workspace.activeModule === 'mcp' }"
        type="button"
        @click="selectMCPModule"
      >
        <span class="dot muted"></span>
        AI 客户端
        <span>MCP</span>
      </button>
    </section>

    <section v-if="workspace.activeModule === 'notes'" ref="notebookListRef" class="nav-section">
      <div class="section-title">
        <span>笔记本</span>
        <button type="button" aria-label="添加笔记本" title="添加笔记本" @click="createNotebook">+</button>
      </div>
      <TransitionGroup name="notebook-reorder" tag="div" class="notebook-list">
        <div
          v-for="notebook in taxonomy.notebooks"
        :key="notebook.id"
        :data-notebook-id="notebook.id"
        class="notebook-row"
        :class="{
          active: workspace.activeModule === 'notes' && workspace.selectedNotebookId === notebook.id,
          dragging: draggingNotebookId === notebook.id,
          'drag-over': dragOverNotebookId === notebook.id && draggingNotebookId !== notebook.id,
          'drag-over-after': dragOverNotebookId === notebook.id && dragOverPlacement === 'after',
        }"
      >
        <span
          class="drag-handle"
          role="button"
          tabindex="0"
          aria-label="拖动排序"
          title="拖动排序"
          @pointerdown="startNotebookDrag($event, notebook.id)"
        >
          ☰
        </span>
        <button type="button" class="notebook-name-button" @click="selectNotebook(notebook.id)">
          <span class="swatch" :style="{ background: notebook.color }"></span>
          <span>{{ notebook.name }}</span>
        </button>
        <span class="notebook-count">{{ notebookCount(notebook.id) }}</span>
        <button
          type="button"
          class="notebook-action danger"
          aria-label="删除笔记本"
          title="删除"
          :disabled="taxonomy.notebooks.length <= 1"
          @click.stop="deleteNotebook(notebook.id)"
        >
          ×
        </button>
        </div>
      </TransitionGroup>
    </section>

    <section v-if="workspace.activeModule === 'checklist'" class="nav-section">
      <div class="section-title">
        <span>清单</span>
        <button type="button" aria-label="添加清单" title="添加清单" @click="createChecklist">+</button>
      </div>
      <div
        v-for="checklist in checklists.checklists"
        :key="checklist.id"
        class="notebook-row"
        :class="{ active: checklists.selectedChecklistId === checklist.id }"
      >
        <span class="dot muted"></span>
        <button type="button" class="notebook-name-button" @click="selectChecklist(checklist.id)">
          <span>{{ checklist.name }}</span>
        </button>
        <span class="notebook-count">{{ checklists.checklistCount(checklist.id) }}</span>
        <button
          type="button"
          class="notebook-action danger"
          aria-label="删除清单"
          title="删除"
          @click.stop="deleteChecklist(checklist.id)"
        >
          ×
        </button>
      </div>
    </section>

    <section v-if="workspace.activeModule === 'notes'" class="nav-section tags">
      <div class="section-title">
        <span>标签</span>
        <button
          type="button"
          class="tag-manage-button"
          :aria-label="managingTags ? '完成标签管理' : '管理标签'"
          :title="managingTags ? '完成标签管理' : '管理标签'"
          @click="managingTags = !managingTags"
        >
          <svg v-if="managingTags" aria-hidden="true" viewBox="0 0 24 24">
            <path d="M20 6 9 17l-5-5" />
          </svg>
          <svg v-else aria-hidden="true" viewBox="0 0 24 24">
            <path d="M4 7h10" />
            <path d="M18 7h2" />
            <path d="M16 5v4" />
            <path d="M4 17h2" />
            <path d="M10 17h10" />
            <path d="M8 15v4" />
          </svg>
        </button>
      </div>
      <form v-if="managingTags" class="sidebar-tag-create-form" @submit.prevent="createTag">
        <input v-model="newTagName" type="text" placeholder="新标签" aria-label="新标签名称" />
        <input v-model="newTagColor" type="color" aria-label="新标签颜色" />
        <button type="submit">+</button>
      </form>
      <div class="sidebar-tags">
        <div v-for="tag in taxonomy.tags" :key="tag.id" class="sidebar-tag-item" :style="{ '--tag-color': tag.color }">
          <form v-if="managingTags && editingTagId === tag.id" class="sidebar-tag-edit-form" @submit.prevent="saveTagEdit">
            <input v-model="editingTagName" type="text" aria-label="标签名称" @keydown.esc.prevent="cancelTagEdit" />
            <input v-model="editingTagColor" type="color" aria-label="标签颜色" />
            <button type="submit">✓</button>
            <button type="button" @click="cancelTagEdit">×</button>
          </form>
          <template v-else>
            <button
              type="button"
              class="tag tag-filter"
              :class="{ selected: workspace.selectedTagId === tag.id }"
              :style="{ color: tag.color }"
              @click="filterByTag(tag.id)"
            >
              {{ tag.name }}
            </button>
            <button
              v-if="managingTags"
              type="button"
              class="tag-tool"
              aria-label="编辑标签"
              title="编辑标签"
              @click="startTagEdit(tag.id)"
            >
              改
            </button>
            <button
              v-if="managingTags"
              type="button"
              class="tag-tool danger"
              aria-label="删除标签"
              title="删除标签"
              @click="deleteTag(tag.id)"
            >
              ×
            </button>
          </template>
        </div>
      </div>
    </section>

    <section class="local-overview" aria-label="本地概览">
      <div class="local-overview-header">
        <span>本地概览</span>
        <strong>{{ totalNotes + archivedCount + trashedCount }}</strong>
      </div>
      <div class="overview-grid">
        <div class="overview-stat">
          <strong>{{ totalNotes }}</strong>
          <span>笔记</span>
        </div>
        <div class="overview-stat">
          <strong>{{ checklistCount }}</strong>
          <span>清单</span>
        </div>
        <div class="overview-stat">
          <strong>{{ taxonomy.tags.length }}</strong>
          <span>标签</span>
        </div>
        <div class="overview-stat">
          <strong>{{ trashedCount }}</strong>
          <span>回收站</span>
        </div>
      </div>
    </section>
  </aside>
</template>
