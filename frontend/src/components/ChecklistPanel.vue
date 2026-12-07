<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useChecklistsStore } from "@/stores/checklists";
import { useWorkspaceStore } from "@/stores/workspace";

const checklists = useChecklistsStore();
const workspace = useWorkspaceStore();
const newTaskTitle = ref("");

const checklist = computed(() => checklists.selectedChecklist);
const taskCount = computed(() => checklists.tasks.length);
const completedCount = computed(() => checklists.tasks.filter((task) => task.isDone).length);

async function ensureChecklistsLoaded() {
  await checklists.load();
}

async function updateChecklistName(value: string) {
  const name = value.trim();
  if (!checklist.value || !name || name === checklist.value.name) {
    return;
  }
  await checklists.updateChecklist({
    id: checklist.value.id,
    name,
    sortOrder: checklist.value.sortOrder ?? 0,
  });
}

async function createTask() {
  const title = newTaskTitle.value.trim();
  if (!title) {
    return;
  }
  await checklists.createTask(title);
  newTaskTitle.value = "";
}

async function toggleTask(taskId: number) {
  await checklists.toggleTask(taskId);
}

async function deleteTask(taskId: number) {
  await checklists.deleteTask(taskId);
}

onMounted(ensureChecklistsLoaded);

watch(
  () => workspace.activeModule,
  (module) => {
    if (module === "checklist") {
      ensureChecklistsLoaded();
    }
  },
  { immediate: true },
);
</script>

<template>
  <section class="checklist-panel">
    <header class="checklist-header">
      <div>
        <span>清单</span>
        <input
          v-if="checklist"
          class="checklist-title-input"
          :value="checklist.name"
          aria-label="清单名称"
          @change="updateChecklistName(($event.target as HTMLInputElement).value)"
          @keydown.enter.prevent="($event.target as HTMLInputElement).blur()"
        />
        <h1 v-else>暂无清单</h1>
      </div>
      <div class="checklist-progress" aria-label="清单完成进度">
        <strong>{{ completedCount }}</strong>
        <span>{{ taskCount }} 项任务</span>
      </div>
    </header>

    <form v-if="checklist" class="task-create-form" @submit.prevent="createTask">
      <input v-model="newTaskTitle" type="text" placeholder="添加任务" aria-label="添加任务" />
      <button type="submit">添加</button>
    </form>

    <div v-if="checklist && checklists.tasks.length" class="checklist-task-list" aria-label="清单任务">
      <article v-for="task in checklists.tasks" :key="task.id" class="checklist-item" :class="{ done: task.isDone }">
        <label>
          <input type="checkbox" :checked="task.isDone" @change="toggleTask(task.id)" />
          <span>{{ task.title }}</span>
        </label>
        <button type="button" aria-label="删除任务" title="删除任务" @click="deleteTask(task.id)">×</button>
      </article>
    </div>

    <p v-else-if="checklist" class="empty-state">暂无任务</p>
    <p v-else class="empty-state">先在左侧新建一个清单</p>
  </section>
</template>
