"use client";

import Link from "next/link";
import { useFormatter, useTranslations } from "next-intl";
import { useState } from "react";
import { EmptyState } from "@/components/feedback/empty-state";
import { ErrorState } from "@/components/feedback/error-state";
import { PageSkeleton } from "@/components/feedback/page-skeleton";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useErrorToast } from "@/lib/api/use-error-toast";
import {
  type BoardCard,
  type BoardColumn,
  type ColumnKey,
} from "@/features/board/types";
import { useBoard, useTaskAction } from "@/features/board/use-board";
import { useProjectChoices } from "@/features/board/use-tasks";

const ALL = "all";

/** The column a card is dropped on: queued starts a task, backlog moves it back. */
function dropAction(card: BoardCard, target: ColumnKey) {
  if (target === "queued" && card.actions.includes("start")) {
    return "start";
  }
  if (target === "backlog" && card.actions.includes("unstart")) {
    return "unstart";
  }
  return undefined;
}

/**
 * The owner's board. From 768px up every column shows side by side; on a phone
 * one column shows, picked with the status switcher. A card moves by its
 * button or by drag, and only start and move-back can be dragged: nothing
 * approves by drag.
 */
export function Board() {
  const t = useTranslations("board");
  const errorToast = useErrorToast();
  const [project, setProject] = useState(ALL);
  const [active, setActive] = useState<ColumnKey>("backlog");
  const [dragging, setDragging] = useState<BoardCard | undefined>();
  const board = useBoard(project === ALL ? undefined : project);
  const projects = useProjectChoices();
  const act = useTaskAction();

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

  const move = (card: BoardCard, action: "start" | "unstart") => {
    act.mutate({ id: card.id, action }, { onError: errorToast });
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <Select value={project} onValueChange={setProject}>
          <SelectTrigger aria-label={t("project")} className="w-56">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>{t("allProjects")}</SelectItem>
            {projects.data?.items.map((p) => (
              <SelectItem key={p.id} value={p.id}>
                {p.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div
        role="group"
        aria-label={t("switcher")}
        className="flex gap-1 overflow-x-auto md:hidden"
      >
        {board.data.columns.map((column) => (
          <Button
            key={column.key}
            type="button"
            size="sm"
            variant={column.key === active ? "default" : "outline"}
            aria-pressed={column.key === active}
            onClick={() => {
              setActive(column.key);
            }}
          >
            {t(`columns.${column.key}`)} {column.cards.length}
          </Button>
        ))}
      </div>
      <div className="grid gap-4 md:grid-cols-5">
        {board.data.columns.map((column) => (
          <Column
            key={column.key}
            column={column}
            hiddenOnPhone={column.key !== active}
            canDrop={
              dragging !== undefined &&
              dropAction(dragging, column.key) !== undefined
            }
            onDrop={() => {
              const action = dragging && dropAction(dragging, column.key);
              if (dragging && action) {
                move(dragging, action);
              }
              setDragging(undefined);
            }}
            onMove={move}
            onDragCard={setDragging}
            busy={act.isPending}
          />
        ))}
      </div>
    </div>
  );
}

function Column({
  column,
  hiddenOnPhone,
  canDrop,
  onDrop,
  onMove,
  onDragCard,
  busy,
}: {
  column: BoardColumn;
  hiddenOnPhone: boolean;
  canDrop: boolean;
  onDrop: () => void;
  onMove: (card: BoardCard, action: "start" | "unstart") => void;
  onDragCard: (card: BoardCard | undefined) => void;
  busy: boolean;
}) {
  const t = useTranslations("board");
  const title = t(`columns.${column.key}`);
  return (
    <section
      aria-label={title}
      onDragOver={(event) => {
        if (canDrop) {
          event.preventDefault();
        }
      }}
      onDrop={(event) => {
        event.preventDefault();
        onDrop();
      }}
      className={`min-w-0 flex-col gap-2 rounded-lg bg-raised p-4 md:flex ${hiddenOnPhone ? "hidden" : "flex"} ${canDrop ? "ring-2 ring-ring" : ""}`}
    >
      <h2 className="text-section font-medium">
        {title} <span className="text-faint">{column.cards.length}</span>
      </h2>
      {column.cards.length === 0 ? (
        <EmptyState title={t("empty")} className="py-4" />
      ) : (
        <ul className="flex flex-col gap-2">
          {column.cards.map((card) => (
            <TaskCard
              key={card.id}
              card={card}
              onMove={onMove}
              onDragCard={onDragCard}
              busy={busy}
            />
          ))}
        </ul>
      )}
    </section>
  );
}

function TaskCard({
  card,
  onMove,
  onDragCard,
  busy,
}: {
  card: BoardCard;
  onMove: (card: BoardCard, action: "start" | "unstart") => void;
  onDragCard: (card: BoardCard | undefined) => void;
  busy: boolean;
}) {
  const t = useTranslations("board");
  const format = useFormatter();
  const movable =
    card.actions.includes("start") || card.actions.includes("unstart");
  return (
    <li
      draggable={movable}
      onDragStart={(event) => {
        // Firefox starts no drag unless data is set.
        event.dataTransfer.setData("text/plain", card.id);
        event.dataTransfer.effectAllowed = "move";
        onDragCard(card);
      }}
      onDragEnd={() => {
        onDragCard(undefined);
      }}
      className="flex flex-col gap-1 rounded-md bg-background p-3 text-body"
    >
      <Link
        href={`/tasks/${card.id}`}
        className="font-medium break-words hover:underline"
      >
        {card.title}
      </Link>
      <p className="text-small break-words text-faint">
        {t("cardRepo", {
          project: card.project_name,
          repository: card.repository,
        })}
      </p>
      <p className="text-small text-faint">
        {t("cardMeta", {
          priority: t(`priority.${card.priority}`),
          holder: t(`heldBy.${card.held_by}`),
          age: format.relativeTime(new Date(card.created_at)),
        })}
      </p>
      {card.actions.includes("start") && (
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy}
          onClick={() => {
            onMove(card, "start");
          }}
        >
          {t("start")}
        </Button>
      )}
      {card.actions.includes("unstart") && (
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy}
          onClick={() => {
            onMove(card, "unstart");
          }}
        >
          {t("moveBack")}
        </Button>
      )}
    </li>
  );
}
