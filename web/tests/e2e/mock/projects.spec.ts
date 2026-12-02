import type { Page, Route } from "@playwright/test";
import { expect, expectNoA11yViolations, test } from "../fixtures";
import { signIn } from "../session";

// The Projects page against an in-memory stand-in for the AI Empire server,
// so the test checks the screen and the requests it sends, not Prism's
// random data. The server's own rules are covered by its S1 tests.

type Row = Record<string, unknown> & { id: string; version: number };

const NOW = "2026-12-02T10:00:00Z";

function fakeServer(page: Page) {
  const clients: Row[] = [
    { id: "c1", name: "Acme", version: 1, created_at: NOW, updated_at: NOW },
  ];
  const projects: Row[] = [
    {
      id: "p1",
      name: "Acme shop",
      client_id: "c1",
      start_mode: "automatic",
      merge_approval_required: false,
      max_attempts: 5,
      version: 1,
      created_at: NOW,
      updated_at: NOW,
    },
  ];
  const sent: {
    method: string;
    path: string;
    search: string;
    ifMatch?: string;
    body?: unknown;
  }[] = [];
  let conflictNext = false;

  const page_ = (items: Row[], size: number) => ({
    data: { items, total: items.length, page: 1, size, total_pages: 1 },
  });

  const handle = async (route: Route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace("/api/empire", "");
    const method = request.method();
    const body: unknown = request.postDataJSON();
    sent.push({
      method,
      path,
      search: new URL(request.url()).search,
      ifMatch: request.headers()["if-match"],
      body,
    });
    const [, kind, id] = path.split("/");
    const rows = kind === "clients" ? clients : projects;
    if (method === "GET" && !id) {
      return route.fulfill({
        json: page_(
          rows,
          Number(new URL(request.url()).searchParams.get("size") ?? 20),
        ),
      });
    }
    if (method === "POST") {
      const row = {
        ...(body as object),
        id: `${kind ?? ""}-${String(rows.length + 1)}`,
        version: 1,
        created_at: NOW,
        updated_at: NOW,
      };
      rows.push(row);
      return route.fulfill({ status: 201, json: { data: row } });
    }
    const row = rows.find((r) => r.id === id);
    if (method === "PATCH" && row) {
      if (conflictNext) {
        // Someone else saved first.
        conflictNext = false;
        row.version += 1;
        return route.fulfill({
          status: 409,
          json: {
            error: {
              code: "ERR_CONFLICT",
              message: "conflict",
              meta: { reason: "VERSION_CONFLICT" },
            },
          },
        });
      }
      Object.assign(row, body, { version: row.version + 1 });
      return route.fulfill({ json: { data: row } });
    }
    return route.fulfill({ status: 404, json: {} });
  };

  return {
    install: () => page.route(/\/api\/empire\/(clients|projects)/, handle),
    sent,
    conflictOnNextEdit: () => {
      conflictNext = true;
    },
  };
}

