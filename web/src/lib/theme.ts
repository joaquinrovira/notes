export type ThemeMode = "system" | "light" | "dark";

const STORAGE_KEY = "theme";

export function getStoredTheme(): ThemeMode {
    if (typeof window === "undefined") return "system";
    const value = window.localStorage.getItem(STORAGE_KEY);
    return value === "light" || value === "dark" || value === "system"
        ? value
        : "system";
}

export function resolveIsDark(mode: ThemeMode = getStoredTheme()): boolean {
    if (typeof window === "undefined") return false;
    if (mode === "dark") return true;
    if (mode === "light") return false;
    return window.matchMedia("(prefers-color-scheme: dark)").matches;
}

export function applyTheme(mode: ThemeMode): void {
    if (typeof document === "undefined") return;
    document.documentElement.classList.toggle("dark", resolveIsDark(mode));
    document.documentElement.dataset.theme = mode;
}

export function setThemeMode(mode: ThemeMode): void {
    if (typeof window === "undefined") return;
    if (mode === "system") {
        window.localStorage.removeItem(STORAGE_KEY);
    } else {
        window.localStorage.setItem(STORAGE_KEY, mode);
    }
    applyTheme(mode);
}

export function initThemeSync(): () => void {
    if (typeof window === "undefined") return () => { };

    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const sync = () => applyTheme(getStoredTheme());

    sync();
    media.addEventListener("change", sync);

    const onStorage = (event: StorageEvent) => {
        if (event.key === STORAGE_KEY) sync();
    };
    window.addEventListener("storage", onStorage);

    return () => {
        media.removeEventListener("change", sync);
        window.removeEventListener("storage", onStorage);
    };
}