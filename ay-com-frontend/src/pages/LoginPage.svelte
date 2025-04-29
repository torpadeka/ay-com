<script lang="ts">
    import { loginUser } from "../lib/users";

    // Props for callbacks
    export let onAuthSuccess: (token: string) => void;
    export let onNavigate: (
        route: "login" | "register" | "verify" | "dashboard" | "forgot-password"
    ) => void;

    let email: string = "";
    let password: string = "";
    let error: string = "";

    async function handleLogin() {
        console.log(
            "handleLogin called with email:",
            email,
            "password:",
            password
        );
        if (!email || !password) {
            error = "Please fill in both email and password.";
            return;
        }
        try {
            const { token } = await loginUser(email, password);
            console.log("Login successful, token:", token);
            onAuthSuccess(token);
        } catch (err: unknown) {
            error =
                err instanceof Error
                    ? err.message
                    : "An error occurred during login";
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
    <p>
        Don't have an account? <button on:click={navigateToRegister}
            >Sign Up</button
        >
    </p>
    <p>
        Forgot password? <button on:click={navigateToForgotPassword}
            >Reset Password</button
        >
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
    }
    button:hover {
        background-color: #0056b3;
    }
</style>
