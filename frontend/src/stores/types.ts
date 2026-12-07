export interface Tag {
  id: number;
  name: string;
  color: string;
}

export interface Notebook {
  id: number;
  name: string;
  color: string;
  sortOrder?: number;
}

export interface Note {
  id: number;
  notebookId: number;
  title: string;
  content: string;
  tags: Tag[];
  createdAt?: string;
  updatedAt: string;
  wordCount: number;
  isStarred: boolean;
  isArchived?: boolean;
  status?: string;
  sortOrder?: number;
  deletedAt?: string;
}

export interface Checklist {
  id: number;
  name: string;
  sortOrder?: number;
  taskCount?: number;
}

export interface ChecklistTask {
  id: number;
  checklistId: number;
  title: string;
  isDone: boolean;
  sortOrder?: number;
  createdAt?: string;
  updatedAt?: string;
}

export interface InsightTask {
  id: number;
  title: string;
  isDone: boolean;
  confidence: number;
}

export interface RelatedNote {
  note: {
    id: number;
    title: string;
  };
  relation: {
    score: number;
    reason: string;
  };
}

export interface InsightContext {
  summary: string;
  tasks: InsightTask[];
  relatedNotes: RelatedNote[];
  status: "idle" | "loading" | "ready" | "error";
  error?: string;
}
