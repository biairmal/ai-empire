// @vitest-environment jsdom
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";
import { Board } from "@/features/board/board";
import { TaskScreen } from "@/features/board/task-screen";
import { renderWithIntl } from "../helpers/intl";
import { server } from "../msw/server";

const KEYS = ["backlog", "queued", "in_progress", "waiting_for_you", "done"];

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

function board(cards: Record<string, unknown[]> = {}) {
  return http.get("*/api/empire/board", () =>
    HttpResponse.json({
      data: { columns: KEYS.map((key) => ({ key, cards: cards[key] ?? [] })) },
    }),
  );
}

const noProjects = http.get("*/api/empire/projects", () =>
  HttpResponse.json({ data: { items: [], total: 0, page: 1, size: 100 } }),
);

describe("Board", () => {
  it("shows every column from the server, each empty", async () => {
    server.use(board(), noProjects);
    renderWithIntl(<Board />);
    const columns = await screen.findAllByRole("region");
    expect(columns.map((column) => column.getAttribute("aria-label"))).toEqual([
      "Backlog",
      "Queued",
      "In progress",
      "Waiting for you",
      "Done",
    ]);
    for (const column of columns) {
      expect(within(column).getByText("No tasks")).toBeInTheDocument();
    }
  });

  it("shows a card's project, repository and priority, and starts it by button", async () => {
    let started = false;
    server.use(
      board({ backlog: [card] }),
      noProjects,
      http.post(`*/api/empire/tasks/${card.id}/start`, () => {
        started = true;
        return HttpResponse.json({ data: { ...card, status: "queued" } });
      }),
    );
    renderWithIntl(<Board />);
    const backlog = await screen.findByRole("region", { name: "Backlog" });
    expect(within(backlog).getByText("Add login")).toBeInTheDocument();
    expect(within(backlog).getByText(/Blog · me\/blog/)).toBeInTheDocument();
    expect(within(backlog).getByText(/High priority/)).toBeInTheDocument();
    await userEvent.click(
      within(backlog).getByRole("button", { name: "Start" }),
    );
    await waitFor(() => {
      expect(started).toBe(true);
    });
  });

  it("offers only the actions the server allows: no Start on a running task", async () => {
    server.use(
      board({
        in_progress: [{ ...card, status: "running", actions: ["cancel"] }],
      }),
      noProjects,
    );
    renderWithIntl(<Board />);
    const column = await screen.findByRole("region", { name: "In progress" });
    expect(within(column).queryByRole("button")).toBeNull();
  });

  it("has a status switcher for a phone", async () => {
    server.use(board(), noProjects);
    renderWithIntl(<Board />);
    const switcher = await screen.findByRole("group", { name: "Show column" });
    expect(within(switcher).getAllByRole("button")).toHaveLength(5);
  });

  it("says so when the board cannot load", async () => {
    server.use(
      http.get("*/api/empire/board", () =>
        HttpResponse.json(
          { error: { code: "ERR_INTERNAL", message: "boom" } },
          { status: 500 },
        ),
      ),
      noProjects,
    );
    renderWithIntl(<Board />);
    expect(await screen.findByText("Couldn't load the board.")).toBeVisible();
  });
});

describe("TaskScreen", () => {
  it("renders an AI-written brief as plain text, never as HTML", async () => {
    const evil = '<img src=x onerror="alert(1)"><script>alert(2)</script>';
    server.use(
      http.get(`*/api/empire/tasks/${card.id}`, () =>
        HttpResponse.json({
          data: {
            ...card,
            brief: evil,
            version: 1,
            repository_id: card.project_id,
            updated_at: card.created_at,
          },
        }),
      ),
      http.get(`*/api/empire/tasks/${card.id}/audit`, () =>
        HttpResponse.json({
          data: {
            items: [
              {
                actor_kind: "owner",
                actor_id: "x",
                action: "status_changed",
                data: { from: "backlog", to: "<b>queued</b>" },
                created_at: card.created_at,
              },
            ],
          },
        }),
      ),
    );
    const { container } = renderWithIntl(<TaskScreen id={card.id} />);
    expect(await screen.findByText(evil)).toBeInTheDocument();
    expect(container.querySelector("img, script, b")).toBeNull();
    expect(
      await screen.findByText(/Moved from backlog to <b>queued<\/b>/),
    ).toBeInTheDocument();
  });
});
