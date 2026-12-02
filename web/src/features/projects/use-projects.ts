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

/** A project's attempt limit when the owner sets none. */
export const DEFAULT_MAX_ATTEMPTS = 3;

/** The server's limit for a client or project name. */
export const NAME_MAX = 200;

/** How often lists refetch, so changes made elsewhere show up. */
const LIST_REFETCH_INTERVAL = 5000;

/** The page size the API allows at most; clients fit on one page. */
const CLIENTS_PAGE_SIZE = 100;

const empireApi = createServiceClient<paths>("/api/empire");

/** The `If-Match` value for a version. */
function ifMatch(version: number): string {
  return `"${String(version)}"`;
}

/**
 * Every client, by name, for the clients list and the project form.
 *
 * shortcut: reads the first 100 clients only; page it when an owner has more.
 */
export function useClients() {
  return useQuery({
    queryKey: queryKeys.clients.all,
    queryFn: () =>
      unwrapPage(
        empireApi.GET("/clients", {
          params: { query: { size: CLIENTS_PAGE_SIZE } },
        }),
      ),
    staleTime: staleTimes.clients,
    refetchInterval: LIST_REFETCH_INTERVAL,
  });
}

/** One page of projects, by name. The previous page stays while the next loads. */
export function useProjects(params: ListParams) {
  return useQuery({
    queryKey: queryKeys.projects.list(params),
    queryFn: () =>
      unwrapPage(
        empireApi.GET("/projects", {
          params: { query: { page: params.page, size: params.size } },
        }),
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
