"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServiceClient, unwrap } from "@/lib/api/client";
import { queryKeys, staleTimes } from "@/lib/api/query-keys";
import type { EmpirePaths, TaskAction } from "@/features/board/types";

// The board and the task actions, through the BFF proxy at /api/empire
// (src/app/api/empire/[...path]/route.ts).

export const empireApi = createServiceClient<EmpirePaths>("/api/empire");

/** How often the board refetches, so work done elsewhere shows up. */
export const BOARD_REFETCH_INTERVAL = 5000;

/** The board, of one project or (no `projectId`) of all of them. */
export function useBoard(projectId?: string) {
  return useQuery({
    queryKey: queryKeys.board.ofProject(projectId),
    queryFn: () =>
      unwrap(
        empireApi.GET("/board", {
          params: { query: projectId ? { project_id: projectId } : {} },
        }),
      ),
    staleTime: staleTimes.board,
    refetchInterval: BOARD_REFETCH_INTERVAL,
  });
}

/** `POST /v1/tasks/{id}/{start,unstart,cancel}`; the board and the task refetch after. */
export function useTaskAction() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, action }: { id: string; action: TaskAction }) =>
      unwrap(
        action === "start"
          ? empireApi.POST("/tasks/{id}/start", { params: { path: { id } } })
          : action === "unstart"
            ? empireApi.POST("/tasks/{id}/unstart", {
                params: { path: { id } },
              })
            : empireApi.POST("/tasks/{id}/cancel", {
                params: { path: { id } },
              }),
      ),
    // Also after a failure: an ILLEGAL_TRANSITION means the screen is stale.
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.board.all });
      return queryClient.invalidateQueries({ queryKey: queryKeys.tasks.all });
    },
  });
}
