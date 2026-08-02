import { describe, expect, it, vi } from "vitest";

const { fire } = vi.hoisted(() => ({
  fire: vi.fn(),
}));

vi.mock("sweetalert2", () => ({
  default: { fire },
}));

import { confirmWithReason } from "../libs/alert";

describe("confirmWithReason", () => {
  it("requires a non-empty cancellation reason", async () => {
    fire.mockResolvedValue({ isConfirmed: false });

    await confirmWithReason("Cancel inbound IN-1?");

    const config = fire.mock.calls[0][0];
    expect(config.input).toBe("textarea");
    expect(config.inputValidator("")).toBe("Cancellation reason is required");
    expect(config.inputValidator("   ")).toBe("Cancellation reason is required");
    expect(config.inputValidator("valid reason")).toBeNull();
  });
});
