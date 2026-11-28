// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import "./testkit";
import { SelfDev } from "./SelfDev";

const status = {
  root: "C:/reasonix",
  current: "b1",
  previous: "",
  running: { build: "b1", pid: 7, startedAt: "2026-11-29T00:00:00Z" },
  builds: [{ id: "b1", commit: "abc123", builtAt: "2026-11-29T00:00:00Z", size: 1 }],
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("self-development panel", () => {
  it("shows the active build and switches to the latest", async () => {
    const fetch = vi.fn(async (url: string) =>
      url === "/selfdev/status"
        ? ({ ok: true, status: 200, json: async () => status } as Response)
        : ({ ok: true, status: 200, json: async () => ({ current: "b1" }) } as Response));
    vi.stubGlobal("fetch", fetch);
    render(<SelfDev />);
    expect((await screen.findAllByText("b1")).length).toBeGreaterThan(0);
    await userEvent.click(screen.getByRole("button", { name: "切换" }));
    await waitFor(() =>
      expect(fetch).toHaveBeenCalledWith("/selfdev/switch", expect.objectContaining({ method: "POST" })),
    );
  });

  it("surfaces a failed action", async () => {
    const fetch = vi.fn(async (url: string) =>
      url === "/selfdev/status"
        ? ({ ok: true, status: 200, json: async () => status } as Response)
        : ({ ok: false, status: 500, json: async () => ({ error: "build failed" }) } as Response));
    vi.stubGlobal("fetch", fetch);
    render(<SelfDev />);
    await screen.findAllByText("b1");
    await userEvent.click(screen.getByRole("button", { name: "构建" }));
    expect((await screen.findByRole("alert")).textContent).toContain("build failed");
  });
});
