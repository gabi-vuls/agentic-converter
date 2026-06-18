import { motion } from "framer-motion";
import { ApertureIcon, MoonIcon, SunIcon } from "./icons";

interface Props {
  theme: "light" | "dark";
  onToggleTheme: () => void;
}

export function Header({ theme, onToggleTheme }: Props) {
  return (
    <header className="flex items-center justify-between">
      <div className="flex items-center gap-3">
        <span className="text-ember animate-safelight">
          <ApertureIcon width={26} height={26} strokeWidth={1.4} />
        </span>
        <div className="leading-none">
          <h1 className="font-display text-[1.65rem] font-600 tracking-tight text-ink">
            Revela
          </h1>
          <p className="mt-0.5 font-mono text-[0.62rem] uppercase tracking-[0.28em] text-faint">
            image converter
          </p>
        </div>
      </div>

      <button
        onClick={onToggleTheme}
        aria-label={`Switch to ${theme === "dark" ? "light" : "dark"} mode`}
        className="group relative flex h-10 w-10 items-center justify-center rounded-full border border-line bg-surface text-muted shadow-card transition-colors hover:text-ember"
      >
        <motion.span
          key={theme}
          initial={{ rotate: -40, opacity: 0, scale: 0.6 }}
          animate={{ rotate: 0, opacity: 1, scale: 1 }}
          transition={{ duration: 0.35, ease: [0.22, 1, 0.36, 1] }}
        >
          {theme === "dark" ? <MoonIcon /> : <SunIcon />}
        </motion.span>
      </button>
    </header>
  );
}
