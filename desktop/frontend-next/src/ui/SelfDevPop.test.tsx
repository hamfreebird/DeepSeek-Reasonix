// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import "./testkit";
import { SelfDevPop } from "./SelfDevPop";
import type { HubPort, SelfDevStatus } from "../port/hub";

const status: SelfDevStatus = {
  root: "C:/reasonix/selfdev",
  current: "b2",
  previous: "b1",
  running: { build: "b2", pid: 7, startedAt: "2026-11-29T00:00:00Z" },
  builds: [
    { id: "b2", commit: "abc123", builtAt: "2026-11-29T00:00:00Z", size: 1 },
    { id: "b1", commit: "def456", builtAt: "2026-11-28T00:00:00Z", size: 1 },
  ],
};

function hubWith(over: Partial<HubPort> = {}) {
  return {
    selfDevStatus: vi.fn(async () => status),
    selfDevAction: vi.fn(async () => ({ current: "b2" })),
    ...over,
  } as unknown as HubPort;
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

describe("iteration pane controls", () => {
  it("builds and switches on the machine the conversation runs on", async () => {
    const hub = hubWith();
    render(<SelfDevPop hub={hub} host="selfdev-iter1" />);
    await userEvent.click(screen.getByRole("button", { name: "迭代" }));
    expect((await screen.findAllByText(/b2/)).length).toBeGreaterThan(0);
    await userEvent.click(screen.getByRole("button", { name: "构建" }));
    await waitFor(() => expect(hub.selfDevAction).toHaveBeenCalledWith("selfdev-iter1", "build"));
    await waitFor(() => expect(screen.getByText("已构建，可切换")).toBeTruthy());
    await userEvent.click(screen.getByRole("button", { name: "切换" }));
    await waitFor(() => expect(hub.selfDevAction).toHaveBeenCalledWith("selfdev-iter1", "switch"));
  });

  it("says why an action failed instead of closing over it", async () => {
    const hub = hubWith({
      selfDevAction: vi.fn(async () => {
        throw new Error("build failed");
      }),
    });
    render(<SelfDevPop hub={hub} host="selfdev-iter1" />);
    await userEvent.click(screen.getByRole("button", { name: "迭代" }));
    await screen.findAllByText(/b2/);
    await userEvent.click(screen.getByRole("button", { name: "构建" }));
    expect((await screen.findByRole("status")).textContent).toContain("build failed");
  });

  it("stays out of a pane that is not an iteration workspace", () => {
    render(<SelfDevPop hub={hubWith()} host="gpu-box" />);
    expect(screen.queryByRole("button", { name: "迭代" })).toBeNull();
  });
});
