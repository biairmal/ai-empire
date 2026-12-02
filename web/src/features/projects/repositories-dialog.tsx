"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useFormatter, useNow, useTranslations } from "next-intl";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { toast } from "@/components/feedback/toast";
import { FormErrorSummary, FormField } from "@/components/forms/form-field";
import { PasswordInput } from "@/components/forms/password-input";
import { SubmitButton } from "@/components/forms/submit-button";
import { Badge } from "@/components/ui/badge";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
import { applyServerErrors } from "@/lib/api/apply-server-errors";
import { useErrorText } from "@/lib/api/use-error-text";
import { useErrorToast } from "@/lib/api/use-error-toast";
import type { Project } from "@/features/projects/use-projects";
import {
  type Credential,
  expiryState,
  STACKS,
  useAddRepository,
  useGitHubTokens,
  useRepositories,
  useStoreGitHubToken,
} from "@/features/projects/use-repositories";

// A project's GitHub token and repositories in one dialog. The token is
// write-only: the owner sees its last four characters and expiry, and can
// replace it. Adding a repository runs the server's access check; a failure
// shows under the clone URL.

/** What the form sends when a field is left blank. */
const DEFAULT_BRANCH = "main";

/** Where an error that names no form field goes. */
function useFormMessage() {
  const errorText = useErrorText();
  const errorToast = useErrorToast();
  return (error: unknown, setMessage: (m: string) => void) => {
    const described = errorText(error);
    if (described.treatment === "toast") {
      errorToast(described);
      return;
    }
    setMessage(described.text);
  };
}

/**
 * A stored token as `•••• abcd`, its expiry, and a warning when it expires
 * within 14 days or already has. Shared by the table and the dialog.
 */
export function TokenSummary({
  credential,
  compact = false,
}: {
  credential: Credential | undefined;
  /** Leaves out the date, for a one-line card where it would push the warning out of view. */
  compact?: boolean;
}) {
  const t = useTranslations("projects.token");
  const format = useFormatter();
  const now = useNow({ updateInterval: 60_000 });
  if (!credential) {
    return <span className="text-muted-foreground">{t("none")}</span>;
  }
  const state = expiryState(credential.expires_at, now.getTime());
  const date = credential.expires_at
    ? format.dateTime(new Date(credential.expires_at), { dateStyle: "medium" })
    : undefined;
  return (
    <span className="inline-flex flex-wrap items-center gap-inline-sm">
      <span className="font-mono text-mono">
        {t("masked", { last4: credential.last4 })}
      </span>
      {!compact && (
        <span className="text-meta text-muted-foreground">
          {date ? t("expiresOn", { date }) : t("noExpiry")}
        </span>
      )}
      {state === "soon" && <Badge variant="warning">{t("expiresSoon")}</Badge>}
      {state === "expired" && <Badge variant="negative">{t("expired")}</Badge>}
    </span>
  );
}

type TokenValues = { value: string; expires_at: string | null };

function TokenForm({
  projectId,
  replacing,
}: {
  projectId: string;
  replacing: boolean;
}) {
  const t = useTranslations("projects.token");
  const store = useStoreGitHubToken(projectId);
  const report = useFormMessage();
  const [message, setMessage] = useState<string | undefined>();
  const form = useForm<TokenValues>({
    resolver: zodResolver(
      z.object({
        value: z
          .string()
          .trim()
          .min(8, { error: t("valueRequired") })
          .max(500, { error: t("valueTooLong") }),
        expires_at: z.string().nullable(),
      }),
    ),
    mode: "onTouched",
    defaultValues: { value: "", expires_at: null },
  });

  const onSubmit = form.handleSubmit(async (values) => {
    setMessage(undefined);
    try {
      await store.mutateAsync({
        value: values.value.trim(),
        // The token stops working at the start of the day it expires.
        ...(values.expires_at
          ? { expires_at: `${values.expires_at}T00:00:00Z` }
          : {}),
      });
      form.reset();
      toast.success(replacing ? t("replaced") : t("stored"));
    } catch (error) {
      if (
        applyServerErrors(form, ["value", "expires_at"], error).applied.length >
        0
      ) {
        return;
      }
      report(error, setMessage);
    }
  });

  return (
    <form
      method="post"
      noValidate
      className="flex flex-col gap-stack-md"
      onSubmit={(event) => {
        void onSubmit(event);
      }}
    >
      <div className="grid gap-stack-md sm:grid-cols-2">
        <FormField
          control={form.control}
          name="value"
          label={replacing ? t("newValue") : t("value")}
          description={t("valueHint")}
          required
          render={(field) => <PasswordInput {...field} autoComplete="off" />}
        />
        <FormField
          control={form.control}
          name="expires_at"
          label={t("expiry")}
          description={t("expiryHint")}
          optional
          render={(field) => (
            <DatePicker
              id={field.id}
              aria-invalid={field["aria-invalid"]}
              aria-describedby={field["aria-describedby"]}
              value={field.value}
              onValueChange={field.onChange}
            />
          )}
        />
      </div>
      <FormErrorSummary
        invalidCount={
          form.formState.submitCount > 0
            ? Object.keys(form.formState.errors).length
            : 0
        }
        message={message}
      />
      <div className="flex justify-end">
        <SubmitButton pending={form.formState.isSubmitting}>
          {replacing ? t("replace") : t("store")}
        </SubmitButton>
      </div>
    </form>
  );
}

type RepoValues = {
  clone_url: string;
  default_branch: string;
  stack: (typeof STACKS)[number];
  check_command: string;
};

const REPO_FIELDS = [
  "clone_url",
  "default_branch",
  "stack",
  "check_command",
] as const;

