<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { createClient, type MCPAccessMode, type MCPAuditEvent, type MCPSetupInstructions } from "@/api/client";

const accessModes: Array<{ value: MCPAccessMode; label: string }> = [
  { value: "disabled", label: "关闭" },
  { value: "read_only", label: "只读" },
  { value: "read_write", label: "读写" },
];

const accessMode = ref<MCPAccessMode>("read_only");
const setup = ref<MCPSetupInstructions>({
  serverName: "zhilu-notes",
  serverCommand: "notes.exe",
  serverArgs: ["--mcp"],
  codexCommand: "",
  configSnippet: "",
});
const auditEvents = ref<MCPAuditEvent[]>([]);
const loading = ref(false);
const saving = ref(false);
const copied = ref("");

const codexCommand = computed(() => setup.value.codexCommand);
const configSnippet = computed(() => setup.value.configSnippet);

onMounted(loadMCPAccess);

async function loadMCPAccess() {
  loading.value = true;
  try {
    const client = await createClient();
    const [settings, setupInstructions, events] = await Promise.all([
      client.mcpSettings(),
      client.mcpSetupInstructions(),
      client.recentMCPAuditEvents(8),
    ]);
    accessMode.value = settings.accessMode;
    setup.value = setupInstructions;
    auditEvents.value = events;
  } finally {
    loading.value = false;
  }
}

async function setAccessMode(mode: MCPAccessMode) {
  if (saving.value || mode === accessMode.value) {
    return;
  }
  saving.value = true;
  try {
    const client = await createClient();
    const settings = await client.updateMCPAccessMode(mode);
    accessMode.value = settings.accessMode;
  } finally {
    saving.value = false;
  }
}

async function copyText(kind: "codex" | "toml", value: string) {
  if (!value) {
    return;
  }
  await navigator.clipboard?.writeText(value);
  copied.value = kind;
  window.setTimeout(() => {
    if (copied.value === kind) {
      copied.value = "";
    }
  }, 1400);
}

function formatAccessMode(mode: MCPAccessMode) {
  return accessModes.find((item) => item.value === mode)?.label ?? mode;
}

function formatResultStatus(status: MCPAuditEvent["resultStatus"]) {
  return status === "success" ? "成功" : "已拒绝";
}
</script>

<template>
  <section class="mcp-access-panel" aria-label="AI 客户端接入">
    <header class="mcp-panel-header">
      <div>
        <p class="panel-eyebrow">本地 MCP</p>
        <h2>AI 客户端接入</h2>
      </div>
      <span class="mcp-state" :class="accessMode">{{ formatAccessMode(accessMode) }}</span>
    </header>

    <section class="mcp-section">
      <div class="section-title">
        <span>访问模式</span>
        <span v-if="loading || saving">{{ saving ? "保存中" : "加载中" }}</span>
      </div>
      <div class="mode-segments" role="group" aria-label="MCP 访问模式">
        <button
          v-for="mode in accessModes"
          :key="mode.value"
          type="button"
          :class="{ active: accessMode === mode.value }"
          :disabled="saving"
          @click="setAccessMode(mode.value)"
        >
          {{ mode.label }}
        </button>
      </div>
    </section>

    <section class="mcp-section command-grid">
      <article>
        <div class="section-title">
          <span>Codex 命令</span>
          <button type="button" @click="copyText('codex', codexCommand)">
            {{ copied === "codex" ? "已复制" : "复制" }}
          </button>
        </div>
        <pre>{{ codexCommand }}</pre>
      </article>

      <article>
        <div class="section-title">
          <span>config.toml</span>
          <button type="button" @click="copyText('toml', configSnippet)">
            {{ copied === "toml" ? "已复制" : "复制" }}
          </button>
        </div>
        <pre>{{ configSnippet }}</pre>
      </article>
    </section>

    <section class="mcp-section">
      <div class="section-title">
        <span>最近 AI 写入</span>
        <button type="button" @click="loadMCPAccess">刷新</button>
      </div>
      <div class="audit-list">
        <article v-for="event in auditEvents" :key="event.id" class="audit-row">
          <div>
            <strong>{{ event.toolName }}</strong>
            <span>{{ event.summary || event.rejectionReason }}</span>
          </div>
          <span :class="['audit-result', event.resultStatus]">{{ formatResultStatus(event.resultStatus) }}</span>
          <small>{{ event.createdAt }}</small>
        </article>
        <p v-if="!auditEvents.length" class="empty-state">暂无 AI 写入记录</p>
      </div>
    </section>
  </section>
</template>
