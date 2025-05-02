<script lang="ts">
    import { loginUser } from "../lib/users";
    import { onMount } from "svelte";
    import api from "../lib/api";

    export let onAuthSuccess: () => void;
    export let onNavigate: (
        route: "login" | "register" | "verify" | "dashboard" | "forgot-password"
    ) => void;

    let email: string = "";
    let password: string = "";
    let error: string = "";

    onMount(() => {
        handleLoginAfterRedirect();
    });

    async function handleLoginAfterRedirect() {
        try {
            const response = await api.get("/session", {
                withCredentials: true,
            });
            const { accessToken, userId, isVerified } = response.data;
            if (accessToken && userId) {
                onAuthSuccess(); // Notify parent component of successful auth
                if (!isVerified) {
                    onNavigate("verify"); // Redirect to verification page if not verified
                } else {
                    onNavigate("dashboard"); // Redirect to dashboard if verified
                }
            } else {
                error = "No access token or user ID received from session";
                console.error(error);
            }
        } catch (err: unknown) {
            if (err instanceof Error) {
                error = "Failed to retrieve session: " + err.message;
                console.error(error);
            }
        }
        window.history.replaceState({}, document.title, window.location.pathname);
    }

    function handleGoogleLogin() {
        window.location.href = "http://localhost:8080/api/google/login";
    }

    async function handleLogin() {
        if (!email || !password) {
            error = "Please fill in both email and password.";
            return;
        }
        try {
            await loginUser(email, password);
            // Server redirects to /; handleLoginAfterRedirect will handle navigation
        } catch (err: unknown) {
            error = err instanceof Error ? err.message : "An error occurred during login";
            console.error("Login error:", error);
        }
    }

    function navigateToRegister() {
        onNavigate("register");
    }

    function navigateToForgotPassword() {
        onNavigate("forgot-password");
    }
</script>

<div class="login">
    <h2>Login</h2>
    {#if error}
        <p class="error">{error}</p>
    {/if}
    <form on:submit|preventDefault={handleLogin}>
        <div>
            <label for="email">Email:</label>
            <input type="email" id="email" bind:value={email} />
        </div>
        <div>
            <label for="password">Password:</label>
            <input type="password" id="password" bind:value={password} />
        </div>
        <button type="submit">Login</button>
    </form>
    <button on:click={handleGoogleLogin}>Login with Google</button>
    <p>
        Don't have an account? <button on:click={navigateToRegister}>Sign Up</button>
    </p>
    <p>
        Forgot password? <button on:click={navigateToForgotPassword}>Reset Password</button>
    </p>
</div>

<style lang="scss">
    .login {
        max-width: 400px;
        margin: 0 auto;
    }
    .error {
        color: red;
    }
    div {
        margin-bottom: 1rem;
    }
    label {
        display: block;
        margin-bottom: 0.5rem;
    }
    input {
        width: 100%;
        padding: 0.5rem;
    }
    button {
        width: 100%;
        padding: 0.75rem;
        background-color: #007bff;
        color: white;
        border: none;
        border-radius: 4px;
        cursor: pointer;
        margin-bottom: 0.5rem;
    }
    button:hover {
        background-color: #0056b3;
    }
</style>