import { mount } from "svelte";
import App from "./App.svelte";
import { initializeTheme } from "./lib/stores";

initializeTheme();

const app = mount(App, {
    target: document.getElementById("app")!,
});

export default app;
