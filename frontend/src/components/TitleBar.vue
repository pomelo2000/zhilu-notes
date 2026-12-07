<script setup lang="ts">
import { computed, ref } from "vue";
import { Quit, WindowMinimise, WindowToggleMaximise } from "../../wailsjs/runtime/runtime";
import { useNotesStore } from "@/stores/notes";
import { useWorkspaceStore } from "@/stores/workspace";

const workspace = useWorkspaceStore();
const notes = useNotesStore();
const searchInput = ref<HTMLInputElement | null>(null);

const saveLabel = computed(() => {
  if (notes.saveState === "pending") return "正在保存";
  if (notes.saveState === "error") return "保存失败";
  return "已同步 · 13:42";
});

function closeWindow() {
  Quit();
}

function minimiseWindow() {
  WindowMinimise();
}

function toggleMaximise() {
  WindowToggleMaximise();
}

defineExpose({
  focusSearch: () => searchInput.value?.focus(),
});
</script>

<template>
  <header class="title-bar drag-region">
    <div class="window-controls no-drag">
      <button type="button" class="control close" aria-label="关闭窗口" @click="closeWindow"></button>
      <button type="button" class="control minimize" aria-label="最小化窗口" @click="minimiseWindow"></button>
      <button type="button" class="control zoom" aria-label="最大化或还原窗口" @click="toggleMaximise"></button>
    </div>
    <strong class="brand">织录 Notes</strong>
    <label class="command-search no-drag">
      <span>⌕</span>
      <input
        ref="searchInput"
        v-model="workspace.globalSearch"
        type="search"
        placeholder="搜索、提问或打开笔记  ⌘K"
        aria-label="全局搜索"
      />
    </label>
    <span class="save-status">{{ saveLabel }}</span>
    <button type="button" class="avatar no-drag" aria-label="当前用户">L</button>
  </header>
</template>
