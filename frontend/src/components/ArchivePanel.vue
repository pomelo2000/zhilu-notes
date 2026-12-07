<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useNotesStore } from "@/stores/notes";
import { useWorkspaceStore } from "@/stores/workspace";
import { plainTextFromRichText } from "@/utils/richText";
import { formatNoteTimestamp } from "@/utils/time";

const notes = useNotesStore();
const workspace = useWorkspaceStore();
const query = ref("");
const loadingArchive = ref(false);

const archivedNotes = computed(() => {
  const keyword = query.value.trim().toLowerCase();
  if (!keyword) {
    return notes.archivedNotes;
  }
  return notes.archivedNotes.filter((note) => {
    return (
      note.title.toLowerCase().includes(keyword) ||
      note.content.toLowerCase().includes(keyword) ||
      note.tags.some((tag) => tag.name.toLowerCase().includes(keyword))
    );
  });
});

async function ensureArchiveLoaded() {
  if (loadingArchive.value) {
    return;
  }
  loadingArchive.value = true;
  try {
    await notes.loadArchived();
  } finally {
    loadingArchive.value = false;
  }
}

async function restoreNote(noteId: number) {
  await notes.restoreNote(noteId);
}

onMounted(ensureArchiveLoaded);

watch(
  () => workspace.activeModule,
  (module) => {
    if (module === "archive") {
      ensureArchiveLoaded();
    }
  },
  { immediate: true },
);
</script>

<template>
  <section class="archive-panel">
    <header class="archive-header">
      <div>
        <span>归档</span>
        <h1>已归档笔记</h1>
      </div>
      <strong>{{ archivedNotes.length }}</strong>
    </header>

    <label class="local-search archive-search">
      <span>⌕</span>
      <input v-model="query" type="search" placeholder="搜索归档" aria-label="搜索归档" />
    </label>

    <div v-if="archivedNotes.length" class="archive-list" aria-label="归档笔记列表">
      <article v-for="note in archivedNotes" :key="note.id" class="archive-row">
        <div>
          <strong>{{ note.title }}</strong>
          <span>{{ plainTextFromRichText(note.content) }}</span>
          <time>{{ formatNoteTimestamp(note.updatedAt) }}</time>
        </div>
        <button type="button" @click="restoreNote(note.id)">恢复</button>
      </article>
    </div>
    <p v-else class="empty-state">暂无归档笔记</p>
  </section>
</template>
