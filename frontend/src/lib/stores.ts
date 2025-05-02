import { writable } from "svelte/store";
import type { SessionData } from "./users";

// Session store
export const session = writable<SessionData | null>(null);

export async function checkSession() {
    const { getSessionData } = await import("./users");
    const sessionData = await getSessionData();
    session.set(sessionData);
}

// Theme store
export type Theme = "light" | "dark";

export const theme = writable<Theme>("dark");

export function toggleTheme() {
    theme.update(currentTheme => (currentTheme === "light" ? "dark" : "light"));
}

export function initializeTheme() {
    const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
    const initialTheme = prefersDark ? "dark" : "light";

    const savedTheme = localStorage.getItem("theme") as Theme;
    if (savedTheme) {
        theme.set(savedTheme);
    } else {
        theme.set(initialTheme);
    }

    theme.subscribe(value => {
        localStorage.setItem("theme", value);
        document.documentElement.setAttribute("data-theme", value);
    });
}