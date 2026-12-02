import { getTranslations } from "next-intl/server";
import { EMPIRE_MANAGE } from "@/lib/authz/permissions";
import { requirePermission } from "@/lib/session/require-permission";
import { Board } from "@/features/board/board";
import { PageHeader } from "@/components/layout/page-header";

// The home page is the owner's board. Needs empire:manage; the server
// checks it again on every call.
export default async function BoardPage() {
  await requirePermission(EMPIRE_MANAGE);
  const t = await getTranslations("board");
  return (
    <div className="flex flex-col gap-6">
      <PageHeader title={t("title")} description={t("description")} />
      <Board />
    </div>
  );
}
