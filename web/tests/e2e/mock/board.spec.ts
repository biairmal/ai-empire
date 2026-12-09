import { expect, expectNoA11yViolations, test } from "../fixtures";
import { signIn } from "../session";

// The board, through the BFF to Prism serving the AI Empire server's spec
// (`bun run mock:empire`). The columns are fixed in the browser so the test
// checks the wiring and the screen, not Prism's random data.

const COLUMNS = ["backlog", "queued", "in_progress", "waiting_for_you", "done"];

test.describe("board", () => {
  test("with empire:manage the home page is the board, every column empty, axe clean", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["empire:manage"] });
    await page.route(
      (url) => url.pathname === "/api/empire/board",
      (route) =>
        route.fulfill({
          json: {
            data: { columns: COLUMNS.map((key) => ({ key, cards: [] })) },
          },
        }),
    );
    await page.goto("/");
    await expect(
      page.getByRole("heading", { level: 1, name: "Board" }),
    ).toBeVisible();
    for (const name of [
      "Backlog",
      "Queued",
      "In progress",
      "Waiting for you",
      "Done",
    ]) {
      await expect(page.getByRole("region", { name })).toContainText(
        "No tasks",
      );
    }
    await expect(page.getByText("No tasks")).toHaveCount(COLUMNS.length);
    await expect(
      page
        .getByRole("navigation", { name: "Main" })
        .getByRole("link", { name: "Board" }),
    ).toHaveAttribute("aria-current", "page");
    await expectNoA11yViolations(page);
  });

  test("the board call reaches the server's spec through the BFF", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["empire:manage"] });
    const board = page.waitForResponse(
      (response) => new URL(response.url()).pathname === "/api/empire/board",
    );
    await page.goto("/");
    expect((await board).status()).toBe(200);
  });

  test("without empire:manage there is no Board link and / is 403", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["users:read"] });
    const response = await page.goto("/");
    expect(response?.status()).toBe(403);
    await expect(
      page
        .getByRole("navigation", { name: "Main" })
        .getByRole("link", { name: "Board" }),
    ).toHaveCount(0);
  });

  test("cards show their details; Start moves a backlog card; a phone shows one column; axe clean", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["empire:manage"] });
    const card = {
      id: "11111111-1111-4111-8111-111111111111",
      title: "Add login",
      status: "backlog",
      priority: "high",
      held_by: "agent",
      project_id: "22222222-2222-4222-8222-222222222222",
      project_name: "Blog",
      repository: "me/blog",
      created_at: "2026-12-01T00:00:00Z",
      actions: ["start", "cancel"],
    };
    let started = false;
    await page.route(
      (url) => url.pathname === "/api/empire/board",
      (route) =>
        route.fulfill({
          json: {
            data: {
              columns: COLUMNS.map((key) => ({
                key,
                cards:
                  key === (started ? "queued" : "backlog")
                    ? [
                        {
                          ...card,
                          status: started ? "queued" : "backlog",
                          actions: started
                            ? ["unstart", "cancel"]
                            : card.actions,
                        },
                      ]
                    : [],
              })),
            },
          },
        }),
    );
    await page.route(
      (url) => url.pathname === "/api/empire/tasks/" + card.id + "/start",
      (route) => {
        started = true;
        return route.fulfill({ json: { data: { ...card, status: "queued" } } });
      },
    );
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto("/");
    const backlog = page.getByRole("region", { name: "Backlog" });
    await expect(backlog.getByText("Blog · me/blog")).toBeVisible();
    await expectNoA11yViolations(page);
    await backlog.getByRole("button", { name: "Start" }).click();
    await expect(
      page.getByRole("region", { name: "Queued" }).getByText("Add login"),
    ).toBeVisible();

    await page.setViewportSize({ width: 390, height: 800 });
    await expect(page.getByRole("region", { name: "Queued" })).toBeHidden();
    await page.getByRole("button", { name: /^Backlog/ }).click();
    await expect(page.getByRole("region", { name: "Backlog" })).toBeVisible();
    await expect(page.getByRole("region", { name: "Queued" })).toBeHidden();
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    );
    expect(overflow).toBe(false);
    await page.screenshot({ path: ".ui-review/board-phone.png" });
  });
});
