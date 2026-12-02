import { expect, expectNoA11yViolations, test } from "../fixtures";
import { signIn } from "../session";

// The signed-in shell, navigation gating and the server permission gate
// (TRD 6.2, 9; APP_FLOW 2). /v1/me comes from tests/e2e/mock-identity.mts.

test.describe("signed-in shell", () => {
  test("FE-30 shows the home page (the board) inside the shell with the user's name", async ({
    page,
    context,
  }) => {
    await signIn(context, { name: "Dina Pratama", perms: ["empire:manage"] });
    await page.goto("/");
    await expect(page).toHaveURL("/");
    await expect(
      page.getByRole("heading", { level: 1, name: "Board" }),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: /Open account menu/ }),
    ).toContainText("Dina Pratama");
    await expectNoA11yViolations(page);
  });

  test("a user with users:read sees the Users link and opens the page", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["users:read"] });
    await page.goto("/");
    const nav = page.getByRole("navigation", { name: "Main" });
    await expect(nav.getByRole("heading", { name: "Admin" })).toBeVisible();
    await nav.getByRole("link", { name: "Users" }).click();
    await expect(page).toHaveURL("/admin/users");
    await expect(
      page.getByRole("heading", { level: 1, name: "Users" }),
    ).toBeVisible();
    await expect(nav.getByRole("link", { name: "Users" })).toHaveAttribute(
      "aria-current",
      "page",
    );
    await expectNoA11yViolations(page);
  });

  test("a user without users:read sees no Users link and gets 403 on /admin/users", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["notes:read"] });
    await page.goto("/");
    const nav = page.getByRole("navigation", { name: "Main" });
    await expect(nav.getByRole("link", { name: "Users" })).toHaveCount(0);
    await expect(nav.getByRole("heading", { name: "Admin" })).toHaveCount(0);

    const response = await page.goto("/admin/users");
    expect(response?.status()).toBe(403);
    await expect(
      page.getByRole("heading", {
        level: 1,
        name: "You don’t have permission to view this",
      }),
    ).toBeVisible();
    // The shell stays, so the user is not stranded.
    await expect(
      page.getByRole("button", { name: /Open account menu/ }),
    ).toBeVisible();
    await expectNoA11yViolations(page);
  });

  test("the super admin passes every permission check", async ({
    page,
    context,
  }) => {
    await signIn(context, { sa: true, perms: [] });
    const response = await page.goto("/admin/users");
    expect(response?.status()).toBe(200);
    await expect(
      page.getByRole("heading", { level: 1, name: "Users" }),
    ).toBeVisible();
  });

  test("FE-31 single mode shows no tenant switcher", async ({
    page,
    context,
  }) => {
    await signIn(context, { sa: true });
    await page.goto("/");
    await expect(
      page.getByRole("button", { name: /Open account menu/ }),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: /Switch tenant/ }),
    ).toHaveCount(0);
  });

  test("a revoked session is cleared and sent to sign-in with next", async ({
    page,
    context,
  }) => {
    await signIn(context, { revoked: true });
    await page.goto("/admin/users?page=2");
    await expect(page).toHaveURL(
      "/sign-in?reason=REFRESH_REUSED&next=%2Fadmin%2Fusers%3Fpage%3D2",
    );
    const names = (await context.cookies()).map((cookie) => cookie.name);
    expect(names).not.toContain("__Host-ws_at");
    expect(names).not.toContain("__Host-ws_rt");
  });
});

test.describe("at 375px", () => {
  test.use({ viewport: { width: 375, height: 812 } });

  test("the sidebar becomes a drawer that navigates and closes", async ({
    page,
    context,
  }) => {
    await signIn(context, { perms: ["users:read"] });
    await page.goto("/");
    await expect(page.getByRole("navigation", { name: "Main" })).toBeHidden();
    await page.getByRole("button", { name: "Open menu" }).click();
    const drawer = page.getByRole("dialog", { name: "Menu" });
    await expect(drawer).toBeVisible();
    // The drawer slides and fades in; axe reads colours blended with the page
    // behind it until that ends, so wait for the timed animations to finish
    // (scroll-linked ones, like the nav's scroll edges, never finish).
    await page.evaluate(() =>
      Promise.all(
        document
          .getAnimations()
          .filter((a) => a.timeline === document.timeline)
          .map((a) => a.finished),
      ).then(() => undefined),
    );
    await expectNoA11yViolations(page);
    await drawer.getByRole("link", { name: "Users" }).click();
    await expect(page).toHaveURL("/admin/users");
    await expect(drawer).toBeHidden();
    await expect(
      page.getByRole("heading", { level: 1, name: "Users" }),
    ).toBeVisible();
  });

  test("the page does not scroll sideways", async ({ page, context }) => {
    await signIn(context);
    await page.goto("/");
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
  });
});

test.describe("at 320px", () => {
  test.use({ viewport: { width: 320, height: 640 } });

  test("a very long person name truncates in the drawer and nothing scrolls sideways", async ({
    page,
    context,
  }) => {
    const long = "x".repeat(80);
    await signIn(context, { name: long });
    await page.goto("/");
    await page.getByRole("button", { name: "Open menu" }).click();
    const drawer = page.getByRole("dialog", { name: "Menu" });
    await expect(drawer).toBeVisible();
    const widths = await page.evaluate(() => ({
      page: document.documentElement.scrollWidth,
      view: document.documentElement.clientWidth,
    }));
    expect(widths.page).toBeLessThanOrEqual(widths.view);
    // The name is cut with an ellipsis inside the drawer. A fixed drawer clips
    // overflow without changing the page width, so check the style itself.
    const style = await drawer.getByTitle(long).evaluate((el) => {
      const computed = getComputedStyle(el);
      return {
        overflowX: computed.overflowX,
        textOverflow: computed.textOverflow,
        whiteSpace: computed.whiteSpace,
      };
    });
    expect(style).toEqual({
      overflowX: "hidden",
      textOverflow: "ellipsis",
      whiteSpace: "nowrap",
    });
  });
});
