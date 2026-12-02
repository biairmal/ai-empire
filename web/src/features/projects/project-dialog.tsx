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
import { NumberInput } from "@/components/ui/number-input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { applyServerErrors } from "@/lib/api/apply-server-errors";
import { isApiError } from "@/lib/api/errors";
import { useErrorText } from "@/lib/api/use-error-text";
import { useErrorToast } from "@/lib/api/use-error-toast";
import {
  ATTEMPTS_MAX,
  ATTEMPTS_MIN,
  NAME_MAX,
  PROJECT_DEFAULTS,
  type Project,
  type ProjectChange,
  START_MODES,
  useClientChoices,
  useCreateProject,
  useUpdateProject,
} from "@/features/projects/use-projects";

// The project form, for a new project or an existing one. A project's client
// is chosen once, at creation. An edit sends only the fields that changed,
// with If-Match; on VERSION_CONFLICT the form keeps what was typed and offers
// Reload.

/** The attempt limit's bounds, for its error message. */
const RANGE = { min: ATTEMPTS_MIN, max: ATTEMPTS_MAX };

/** The client select's value for a project with no client. */
const PERSONAL = "personal";

type FormValues = {
  name: string;
  client_id: string;
  start_mode: (typeof START_MODES)[number];
  merge_approval_required: boolean;
  max_attempts: string;
};

const FIELDS = [
  "name",
  "client_id",
  "start_mode",
  "merge_approval_required",
  "max_attempts",
] as const;

function initialValues(project: Project | undefined): FormValues {
  return {
    name: project?.name ?? "",
    client_id: project?.client_id ?? PERSONAL,
    start_mode: project?.start_mode ?? PROJECT_DEFAULTS.start_mode,
    merge_approval_required:
      project?.merge_approval_required ??
      PROJECT_DEFAULTS.merge_approval_required,
    max_attempts: String(
      project?.max_attempts ?? PROJECT_DEFAULTS.max_attempts,
    ),
  };
}

/** The fields of values that differ from project. */
function changes(project: Project, values: FormValues): ProjectChange {
  const name = values.name.trim();
  const attempts = Number(values.max_attempts);
  return {
    ...(name !== project.name ? { name } : {}),
    ...(values.start_mode !== project.start_mode
      ? { start_mode: values.start_mode }
      : {}),
    ...(values.merge_approval_required !== project.merge_approval_required
      ? { merge_approval_required: values.merge_approval_required }
      : {}),
    ...(attempts !== project.max_attempts ? { max_attempts: attempts } : {}),
  };
}

function ProjectForm({
  project,
  onDone,
  onCancel,
}: {
  project: Project | undefined;
  onDone: () => void;
  onCancel: () => void;
}) {
  const t = useTranslations("projects.form");
  const errorText = useErrorText();
  const errorToast = useErrorToast();
  const clients = useClientChoices();
  const create = useCreateProject();
  // An edit form is only mounted with a project; the hook needs one either way.
  const update = useUpdateProject(project ?? { id: "", version: 1 });
  const [conflict, setConflict] = useState(false);
  const [message, setMessage] = useState<string | undefined>();

  const form = useForm<FormValues>({
    resolver: zodResolver(
      z.object({
        name: z
          .string()
          .trim()
          .min(1, { error: t("nameRequired") })
          .max(NAME_MAX, { error: t("nameTooLong", { max: NAME_MAX }) }),
        client_id: z.string(),
        start_mode: z.enum(START_MODES),
        merge_approval_required: z.boolean(),
        max_attempts: z
          .string()
          .trim()
          .refine(
            (v) =>
              /^\d+$/.test(v) &&
              Number(v) >= ATTEMPTS_MIN &&
              Number(v) <= ATTEMPTS_MAX,
            { error: t("attemptsInvalid", RANGE) },
          ),
      }),
    ),
    mode: "onTouched",
    defaultValues: initialValues(project),
  });

  const submit = async (values: FormValues) => {
    if (project) {
      const change = changes(project, values);
      if (Object.keys(change).length > 0) {
        await update.mutateAsync(change);
      }
      return;
    }
    await create.mutateAsync({
      name: values.name.trim(),
      start_mode: values.start_mode,
      merge_approval_required: values.merge_approval_required,
      max_attempts: Number(values.max_attempts),
      ...(values.client_id === PERSONAL ? {} : { client_id: values.client_id }),
    });
  };

  const onSubmit = form.handleSubmit(async (values) => {
    setMessage(undefined);
    setConflict(false);
    try {
      await submit(values);
      onDone();
    } catch (error) {
      if (isApiError(error) && error.reason === "VERSION_CONFLICT") {
        setConflict(true);
        return;
      }
      if (applyServerErrors(form, FIELDS, error).applied.length > 0) {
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
          changes={JSON.stringify(form.getValues(), null, 2)}
          onReload={() => {
            // The list refetched after the conflict; closing drops the stale form.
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
      <FormField
        control={form.control}
        name="client_id"
        label={t("client")}
        description={project ? t("clientFixed") : t("clientHint")}
        render={({ value, onChange, onBlur, ref, ...aria }) => (
          <Select
            value={value}
            onValueChange={onChange}
            disabled={project !== undefined}
          >
            <SelectTrigger
              {...aria}
              ref={ref}
              onBlur={onBlur}
              className="w-full"
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={PERSONAL}>{t("personal")}</SelectItem>
              {clients.data?.items.map((client) => (
                <SelectItem key={client.id} value={client.id}>
                  {client.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      />
      <div className="grid gap-5 sm:grid-cols-2">
        <FormField
          control={form.control}
          name="start_mode"
          label={t("startMode")}
          description={t(`startModeHint.${form.watch("start_mode")}`)}
          render={({ value, onChange, onBlur, ref, ...aria }) => (
            <Select value={value} onValueChange={onChange}>
              <SelectTrigger
                {...aria}
                ref={ref}
                onBlur={onBlur}
                className="w-full"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {START_MODES.map((mode) => (
                  <SelectItem key={mode} value={mode}>
                    {t(`startModes.${mode}`)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        />
        <FormField
          control={form.control}
          name="max_attempts"
          label={t("attempts")}
          description={t("attemptsHint")}
          required
          render={(field) => (
            <NumberInput
              {...field}
              min={ATTEMPTS_MIN}
              max={ATTEMPTS_MAX}
              inputMode="numeric"
            />
          )}
        />
      </div>
      <FormField
        control={form.control}
        name="merge_approval_required"
        label={t("approval")}
        description={t("approvalHint")}
        render={({ value, onChange, onBlur, ref, ...aria }) => (
          // Field stretches its direct children; the switch keeps its own width.
          <div>
            <Switch
              {...aria}
              ref={ref}
              checked={value}
              onCheckedChange={onChange}
              onBlur={onBlur}
            />
          </div>
        )}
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
          {project ? t("save") : t("create")}
        </SubmitButton>
      </DialogFooter>
    </form>
  );
}

/** The new-project or edit-project dialog; `project` undefined creates. */
export function ProjectDialog({
  open,
  onOpenChange,
  project,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  project?: Project | undefined;
}) {
  const t = useTranslations("projects.form");
  const close = () => {
    onOpenChange(false);
  };
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>
            {project ? t("editTitle") : t("createTitle")}
          </DialogTitle>
          <DialogDescription>{t("body")}</DialogDescription>
        </DialogHeader>
        {/* Mounted only while open, so every opening starts from the project shown. */}
        {open && (
          <ProjectForm
            project={project}
            onCancel={close}
            onDone={() => {
              close();
              toast.success(project ? t("saved") : t("created"));
            }}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}
