<script lang="ts">
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { toggleTheme, theme } from "../lib/stores";
    import { SunMoon } from "lucide-svelte";
    import { navigate } from "svelte5-router";
</script>

<main>
    <div class="main-container">
        <button
            class="button theme-button"
            aria-label="Theme"
            onclick={toggleTheme}><SunMoon size={25} stroke-width={1} /></button
        >
        <div class="logo-container">
            {#if $theme === "dark"}
                <img class="logo" src={dark_logo} alt="" />
            {:else}
                <img class="logo" src={light_logo} alt="" />
            {/if}
        </div>
        <div class="text-container">
            <div class="titles-container">
                <div class="landing-title">Happening now</div>
                <div class="landing-subtitle">Join today.</div>
                <div class="landing-minititle">Connect, share, engage.</div>
            </div>
            <div class="register-prompt-container">
                <div>Don't have an account?</div>
                <button
                    class="blue-button register-button"
                    aria-label="Create Account"
                    onclick={() => navigate("/register")}>Create Account</button
                >
            </div>
            <div class="login-prompt-container">
                <div>Already have an account?</div>
                <button
                    class="button login-button"
                    aria-label="Login"
                    onclick={() => navigate("/login")}>Login</button
                >
            </div>
        </div>
    </div>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    main {
        width: 100%;
        height: 100%;
        display: flex;
        flex-direction: row;
        align-items: center;
        justify-content: center;
        gap: 10rem;
        position: relative;
    }

    .theme-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        height: 2.5rem;
        position: absolute;
        top: 2rem;
        right: 2rem;
    }

    .main-container {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 10rem;
    }

    .text-container {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 2rem;
    }

    .titles-container {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 0.5rem;
    }

    .landing-title {
        font-size: 3rem;
        font-weight: bold;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        padding: 1rem 0;
    }

    .landing-subtitle {
        font-size: 2rem;
        font-weight: bold;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
    }

    .landing-minititle {
        font-size: 1.5rem;
        font-weight: bold;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
    }

    .register-prompt-container {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 1rem;
    }

    .register-button {
        width: 15rem;
    }

    .login-prompt-container {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 1rem;
    }

    .login-button {
        width: 15rem;
    }

    @media (min-width: v.$breakpoint-tablet) and (max-width: v.$breakpoint-desktop) {
        .main-container {
            gap: 0.5rem;
        }
    }

    @media (max-width: v.$breakpoint-mobile) {
        .main-container {
            flex-direction: column;
            gap: 0rem;
        }

        .logo {
            width: 10rem;
        }

        .text-container{
            align-items: center;
        }
    }
</style>
