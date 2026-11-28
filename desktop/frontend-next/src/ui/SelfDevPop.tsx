import { useCallback, useEffect, useRef, useState } from "react";
import { t } from "../i18n";
import { reason } from "../i18n/kernel";
import type { HubPort, SelfDevStatus } from "../port/hub";
import { useDismiss } from "./dismiss";
import { StudioIcon } from "./StudioIcon";
import { TooltipButton } from "./TooltipButton";

type Action = "build" | "switch" | "rollback";

const doneNote = (action: Action) =>
  action === "build"
    ? t("settings.selfdev_built")
    : action === "switch"
      ? t("settings.selfdev_switched")
      : t("settings.selfdev_rolled_back");

/** Iteration panes name their host selfdev-<id>: the kernel serving the
 *  conversation is the one the build store belongs to, so these actions reach
 *  that machine rather than the window's own. */
export const isIterationHost = (host?: string) => !!host && host.startsWith("selfdev-");

/** The chrome's build/switch/rollback for an iteration pane. The build and the
 *  pointer live on the machine the pane runs on, so the call goes through the
 *  host book's link rather than this window's own /selfdev routes. */
export function SelfDevPop({ hub, host }: { hub: HubPort; host: string }) {
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState<Action | "">("");
  const [status, setStatus] = useState<SelfDevStatus | null>(null);
  const [note, setNote] = useState("");
  const box = useRef<HTMLDivElement>(null);
  const close = useCallback(() => setOpen(false), []);
  useDismiss(open, box, close);

  // Read each time the card opens: a build made from the terminal must show up
  // here, and the store is the only authority on what is current.
  useEffect(() => {
    if (!open) return;
    let live = true;
    setNote("");
    hub
      .selfDevStatus(host)
      .then((now) => {
        if (live) setStatus(now);
      })
      .catch((e: unknown) => {
        if (live) setNote(reason(e));
      });
    return () => {
      live = false;
    };
  }, [open, host, hub]);

  const act = async (action: Action) => {
    setBusy(action);
    setNote("");
    try {
      await hub.selfDevAction(host, action);
      setNote(doneNote(action));
      setStatus(await hub.selfDevStatus(host).catch(() => status));
    } catch (e) {
      setNote(reason(e));
    } finally {
      setBusy("");
    }
  };

  if (!isIterationHost(host)) return null;
  const builds = status?.builds ?? [];
  return (
    <div className="selfdevpop" ref={box}>
      <TooltipButton
        className="thbtn"
        data-action="selfdev.menu"
        aria-expanded={open}
        aria-label={t("settings.selfdev_pane")}
        title={t("settings.selfdev_pane_hint")}
        onClick={() => setOpen((v) => !v)}
      >
        <StudioIcon name="package" />
      </TooltipButton>
      {open && (
        <div className="selfdevcard" role="group" aria-label={t("settings.selfdev_pane")}>
          <b>{status?.current ? t("settings.selfdev_current_n", { id: status.current }) : t("settings.selfdev_no_builds")}</b>
          <div className="srow-acts">
            <button type="button" className="btn sm" disabled={!!busy} onClick={() => void act("build")}>
              {busy === "build" ? "…" : t("settings.selfdev_build")}
            </button>
            <button type="button" className="btn sm" disabled={!!busy || builds.length === 0} onClick={() => void act("switch")}>
              {busy === "switch" ? "…" : t("settings.selfdev_switch")}
            </button>
            <button type="button" className="btn sm" disabled={!!busy || !status?.previous} onClick={() => void act("rollback")}>
              {t("settings.selfdev_rollback")}
            </button>
          </div>
          {note && (
            <p className="rnote" role="status">
              {note}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
