"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { ConflictBanner } from "@/components/feedback/conflict-banner";
import { toast } from "@/components/feedback/toast";
import { FormErrorSummary, FormField } from "@/components/forms/form-field";
import { SubmitButton } from "@/components/forms/submit-button";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { applyServerErrors } from "@/lib/api/apply-server-errors";
import { isApiError } from "@/lib/api/errors";
import { useErrorText } from "@/lib/api/use-error-text";
import { useErrorToast } from "@/lib/api/use-error-toast";
import {
  type Client,
  NAME_MAX,
  useCreateClient,
  useRenameClient,
} from "@/features/projects/use-projects";

// The new-client or rename-client form. A rename sends If-Match; on
// VERSION_CONFLICT the form keeps the name typed and offers Reload.

function ClientForm({
  client,
  onDone,
  onCancel,
}: {
  client: Client | undefined;
  onDone: () => void;
  onCancel: () => void;
}) {
  const t = useTranslations("projects.clientForm");
  const errorText = useErrorText();
  const errorToast = useErrorToast();
  const create = useCreateClient();
  const rename = useRenameClient(client ?? { id: "", version: 1 });
  const [conflict, setConflict] = useState(false);
  const [message, setMessage] = useState<string | undefined>();
  const form = useForm<{ name: string }>({
    resolver: zodResolver(
      z.object({
        name: z
          .string()
          .trim()
          .min(1, { error: t("nameRequired") })
          .max(NAME_MAX, { error: t("nameTooLong", { max: NAME_MAX }) }),
      }),
    ),
    mode: "onTouched",
    defaultValues: { name: client?.name ?? "" },
  });

  const onSubmit = form.handleSubmit(async ({ name }) => {
    setMessage(undefined);
    setConflict(false);
    try {
      if (!client) {
        await create.mutateAsync(name.trim());
      } else if (name.trim() !== client.name) {
        await rename.mutateAsync(name.trim());
      }
      onDone();
    } catch (error) {
      if (isApiError(error) && error.reason === "VERSION_CONFLICT") {
        setConflict(true);
        return;
      }
      if (applyServerErrors(form, ["name"], error).applied.length > 0) {
        return;
      }
      const described = errorText(error);
      if (described.treatment === "toast") {
        errorToast(described);
        return;
      }
      setMessage(described.text);
    }
  });

  return (
    <form
      method="post"
      noValidate
      className="flex flex-col gap-5"
      onSubmit={(event) => {
        void onSubmit(event);
      }}
    >
      {conflict && (
        <ConflictBanner
          changes={form.getValues("name")}
          onReload={() => {
            setConflict(false);
            onCancel();
          }}
        />
      )}
      <FormField
        control={form.control}
        name="name"
        label={t("name")}
        required
        render={(field) => <Input {...field} autoComplete="off" />}
      />
      <FormErrorSummary
        invalidCount={
          form.formState.submitCount > 0
            ? Object.keys(form.formState.errors).length
            : 0
        }
        message={message}
      />
      <DialogFooter>
        <Button type="button" variant="outline" onClick={onCancel}>
          {t("cancel")}
        </Button>
        <SubmitButton pending={form.formState.isSubmitting}>
          {client ? t("save") : t("create")}
        </SubmitButton>
      </DialogFooter>
    </form>
  );
}

/** The new-client or rename dialog; `client` undefined creates. */
export function ClientDialog({
  open,
  onOpenChange,
  client,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  client?: Client | undefined;
}) {
  const t = useTranslations("projects.clientForm");
  const close = () => {
    onOpenChange(false);
  };
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {client ? t("editTitle") : t("createTitle")}
          </DialogTitle>
          <DialogDescription>{t("body")}</DialogDescription>
        </DialogHeader>
        {open && (
          <ClientForm
            client={client}
            onCancel={close}
            onDone={() => {
              close();
              toast.success(client ? t("saved") : t("created"));
            }}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}
