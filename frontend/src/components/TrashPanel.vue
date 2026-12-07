<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useNotesStore } from "@/stores/notes";
import { useWorkspaceStore } from "@/stores/workspace";
import { plainTextFromRichText } from "@/utils/richText";
import { formatNoteTimestamp } from "@/utils/time";

const notes = useNotesStore();
const workspace = useWorkspaceStore();
const query = ref("");
const loadingTrash = ref(false);

const trashedNotes = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  if (!keyword) {
    return notes.trashedNotes;
  }
  return notes.trashedNotes.filter((note) => {
    return (
      note.title.toLowerCase().includes(keyword) ||
      note.content.toLowerCase().includes(keyword) ||
      note.tags.some((tag) => tag.name.toLowerCase().includes(keyword))
    );
  });
});

async function ensureTrashLoaded() {
  if (loadingTrash.value) {
    return;
  }
  loadingTrash.value = true;
  try {
    await notes.loadTrashed();
  } finally {
    loadingTrash.value = false;
  }
}

async function restoreNote(noteId: number) {
  await notes.restoreTrashedNote(noteId);
}

async function emptyTrash() {
  if (!notes.trashedNotes.length) {
    return;
  }
  if (!window.confirm("清空回收站后，里面的笔记会被永久删除。确定清空？")) {
    return;
  }
  await notes.emptyTrash();
}

onMounted(ensureTrashLoaded);

watch(
  () => workspace.activeModule,
  (module) => {
    if (module === "trash") {
      ensureTrashLoaded();
    }
  },
  { immediate: true },
);
</script>

<template>
  <section class="archive-panel">
    <header class="archive-header">
      <div>
        <span>回收站</span>
        <h1>已删除笔记</h1>
      </div>
      <div class="archive-actions">
        <strong>{{ trashedNotes.length }}</strong>
        <button type="button" :disabled="!notes.trashedNotes.length" @click="emptyTrash">清空</button>
      </div>
    </header>

    <label class="local-search archive-search">
      <span>⌕</span>
      <input v-model="query" type="search" placeholder="搜索回收站" aria-label="搜索回收站" />
    </label>

    <div v-if="trashedNotes.length" class="archive-list" aria-label="回收站笔记列表">
      <article v-for="note in trashedNotes" :key="note.id" class="archive-row">
        <div>
          <strong>{{ note.title }}</strong>
          <span>{{ plainTextFromRichText(note.content) }}</span>
          <time>{{ formatNoteTimestamp(note.deletedAt || note.updatedAt) }}</time>
        </div>
        <button type="button" @click="restoreNote(note.id)">恢复</button>
      </article>
    </div>
    <p v-else class="empty-state">回收站为空</p>
  </section>
</template>
