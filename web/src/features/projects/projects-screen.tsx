"use client";

import {
  Briefcase,
  FolderGit2,
  FolderKanban,
  Pencil,
  Plus,
} from "lucide-react";
import { usePathname, useRouter } from "next/navigation";
import { useFormatter, useTranslations } from "next-intl";
import { useState } from "react";
import {
  DataTable,
  type DataTableColumn,
} from "@/components/data-table/data-table";
import { RowActions } from "@/components/data-table/row-actions";
import { useListParams } from "@/components/data-table/use-list-params";
import { EmptyState } from "@/components/feedback/empty-state";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useUrlTab } from "@/lib/use-url-tab";
import { ClientDialog } from "@/features/projects/client-dialog";
import { ProjectDialog } from "@/features/projects/project-dialog";
import {
  RepositoriesDialog,
  TokenSummary,
} from "@/features/projects/repositories-dialog";
import {
  type Client,
  type Project,
  useClientChoices,
  useClients,
  useProjects,
} from "@/features/projects/use-projects";
import { useGitHubTokens } from "@/features/projects/use-repositories";

// The Projects page: a Projects tab with every project and its settings, and
// a Clients tab with the clients that group them. Each tab is a list whose
// page and sort live in the URL; switching tabs starts the other list fresh.
// A table from 640px and cards below. New and Edit open dialogs; a
// project's Repositories action opens its GitHub token and repositories.

const TABS = ["projects", "clients"] as const;
type Tab = (typeof TABS)[number];

const LIST_CONFIG = { filters: [] } as const;

type Editing =
  | { kind: "project"; project?: Project }
  | { kind: "client"; client?: Client }
  | { kind: "repositories"; project: Project }
  | undefined;

/** The labels of a project's settings, shared by the table and its cards. */
function useSettingLabels() {
  const t = useTranslations("projects.table");
  return {
    start: (project: Project) => t(`startModes.${project.start_mode}`),
    approval: (project: Project) =>
      project.merge_approval_required ? t("approvalOn") : t("approvalOff"),
    attempts: (project: Project) =>
      t("attempts", { count: project.max_attempts }),
  };
}

function EditButton({
  label,
  onClick,
}: {
  label: string;
  onClick: () => void;
}) {
  return (
    <Button variant="ghost" size="icon-sm" aria-label={label} onClick={onClick}>
      <Pencil aria-hidden="true" />
    </Button>
  );
}

