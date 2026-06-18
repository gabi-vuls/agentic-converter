import { useState } from "react";
import { motion } from "framer-motion";
import type { ConvFile, OutputFormat } from "../types";
import { formatBytes } from "../lib/format";
import {
  CheckIcon,
  DownloadIcon,
  GripIcon,
  ImageIcon,
  SpinnerIcon,
  XIcon,
} from "./icons";
import { FormatSelect } from "./ui";

export interface DragProps {
  onHandleDragStart: () => void;
  onCardDragOver: (e: React.DragEvent) => void;
  onCardDrop: () => void;
  onDragEnd: () => void;
  dragging: boolean;
}

interface Props {
  file: ConvFile;
  targetFormat: string;
  formats: OutputFormat[];
  index: number;
  showFormatSelect: boolean;
  pageNumber?: number;
  drag?: DragProps;
  onFormatChange: (fileId: string, key: string) => void;
  onDownload: (file: ConvFile) => void;
  onPreview: (file: ConvFile) => void;
  onRemove?: (file: ConvFile) => void;
}

export function FileCard({
  file,
  targetFormat,
  formats,
  index,
  showFormatSelect,
  pageNumber,
  drag,
  onFormatChange,
  onDownload,
  onPreview,
  onRemove,
}: Props) {
  // Some source formats (HEIC, TIFF, PDF) can't be rendered by browsers as a
  // preview — fall back to an icon if the <img> fails to decode.
  const [previewBroken, setPreviewBroken] = useState(false);
  const showPreview = file.previewUrl && !previewBroken;

  const delta =
    file.outputSize && file.size
      ? Math.round((1 - file.outputSize / file.size) * 100)
      : null;

  return (
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4, delay: Math.min(index * 0.03, 0.3) }}
      onDragOver={drag?.onCardDragOver}
      onDrop={drag?.onCardDrop}
      className={`group flex items-center gap-3 rounded-2xl border bg-surface p-3 shadow-card transition-shadow hover:shadow-lift sm:gap-4 ${
        drag?.dragging ? "border-ember opacity-60" : "border-line"
      }`}
    >
      {/* Drag handle */}
      {drag && (
        <div
          draggable
          onDragStart={drag.onHandleDragStart}
          onDragEnd={drag.onDragEnd}
          title="Drag to reorder"
          className="flex cursor-grab items-center self-stretch px-0.5 text-faint transition-colors hover:text-ember active:cursor-grabbing"
        >
          <GripIcon width={18} height={18} />
        </div>
      )}

      {/* Thumbnail (click to preview) */}
      <button
        onClick={() => onPreview(file)}
        className="relative h-16 w-16 shrink-0 overflow-hidden rounded-xl bg-paper ring-1 ring-line transition-transform hover:scale-[1.04]"
        title="Click to preview"
      >
        {pageNumber != null && (
          <span className="absolute left-1 top-1 z-10 rounded bg-ink/70 px-1 font-mono text-[0.55rem] text-paper">
            {pageNumber}
          </span>
        )}
        {showPreview ? (
          <img
            src={file.previewUrl}
            alt={file.originalName}
            className="h-full w-full object-cover"
            loading="lazy"
            onError={() => setPreviewBroken(true)}
          />
        ) : (
          <div className="flex h-full w-full flex-col items-center justify-center gap-0.5 text-faint">
            <ImageIcon width={18} height={18} />
            <span className="font-mono text-[0.5rem] uppercase">
              {file.sourceFormat}
            </span>
          </div>
        )}
        {file.state === "converting" && (
          <div className="absolute inset-0 flex items-center justify-center bg-paper/70 text-ember backdrop-blur-sm">
            <SpinnerIcon />
          </div>
        )}
      </button>

      {/* Details */}
      <div className="min-w-0 flex-1">
        <p className="truncate font-500 text-ink" title={file.originalName}>
          {file.originalName}
        </p>
        <div className="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-1 font-mono text-[0.7rem] text-faint">
          <span className="uppercase">{file.sourceFormat}</span>
          <span>·</span>
          <span>
            {file.width}×{file.height}
          </span>
          <span>·</span>
          <span>{formatBytes(file.size)}</span>
          {file.state === "converted" && file.outputSize != null && (
            <>
              <span className="text-ember">→</span>
              <span className="text-ember">{formatBytes(file.outputSize)}</span>
              {delta != null && delta > 0 && (
                <span className="rounded-full bg-[var(--ember-soft)] px-1.5 py-0.5 text-ember">
                  −{delta}%
                </span>
              )}
            </>
          )}
        </div>
        {file.state === "error" && (
          <p className="mt-1 flex items-center gap-1 text-xs text-ember">
            <XIcon width={13} height={13} /> {file.error || "Conversion failed"}
          </p>
        )}
      </div>

      {/* Action zone */}
      <div className="shrink-0">
        {showFormatSelect &&
          (file.state === "uploaded" || file.state === "converting") && (
            <FormatSelect
              value={targetFormat}
              formats={formats}
              compact
              onChange={(key) => onFormatChange(file.id, key)}
            />
          )}

        {file.state === "converted" && (
          <button
            onClick={() => onDownload(file)}
            className="flex items-center gap-1.5 rounded-full bg-ink px-4 py-2 text-xs font-600 text-paper transition-transform hover:scale-[1.03]"
          >
            <DownloadIcon width={15} height={15} />
            {formats.find((f) => f.key === file.targetFormat)?.label ??
              "Download"}
          </button>
        )}

        {file.state === "downloaded" && (
          <span className="flex items-center gap-1.5 rounded-full border border-line px-4 py-2 text-xs font-500 text-faint">
            <CheckIcon width={15} height={15} /> Saved
          </span>
        )}
      </div>

      {/* Remove from batch */}
      {onRemove && (
        <button
          onClick={() => onRemove(file)}
          aria-label={`Remove ${file.originalName}`}
          title="Remove"
          className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-faint transition-colors hover:bg-[var(--ember-soft)] hover:text-ember"
        >
          <XIcon width={16} height={16} />
        </button>
      )}
    </motion.div>
  );
}