test.describe("projects", () => {
  test.beforeEach(async ({ context }) => {
    await signIn(context, { perms: ["empire:manage"] });
  });

  test("lists projects with their client and settings, axe clean", async ({
    page,
  }) => {
    await fakeServer(page).install();
    await page.goto("/projects");
    await expect(
      page.getByRole("heading", { level: 1, name: "Projects" }),
    ).toBeVisible();
    const row = page.getByRole("row", { name: /Acme shop/ });
    await expect(row).toContainText("Acme");
    await expect(row).toContainText("Automatic");
    await expect(row).toContainText("Merge automatically");
    await expect(row).toContainText("5");
    await expect(
      page
        .getByRole("navigation", { name: "Main" })
        .getByRole("link", { name: "Projects" }),
    ).toHaveAttribute("aria-current", "page");
    await expectNoA11yViolations(page);
    await page.screenshot({
      path: ".ui-review/projects-desktop.png",
      fullPage: true,
    });
  });

  test("creates a personal project with the defaults", async ({ page }) => {
    const server = fakeServer(page);
    await server.install();
    await page.goto("/projects");
    await page.getByRole("button", { name: "New project" }).first().click();
    const dialog = page.getByRole("dialog", { name: "New project" });
    await expect(dialog.getByLabel("Attempt limit")).toHaveValue("3");
    await expectNoA11yViolations(page);
    await dialog.getByLabel("Name").fill("Blog");
    await dialog.getByRole("button", { name: "Create project" }).click();
    await expect(dialog).toBeHidden();
    await expect(page.getByRole("row", { name: /Blog/ })).toContainText(
      "Personal",
    );
    expect(server.sent.find((r) => r.method === "POST")?.body).toEqual({
      name: "Blog",
      start_mode: "manual",
      merge_approval_required: true,
      max_attempts: 3,
    });
  });

  for (const value of ["0", "101"]) {
    test(`refuses an attempt limit of ${value}`, async ({ page }) => {
      await fakeServer(page).install();
      await page.goto("/projects");
      await page.getByRole("button", { name: "New project" }).first().click();
      const dialog = page.getByRole("dialog", { name: "New project" });
      await dialog.getByLabel("Name").fill("Blog");
      await dialog.getByLabel("Attempt limit").fill(value);
      await dialog.getByRole("button", { name: "Create project" }).click();
      await expect(dialog).toContainText("Enter a whole number from 1 to 100.");
    });
  }

  test("sorting a column puts the sort in the URL and the request", async ({
    page,
  }) => {
    const server = fakeServer(page);
    await server.install();
    await page.goto("/projects");
    await page.getByRole("button", { name: /^Name/ }).first().click();
    await expect(page).toHaveURL(/sort=name%2CASC/);
    await expect
      .poll(() => server.sent.some((r) => r.search.includes("sort=name%2CASC")))
      .toBe(true);
  });

  test("the Clients tab lists clients and starts its list fresh, axe clean", async ({
    page,
  }) => {
    await fakeServer(page).install();
    await page.goto("/projects?page=2");
    await page.getByRole("tab", { name: "Clients" }).click();
    await expect(page).toHaveURL(/\/projects\?tab=clients$/);
    await expect(page.getByRole("row", { name: /Acme/ })).toBeVisible();
    await expectNoA11yViolations(page);
  });

  test("an edit sends only what changed with If-Match; on a conflict Reload picks up the new version", async ({
    page,
  }) => {
    const server = fakeServer(page);
    await server.install();
    await page.goto("/projects");
    await page.getByRole("button", { name: "Edit" }).first().click();
    const dialog = page.getByRole("dialog", { name: "Edit project" });
    await expect(
      dialog.getByRole("combobox", { name: "Client" }),
    ).toBeDisabled();
    await dialog.getByLabel("Attempt limit").fill("2");

    server.conflictOnNextEdit();
    await dialog.getByRole("button", { name: "Save changes" }).click();
    await expect(dialog.getByRole("alert")).toBeVisible();
    await expect(dialog.getByLabel("Attempt limit")).toHaveValue("2");

    await dialog.getByRole("button", { name: "Reload" }).click();
    await expect(dialog).toBeHidden();
    await page.getByRole("button", { name: "Edit" }).first().click();
    await dialog.getByLabel("Attempt limit").fill("2");
    await dialog.getByRole("button", { name: "Save changes" }).click();
    await expect(dialog).toBeHidden();
    const patches = server.sent.filter((r) => r.method === "PATCH");
    expect(patches.map((r) => r.ifMatch)).toEqual(['"1"', '"2"']);
    expect(patches.at(-1)).toMatchObject({
      path: "/projects/p1",
      body: { max_attempts: 2 },
    });
  });

  test("creates and renames a client", async ({ page }) => {
    const server = fakeServer(page);
    await server.install();
    await page.goto("/projects?tab=clients");
    await page.getByRole("button", { name: "New client" }).click();
    let dialog = page.getByRole("dialog", { name: "New client" });
    await dialog.getByLabel("Name").fill("Globex");
    await dialog.getByRole("button", { name: "Create client" }).click();
    await expect(dialog).toBeHidden();

    await page
      .getByRole("row", { name: /^Acme/ })
      .getByRole("button", { name: "Rename" })
      .click();
    dialog = page.getByRole("dialog", { name: "Rename client" });
    await dialog.getByLabel("Name").fill("Acme Ltd");
    await dialog.getByRole("button", { name: "Save" }).click();
    await expect(dialog).toBeHidden();
    await expect(page.getByRole("row", { name: /Acme Ltd/ })).toBeVisible();
    expect(server.sent.filter((r) => r.method !== "GET")).toMatchObject([
      { method: "POST", path: "/clients", body: { name: "Globex" } },
      { method: "PATCH", path: "/clients/c1", ifMatch: '"1"' },
    ]);
  });

  test("works at phone width", async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 812 });
    await fakeServer(page).install();
    await page.goto("/projects");
    await expect(
      page.getByRole("list", { name: "Projects" }).getByText("Acme shop"),
    ).toBeVisible();
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    );
    expect(overflow).toBe(false);
    await page.screenshot({
      path: ".ui-review/projects-phone.png",
      fullPage: true,
    });
    await page.getByRole("button", { name: "Edit Acme shop" }).click();
    await expect(
      page.getByRole("dialog", { name: "Edit project" }),
    ).toBeVisible();
    await page.waitForTimeout(500); // let the open animation finish
    await page.screenshot({ path: ".ui-review/projects-phone-dialog.png" });
    await page.keyboard.press("Escape");
    await page.goto("/projects?tab=clients");
    await expect(
      page.getByRole("list", { name: "Clients" }).getByText("Acme"),
    ).toBeVisible();
    await page.screenshot({
      path: ".ui-review/projects-phone-clients.png",
      fullPage: true,
    });
  });
});

