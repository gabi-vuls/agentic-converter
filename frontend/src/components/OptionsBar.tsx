import { motion } from "framer-motion";
import type { OutputFormat } from "../types";
import { ArrowRightIcon, FileTextIcon, SpinnerIcon } from "./icons";
import { FormatSelect, Toggle } from "./ui";

export interface BulkOptions {
  format: string;
  quality: number;
  resizeEnabled: boolean;
  maxDimension: number;
  stripMetadata: boolean;
  dpi: number;
}

interface Props {
  mode: "image" | "pdf";
  formats: OutputFormat[];
  options: BulkOptions;
  onChange: (patch: Partial<BulkOptions>) => void;
  onApplyFormatToAll: () => void;
  onConvert: () => void;
  converting: boolean;
  count: number;
}

export function OptionsBar({
  mode,
  formats,
  options,
  onChange,
  onApplyFormatToAll,
  onConvert,
  converting,
  count,
}: Props) {
  const makingPdf = mode === "image" && options.format === "pdf";

  let label: string;
  let actionLabel: string;
  if (mode === "pdf") {
    label = "Convert pages to";
    actionLabel = "Convert to images";
  } else if (makingPdf) {
    label = "Combine into";
    actionLabel = "Combine into PDF";
  } else {
    label = "Convert all to";
    actionLabel = `Convert ${count} ${count === 1 ? "file" : "files"}`;
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.4 }}
      className="sticky top-4 z-20 rounded-2xl border border-line bg-surface/80 p-5 shadow-lift backdrop-blur-md"
    >
      <div className="flex flex-wrap items-end gap-x-8 gap-y-5">
        {/* Target format */}
        <div>
          <Label>{label}</Label>
          <div className="flex items-center gap-2">
            <FormatSelect
              value={options.format}
              formats={formats}
              onChange={(format) => onChange({ format })}
            />
            {mode === "image" && !makingPdf && (
              <button
                onClick={onApplyFormatToAll}
                className="rounded-full border border-line px-3 py-2.5 text-[0.7rem] font-600 uppercase tracking-wide text-muted transition-colors hover:border-ember hover:text-ember"
              >
                Apply to all
              </button>
            )}
          </div>
        </div>

        {/* DPI — only when rasterising a PDF */}
        {mode === "pdf" && (
          <div>
            <Label>Resolution</Label>
            <div className="flex items-center gap-1.5 pt-0.5">
              <input
                type="number"
                min={72}
                max={600}
                step={6}
                value={options.dpi}
                onChange={(e) => onChange({ dpi: Number(e.target.value) })}
                className="w-20 rounded-lg border border-line bg-raised px-2 py-2 font-mono text-sm text-ink focus:border-ember focus:outline-none"
              />
              <span className="font-mono text-[0.7rem] uppercase text-faint">
                dpi
              </span>
            </div>
          </div>
        )}

        {/* Quality */}
        <div className="min-w-[180px]">
          <Label>
            Quality <span className="text-faint">· lossy formats</span>
          </Label>
          <div className="flex items-center gap-3 pt-1.5">
            <input
              type="range"
              min={40}
              max={100}
              value={options.quality}
              onChange={(e) => onChange({ quality: Number(e.target.value) })}
              className="ember-range w-32"
            />
            <span className="w-9 font-mono text-sm text-ink">
              {options.quality}
            </span>
          </div>
        </div>

        {/* Resize */}
        <div>
          <Label>Resize</Label>
          <div className="flex items-center gap-3 pt-0.5">
            <Toggle
              checked={options.resizeEnabled}
              onChange={(resizeEnabled) => onChange({ resizeEnabled })}
              label=""
            />
            <div
              className={`flex items-center gap-1.5 transition-opacity ${
                options.resizeEnabled ? "opacity-100" : "opacity-40"
              }`}
            >
              <span className="font-mono text-[0.7rem] uppercase text-faint">
                max
              </span>
              <input
                type="number"
                min={64}
                step={64}
                disabled={!options.resizeEnabled}
                value={options.maxDimension}
                onChange={(e) =>
                  onChange({ maxDimension: Number(e.target.value) })
                }
                className="w-20 rounded-lg border border-line bg-raised px-2 py-1.5 font-mono text-sm text-ink focus:border-ember focus:outline-none disabled:cursor-not-allowed"
              />
              <span className="font-mono text-[0.7rem] uppercase text-faint">
                px
              </span>
            </div>
          </div>
        </div>

        {/* Strip metadata */}
        <div>
          <Label>Privacy</Label>
          <div className="pt-1">
            <Toggle
              checked={options.stripMetadata}
              onChange={(stripMetadata) => onChange({ stripMetadata })}
              label="Strip EXIF / GPS"
            />
          </div>
        </div>

        {/* Convert */}
        <div className="ml-auto">
          <button
            onClick={onConvert}
            disabled={converting || count === 0}
            className="group flex items-center gap-2 rounded-full bg-ember px-6 py-3 font-600 text-white shadow-card transition-all hover:shadow-lift disabled:cursor-not-allowed disabled:opacity-50"
          >
            {converting ? (
              <>
                <SpinnerIcon width={18} height={18} />
                Working…
              </>
            ) : (
              <>
                {makingPdf && <FileTextIcon width={18} height={18} />}
                {actionLabel}
                {!makingPdf && (
                  <ArrowRightIcon
                    width={18}
                    height={18}
                    className="transition-transform group-hover:translate-x-0.5"
                  />
                )}
              </>
            )}
          </button>
        </div>
      </div>

      {makingPdf && (
        <p className="mt-3 font-mono text-[0.66rem] uppercase tracking-wider text-faint">
          one image per page · drag to reorder below
        </p>
      )}
    </motion.div>
  );
}

function Label({ children }: { children: React.ReactNode }) {
  return (
    <p className="mb-2 font-mono text-[0.62rem] uppercase tracking-[0.18em] text-faint">
      {children}
    </p>
  );
}
