import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { brand } from "@/config/brand";
import { EMPIRE_MANAGE } from "@/lib/authz/permissions";
import { requirePermission } from "@/lib/session/require-permission";
import { TaskScreen } from "@/features/board/task-screen";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("task");
  return { title: `${t("title")} · ${brand.appName}` };
}

// /tasks/{id}: one task. Needs empire:manage; the server checks it again.
export default async function TaskPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const [{ id }] = await Promise.all([
    params,
    requirePermission(EMPIRE_MANAGE),
  ]);
  return <TaskScreen id={decodeURIComponent(id)} />;
}
