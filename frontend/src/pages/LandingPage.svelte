<script lang="ts">
    import { toggleTheme } from "../lib/stores";
</script>

<main>
    <button on:click={toggleTheme} aria-label="Toggle Theme"
        >Toggle Theme</button
    >
    <p>Welcome to the Landing Page!</p>
    <a href="/login">Go to Login</a>
</main>

<style lang="scss">
    main {
        width: 100%;
        height: 100%;
        display: flex;
        flex-direction: row;
        align-items: center;
        justify-content: center;
        gap: 10rem;
    }
</style>
