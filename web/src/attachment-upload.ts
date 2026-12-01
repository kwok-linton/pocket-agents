import { api } from "./api";

export const maxAttachments = 8;
export const maxAttachmentBytes = 8 * 1024 * 1024;

type Target = { cwd: string } & ({ sessionId: string } | { nodeId: string });

export async function uploadAttachment(target: Target, file: File, signal?: AbortSignal): Promise<string> {
  const query = new URLSearchParams({ name: file.name, uploadId: crypto.randomUUID() });
  const base = "sessionId" in target
    ? `/api/sessions/${encodeURIComponent(target.sessionId)}`
    : `/api/devices/${encodeURIComponent(target.nodeId)}`;
  if ("nodeId" in target) query.set("cwd", target.cwd);
  const entry = await api<{ path: string }>(`${base}/files?${query}`, {
    method: "POST", body: file, headers: { "Content-Type": "application/octet-stream" }, signal,
  });
  return `${target.cwd.replace(/\/$/, "")}/${entry.path}`;
}
