import { env } from "@/config/env";
import { createServiceProxy } from "@/lib/bff/proxy";

// The AI Empire server: /api/empire/<path> goes to EMPIRE_INTERNAL_URL/v1/<path>
// with the session's bearer token, when the allow-list permits it
// (docs/adding-a-module.md).

export const { GET, POST, PUT, PATCH, DELETE } = createServiceProxy({
  prefix: "/v1",
  baseUrl: () => env.EMPIRE_INTERNAL_URL,
  allow: { allow: ["board"] },
});
