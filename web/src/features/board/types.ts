import type { components, paths } from "@/lib/api/empire-schema";

// Named aliases over the generated AI Empire server types (openapi/empire.json,
// from server/api/swagger). The board's code imports from here.

type Schemas = components["schemas"];

export type EmpirePaths = paths;
export type BoardColumn = Schemas["internal_module_task.ColumnResponse"];
