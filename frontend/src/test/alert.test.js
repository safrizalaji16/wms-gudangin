import { beforeEach, describe, expect, it, vi } from "vitest";

const { fire } = vi.hoisted(() => ({ fire: vi.fn() }));

vi.mock("sweetalert2", () => ({ default: { mixin: () => ({ fire }) } }));

import { askCancellationReason, confirmAction, notifySuccess } from "../libs/alert";

beforeEach(() => fire.mockReset());

describe("askCancellationReason", () => {
  it("rejects an empty reason and trims the given one", async () => {
    fire.mockResolvedValue({ isConfirmed: true, value: "  salah input  " });

    expect(await askCancellationReason("barang masuk BM-1")).toBe("salah input");
    const { inputValidator } = fire.mock.calls[0][0];
    expect(inputValidator("   ")).toBe("Alasan pembatalan wajib diisi");
    expect(inputValidator("salah input")).toBeNull();
  });

  it("returns null when the dialog is dismissed", async () => {
    fire.mockResolvedValue({ isConfirmed: false });
    expect(await askCancellationReason("barang masuk BM-1")).toBeNull();
  });
});

it("never passes user text to an option that renders HTML", async () => {
  fire.mockResolvedValue({ isConfirmed: true });
  notifySuccess("<img src=x onerror=alert(1)>");
  await confirmAction({ title: "<b>x</b>", text: "<b>y</b>", confirmText: "Ya" });

  fire.mock.calls.forEach(([options]) => {
    expect(options).not.toHaveProperty("title");
    expect(options).not.toHaveProperty("html");
  });
});
