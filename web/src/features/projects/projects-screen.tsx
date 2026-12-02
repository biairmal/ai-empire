"use client";

import { Briefcase, FolderKanban, Pencil, Plus } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import {
  DataTable,
  type DataTableColumn,
} from "@/components/data-table/data-table";
import { RowActions } from "@/components/data-table/row-actions";
import { useListParams } from "@/components/data-table/use-list-params";
import { EmptyState } from "@/components/feedback/empty-state";
import { ErrorState } from "@/components/feedback/error-state";
import { SkeletonBar } from "@/components/feedback/page-skeleton";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ClientDialog } from "@/features/projects/client-dialog";
import { ProjectDialog } from "@/features/projects/project-dialog";
import {
  type Client,
  type Project,
  useClients,
  useProjects,
} from "@/features/projects/use-projects";

// The Projects page: every project with its settings, and the clients that
// group them. A table from 640px and cards below. New project and New client
// open dialogs; a row's Edit opens the same dialog for that row.

const LIST_CONFIG = { filters: [] } as const;

type Editing =
  | { kind: "project"; project?: Project }
  | { kind: "client"; client?: Client }
  | undefined;

function ProjectsTable({
  clientName,
  onEdit,
  onCreate,
}: {
  clientName: (project: Project) => string;
  onEdit: (project: Project) => void;
  onCreate: () => void;
}) {
  const t = useTranslations("projects.table");
  const list = useListParams(LIST_CONFIG);
  const projects = useProjects(list.params);

  const settings = (project: Project) => [
    t(`startModes.${project.start_mode}`),
    project.merge_approval_required ? t("approvalOn") : t("approvalOff"),
    t("attempts", { count: project.max_attempts }),
  ];

  const columns: DataTableColumn<Project>[] = [
    {
      id: "name",
      header: t("name"),
      identity: true,
      cell: (project) => <span className="font-medium">{project.name}</span>,
    },
    { id: "client", header: t("client"), cell: clientName },
    {
      id: "start",
      header: t("startMode"),
      cell: (project) => t(`startModes.${project.start_mode}`),
    },
    {
      id: "approval",
      header: t("approval"),
      cell: (project) =>
        project.merge_approval_required ? t("approvalOn") : t("approvalOff"),
    },
    {
      id: "attempts",
      header: t("maxAttempts"),
      align: "end",
      cell: (project) => project.max_attempts,
    },
    {
      id: "actions",
      header: <span className="sr-only">{t("actions")}</span>,
      align: "end",
      cell: (project) => (
        <RowActions
          name={project.name}
          inline={1}
          actions={[
            {
              id: "edit",
              label: t("edit"),
              icon: Pencil,
              onSelect: () => {
                onEdit(project);
              },
            },
          ]}
        />
      ),
    },
  ];

  return (
    <DataTable
      columns={columns}
      query={projects}
      getRowId={(project) => project.id}
      caption={t("caption")}
      errorTitle={t("loadFailed")}
      onPageChange={list.setPage}
      onSizeChange={list.setSize}
      mobileCard={(project) => ({
        title: project.name,
        value: (
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={t("editNamed", { name: project.name })}
            onClick={() => {
              onEdit(project);
            }}
          >
            <Pencil aria-hidden="true" />
          </Button>
        ),
        meta: [clientName(project), ...settings(project)],
      })}
      empty={
        <EmptyState
          icon={FolderKanban}
          title={t("empty")}
          description={t("emptyBody")}
          action={
            <Button onClick={onCreate}>
              <Plus aria-hidden="true" />
              {t("create")}
            </Button>
          }
        />
      }
    />
  );
}

function ClientsCard({
  onEdit,
  onCreate,
}: {
  onEdit: (client: Client) => void;
  onCreate: () => void;
}) {
  const t = useTranslations("projects.clients");
  const clients = useClients();

  let body: React.ReactNode;
  if (clients.isPending) {
    body = <SkeletonBar className="h-10 w-full" />;
  } else if (clients.isError) {
    body = (
      <ErrorState
        title={t("loadFailed")}
        error={clients.error}
        onRetry={() => void clients.refetch()}
      />
    );
  } else if (clients.data.items.length === 0) {
    body = (
      <EmptyState
        icon={Briefcase}
        title={t("empty")}
        description={t("emptyBody")}
      />
    );
  } else {
    body = (
      <ul className="flex flex-col divide-y divide-border">
        {clients.data.items.map((client) => (
          <li
            key={client.id}
            className="flex min-h-11 items-center justify-between gap-3 py-1"
          >
            <span className="min-w-0 truncate text-body">{client.name}</span>
            <Button
              variant="ghost"
              size="sm"
              aria-label={t("renameNamed", { name: client.name })}
              onClick={() => {
                onEdit(client);
              }}
            >
              <Pencil aria-hidden="true" />
              {t("rename")}
            </Button>
          </li>
        ))}
      </ul>
    );
  }

  return (
    <Card
      title={t("title")}
      description={t("description")}
      action={
        <Button variant="outline" size="sm" onClick={onCreate}>
          <Plus aria-hidden="true" />
          {t("create")}
        </Button>
      }
    >
      {body}
    </Card>
  );
}

export function ProjectsScreen() {
  const t = useTranslations("projects");
  const clients = useClients();
  const [editing, setEditing] = useState<Editing>();

  const names = new Map(clients.data?.items.map((c) => [c.id, c.name]));
  const clientName = (project: Project) =>
    project.client_id
      ? (names.get(project.client_id) ?? t("table.unknownClient"))
      : t("table.personal");
  const onOpenChange = (open: boolean) => {
    if (!open) {
      setEditing(undefined);
    }
  };

  return (
    <div className="flex flex-col gap-6">
      <PageHeader
        title={t("title")}
        description={t("description")}
        action={
          <Button
            onClick={() => {
              setEditing({ kind: "project" });
            }}
          >
            <Plus aria-hidden="true" />
            {t("table.create")}
          </Button>
        }
      />
      <ProjectsTable
        clientName={clientName}
        onEdit={(project) => {
          setEditing({ kind: "project", project });
        }}
        onCreate={() => {
          setEditing({ kind: "project" });
        }}
      />
      <ClientsCard
        onEdit={(client) => {
          setEditing({ kind: "client", client });
        }}
        onCreate={() => {
          setEditing({ kind: "client" });
        }}
      />
      <ProjectDialog
        open={editing?.kind === "project"}
        onOpenChange={onOpenChange}
        project={editing?.kind === "project" ? editing.project : undefined}
      />
      <ClientDialog
        open={editing?.kind === "client"}
        onOpenChange={onOpenChange}
        client={editing?.kind === "client" ? editing.client : undefined}
      />
    </div>
  );
}
