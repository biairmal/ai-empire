"use client";

import { useQuery } from "@tanstack/react-query";
import { createServiceClient, unwrap } from "@/lib/api/client";
import { queryKeys, staleTimes } from "@/lib/api/query-keys";
import type { EmpirePaths } from "@/features/board/types";

// The board, through the BFF proxy at /api/empire
// (src/app/api/empire/[...path]/route.ts).

export const empireApi = createServiceClient<EmpirePaths>("/api/empire");

/** How often the board refetches, so work done elsewhere shows up. */
export const BOARD_REFETCH_INTERVAL = 5000;

export function useBoard() {
  return useQuery({
    queryKey: queryKeys.board.all,
    queryFn: () => unwrap(empireApi.GET("/board")),
    staleTime: staleTimes.board,
    refetchInterval: BOARD_REFETCH_INTERVAL,
  });
}
