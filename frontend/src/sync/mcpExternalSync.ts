import { createClient, type MCPAuditEvent } from "@/api/client";
import { useNotesStore } from "@/stores/notes";

const writeToolNames = new Set([
  "notes.create_note",
  "notes.update_note",
  "notes.patch_note_content",
  "notes.assign_tag",
  "notes.archive_note",
]);

type MCPExternalSyncOptions = {
  intervalMs?: number;
  pollAuditEvents?: () => Promise<MCPAuditEvent[]>;
  applyWriteEvents?: (events: MCPAuditEvent[]) => Promise<void>;
};

export function createMCPExternalSync(options: MCPExternalSyncOptions = {}) {
  const intervalMs = options.intervalMs ?? 1500;
  const pollAuditEvents = options.pollAuditEvents ?? pollRecentMCPAuditEvents;
  const applyWriteEvents = options.applyWriteEvents ?? applyMCPWriteEvents;
  let lastSeenEventId = 0;
  let checking = false;
  let timer: number | undefined;

  const handleVisibilityChange = () => {
    if (!document.hidden) {
      void checkNow();
    }
  };

  async function checkNow() {
    if (checking) {
      return;
    }
    checking = true;
    try {
      const events = await pollAuditEvents();
      const newestEventId = Math.max(0, ...events.map((event) => event.id));
      if (lastSeenEventId === 0) {
        lastSeenEventId = newestEventId;
        return;
      }

      const newWriteEvents = events
        .filter((event) => event.id > lastSeenEventId)
        .filter(isSuccessfulWriteEvent)
        .sort((first, second) => first.id - second.id);
      lastSeenEventId = Math.max(lastSeenEventId, newestEventId);

      if (newWriteEvents.length > 0) {
        await applyWriteEvents(newWriteEvents);
      }
    } finally {
      checking = false;
    }
  }

  function start() {
    if (timer) {
      return;
    }
    void checkNow();
    timer = window.setInterval(() => {
      if (!document.hidden) {
        void checkNow();
      }
    }, intervalMs);
    document.addEventListener("visibilitychange", handleVisibilityChange);
  }

  function stop() {
    if (timer) {
      window.clearInterval(timer);
      timer = undefined;
    }
    document.removeEventListener("visibilitychange", handleVisibilityChange);
  }

  return {
    checkNow,
    start,
    stop,
  };
}

async function pollRecentMCPAuditEvents() {
  const client = await createClient();
  return client.recentMCPAuditEvents(20);
}

export async function applyMCPWriteEvents(events: MCPAuditEvent[]) {
  if (!events.some(isSuccessfulWriteEvent)) {
    return;
  }
  const notes = useNotesStore();
  await notes.refreshAfterExternalChange({
    refreshArchived: events.some((event) => event.toolName === "notes.archive_note"),
  });
}

function isSuccessfulWriteEvent(event: MCPAuditEvent) {
  return event.resultStatus === "success" && writeToolNames.has(event.toolName);
}
