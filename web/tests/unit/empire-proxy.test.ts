import { http, HttpResponse } from "msw";
import { NextRequest } from "next/server";
import { afterEach, describe, expect, it, vi } from "vitest";
import type * as EmpireRoute from "@/app/api/empire/[...path]/route";
import { CSRF_HEADER, CSRF_HEADER_VALUE } from "@/lib/bff/csrf";
import { sealSessionCookies } from "@/lib/session/cookies";
import { server } from "../msw/server";
import { fakeAccessToken, tokenResponse } from "../helpers/tokens";

// The AI Empire proxy route (TRD 7.4): /api/empire/<path> goes to
// EMPIRE_INTERNAL_URL/v1/<path> with the session's bearer token.

const APP = "http://localhost:3000";
const EMPIRE = "http://empire.test";
const ACCESS = fakeAccessToken({ sid: "family-1", sub: "user-1" });

async function cookie(): Promise<string> {
  const specs = await sealSessionCookies(
    tokenResponse({}, { access_token: ACCESS }),
  );
  return specs
    .filter((spec) => spec.value)
    .map((spec) => `${spec.name}=${spec.value}`)
    .join("; ");
}

type Route = typeof EmpireRoute;

async function call(
  route: Route,
  path: string[],
  init: {
    method?: string;
    headers?: Record<string, string>;
    body?: string;
  } = {},
) {
  const method = init.method ?? "GET";
  const request = new NextRequest(`${APP}/api/empire/${path.join("/")}`, {
    method,
    headers: {
      cookie: await cookie(),
      ...(method === "GET"
        ? {}
        : { origin: APP, [CSRF_HEADER]: CSRF_HEADER_VALUE }),
      ...init.headers,
    },
    ...(init.body === undefined ? {} : { body: init.body }),
  });
  return route[method as "GET"](request, {
    params: Promise.resolve({ path }),
  });
}

afterEach(() => {
  vi.unstubAllEnvs();
  vi.resetModules();
});

describe("empire proxy", () => {
  it("forwards /api/empire/board to the server's /v1/board with the bearer token", async () => {
    let seen: Request | undefined;
    server.use(
      http.get(`${EMPIRE}/v1/board`, ({ request }) => {
        seen = request;
        return HttpResponse.json({ data: { columns: [] } });
      }),
    );
    const route = await import("@/app/api/empire/[...path]/route");
    const response = await call(route, ["board"]);
    expect(response.status).toBe(200);
    expect(seen?.headers.get("authorization")).toBe(`Bearer ${ACCESS}`);
  });

  it("refuses paths outside the allow-list with 404 NOT_ALLOWED", async () => {
    const route = await import("@/app/api/empire/[...path]/route");
    const response = await call(route, ["internal", "board"]);
    expect(response.status).toBe(404);
    const body = (await response.json()) as {
      error: { meta: { reason: string } };
    };
    expect(body.error.meta.reason).toBe("NOT_ALLOWED");
  });
});
