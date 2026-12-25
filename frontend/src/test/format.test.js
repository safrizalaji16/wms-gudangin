import { describe, expect, it } from "vitest";
import { axisTicks } from "../utils/chart";
import { extractApiError } from "../utils/errors";
import { formatDate, formatSignedNumber, suggestDocumentNo, todayISO } from "../utils/format";
import { apiError } from "./fakeApi";

describe("format", () => {
  it("keeps a plain date on its own day in every time zone", () => {
    expect(formatDate("2026-01-31")).toBe("31 Jan 2026");
  });

  it("shows a dash for a missing or invalid date", () => {
    expect(formatDate(null)).toBe("-");
    expect(formatDate("bukan tanggal")).toBe("-");
  });

  it("always shows the sign of a change", () => {
    expect(formatSignedNumber(1200)).toBe("+1.200");
    expect(formatSignedNumber(-5)).toBe("−5");
    expect(formatSignedNumber(0)).toBe("0");
  });

  it("suggests a document number from the local time", () => {
    const now = new Date(2026, 0, 2, 3, 4, 5);
    expect(todayISO(now)).toBe("2026-01-02");
    expect(suggestDocumentNo("BM", now)).toBe("BM-20260102-030405");
  });
});

describe("axisTicks", () => {
  it.each([[0], [1], [7], [95], [1234], [98765]])("covers a maximum of %i with whole, even steps", (max) => {
    const ticks = axisTicks(max);
    expect(ticks[0]).toBe(0);
    expect(ticks.at(-1)).toBeGreaterThanOrEqual(max);
    expect(ticks.length).toBeLessThanOrEqual(6);
    ticks.forEach((tick, index) => expect(tick).toBe(index * ticks[1]));
    expect(ticks.every(Number.isInteger)).toBe(true);
  });
});

describe("extractApiError", () => {
  it("prefers the messages of invalid fields", () => {
    expect(extractApiError(apiError(400, "Data belum valid", { sku: "sku wajib diisi" }))).toBe("sku wajib diisi");
  });

  it("explains a lost connection", () => {
    expect(extractApiError({ isAxiosError: true })).toMatch(/tidak dapat terhubung/i);
  });
});
