"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { z } from "zod";
import { FormErrorSummary, FormField } from "@/components/forms/form-field";
import { SubmitButton } from "@/components/forms/submit-button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { applyServerErrors } from "@/lib/api/apply-server-errors";
import { useErrorText } from "@/lib/api/use-error-text";
import { BRIEF_MAX, PRIORITIES, TITLE_MAX } from "@/features/board/types";
import {
  useCreateTask,
  useProjectChoices,
  useRepositoryChoices,
} from "@/features/board/use-tasks";

type Values = {
  project_id: string;
  repository_id: string;
  title: string;
  brief: string;
  priority: (typeof PRIORITIES)[number];
};

/** The new-task form: project, repository of that project, title, brief, priority. */
export function NewTaskForm() {
  const t = useTranslations("task.form");
  const router = useRouter();
  const errorText = useErrorText();
  const create = useCreateTask();
  const [message, setMessage] = useState<string | undefined>();
  const projects = useProjectChoices();
  const form = useForm<Values>({
    resolver: zodResolver(
      z.object({
        project_id: z.string().min(1, { error: t("projectRequired") }),
        repository_id: z.string().min(1, { error: t("repositoryRequired") }),
        title: z
          .string()
          .trim()
          .min(1, { error: t("titleRequired") })
          .max(TITLE_MAX, { error: t("titleTooLong", { max: TITLE_MAX }) }),
        brief: z
          .string()
          .trim()
          .min(1, { error: t("briefRequired") })
          .max(BRIEF_MAX, { error: t("briefTooLong", { max: BRIEF_MAX }) }),
        priority: z.enum(PRIORITIES),
      }),
    ),
    mode: "onTouched",
    defaultValues: {
      project_id: "",
      repository_id: "",
      title: "",
      brief: "",
      priority: "normal",
    },
  });
  const projectId = useWatch({ control: form.control, name: "project_id" });
  const repositories = useRepositoryChoices(projectId);

  const onSubmit = form.handleSubmit(async (values) => {
    setMessage(undefined);
    try {
      const task = await create.mutateAsync({
        ...values,
        title: values.title.trim(),
        brief: values.brief.trim(),
      });
      router.push(`/tasks/${task.id}`);
    } catch (error) {
      const fields = [
        "project_id",
        "repository_id",
        "title",
        "brief",
        "priority",
      ] as const;
      if (applyServerErrors(form, [...fields], error).applied.length > 0) {
        return;
      }
      setMessage(errorText(error).text);
    }
  });

  return (
    <form
      method="post"
      noValidate
      className="flex max-w-2xl flex-col gap-5"
      onSubmit={(event) => {
        void onSubmit(event);
      }}
    >
      <FormField
        control={form.control}
        name="project_id"
        label={t("project")}
        required
        render={({ value, onChange, onBlur, ref, ...aria }) => (
          <Select
            value={value}
            onValueChange={(v) => {
              onChange(v);
              form.setValue("repository_id", "");
            }}
          >
            <SelectTrigger
              {...aria}
              ref={ref}
              onBlur={onBlur}
              className="w-full"
            >
              <SelectValue placeholder={t("choose")} />
            </SelectTrigger>
            <SelectContent>
              {projects.data?.items.map((p) => (
                <SelectItem key={p.id} value={p.id}>
                  {p.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      />
      <FormField
        control={form.control}
        name="repository_id"
        label={t("repository")}
        required
        render={({ value, onChange, onBlur, ref, ...aria }) => (
          <Select
            value={value}
            onValueChange={onChange}
            disabled={projectId === ""}
          >
            <SelectTrigger
              {...aria}
              ref={ref}
              onBlur={onBlur}
              className="w-full"
            >
              <SelectValue placeholder={t("choose")} />
            </SelectTrigger>
            <SelectContent>
              {repositories.data?.map((r) => (
                <SelectItem key={r.id} value={r.id}>
                  {r.clone_url.replace("https://github.com/", "")}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      />
      <FormField
        control={form.control}
        name="title"
        label={t("title")}
        required
        render={(field) => <Input {...field} autoComplete="off" />}
      />
      <FormField
        control={form.control}
        name="brief"
        label={t("brief")}
        description={t("briefHint")}
        required
        render={(field) => <Textarea {...field} rows={8} />}
      />
      <FormField
        control={form.control}
        name="priority"
        label={t("priority")}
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
              {PRIORITIES.map((p) => (
                <SelectItem key={p} value={p}>
                  {t(`priorities.${p}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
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
      <div>
        <SubmitButton pending={form.formState.isSubmitting}>
          {t("create")}
        </SubmitButton>
      </div>
    </form>
  );
}
