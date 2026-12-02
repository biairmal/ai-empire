// @vitest-environment jsdom
import { screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";
import { Board } from "@/features/board/board";
import { renderWithIntl } from "../helpers/intl";
import { server } from "../msw/server";

const EMPTY = ["backlog", "queued", "in_progress", "waiting_for_you", "done"];

describe("Board", () => {
  it("shows every column from the server, each empty", async () => {
    server.use(
      http.get("*/api/empire/board", () =>
        HttpResponse.json({
          data: { columns: EMPTY.map((key) => ({ key, cards: [] })) },
        }),
      ),
    );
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

  it("says so when the board cannot load", async () => {
    server.use(
      http.get("*/api/empire/board", () =>
        HttpResponse.json(
          { error: { code: "ERR_INTERNAL", message: "boom" } },
          { status: 500 },
        ),
      ),
    );
    renderWithIntl(<Board />);
    expect(await screen.findByText("Couldn't load the board.")).toBeVisible();
  });
});
