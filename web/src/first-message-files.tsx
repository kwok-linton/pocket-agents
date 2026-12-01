import { useEffect, useRef, useState } from "react";
import { maxAttachmentBytes, maxAttachments, uploadAttachment } from "./attachment-upload";
import { t } from "./i18n.ts";

type PickedFile = { id: string; file: File };
type UploadedFile = { nodeId: string; cwd: string; path: string };

export function useFirstMessageFiles() {
  const [files, setFiles] = useState<PickedFile[]>([]);
  const [progress, setProgress] = useState("");
  const uploaded = useRef(new WeakMap<File, UploadedFile>());

  async function upload(nodeId: string, cwd: string, signal: AbortSignal) {
    const paths: string[] = [];
    try {
      for (const [index, { file }] of files.entries()) {
        const cached = uploaded.current.get(file);
        if (cached?.nodeId === nodeId && cached.cwd === cwd) {
          paths.push(cached.path);
          continue;
        }
        setProgress(t("正在上传 {0}/{1}：{2}", { 0: index + 1, 1: files.length, 2: file.name }));
        try {
          const path = await uploadAttachment({ nodeId, cwd }, file, signal);
          uploaded.current.set(file, { nodeId, cwd, path });
          paths.push(path);
        } catch (err) {
          throw new Error(t("「{0}」上传失败，会话尚未创建。{1}", { 0: file.name, 1: (err as Error).message }));
        }
      }
      return paths;
    } finally {
      if (!signal.aborted) setProgress("");
    }
  }
  return { files, setFiles, progress, upload };
}

function Thumbnail({ file }: { file: File }) {
  const [url, setUrl] = useState("");
  useEffect(() => {
    if (!/^image\/(png|jpeg|webp|gif)$/i.test(file.type)) return;
    const url = URL.createObjectURL(file);
    setUrl(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);
  return url ? <img src={url} alt="" /> : null;
}

export function FirstMessageFiles({ draft }: { draft: ReturnType<typeof useFirstMessageFiles> }) {
  const { files, setFiles, progress } = draft;
  const photos = useRef<HTMLInputElement>(null);
  const picker = useRef<HTMLInputElement>(null);
  const [error, setError] = useState("");

  function select(input: HTMLInputElement) {
    const selected = Array.from(input.files || []);
    input.value = "";
    if (!selected.length) return;
    if (files.length + selected.length > maxAttachments) {
      setError(t("每条消息最多 8 个附件，请减少选择后重试"));
      return;
    }
    if (selected.some(file => file.size > maxAttachmentBytes)) {
      setError(t("每个附件最多 8 MiB"));
      return;
    }
    setError("");
    setFiles([...files, ...selected.map(file => ({ id: crypto.randomUUID(), file }))]);
  }

  return <>
    <div className="button-row first-message-pickers" role="group" aria-label={t("添加图片或文件")}>
      <input hidden ref={photos} type="file" multiple accept="image/*" onChange={e => select(e.currentTarget)} />
      <input hidden ref={picker} type="file" multiple onChange={e => select(e.currentTarget)} />
      <button type="button" className="button" disabled={files.length >= maxAttachments} onClick={() => photos.current?.click()}>{t("照片 / 拍照")}</button>
      <button type="button" className="button" disabled={files.length >= maxAttachments} onClick={() => picker.current?.click()}>{t("选择文件")}</button>
    </div>
    {files.length > 0 && <div className="pending-attachments">{files.map(({ id, file }) =>
      <div key={id} className="pending-attachment">
        <Thumbnail file={file} /><span title={file.name}>{file.name}</span>
        <button type="button" aria-label={t("移除 {0}", { 0: file.name })} onClick={() => { setFiles(files.filter(item => item.id !== id)); setError(""); }}>×</button>
      </div>
    )}</div>}
    {error && <p className="form-error" role="alert">{error}</p>}
    {progress && <p className="small" role="status">{progress}</p>}
  </>;
}
