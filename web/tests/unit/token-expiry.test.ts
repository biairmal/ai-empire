import { describe, expect, it } from "vitest";
import { expiryState } from "@/features/projects/use-repositories";

const NOW = Date.parse("2026-12-02T10:00:00Z");
const days = (n: number) => new Date(NOW + n * 86_400_000).toISOString();

describe("expiryState", () => {
  it.each([
    ["no expiry", undefined, "ok"],
    ["a month away", days(30), "ok"],
    ["just over 14 days", days(14.1), "ok"],
    ["exactly 14 days", days(14), "soon"],
    ["tomorrow", days(1), "soon"],
    ["now", days(0), "expired"],
    ["last week", days(-7), "expired"],
  ] as const)("%s is %s", (_, expiresAt, want) => {
    expect(expiryState(expiresAt, NOW)).toBe(want);
  });
});
