import { useCallback, useEffect, useState } from "react";
import { t } from "../i18n";

interface Build {
  id: string;
  commit: string;
  builtAt: string;
  size: number;
}

interface Status {
  root: string;
  current: string;
  previous: string;
  running: { build: string; pid: number; startedAt: string };
  builds: Build[];
}

async function call(path: string, init?: RequestInit): Promise<unknown> {
  const res = await fetch(path, { cache: "no-store", ...init });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((body as { error?: string }).error || res.statusText);
  return body;
}

export function SelfDev() {
  const [status, setStatus] = useState<Status | null>(null);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    setStatus((await call("/selfdev/status")) as Status);
  }, []);

  useEffect(() => {
    load().catch((e: Error) => setError(e.message));
  }, [load]);

  const act = async (name: string, body?: unknown) => {
    setBusy(name);
    setError("");
    try {
      await call(`/selfdev/${name}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: body ? JSON.stringify(body) : undefined,
      });
      await load();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy("");
    }
  };

  const builds = status?.builds ?? [];

  return (
    <div className="srow" data-selfdev>
      {error && <p className="rnote" data-s="bad" role="alert">{error}</p>}
      <div className="srow-line">
        <span className="srow-k">{t("settings.selfdev_current")}</span>
        <code>{status?.current || t("settings.selfdev_no_builds")}</code>
      </div>
      {status?.running.build && (
        <div className="srow-line">
          <span className="srow-k">{t("settings.selfdev_running")}</span>
          <code>{status.running.build}</code>
          <span className="srow-hint">pid {status.running.pid}</span>
        </div>
      )}
      <div className="srow-acts">
        <button type="button" className="btn sm" disabled={!!busy} onClick={() => act("build")}>
          {busy === "build" ? "…" : t("settings.selfdev_build")}
        </button>
        <button type="button" className="btn sm" disabled={!!busy} onClick={() => act("switch", { id: "latest" })}>
          {t("settings.selfdev_switch")}
        </button>
        <button type="button" className="btn sm" disabled={!!busy} onClick={() => act("rollback")}>
          {t("settings.selfdev_rollback")}
        </button>
      </div>
      {builds.length > 0 && (
        <ul className="srow-list" aria-label={t("settings.selfdev")}>
          {builds.map((b) => (
            <li key={b.id} data-active={b.id === status?.current || undefined}>
              <code>{b.id}</code> <span className="srow-hint">{b.commit} · {b.builtAt}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
