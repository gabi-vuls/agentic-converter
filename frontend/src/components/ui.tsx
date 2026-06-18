import type { OutputFormat } from "../types";

export function FormatSelect({
  value,
  formats,
  onChange,
  compact,
}: {
  value: string;
  formats: OutputFormat[];
  onChange: (key: string) => void;
  compact?: boolean;
}) {
  return (
    <div className="relative inline-flex">
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className={`appearance-none rounded-full border border-line bg-raised font-mono uppercase tracking-wide text-ink shadow-sm transition-colors hover:border-ember focus:border-ember focus:outline-none ${
          compact
            ? "py-1.5 pl-3 pr-8 text-[0.72rem]"
            : "py-2.5 pl-4 pr-9 text-xs"
        }`}
      >
        {formats.map((f) => (
          <option key={f.key} value={f.key}>
            {f.label}
          </option>
        ))}
      </select>
      <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-faint">
        <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
          <path d="M6 9l6 6 6-6" />
        </svg>
      </span>
    </div>
  );
}

export function Toggle({
  checked,
  onChange,
  label,
}: {
  checked: boolean;
  onChange: (v: boolean) => void;
  label: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      onClick={() => onChange(!checked)}
      className="group flex items-center gap-3"
    >
      <span
        className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full border transition-colors duration-200 ${
          checked ? "border-ember bg-ember" : "border-line bg-line"
        }`}
      >
        <span
          className={`absolute top-1/2 h-[18px] w-[18px] -translate-y-1/2 rounded-full bg-raised shadow-sm transition-transform duration-200 ${
            checked ? "translate-x-[23px]" : "translate-x-[3px]"
          }`}
        />
      </span>
      {label && <span className="text-sm font-500 text-ink">{label}</span>}
    </button>
  );
}
