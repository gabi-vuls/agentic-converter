import { motion } from "framer-motion";
import type { ConvResult } from "../types";
import { formatBytes } from "../lib/format";
import { CheckIcon, DownloadIcon, FileTextIcon, ImageIcon } from "./icons";

interface Props {
  result: ConvResult;
  index: number;
  onDownload: (result: ConvResult) => void;
}

export function ResultCard({ result, index, onDownload }: Props) {
  const isPdf = result.format === "pdf";
  return (
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, delay: Math.min(index * 0.03, 0.3) }}
      className="flex items-center gap-4 rounded-2xl border border-line bg-surface p-3 shadow-card"
    >
      <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-[var(--ember-soft)] text-ember">
        {isPdf ? <FileTextIcon /> : <ImageIcon />}
      </div>
      <div className="min-w-0 flex-1">
        <p className="truncate font-500 text-ink" title={result.name}>
          {result.name}
        </p>
        <p className="mt-0.5 font-mono text-[0.7rem] uppercase text-faint">
          {result.format} · {formatBytes(result.size)}
        </p>
      </div>
      {result.state === "downloaded" ? (
        <span className="flex items-center gap-1.5 rounded-full border border-line px-4 py-2 text-xs font-500 text-faint">
          <CheckIcon width={15} height={15} /> Saved
        </span>
      ) : (
        <button
          onClick={() => onDownload(result)}
          className="flex items-center gap-1.5 rounded-full bg-ink px-4 py-2 text-xs font-600 text-paper transition-transform hover:scale-[1.03]"
        >
          <DownloadIcon width={15} height={15} /> Download
        </button>
      )}
    </motion.div>
  );
}
