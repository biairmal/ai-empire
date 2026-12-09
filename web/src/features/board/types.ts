import type { components, paths } from "@/lib/api/empire-schema";

// Named aliases over the generated AI Empire server types (openapi/empire.json,
// from server/api/swagger). The board's and the tasks' code import from here.

type Schemas = components["schemas"];

export type EmpirePaths = paths;
export type BoardColumn = Schemas["internal_module_task.ColumnResponse"];
export type BoardCard = Schemas["internal_module_task.CardResponse"];
export type Task = Schemas["internal_module_task.TaskResponse"];
export type NewTask = Schemas["internal_module_task.CreateTaskRequest"];
export type AuditEvent = Schemas["internal_module_task.AuditEventResponse"];

/** The owner actions the API offers on a task; the server says which are allowed now. */
export type TaskAction = "start" | "unstart" | "cancel";

export const COLUMN_KEYS = [
  "backlog",
  "queued",
  "in_progress",
  "waiting_for_you",
  "done",
] as const;
export type ColumnKey = (typeof COLUMN_KEYS)[number];

export const PRIORITIES = ["low", "normal", "high"] as const;

/** The server's limits for a task's title and brief. */
export const TITLE_MAX = 200;
export const BRIEF_MAX = 50000;