const DAY = 86_400_000;

/** Stand-ins for /credentials and /repositories. */
function fakeRepositories(page: Page) {
  const credentials: Record<string, unknown>[] = [
    {
      id: "cr1",
      project_id: "p1",
      kind: "github_token",
      last4: "wxyz",
      expires_at: new Date(Date.now() + 5 * DAY).toISOString(),
      version: 1,
      created_at: NOW,
      updated_at: NOW,
    },
  ];
  const repositories: Record<string, unknown>[] = [];
  const sent: { method: string; path: string; body?: unknown }[] = [];

  const handle = async (route: Route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace("/api/empire", "");
    const method = request.method();
    const body = request.postDataJSON() as Record<string, unknown> | null;
    sent.push({ method, path, body });
    if (path === "/credentials" && method === "GET") {
      return route.fulfill({ json: { data: credentials } });
    }
    if (path === "/credentials" && method === "POST" && body) {
      const value = String(body.value);
      const row = {
        id: "cr2",
        project_id: body.project_id,
        kind: "github_token",
        last4: value.slice(-4),
        expires_at: body.expires_at,
        version: 1,
        created_at: NOW,
        updated_at: NOW,
      };
      credentials.splice(
        0,
        credentials.length,
        ...credentials.filter((c) => c.project_id !== body.project_id),
        row,
      );
      return route.fulfill({ status: 201, json: { data: row } });
    }
    if (path === "/repositories" && method === "GET") {
      const project = url.searchParams.get("project_id");
      return route.fulfill({
        json: { data: repositories.filter((r) => r.project_id === project) },
      });
    }
    if (path === "/repositories" && method === "POST" && body) {
      if (String(body.clone_url).includes("private")) {
        return route.fulfill({
          status: 400,
          json: {
            error: {
              code: "ERR_BAD_REQUEST",
              message: "bad request",
              meta: {
                reason: "ACCESS_CHECK_FAILED",
                fields: {
                  clone_url:
                    "repository not found, or the token cannot read it",
                },
              },
            },
          },
        });
      }
      const row = {
        ...body,
        id: `r${String(repositories.length + 1)}`,
        version: 1,
        created_at: NOW,
        updated_at: NOW,
      };
      repositories.push(row);
      return route.fulfill({ status: 201, json: { data: row } });
    }
    return route.fulfill({ status: 404, json: {} });
  };

  return {
    install: () =>
      page.route(/\/api\/empire\/(credentials|repositories)/, handle),
    sent,
  };
}

