"use client";

import { useFormatter, useTranslations } from "next-intl";
import { useState } from "react";
import { ConfirmDialog } from "@/components/feedback/confirm-dialog";
import { ErrorState } from "@/components/feedback/error-state";
import { PageSkeleton } from "@/components/feedback/page-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { useErrorToast } from "@/lib/api/use-error-toast";
import type { TaskAction } from "@/features/board/types";
import { useTaskAction } from "@/features/board/use-board";
import { useTask, useTaskAudit } from "@/features/board/use-tasks";

const STATUSES = [
  "backlog",
  "queued",
  "running",
  "checking",
  "reviewing",
  "pr_open",
  "awaiting_merge",
  "blocked",
  "failed",
  "done",
  "cancelled",
] as const;

/**
 * A task: status, brief, the actions allowed now and its audit log. The brief
 * and every audit value are React text, so AI-written content can never run as
 * HTML.
 */
export function TaskScreen({ id }: { id: string }) {
  const t = useTranslations("task");
  const format = useFormatter();
  const errorToast = useErrorToast();
  const task = useTask(id);
  const audit = useTaskAudit(id);
  const act = useTaskAction();
  const [confirmCancel, setConfirmCancel] = useState(false);
  // Audit data is free-form JSON: only a known status is shown, by its label.
  const statusLabel = (value: unknown) => {
    const status = STATUSES.find((s) => s === value);
    return status ? t(`status.${status}`) : "";
  };

  if (task.isPending) {
    return <PageSkeleton />;
  }
  if (task.isError) {
    return (
      <ErrorState
        title={t("loadError")}
        error={task.error}
        onRetry={() => void task.refetch()}
        retrying={task.isFetching}
      />
    );
  }
  const data = task.data;
  const run = (action: TaskAction) => {
    act.mutate(
      { id, action },
      {
        onError: errorToast,
        onSettled: () => {
          setConfirmCancel(false);
        },
      },
    );
  };

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={<span className="break-words">{data.title}</span>}
        description={t(`status.${data.status}`)}
        action={
          <div className="flex gap-2">
            {data.actions.includes("start") && (
              <Button
                disabled={act.isPending}
                onClick={() => {
                  run("start");
                }}
              >
                {t("start")}
              </Button>
            )}
            {data.actions.includes("unstart") && (
              <Button
                variant="outline"
                disabled={act.isPending}
                onClick={() => {
                  run("unstart");
                }}
              >
                {t("moveBack")}
              </Button>
            )}
            {data.actions.includes("cancel") && (
              <Button
                variant="outline"
                disabled={act.isPending}
                onClick={() => {
                  setConfirmCancel(true);
                }}
              >
                {t("cancel")}
              </Button>
            )}
          </div>
        }
      />
      <dl className="flex flex-col gap-1 text-body">
        <dt className="text-faint">{t("priority")}</dt>
        <dd>{t(`priorities.${data.priority}`)}</dd>
        <dt className="text-faint">{t("heldBy")}</dt>
        <dd>{t(`holders.${data.held_by}`)}</dd>
        <dt className="text-faint">{t("created")}</dt>
        <dd>
          {format.dateTime(new Date(data.created_at), {
            dateStyle: "medium",
            timeStyle: "short",
          })}
        </dd>
      </dl>
      <section className="flex flex-col gap-2">
        <h2 className="text-section font-medium">{t("brief")}</h2>
        <p className="text-body break-words whitespace-pre-wrap">
          {data.brief}
        </p>
      </section>
      <section className="flex flex-col gap-2">
        <h2 className="text-section font-medium">{t("history")}</h2>
        {audit.isPending && <p className="text-faint">{t("loading")}</p>}
        {audit.isError && (
          <p role="alert" className="text-negative">
            {t("historyError")}
          </p>
        )}
        {audit.data && (
          <ol className="flex flex-col gap-2">
            {audit.data.items.map((event, i) => (
              <li key={i} className="text-body">
                <span className="font-medium">
                  {event.action === "status_changed"
                    ? t("statusChanged", {
                        from: statusLabel(event.data.from),
                        to: statusLabel(event.data.to),
                      })
                    : t("createdEvent")}
                </span>
                <span className="block text-small text-faint">
                  {t("by", { actor: t(`actors.${event.actor_kind}`) })}
                  <time className="block" dateTime={event.created_at}>
                    {format.dateTime(new Date(event.created_at), {
                      dateStyle: "medium",
                      timeStyle: "short",
                    })}
                  </time>
                </span>
              </li>
            ))}
          </ol>
        )}
      </section>
      <ConfirmDialog
        open={confirmCancel}
        onOpenChange={setConfirmCancel}
        title={t("cancelTitle", { title: data.title })}
        description={t("cancelBody")}
        confirmLabel={t("cancel")}
        destructive
        pending={act.isPending}
        onConfirm={() => {
          run("cancel");
        }}
      />
    </div>
  );
}
