// @vitest-environment jsdom
import { describe, expect, it, beforeEach } from "vitest";
import { clearSession, getStoredUser, getToken, setSession } from "./api";

describe("session storage", () => {
  beforeEach(() => localStorage.clear());

  it("persists and clears the session", () => {
    expect(getToken()).toBeNull();
    setSession("tok", { id: 1, username: "manager", name: "Product Manager", role: "Product Manager" });
    expect(getToken()).toBe("tok");
    expect(getStoredUser()?.username).toBe("manager");

    clearSession();
    expect(getToken()).toBeNull();
    expect(getStoredUser()).toBeNull();
  });
});
