import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { brand } from "@/config/brand";
import { EMPIRE_MANAGE } from "@/lib/authz/permissions";
import { requirePermission } from "@/lib/session/require-permission";
import { ProjectsScreen } from "@/features/projects/projects-screen";

export async function generateMetadata(): Promise<Metadata> {
  const t = await getTranslations("projects");
  return { title: `${t("title")} · ${brand.appName}` };
}

// /projects: the owner's clients and projects. Needs empire:manage; the
// server checks it again on every call.
export default async function ProjectsPage() {
  await requirePermission(EMPIRE_MANAGE);
  return <ProjectsScreen />;
}
