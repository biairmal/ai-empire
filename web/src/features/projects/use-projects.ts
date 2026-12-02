"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { createServiceClient, unwrap, unwrapPage } from "@/lib/api/client";
import type { components, paths } from "@/lib/api/empire-schema";
import { type ListParams, queryKeys, staleTimes } from "@/lib/api/query-keys";

// Clients and projects, through the BFF proxy at /api/empire.

type Schemas = components["schemas"];

export type Client = Schemas["internal_module_project.ClientResponse"];
export type Project = Schemas["internal_module_project.ProjectResponse"];
export type NewProject =
  Schemas["internal_module_project.CreateProjectRequest"];
export type ProjectChange =
  Schemas["internal_module_project.UpdateProjectRequest"];

export const START_MODES = ["manual", "automatic"] as const;

/**
 * What the new-project form starts with. These mirror the server's defaults
 * (project.DefaultStartMode and friends), which apply when a field is left
 * out; the form shows them so the owner sees what they get.
 */
export const PROJECT_DEFAULTS = {
  start_mode: "manual",
  merge_approval_required: true,
  max_attempts: 3,
} as const satisfies Partial<NewProject>;

/** The attempt limit's bounds, as the server checks them. */
export const ATTEMPTS_MIN = 1;
export const ATTEMPTS_MAX = 100;

/** The server's limit for a client or project name. */
export const NAME_MAX = 200;

/** The fields each list can be sorted by. */
export const SORT_FIELDS = ["name", "created_at", "updated_at"] as const;

/** How often lists refetch, so changes made elsewhere show up. */
const LIST_REFETCH_INTERVAL = 5000;

/** The page size the API allows at most. */
const CHOICES_SIZE = 100;

const empireApi = createServiceClient<paths>("/api/empire");

/** The `If-Match` value for a version. */
function ifMatch(version: number): string {
  return `"${String(version)}"`;
}

/** The page, size and sort of a list query. */
function listQuery(params: ListParams) {
  return {
    page: params.page,
    size: params.size,
    ...(params.sort ? { sort: [params.sort].flat() } : {}),
  };
}

/** One page of clients. The previous page stays while the next loads. */
export function useClients(params: ListParams) {
  return useQuery({
    queryKey: queryKeys.clients.list(params),
    queryFn: () =>
      unwrapPage(
        empireApi.GET("/clients", { params: { query: listQuery(params) } }),
      ),
    staleTime: staleTimes.clients,
    refetchInterval: LIST_REFETCH_INTERVAL,
    placeholderData: keepPreviousData,
  });
}

/**
 * Clients by name, for the project form's client select and for naming a
 * project's client in the projects list.
 *
 * shortcut: reads the first 100 clients only; add a searchable select over pages when an owner has more.
 */
export function useClientChoices() {
  return useQuery({
    queryKey: queryKeys.clients.choices,
    queryFn: () =>
      unwrapPage(
        empireApi.GET("/clients", {
          params: { query: { size: CHOICES_SIZE } },
        }),
      ),
    staleTime: staleTimes.clients,
    refetchInterval: LIST_REFETCH_INTERVAL,
  });
}

/** One page of projects. The previous page stays while the next loads. */
export function useProjects(params: ListParams) {
  return useQuery({
    queryKey: queryKeys.projects.list(params),
    queryFn: () =>
      unwrapPage(
        empireApi.GET("/projects", { params: { query: listQuery(params) } }),
      ),
    staleTime: staleTimes.projects,
    refetchInterval: LIST_REFETCH_INTERVAL,
    placeholderData: keepPreviousData,
  });
}

/** `POST /v1/clients`. */
export function useCreateClient() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (name: string) =>
      unwrap(empireApi.POST("/clients", { body: { name } })),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.clients.all }),
  });
}

/** `PATCH /v1/clients/{id}` with `If-Match` at the version shown. */
export function useRenameClient(client: Pick<Client, "id" | "version">) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (name: string) =>
      unwrap(
        empireApi.PATCH("/clients/{id}", {
          params: {
            path: { id: client.id },
            header: { "If-Match": ifMatch(client.version) },
          },
          body: { name },
        }),
      ),
    // Also after a failure: a VERSION_CONFLICT means the list is stale.
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.clients.all }),
  });
}

/** `POST /v1/projects`. */
export function useCreateProject() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: NewProject) =>
      unwrap(empireApi.POST("/projects", { body })),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.projects.all }),
  });
}

/** `PATCH /v1/projects/{id}` with `If-Match` at the version shown. */
export function useUpdateProject(project: Pick<Project, "id" | "version">) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (change: ProjectChange) =>
      unwrap(
        empireApi.PATCH("/projects/{id}", {
          params: {
            path: { id: project.id },
            header: { "If-Match": ifMatch(project.version) },
          },
          body: change,
        }),
      ),
    // Also after a failure: a VERSION_CONFLICT means the list is stale.
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.projects.all }),
  });
}
