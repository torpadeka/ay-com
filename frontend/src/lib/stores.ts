import { writable } from "svelte/store";
import type { SessionData } from "./users";

export const session = writable<SessionData | null>(null);

export async function checkSession() {
    const { getSessionData } = await import("./users");
    const sessionData = await getSessionData();
    session.set(sessionData);
}