function AddRepositoryForm({ projectId }: { projectId: string }) {
  const t = useTranslations("projects.repositories");
  const add = useAddRepository(projectId);
  const report = useFormMessage();
  const [message, setMessage] = useState<string | undefined>();
  const form = useForm<RepoValues>({
    resolver: zodResolver(
      z.object({
        clone_url: z
          .string()
          .trim()
          .regex(/^https:\/\/github\.com\/[^/\s]+\/[^/\s]+?\/?$/, {
            error: t("urlInvalid"),
          }),
        default_branch: z
          .string()
          .trim()
          .min(1, { error: t("branchRequired") })
          .max(255),
        stack: z.enum(STACKS),
        check_command: z.string().max(1000, { error: t("commandTooLong") }),
      }),
    ),
    mode: "onTouched",
    defaultValues: {
      clone_url: "",
      default_branch: DEFAULT_BRANCH,
      stack: "go-service",
      check_command: "",
    },
  });

  const onSubmit = form.handleSubmit(async (values) => {
    setMessage(undefined);
    const command = values.check_command.trim();
    try {
      await add.mutateAsync({
        clone_url: values.clone_url.trim(),
        default_branch: values.default_branch.trim(),
        stack: values.stack,
        ...(command ? { check_command: command } : {}),
      });
      form.reset();
      toast.success(t("added"));
    } catch (error) {
      if (applyServerErrors(form, REPO_FIELDS, error).applied.length > 0) {
        return;
      }
      report(error, setMessage);
    }
  });

  return (
    <form
      method="post"
      noValidate
      className="flex flex-col gap-stack-md"
      onSubmit={(event) => {
        void onSubmit(event);
      }}
    >
      <FormField
        control={form.control}
        name="clone_url"
        label={t("cloneUrl")}
        description={t("cloneUrlHint")}
        required
        render={(field) => (
          <Input
            {...field}
            type="url"
            inputMode="url"
            autoComplete="off"
            spellCheck={false}
            placeholder={t("cloneUrlPlaceholder")}
          />
        )}
      />
      <div className="grid gap-stack-md sm:grid-cols-2">
        <FormField
          control={form.control}
          name="default_branch"
          label={t("branch")}
          required
          render={(field) => (
            <Input {...field} autoComplete="off" spellCheck={false} />
          )}
        />
        <FormField
          control={form.control}
          name="stack"
          label={t("stack")}
          required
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
                {STACKS.map((stack) => (
                  <SelectItem key={stack} value={stack}>
                    {t(`stacks.${stack}`)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
        />
      </div>
      <FormField
        control={form.control}
        name="check_command"
        label={t("checkCommand")}
        description={t("checkCommandHint")}
        optional
        render={(field) => (
          <Input
            {...field}
            className="font-mono"
            autoComplete="off"
            spellCheck={false}
          />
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
      <div className="flex justify-end">
        <SubmitButton pending={form.formState.isSubmitting}>
          {t("add")}
        </SubmitButton>
      </div>
    </form>
  );
}

function RepositoryList({ projectId }: { projectId: string }) {
  const t = useTranslations("projects.repositories");
  const repositories = useRepositories(projectId);
  if (repositories.isPending) {
    return <p className="text-meta text-muted-foreground">{t("loading")}</p>;
  }
  if (repositories.isError) {
    return (
      <p role="alert" className="text-body text-negative">
        {t("loadFailed")}
      </p>
    );
  }
  if (repositories.data.length === 0) {
    return <p className="text-meta text-muted-foreground">{t("empty")}</p>;
  }
  return (
    <ul
      aria-label={t("listLabel")}
      className="flex flex-col divide-y divide-rule rounded-lg border border-border"
    >
      {repositories.data.map((repo) => (
        <li key={repo.id} className="flex flex-col gap-stack-xs p-inset-sm">
          <span className="font-mono text-mono break-all">
            {repo.clone_url}
          </span>
          <span className="text-meta text-muted-foreground">
            {t("meta", {
              branch: repo.default_branch,
              stack: t(`stacks.${repo.stack}`),
            })}
          </span>
          <span className="text-small text-muted-foreground">
            {repo.check_command ? (
              <>
                {t("checkCommandLabel")}
                <code className="ml-1 font-mono break-all">
                  {repo.check_command}
                </code>
              </>
            ) : (
              t("stackCheck")
            )}
          </span>
        </li>
      ))}
    </ul>
  );
}

/** The GitHub token and repositories of `project`. */
export function RepositoriesDialog({
  open,
  onOpenChange,
  project,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  project: Project | undefined;
}) {
  const t = useTranslations("projects.repositories");
  const tToken = useTranslations("projects.token");
  const tokens = useGitHubTokens();
  const credential = project ? tokens.data?.get(project.id) : undefined;
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="lg">
        <DialogHeader>
          <DialogTitle>{t("title", { name: project?.name ?? "" })}</DialogTitle>
          <DialogDescription>{t("body")}</DialogDescription>
        </DialogHeader>
        {open && project && (
          <DialogBody className="flex flex-col gap-stack-lg">
            <section
              aria-labelledby="token-heading"
              className="flex flex-col gap-stack-md"
            >
              <div className="flex flex-col gap-stack-xs">
                <h3 id="token-heading" className="text-section">
                  {tToken("heading")}
                </h3>
                <TokenSummary credential={credential} />
              </div>
              <TokenForm
                projectId={project.id}
                replacing={credential !== undefined}
              />
            </section>
            <Separator />
            <section
              aria-labelledby="repositories-heading"
              className="flex flex-col gap-stack-md"
            >
              <h3 id="repositories-heading" className="text-section">
                {t("heading")}
              </h3>
              <RepositoryList projectId={project.id} />
              <AddRepositoryForm projectId={project.id} />
            </section>
          </DialogBody>
        )}
      </DialogContent>
    </Dialog>
  );
}
