"use client";

import { useTranslations } from "next-intl";
import { EmptyState } from "@/components/feedback/empty-state";
import { ErrorState } from "@/components/feedback/error-state";
import { PageSkeleton } from "@/components/feedback/page-skeleton";
import type { BoardColumn } from "@/features/board/types";
import { useBoard } from "@/features/board/use-board";

/** The owner's board: one column per stage, stacked on a phone. */
export function Board() {
  const t = useTranslations("board");
  const board = useBoard();

  if (board.isPending) {
    return <PageSkeleton />;
  }
  if (board.isError) {
    return (
      <ErrorState
        title={t("loadError")}
        error={board.error}
        onRetry={() => void board.refetch()}
        retrying={board.isFetching}
      />
    );
  }
  return (
    <div className="grid gap-4 md:grid-cols-5">
      {board.data.columns.map((column) => (
        <Column key={column.key} column={column} />
      ))}
    </div>
  );
}

function Column({ column }: { column: BoardColumn }) {
  const t = useTranslations("board");
  const title = t(`columns.${column.key}`);
  return (
    <section
      aria-label={title}
      className="flex min-w-0 flex-col gap-2 rounded-lg bg-raised p-4"
    >
      <h2 className="text-section font-medium">{title}</h2>
      {column.cards.length === 0 ? (
        <EmptyState title={t("empty")} className="py-4" />
      ) : (
        <ul className="flex flex-col gap-2">
          {column.cards.map((card) => (
            <li
              key={card.id}
              className="rounded-md bg-background p-3 text-body"
            >
              {card.title}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
