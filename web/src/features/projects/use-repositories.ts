"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServiceClient, unwrap } from "@/lib/api/client";
import type { components, paths } from "@/lib/api/empire-schema";
import { queryKeys, staleTimes } from "@/lib/api/query-keys";

// A project's GitHub token and repositories, through the BFF proxy at
// /api/empire. The server never returns a token's value: only its last four
// characters and expiry.

type Schemas = components["schemas"];

export type Credential =
  Schemas["internal_module_credential.CredentialResponse"];
export type Repository = Schemas["internal_module_project.RepositoryResponse"];
export type NewRepository =
  Schemas["internal_module_project.CreateRepositoryRequest"];

export const STACKS = ["go-service", "nextjs-web"] as const;

/** How many days before expiry a GitHub token is flagged. */
export const EXPIRY_WARNING_DAYS = 14;

const DAY = 24 * 60 * 60 * 1000;

/**
 * Whether a token's expiry needs the owner: `expired`, `soon` (within
 * EXPIRY_WARNING_DAYS) or `ok`. A token with no expiry is `ok`.
 */
export function expiryState(
  expiresAt: string | undefined,
  now: number = Date.now(),
): "expired" | "soon" | "ok" {
  if (!expiresAt) {
    return "ok";
  }
  const left = new Date(expiresAt).getTime() - now;
  if (left <= 0) {
    return "expired";
  }
  return left <= EXPIRY_WARNING_DAYS * DAY ? "soon" : "ok";
}

const empireApi = createServiceClient<paths>("/api/empire");

/** Every project-scoped GitHub token, without values, by project id. */
export function useGitHubTokens() {
  return useQuery({
    queryKey: queryKeys.credentials.all,
    queryFn: () => unwrap(empireApi.GET("/credentials")),
    staleTime: staleTimes.credentials,
    select: (rows) =>
      new Map(
        rows.flatMap((c) =>
          c.kind === "github_token" && c.project_id
            ? [[c.project_id, c] as const]
            : [],
        ),
      ),
  });
}

/** `POST /v1/credentials`: stores or replaces a project's GitHub token. */
export function useStoreGitHubToken(projectId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: { value: string; expires_at?: string }) =>
      unwrap(
        empireApi.POST("/credentials", {
          body: { project_id: projectId, kind: "github_token", ...body },
        }),
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.credentials.all }),
  });
}

/** Every repository of one project. */
export function useRepositories(projectId: string) {
  return useQuery({
    queryKey: queryKeys.repositories.ofProject(projectId),
    queryFn: () =>
      unwrap(
        empireApi.GET("/repositories", {
          params: { query: { project_id: projectId } },
        }),
      ),
    staleTime: staleTimes.repositories,
  });
}

/** `POST /v1/repositories`: the server runs the access check first. */
export function useAddRepository(projectId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: Omit<NewRepository, "project_id">) =>
      unwrap(
        empireApi.POST("/repositories", {
          body: { ...body, project_id: projectId },
        }),
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: queryKeys.repositories.ofProject(projectId),
      }),
  });
}
