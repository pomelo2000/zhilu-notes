<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import ArchivePanel from "@/components/ArchivePanel.vue";
import ChecklistPanel from "@/components/ChecklistPanel.vue";
import EditorWorkspace from "@/components/EditorWorkspace.vue";
import KnowledgeSidebar from "@/components/KnowledgeSidebar.vue";
import MCPAccessPanel from "@/components/MCPAccessPanel.vue";
import NoteListPanel from "@/components/NoteListPanel.vue";
import TrashPanel from "@/components/TrashPanel.vue";
import { useChecklistsStore } from "@/stores/checklists";
import { useNotesStore } from "@/stores/notes";
import { useTaxonomyStore } from "@/stores/taxonomy";
import { useWorkspaceStore } from "@/stores/workspace";
import { createMCPExternalSync } from "@/sync/mcpExternalSync";

const workspace = useWorkspaceStore();
const taxonomy = useTaxonomyStore();
const notes = useNotesStore();
const checklists = useChecklistsStore();
const sidebar = ref<InstanceType<typeof KnowledgeSidebar> | null>(null);
const noteList = ref<InstanceType<typeof NoteListPanel> | null>(null);
const mcpExternalSync = createMCPExternalSync();

onMounted(() => {
  taxonomy.load().then(() => {
    const notebookId = taxonomy.notebooks[0]?.id ?? 1;
    workspace.selectNotebook(notebookId);
    notes.loadNotebookCounts();
    notes.loadArchived();
    notes.loadTrashed();
    checklists.load();
    notes.load(notebookId).then(() => {
      workspace.selectNote(notes.currentNote?.id ?? 0);
    });
  });
  workspace.bindShortcutHandlers({
    createNote: () => sidebar.value?.createNote(),
    focusListSearch: () => noteList.value?.focusListSearch(),
  });
  window.addEventListener("keydown", workspace.handleShortcut);
  mcpExternalSync.start();
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", workspace.handleShortcut);
  mcpExternalSync.stop();
});
</script>

<template>
  <main class="app-shell" aria-label="织录 Notes 工作台">
    <div class="workspace-grid">
      <KnowledgeSidebar ref="sidebar" />
      <template v-if="workspace.activeModule === 'notes'">
        <NoteListPanel ref="noteList" />
        <EditorWorkspace />
      </template>
      <ChecklistPanel v-else-if="workspace.activeModule === 'checklist'" />
      <ArchivePanel v-else-if="workspace.activeModule === 'archive'" />
      <TrashPanel v-else-if="workspace.activeModule === 'trash'" />
      <MCPAccessPanel v-else />
    </div>
  </main>
</template>
