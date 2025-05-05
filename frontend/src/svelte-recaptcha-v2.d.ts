// types/svelte-recaptcha-v2.d.ts
declare module "@beyowi/svelte-recaptcha-v2" {
    import { SvelteComponentTyped } from "svelte";

    export class Recaptcha extends SvelteComponentTyped<{
        sitekey: string;
        badge?: "bottomright" | "bottomleft" | "inline" | "top";
        size?: "invisible" | "normal" | "compact";
    }> {
        execute(): void;
    }

    export const recaptcha: Recaptcha;
    export const observer: Promise<CustomEvent>;
}
