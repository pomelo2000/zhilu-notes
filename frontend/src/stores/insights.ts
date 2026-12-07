import { defineStore } from "pinia";
import { createClient } from "@/api/client";
import type { InsightContext } from "./types";

export const useInsightsStore = defineStore("insights", {
  state: () => ({
    context: {
      summary: "核心机会：传统笔记强调收藏，下一代桌面笔记应把「搜索、整理、行动」放到同一条工作流中。",
      tasks: [
        { id: 1, title: "补充 Notion 离线能力对比", isDone: false, confidence: 0.82 },
        { id: 2, title: "整理剪藏入口流程图", isDone: false, confidence: 0.74 },
        { id: 3, title: "评估语义搜索付费点", isDone: false, confidence: 0.68 },
      ],
      relatedNotes: [
        { note: { id: 4, title: "语义搜索结果质量评估" }, relation: { score: 0.89, reason: "关键词重合" } },
        { note: { id: 5, title: "Web Clipper 流程拆解" }, relation: { score: 0.76, reason: "同一笔记本" } },
        { note: { id: 6, title: "订阅转化页文案摘录" }, relation: { score: 0.64, reason: "标签相同" } },
      ],
      status: "ready",
    } as InsightContext,
  }),
  getters: {
    taskCount(state) {
      return state.context.tasks.length;
    },
    topRelatedTitle(state) {
      return state.context.relatedNotes[0]?.note.title ?? "";
    },
  },
  actions: {
    async load(noteId: number) {
      this.context = { ...this.context, status: "loading" };
      try {
        const client = await createClient();
        this.context = await client.insightContext(noteId);
      } catch (error) {
        this.context = {
          ...this.context,
          status: "error",
          error: error instanceof Error ? error.message : "加载上下文失败",
        };
      }
    },
    refresh() {
      this.context = { ...this.context, status: "ready" };
    },
  },
});
