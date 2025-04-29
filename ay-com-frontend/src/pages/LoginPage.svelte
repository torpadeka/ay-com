<script lang="ts">
    import { loginUser } from '../lib/users';

    // Props for callbacks
    export let onAuthSuccess: (token: string) => void;
    export let onNavigate: (route: 'login' | 'register' | 'verify' | 'dashboard' | 'forgot-password') => void;

    let email: string = '';
    let password: string = '';
    let error: string = '';

    async function handleLogin() {
        try {
            const { token } = await loginUser(email, password);
            onAuthSuccess(token);
        } catch (err: unknown) {
            error = err instanceof Error ? err.message : 'An error occurred during login';
        }
    }

    function navigateToRegister() {
        onNavigate('register');
    }

    function navigateToForgotPassword() {
        onNavigate('forgot-password');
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
            <input type="email" id="email" bind:value={email} required />
        </div>
        <div>
            <label for="password">Password:</label>
            <input type="password" id="password" bind:value={password} required />
        </div>
        <button type="submit">Login</button>
    </form>
    <p>
        Don't have an account? <a href="/register" on:click={navigateToRegister}>Sign Up</a>
    </p>
    <p>
        Forgot password? <a href="/login" on:click={navigateToForgotPassword}>Reset Password</a>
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