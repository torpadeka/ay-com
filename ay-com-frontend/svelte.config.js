import adapter from "@sveltejs/adapter-auto";
import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";

/** @type {import('@sveltejs/kit').Config} */
const config = {
    preprocess: vitePreprocess({
        scss: {
            prependData: `@import 'src/styles/variables.scss';`,
        },
    }),
    kit: {
        adapter: adapter(),
    },
};

export default config;