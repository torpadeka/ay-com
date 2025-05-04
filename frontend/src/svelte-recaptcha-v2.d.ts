declare module "@beyowi/svelte-recaptcha-v2" {
    import { SvelteComponent } from "svelte";

    export class Recaptcha extends SvelteComponent {
        $$prop_def: {
            sitekey: string;
            on: {
                success: (event: CustomEvent<{ token: string }>) => void;
                error: (event: CustomEvent<any>) => void;
                expired: (event: CustomEvent<any>) => void;
                ready: (event: CustomEvent<any>) => void;
                close: (event: CustomEvent<any>) => void;
            };
        };
    }
}
