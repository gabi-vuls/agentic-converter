import { AnimatePresence, motion } from "framer-motion";
import type { ConvFile } from "../types";
import { formatBytes } from "../lib/format";
import { FileTextIcon, XIcon } from "./icons";

interface Props {
  file: ConvFile | null;
  onClose: () => void;
}

export function Lightbox({ file, onClose }: Props) {
  return (
    <AnimatePresence>
      {file && (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          onClick={onClose}
          className="fixed inset-0 z-50 flex items-center justify-center bg-ink/70 p-6 backdrop-blur-sm"
        >
          <motion.div
            initial={{ scale: 0.94, y: 12 }}
            animate={{ scale: 1, y: 0 }}
            exit={{ scale: 0.96, opacity: 0 }}
            transition={{ duration: 0.28, ease: [0.22, 1, 0.36, 1] }}
            onClick={(e) => e.stopPropagation()}
            className="relative max-h-[88vh] max-w-3xl overflow-hidden rounded-2xl border border-line bg-surface shadow-lift"
          >
            <button
              onClick={onClose}
              aria-label="Close preview"
              className="absolute right-3 top-3 z-10 flex h-9 w-9 items-center justify-center rounded-full bg-paper/80 text-ink backdrop-blur transition-colors hover:text-ember"
            >
              <XIcon />
            </button>

            {file.previewUrl ? (
              <img
                src={file.previewUrl}
                alt={file.originalName}
                className="max-h-[78vh] w-auto object-contain"
              />
            ) : (
              <div className="flex h-72 w-[34rem] max-w-full flex-col items-center justify-center gap-3 text-faint">
                <FileTextIcon width={48} height={48} strokeWidth={1.2} />
                <span className="font-mono text-xs uppercase tracking-wider">
                  no preview · {file.sourceFormat}
                </span>
              </div>
            )}

            <div className="flex items-center justify-between gap-4 border-t border-line bg-raised px-5 py-3">
              <p className="truncate font-500 text-ink">{file.originalName}</p>
              <p className="shrink-0 font-mono text-xs text-faint">
                {file.sourceFormat.toUpperCase()} · {file.width}×{file.height} ·{" "}
                {formatBytes(file.size)}
              </p>
            </div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