function ProjectsTable({
  onEdit,
  onRepositories,
  onCreate,
}: {
  onEdit: (project: Project) => void;
  onRepositories: (project: Project) => void;
  onCreate: () => void;
}) {
  const t = useTranslations("projects.table");
  const labels = useSettingLabels();
  const list = useListParams(LIST_CONFIG);
  const projects = useProjects(list.params);
  const clients = useClientChoices();
  const tokens = useGitHubTokens();
  const token = (project: Project, compact = false) => (
    <TokenSummary credential={tokens.data?.get(project.id)} compact={compact} />
  );
  const names = new Map(clients.data?.items.map((c) => [c.id, c.name]));
  const clientName = (project: Project) =>
    project.client_id
      ? (names.get(project.client_id) ?? t("unknownClient"))
      : t("personal");

  const columns: DataTableColumn<Project>[] = [
    {
      id: "name",
      header: t("name"),
      identity: true,
      sortField: "name",
      cell: (project) => <span className="font-medium">{project.name}</span>,
    },
    { id: "client", header: t("client"), cell: clientName },
    { id: "start", header: t("startMode"), cell: labels.start },
    { id: "approval", header: t("approval"), cell: labels.approval },
    {
      id: "attempts",
      header: t("maxAttempts"),
      align: "end",
      cell: (project) => project.max_attempts,
    },
    {
      id: "token",
      header: t("githubToken"),
      cell: (project) => token(project),
    },
    {
      id: "actions",
      header: <span className="sr-only">{t("actions")}</span>,
      align: "end",
      cell: (project) => (
        <RowActions
          name={project.name}
          inline={2}
          actions={[
            {
              id: "repositories",
              label: t("repositories"),
              icon: FolderGit2,
              onSelect: () => {
                onRepositories(project);
              },
            },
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
      sort={list.params.sort}
      onSortChange={list.setSort}
      onPageChange={list.setPage}
      onSizeChange={list.setSize}
      mobileCard={(project) => ({
        title: project.name,
        value: (
          <div className="flex items-center gap-inline-xs">
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={t("repositoriesNamed", { name: project.name })}
              onClick={() => {
                onRepositories(project);
              }}
            >
              <FolderGit2 aria-hidden="true" />
            </Button>
            <EditButton
              label={t("editNamed", { name: project.name })}
              onClick={() => {
                onEdit(project);
              }}
            />
          </div>
        ),
        meta: [
          token(project, true),
          clientName(project),
          labels.start(project),
          labels.approval(project),
          labels.attempts(project),
        ],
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

function ClientsTable({
  onEdit,
  onCreate,
}: {
  onEdit: (client: Client) => void;
  onCreate: () => void;
}) {
  const t = useTranslations("projects.clients");
  const format = useFormatter();
  const list = useListParams(LIST_CONFIG);
  const clients = useClients(list.params);
  const created = (client: Client) =>
    format.dateTime(new Date(client.created_at), { dateStyle: "medium" });

  const columns: DataTableColumn<Client>[] = [
    {
      id: "name",
      header: t("name"),
      identity: true,
      sortField: "name",
      cell: (client) => <span className="font-medium">{client.name}</span>,
    },
    {
      id: "created",
      header: t("created"),
      align: "end",
      sortField: "created_at",
      cell: created,
    },
    {
      id: "actions",
      header: <span className="sr-only">{t("actions")}</span>,
      align: "end",
      cell: (client) => (
        <RowActions
          name={client.name}
          inline={1}
          actions={[
            {
              id: "rename",
              label: t("rename"),
              icon: Pencil,
              onSelect: () => {
                onEdit(client);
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
      query={clients}
      getRowId={(client) => client.id}
      caption={t("caption")}
      errorTitle={t("loadFailed")}
      sort={list.params.sort}
      onSortChange={list.setSort}
      onPageChange={list.setPage}
      onSizeChange={list.setSize}
      mobileCard={(client) => ({
        title: client.name,
        value: (
          <EditButton
            label={t("renameNamed", { name: client.name })}
            onClick={() => {
              onEdit(client);
            }}
          />
        ),
        meta: [t("createdOn", { date: created(client) })],
      })}
      empty={
        <EmptyState
          icon={Briefcase}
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

export function ProjectsScreen() {
  const t = useTranslations("projects");
  const router = useRouter();
  const pathname = usePathname();
  const [tab] = useUrlTab<Tab>("tab", TABS);
  const [editing, setEditing] = useState<Editing>();

  // A new tab drops the other list's page and sort from the URL.
  const switchTab = (value: string) => {
    router.replace(value === "clients" ? `${pathname}?tab=clients` : pathname, {
      scroll: false,
    });
  };
  const create = () => {
    setEditing(tab === "clients" ? { kind: "client" } : { kind: "project" });
  };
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
          <Button onClick={create}>
            <Plus aria-hidden="true" />
            {tab === "clients" ? t("clients.create") : t("table.create")}
          </Button>
        }
      />
      <Tabs value={tab} onValueChange={switchTab}>
        <TabsList>
          <TabsTrigger value="projects">{t("tabs.projects")}</TabsTrigger>
          <TabsTrigger value="clients">{t("tabs.clients")}</TabsTrigger>
        </TabsList>
        <TabsContent value="projects" className="pt-4">
          <ProjectsTable
            onEdit={(project) => {
              setEditing({ kind: "project", project });
            }}
            onRepositories={(project) => {
              setEditing({ kind: "repositories", project });
            }}
            onCreate={create}
          />
        </TabsContent>
        <TabsContent value="clients" className="pt-4">
          <ClientsTable
            onEdit={(client) => {
              setEditing({ kind: "client", client });
            }}
            onCreate={create}
          />
        </TabsContent>
      </Tabs>
      <ProjectDialog
        open={editing?.kind === "project"}
        onOpenChange={onOpenChange}
        project={editing?.kind === "project" ? editing.project : undefined}
      />
      <RepositoriesDialog
        open={editing?.kind === "repositories"}
        onOpenChange={onOpenChange}
        project={editing?.kind === "repositories" ? editing.project : undefined}
      />
      <ClientDialog
        open={editing?.kind === "client"}
        onOpenChange={onOpenChange}
        client={editing?.kind === "client" ? editing.client : undefined}
      />
    </div>
  );
}
