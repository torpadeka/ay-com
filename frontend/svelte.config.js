import adapter from "@sveltejs/adapter-auto";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";

/** @type {import('@sveltejs/kit').Config} */
const config = {
    preprocess: vitePreprocess({
        scss: {},
    }),
    onwarn: (warning, handler) => {
        const { code, frame } = warning;
        if (code === "css_unused_selector") return;
        if (code === "a11y_invalid_attribute") return;
        handler(warning);
    },
    kit: {
        adapter: adapter(),
    },
};

export default config;
