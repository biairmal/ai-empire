"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { unwrap, unwrapPage } from "@/lib/api/client";
import { queryKeys, staleTimes } from "@/lib/api/query-keys";
import type { NewTask } from "@/features/board/types";
import { empireApi } from "@/features/board/use-board";

/** One task, refetched so its status follows the work. */
export function useTask(id: string) {
  return useQuery({
    queryKey: queryKeys.tasks.detail(id),
    queryFn: () =>
      unwrap(empireApi.GET("/tasks/{id}", { params: { path: { id } } })),
    staleTime: staleTimes.tasks,
    refetchInterval: 5000,
  });
}

/** The task's audit log, oldest first. */
export function useTaskAudit(id: string) {
  return useQuery({
    queryKey: queryKeys.tasks.audit(id),
    queryFn: () =>
      unwrap(empireApi.GET("/tasks/{id}/audit", { params: { path: { id } } })),
    staleTime: staleTimes.tasks,
    refetchInterval: 5000,
  });
}

/** `POST /v1/tasks`. */
export function useCreateTask() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: NewTask) => unwrap(empireApi.POST("/tasks", { body })),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.board.all }),
  });
}

/** Project names for the board's filter and the new-task form. A feature does not import another's hooks. */
export function useProjectChoices() {
  return useQuery({
    queryKey: queryKeys.projects.list({ page: 1, size: 100, filters: {} }),
    queryFn: () =>
      unwrapPage(
        empireApi.GET("/projects", { params: { query: { size: 100 } } }),
      ),
    staleTime: staleTimes.projects,
  });
}

/** The repositories of one project. */
export function useRepositoryChoices(projectId: string) {
  return useQuery({
    queryKey: queryKeys.repositories.ofProject(projectId),
    queryFn: () =>
      unwrap(
        empireApi.GET("/repositories", {
          params: { query: { project_id: projectId } },
        }),
      ),
    enabled: projectId !== "",
    staleTime: staleTimes.repositories,
  });
}
