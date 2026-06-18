import { useRef, useState } from "react";
import { motion } from "framer-motion";
import type { Limits } from "../types";
import { SpinnerIcon, UploadIcon } from "./icons";

interface Props {
  limits: Limits | null;
  uploading: boolean;
  progress: number;
  onFiles: (files: File[]) => void;
  onReject: (message: string) => void;
}

export function Dropzone({
  limits,
  uploading,
  progress,
  onFiles,
  onReject,
}: Props) {
  const [dragging, setDragging] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const handle = (list: FileList | null) => {
    if (!list || list.length === 0) return;
    const accept = (f: File) => {
      const t = f.type;
      if (!t) return true; // let the server decide (e.g. .heic with no MIME)
      return t.startsWith("image/") || t === "application/pdf";
    };
    const files = Array.from(list).filter(accept);
    if (files.length === 0) {
      onReject("Those don't look like images or PDFs.");
      return;
    }
    if (limits && files.length > limits.maxFiles) {
      onReject(`You can convert up to ${limits.maxFiles} images at once.`);
      return;
    }
    if (limits) {
      const tooBig = files.find((f) => f.size > limits.maxFileSize);
      if (tooBig) {
        onReject(
          `"${tooBig.name}" is larger than the ${limits.maxFileSizeMB} MB limit.`,
        );
        return;
      }
    }
    onFiles(files);
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.5, ease: [0.22, 1, 0.36, 1] }}
      onDragOver={(e) => {
        e.preventDefault();
        if (!uploading) setDragging(true);
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={(e) => {
        e.preventDefault();
        setDragging(false);
        if (!uploading) handle(e.dataTransfer.files);
      }}
      onClick={() => !uploading && inputRef.current?.click()}
      className={`relative cursor-pointer overflow-hidden rounded-3xl border-2 border-dashed bg-surface px-8 py-16 text-center shadow-card transition-all duration-300 sm:py-24 ${
        dragging
          ? "border-ember bg-[var(--ember-soft)] scale-[1.01]"
          : "border-line hover:border-ember/50"
      }`}
    >
      <input
        ref={inputRef}
        type="file"
        accept="image/*,application/pdf"
        multiple
        hidden
        onChange={(e) => handle(e.target.files)}
      />

      {uploading ? (
        <div className="mx-auto max-w-sm">
          <div className="mx-auto mb-5 flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--ember-soft)] text-ember">
            <SpinnerIcon width={26} height={26} />
          </div>
          <p className="font-display text-xl text-ink">Developing…</p>
          <div className="mt-5 h-1.5 w-full overflow-hidden rounded-full bg-line">
            <motion.div
              className="h-full rounded-full bg-ember"
              animate={{ width: `${progress}%` }}
              transition={{ ease: "easeOut" }}
            />
          </div>
          <p className="mt-2 font-mono text-xs text-faint">{progress}%</p>
        </div>
      ) : (
        <>
          <div
            className={`mx-auto mb-6 flex h-16 w-16 items-center justify-center rounded-2xl bg-[var(--ember-soft)] text-ember transition-transform duration-300 ${
              dragging ? "scale-110" : ""
            }`}
          >
            <UploadIcon width={28} height={28} />
          </div>
          <p className="font-display text-2xl font-500 text-ink sm:text-[1.75rem]">
            Drop your images or a PDF here
          </p>
          <p className="mt-2 text-sm text-muted">
            or{" "}
            <span className="font-600 text-ember underline decoration-ember/30 underline-offset-4">
              browse your files
            </span>
          </p>
          {limits && (
            <p className="mt-6 font-mono text-[0.7rem] uppercase tracking-wider text-faint">
              up to {limits.maxFiles} files · {limits.maxFileSizeMB} MB each ·
              heic, jpeg, png, webp, avif, tiff, gif, pdf
            </p>
          )}
        </>
      )}
    </motion.div>
  );
}
