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
    @use "../styles/variables.scss" as v;

    :global(html.theme-light) {
        @include themify(v.$themes) {
            main {
                background-color: g.themed("bg");
                width: 100vw;
                height: 100vh;
            }

            p {
                color: g.themed("text");
                background-color: g.themed("bg");
            }

            button {
                background-color: g.themed("bg");
                color: g.themed("text");
                border-radius: 2rem;
            }

            a {
                color: g.themed("text");
            }
        }
    }

    :global(html.theme-dark) {
        @include g.themify(v.$themes) {
            main {
                background-color: g.themed("bg");
                width: 100vw;
                height: 100vh;
            }

            p {
                color: g.themed("text");
                background-color: g.themed("bg");
            }

            button {
                background-color: g.themed("bg");
                color: g.themed("text");
                border-radius: 2rem;
            }

            a {
                color: g.themed("text");
            }
        }
    }
</style>