test.describe("project repositories and GitHub token", () => {
  test.beforeEach(async ({ context }) => {
    await signIn(context, { perms: ["empire:manage"] });
  });

  test("the table shows only the token's last four and warns before it expires", async ({
    page,
  }) => {
    await fakeServer(page).install();
    await fakeRepositories(page).install();
    await page.goto("/projects");
    const row = page.getByRole("row", { name: /Acme shop/ });
    await expect(row).toContainText("•••• wxyz");
    await expect(row).toContainText("Expires soon");
  });

  test("stores a token, then adds a repository after a failed access check, axe clean", async ({
    page,
  }) => {
    const server = fakeServer(page);
    await server.install();
    const repos = fakeRepositories(page);
    await repos.install();
    await page.goto("/projects");
    await page
      .getByRole("row", { name: /Acme shop/ })
      .getByRole("button", { name: "Repositories" })
      .click();
    const dialog = page.getByRole("dialog", {
      name: "Acme shop: repositories",
    });
    await expect(dialog).toContainText("No repositories yet.");
    await expectNoA11yViolations(page);

    await dialog.getByLabel("New token").fill("github_pat_fresh1234");
    await dialog.getByRole("button", { name: "Replace token" }).click();
    await expect(dialog).toContainText("•••• 1234");
    await expect(dialog.getByLabel("New token")).toHaveValue("");
    await expect(page.getByText("github_pat_fresh1234")).toHaveCount(0);

    await dialog
      .getByLabel("Clone URL")
      .fill("https://github.com/acme/private");
    await dialog.getByRole("button", { name: "Add repository" }).click();
    await expect(dialog).toContainText(
      "repository not found, or the token cannot read it",
    );

    await dialog.getByLabel("Clone URL").fill("https://github.com/acme/shop");
    await dialog.getByLabel("Check command").fill("make check");
    await dialog.getByRole("button", { name: "Add repository" }).click();
    const list = dialog.getByRole("list", { name: "Repositories" });
    await expect(list).toContainText("https://github.com/acme/shop");
    await expect(list).toContainText("main · Go service");
    await expect(list).toContainText("make check");
    await page.screenshot({ path: ".ui-review/projects-repositories.png" });

    expect(repos.sent.filter((r) => r.method === "POST")).toMatchObject([
      {
        path: "/credentials",
        body: {
          project_id: "p1",
          kind: "github_token",
          value: "github_pat_fresh1234",
        },
      },
      {
        path: "/repositories",
        body: {
          project_id: "p1",
          clone_url: "https://github.com/acme/private",
        },
      },
      {
        path: "/repositories",
        body: {
          project_id: "p1",
          clone_url: "https://github.com/acme/shop",
          default_branch: "main",
          stack: "go-service",
          check_command: "make check",
        },
      },
    ]);
  });

  test("the repositories dialog works at phone width", async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 812 });
    await fakeServer(page).install();
    await fakeRepositories(page).install();
    await page.goto("/projects");
    await page
      .getByRole("button", { name: "Repositories and token of Acme shop" })
      .click();
    const dialog = page.getByRole("dialog", {
      name: "Acme shop: repositories",
    });
    await expect(dialog).toContainText("•••• wxyz");
    await page.waitForTimeout(500); // let the open animation finish
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    );
    expect(overflow).toBe(false);
    await page.screenshot({
      path: ".ui-review/projects-phone-repositories.png",
    });
  });
});
