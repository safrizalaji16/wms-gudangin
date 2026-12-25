import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("../libs/auth", () => ({ getToken: vi.fn(() => "token"), clearAuth: vi.fn() }));

import api from "../libs/api";
import { clearAuth } from "../libs/auth";

const assign = vi.fn();

function answerWith(status) {
  api.defaults.adapter = (config) => Promise.reject(Object.assign(new Error(`HTTP ${status}`), { config, response: { status } }));
}

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal("location", { ...window.location, assign });
});

describe("rejected requests", () => {
  it("ends the session when the token is no longer accepted", async () => {
    answerWith(401);
    await expect(api.get("/products")).rejects.toThrow("HTTP 401");
    expect(clearAuth).toHaveBeenCalled();
    expect(assign).toHaveBeenCalledWith("/login?expired=1");
  });

  it("leaves a failed login to the login form", async () => {
    answerWith(401);
    await expect(api.post("/auth/login", {})).rejects.toThrow("HTTP 401");
    expect(assign).not.toHaveBeenCalled();
  });

  it("keeps the session when an action is forbidden", async () => {
    answerWith(403);
    await expect(api.get("/users")).rejects.toThrow("HTTP 403");
    expect(clearAuth).not.toHaveBeenCalled();
  });
});
