import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { brand } from "@/config/brand";
import { EMPIRE_MANAGE } from "@/lib/authz/permissions";
import { requirePermission } from "@/lib/session/require-permission";
import { PageHeader } from "@/components/layout/page-header";
import { NewTaskForm } from "@/features/board/new-task-form";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("task.form");
  return { title: `${t("pageTitle")} · ${brand.appName}` };
}

// /tasks/new: hand off a task. Needs empire:manage; the server checks it again.
export default async function NewTaskPage() {
  await requirePermission(EMPIRE_MANAGE);
  const t = await getTranslations("task.form");
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("pageTitle")} description={t("pageDescription")} />
      <NewTaskForm />
    </div>
  );
}
