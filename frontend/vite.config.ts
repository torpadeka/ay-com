import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import path from "path"; // Use Node.js path module for path resolution
import { fileURLToPath } from "url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

export default defineConfig({
    plugins: [
        svelte({
            // Optional: Configure Svelte-specific options if needed
        }),
    ],
    resolve: {
        alias: {
            // Alias for easier imports (e.g., "@styles/global" instead of "src/styles/global.scss")
            "@styles": path.resolve(__dirname, "src/styles"),
        },
    },
    css: {
        preprocessorOptions: {
            scss: {
                // Automatically include global SCSS files in every component
                additionalData: `
        `,
                // Optional: Add include paths if needed (not strictly necessary with alias)
                includePaths: [path.resolve(__dirname, "src/styles")],
            },
        },
    },
});
