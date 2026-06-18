import { useEffect, useMemo, useRef, useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { Header } from "./components/Header";
import { Dropzone } from "./components/Dropzone";
import { OptionsBar, type BulkOptions } from "./components/OptionsBar";
import { FileCard, type DragProps } from "./components/FileCard";
import { ResultCard } from "./components/ResultCard";
import { Lightbox } from "./components/Lightbox";
import { ArchiveIcon, CheckIcon } from "./components/icons";
import { useTheme } from "./hooks/useTheme";
import * as api from "./lib/api";
import { formatBytes } from "./lib/format";
import type {
  ConvFile,
  ConvResult,
  ConvertItem,
  Limits,
  OutputFormat,
  Rejected,
} from "./types";

type Phase = "idle" | "uploading" | "ready" | "converting" | "done";

const COMPRESS: OutputFormat = {
  key: "original",
  label: "Compress",
  ext: "",
  mime: "",
  lossy: true,
};
const PDF: OutputFormat = {
  key: "pdf",
  label: "PDF",
  ext: ".pdf",
  mime: "application/pdf",
  lossy: true,
};

export default function App() {
  const [theme, toggleTheme] = useTheme();

  const [formats, setFormats] = useState<OutputFormat[]>([]);
  const [limits, setLimits] = useState<Limits | null>(null);

  const [phase, setPhase] = useState<Phase>("idle");
  const [progress, setProgress] = useState(0);
  const [jobId, setJobId] = useState<string | null>(null);
  const [files, setFiles] = useState<ConvFile[]>([]);
  const [results, setResults] = useState<ConvResult[]>([]);
  const [targetFormats, setTargetFormats] = useState<Record<string, string>>(
    {},
  );
  const [toast, setToast] = useState<string | null>(null);
  const [preview, setPreview] = useState<ConvFile | null>(null);
  const [dragIndex, setDragIndex] = useState<number | null>(null);

  const [options, setOptions] = useState<BulkOptions>({
    format: "jpeg",
    quality: 82,
    resizeEnabled: false,
    maxDimension: 2000,
    stripMetadata: false,
    dpi: 150,
  });

  const previewUrls = useRef<string[]>([]);

  useEffect(() => {
    api
      .getFormats()
      .then((res) => {
        setFormats(res.outputFormats);
        setLimits(res.limits);
      })
      .catch(() => setToast("Could not reach the converter service."));
  }, []);

  useEffect(() => {
    if (!toast) return;
    const t = setTimeout(() => setToast(null), 5000);
    return () => clearTimeout(t);
  }, [toast]);

  const showToast = (m: string) => setToast(m);

  // A job is "pdf mode" when every uploaded file is a PDF.
  const isPdfJob =
    files.length > 0 && files.every((f) => f.sourceFormat === "pdf");
  const mode: "image" | "pdf" = isPdfJob ? "pdf" : "image";

  const bulkFormatOptions = isPdfJob ? formats : [...formats, COMPRESS, PDF];
  const perFileFormatOptions = useMemo(() => [...formats, COMPRESS], [formats]);
  const makingPdf = mode === "image" && options.format === "pdf";

  async function handleFiles(picked: File[]) {
    setPhase("uploading");
    setProgress(0);
    try {
      const res = await api.uploadFiles(picked, setProgress);

      const rejected = res.rejected ?? [];
      const rejectedCounts = new Map<string, number>();
      for (const r of rejected) {
        rejectedCounts.set(r.name, (rejectedCounts.get(r.name) ?? 0) + 1);
      }
      const accepted: File[] = [];
      for (const f of picked) {
        const c = rejectedCounts.get(f.name) ?? 0;
        if (c > 0) {
          rejectedCounts.set(f.name, c - 1);
          continue;
        }
        accepted.push(f);
      }

      previewUrls.current.forEach(URL.revokeObjectURL);
      previewUrls.current = [];

      const withPreviews = res.files.map((f, i) => {
        let previewUrl: string | undefined;
        if (accepted[i]) {
          previewUrl = URL.createObjectURL(accepted[i]);
          previewUrls.current.push(previewUrl);
        }
        return { ...f, previewUrl };
      });

      const pdfJob =
        withPreviews.length > 0 &&
        withPreviews.every((f) => f.sourceFormat === "pdf");
      const defaultFormat = pdfJob ? "png" : (formats[0]?.key ?? "jpeg");

      setJobId(res.jobId);
      setFiles(withPreviews);
      setResults([]);
      setOptions((o) => ({ ...o, format: defaultFormat }));
      setTargetFormats(
        Object.fromEntries(withPreviews.map((f) => [f.id, defaultFormat])),
      );
      setPhase("ready");
      reportRejected(rejected);
    } catch (e) {
      setPhase("idle");
      showToast(e instanceof Error ? e.message : "Upload failed.");
    }
  }

  function reportRejected(rejected: Rejected[]) {
    if (!rejected || rejected.length === 0) return;
    const first = rejected[0];
    showToast(
      rejected.length === 1
        ? `Skipped "${first.name}" — ${first.reason}.`
        : `Skipped ${rejected.length} files (e.g. "${first.name}" — ${first.reason}).`,
    );
  }

  function applyFormatToAll() {
    setTargetFormats(
      Object.fromEntries(files.map((f) => [f.id, options.format])),
    );
  }

  function patchOptions(patch: Partial<BulkOptions>) {
    setOptions((o) => ({ ...o, ...patch }));
    // "Convert all to X" reflects on every card — except PDF, which is a
    // whole-batch action, not a per-file format.
    if (patch.format && patch.format !== "pdf" && mode === "image") {
      setTargetFormats(
        Object.fromEntries(files.map((f) => [f.id, patch.format!])),
      );
    }
  }

  const resizeArg = () => (options.resizeEnabled ? options.maxDimension : 0);

  function onConvert() {
    if (mode === "pdf") return runPdfToImages();
    if (makingPdf) return runImagesToPdf();
    return runConvert();
  }

  async function runConvert() {
    if (!jobId) return;
    setPhase("converting");
    setFiles((fs) => fs.map((f) => ({ ...f, state: "converting" })));

    const items: ConvertItem[] = files.map((f) => ({
      fileId: f.id,
      targetFormat: targetFormats[f.id] ?? options.format,
      quality: options.quality,
      maxDimension: resizeArg(),
      stripMetadata: options.stripMetadata,
    }));

    try {
      const res = await api.convert(jobId, items);
      setFiles((prev) =>
        res.files.map((f) => {
          const old = prev.find((p) => p.id === f.id);
          return { ...f, previewUrl: old?.previewUrl };
        }),
      );
      setPhase("done");
    } catch (e) {
      setPhase("ready");
      setFiles((fs) => fs.map((f) => ({ ...f, state: "uploaded" })));
      showToast(e instanceof Error ? e.message : "Conversion failed.");
    }
  }

  async function runImagesToPdf() {
    if (!jobId) return;
    setPhase("converting");
    try {
      const res = await api.imagesToPdf(
        jobId,
        files.map((f) => f.id),
        {
          quality: options.quality,
          maxDimension: resizeArg(),
          stripMetadata: options.stripMetadata,
        },
      );
      setResults(res.results);
      setPhase("done");
    } catch (e) {
      setPhase("ready");
      showToast(e instanceof Error ? e.message : "Could not build PDF.");
    }
  }

  async function runPdfToImages() {
    if (!jobId) return;
    setPhase("converting");
    try {
      const res = await api.pdfToImages(jobId, {
        format: options.format,
        dpi: options.dpi,
        quality: options.quality,
        maxDimension: resizeArg(),
        stripMetadata: options.stripMetadata,
      });
      setResults(res.results);
      setPhase("done");
    } catch (e) {
      setPhase("ready");
      showToast(e instanceof Error ? e.message : "Could not convert PDF.");
    }
  }

  function triggerDownload(url: string) {
    const a = document.createElement("a");
    a.href = url;
    a.rel = "noopener";
    document.body.appendChild(a);
    a.click();
    a.remove();
  }

  function downloadFile(file: ConvFile) {
    if (!jobId) return;
    triggerDownload(api.downloadUrl(jobId, file.id));
    setFiles((fs) =>
      fs.map((f) => (f.id === file.id ? { ...f, state: "downloaded" } : f)),
    );
  }

  function downloadFilesZip() {
    if (!jobId) return;
    triggerDownload(api.zipUrl(jobId));
    setFiles((fs) => fs.map((f) => ({ ...f, state: "downloaded" })));
  }

  function downloadResult(result: ConvResult) {
    if (!jobId) return;
    triggerDownload(api.resultDownloadUrl(jobId, result.id));
    setResults((rs) =>
      rs.map((r) => (r.id === result.id ? { ...r, state: "downloaded" } : r)),
    );
  }

  function downloadResultsZip() {
    if (!jobId) return;
    triggerDownload(api.resultsZipUrl(jobId));
    setResults((rs) => rs.map((r) => ({ ...r, state: "downloaded" })));
  }

  function startOver() {
    previewUrls.current.forEach(URL.revokeObjectURL);
    previewUrls.current = [];
    setFiles([]);
    setResults([]);
    setTargetFormats({});
    setJobId(null);
    setPhase("idle");
    setProgress(0);
  }

  function removeFile(file: ConvFile) {
    if (file.previewUrl) URL.revokeObjectURL(file.previewUrl);
    const remaining = files.filter((f) => f.id !== file.id);
    if (remaining.length === 0) {
      startOver();
      return;
    }
    setFiles(remaining);
    setTargetFormats((m) => {
      const rest = { ...m };
      delete rest[file.id];
      return rest;
    });
  }

  function reorder(from: number, to: number) {
    setFiles((fs) => {
      const a = [...fs];
      const [moved] = a.splice(from, 1);
      a.splice(to, 0, moved);
      return a;
    });
  }

  const reorderable = mode === "image" && phase === "ready";
  const dragFor = (i: number): DragProps | undefined =>
    reorderable
      ? {
          onHandleDragStart: () => setDragIndex(i),
          onCardDragOver: (e) => e.preventDefault(),
          onCardDrop: () => {
            if (dragIndex !== null && dragIndex !== i) reorder(dragIndex, i);
            setDragIndex(null);
          },
          onDragEnd: () => setDragIndex(null),
          dragging: dragIndex === i,
        }
      : undefined;

  // Done-view summaries — over results when present, else over files.
  const resultsMode = results.length > 0;
  const convertedFiles = useMemo(
    () => files.filter((f) => f.state === "converted").length,
    [files],
  );
  const pendingResults = useMemo(
    () => results.filter((r) => r.state !== "downloaded").length,
    [results],
  );
  const readyCount = resultsMode ? pendingResults : convertedFiles;
  const allSaved = resultsMode
    ? results.length > 0 && results.every((r) => r.state === "downloaded")
    : files.length > 0 && files.every((f) => f.state === "downloaded");
  const savedBytes = useMemo(
    () =>
      files.reduce(
        (sum, f) =>
          f.outputSize != null && f.size > f.outputSize
            ? sum + (f.size - f.outputSize)
            : sum,
        0,
      ),
    [files],
  );

  const doneTitle = allSaved
    ? "All done — your files are saved."
    : resultsMode
      ? results.length === 1 && results[0].format === "pdf"
        ? "Your PDF is ready"
        : `${readyCount} ${readyCount === 1 ? "file" : "files"} ready to download`
      : `${readyCount} ${readyCount === 1 ? "image" : "images"} ready to download`;

  return (
    <div className="mx-auto min-h-screen max-w-5xl px-5 pb-24 pt-7 sm:px-8">
      <Header theme={theme} onToggleTheme={toggleTheme} />

      {phase === "idle" && (
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          className="mb-9 mt-14 text-center"
        >
          <h2 className="font-display text-4xl font-500 leading-[1.05] tracking-tight text-ink sm:text-6xl">
            Develop your images
            <br />
            <span className="text-ember">into any format.</span>
          </h2>
          <p className="mx-auto mt-5 max-w-lg text-base text-muted">
            Convert HEIC, JPEG, PNG, WebP, AVIF and more — compress them, bundle
            them into a PDF, or split a PDF back into images. No account, no
            fuss. Files vanish after you download them.
          </p>
        </motion.div>
      )}

      {(phase === "idle" || phase === "uploading") && (
        <div className="mt-6">
          <Dropzone
            limits={limits}
            uploading={phase === "uploading"}
            progress={progress}
            onFiles={handleFiles}
            onReject={showToast}
          />
        </div>
      )}

      {(phase === "ready" || phase === "converting" || phase === "done") && (
        <div className="mt-8 space-y-5">
          {phase !== "done" && (
            <OptionsBar
              mode={mode}
              formats={bulkFormatOptions}
              options={options}
              onChange={patchOptions}
              onApplyFormatToAll={applyFormatToAll}
              onConvert={onConvert}
              converting={phase === "converting"}
              count={files.length}
            />
          )}

          <AnimatePresence>
            {phase === "done" && (
              <motion.div
                initial={{ opacity: 0, y: 8 }}
                animate={{ opacity: 1, y: 0 }}
                className="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-line bg-surface p-5 shadow-card"
              >
                <div className="flex items-center gap-3">
                  <span className="flex h-10 w-10 items-center justify-center rounded-full bg-[var(--ember-soft)] text-ember">
                    <CheckIcon />
                  </span>
                  <div>
                    <p className="font-display text-lg text-ink">{doneTitle}</p>
                    <p className="font-mono text-xs text-faint">
                      {savedBytes > 0 ? `saved ${formatBytes(savedBytes)} · ` : ""}
                      downloads are removed from the server automatically
                    </p>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  {readyCount > 1 && (
                    <button
                      onClick={
                        resultsMode ? downloadResultsZip : downloadFilesZip
                      }
                      className="flex items-center gap-2 rounded-full bg-ember px-5 py-2.5 font-600 text-white shadow-card transition-all hover:shadow-lift"
                    >
                      <ArchiveIcon width={17} height={17} />
                      Download all (ZIP)
                    </button>
                  )}
                  <button
                    onClick={startOver}
                    className="rounded-full border border-line px-5 py-2.5 font-600 text-muted transition-colors hover:border-ember hover:text-ember"
                  >
                    {allSaved ? "Convert more" : "Start over"}
                  </button>
                </div>
              </motion.div>
            )}
          </AnimatePresence>

          {/* Results (PDF / PDF pages) take over the list when present. */}
          {resultsMode ? (
            <div className="space-y-2.5">
              {results.map((r, i) => (
                <ResultCard
                  key={r.id}
                  result={r}
                  index={i}
                  onDownload={downloadResult}
                />
              ))}
            </div>
          ) : (
            <div className="space-y-2.5">
              {files.map((f, i) => (
                <FileCard
                  key={f.id}
                  file={f}
                  index={i}
                  targetFormat={targetFormats[f.id] ?? options.format}
                  formats={perFileFormatOptions}
                  showFormatSelect={mode === "image" && !makingPdf}
                  pageNumber={makingPdf ? i + 1 : undefined}
                  drag={dragFor(i)}
                  onFormatChange={(id, key) =>
                    setTargetFormats((m) => ({ ...m, [id]: key }))
                  }
                  onDownload={downloadFile}
                  onPreview={setPreview}
                  onRemove={phase === "ready" ? removeFile : undefined}
                />
              ))}
            </div>
          )}
        </div>
      )}

      <Lightbox file={preview} onClose={() => setPreview(null)} />

      <AnimatePresence>
        {toast && (
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: 20 }}
            className="fixed bottom-6 left-1/2 z-[60] -translate-x-1/2 rounded-full border border-line bg-raised px-5 py-3 text-sm font-500 text-ink shadow-lift"
          >
            {toast}
          </motion.div>
        )}
      </AnimatePresence>

      <footer className="mt-20 border-t border-line pt-6 text-center font-mono text-[0.68rem] uppercase tracking-[0.2em] text-faint">
        Revela · self-hosted image converter · v0.1
      </footer>
    </div>
  );
}
