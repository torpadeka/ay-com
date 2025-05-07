<script lang="ts">
    import { onMount } from "svelte";
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { navigate } from "svelte5-router";
    import { session, theme, toggleTheme } from "../lib/stores";
    import { ArrowBigLeft, SunMoon } from "lucide-svelte";
    import { getSessionData, loginUser } from "../lib/users";
    import { Recaptcha, recaptcha } from "@beyowi/svelte-recaptcha-v2";

    const googleRecaptchaSiteKey = import.meta.env.VITE_CAPTCHA_SITE_KEY;

    let email: string = $state("");
    let password: string = $state("");
    let error: string = $state("");
    let loading: boolean = $state(false);
    let recaptchaToken: string = $state("");
    let recaptchaReady: boolean = $state(false);

    onMount(() => {
        handleLoginAftermath();
    });

    async function handleLoginAftermath() {
        try {
            const sessionData = await getSessionData();
            const accessToken = sessionData?.accessToken;
            const userId = sessionData?.userId;
            const isVerified = sessionData?.isVerified;
            const dataComplete = sessionData?.dataComplete;

            session.set(sessionData);

            if (accessToken && userId) {
                if (!isVerified) {
                    navigate("/verify");
                } else if (!dataComplete) {
                    navigate("/complete-data");
                } else {
                    navigate("/main");
                }
            }
        } catch (err: unknown) {
            if (err instanceof Error) {
                console.error(error);
            }
        }
        window.history.replaceState(
            {},
            document.title,
            window.location.pathname
        );
    }

    function handleGoogleLogin() {
        window.location.href = "http://localhost:8080/api/google/login";
    }

    async function handleLogin(e: SubmitEvent) {
        e.preventDefault();

        if (!email || !password) {
            error = "Please fill in both email and password.";
            return;
        }

        if (!recaptchaToken) {
            error = "Please complete the reCAPTCHA.";
            return;
        }

        loading = true;
        error = "";
        try {
            await loginUser(email, password, recaptchaToken!); // Pass recaptchaToken to backend
            // Server redirects to /; handleLoginAfterRedirect will handle navigation
        } catch (err: unknown) {
            error =
                err instanceof Error
                    ? err.message
                    : "An error occurred during login";
            console.error("Login error:", error);
            if (recaptchaReady) {
                recaptcha.reset();
                recaptchaToken = "";
            }
        } finally {
            loading = false;
        }

        handleLoginAftermath();
    }

    // Handle reCAPTCHA success
    async function onCaptchaSuccess(event: CustomEvent) {
        recaptchaToken = event.detail.token;
        console.log("reCAPTCHA token received:", recaptchaToken);
    }

    // Handle reCAPTCHA errors
    function onCaptchaError(event: CustomEvent) {
        error = "reCAPTCHA failed to initialize. Please try again.";
        console.error("reCAPTCHA error:", event);
    }

    // Handle reCAPTCHA expiration
    function onCaptchaExpire(event: CustomEvent) {
        recaptchaToken = "";
        error = "reCAPTCHA session expired. Please try again.";
        console.log("reCAPTCHA expired:", event);
    }

    function onCaptchaReady(event: CustomEvent) {
        recaptchaReady = true;
    }
</script>

<main>
    <div class="main-container">
        <button
            class="button theme-button"
            aria-label="Theme"
            onclick={toggleTheme}
        >
            <SunMoon size={25} stroke-width={1} />
        </button>
        <button
            class="button landing-button"
            aria-label="Landing"
            onclick={() => navigate("/landing")}
        >
            <ArrowBigLeft size={25} stroke-width={1} />
        </button>
        <div class="logo-container">
            {#if $theme === "dark"}
                <img class="logo" src={dark_logo} alt="Dark Logo" />
            {:else}
                <img class="logo" src={light_logo} alt="Light Logo" />
            {/if}
        </div>
        <form onsubmit={handleLogin} class="login-form">
            <div class="login-title">Login</div>
            <div class="form-fields">
                <div class="form-fields-column">
                    <div class="form-group">
                        <label for="email">Email</label>
                        <div class="input-wrapper">
                            <input
                                type="email"
                                id="email"
                                class="form-input"
                                bind:value={email}
                                placeholder="Enter your email"
                                required
                            />
                        </div>
                    </div>
                    <div class="form-group">
                        <label for="password">Password</label>
                        <div class="input-wrapper">
                            <input
                                type="password"
                                id="password"
                                class="form-input"
                                bind:value={password}
                                placeholder="Enter your password"
                                required
                            />
                        </div>
                    </div>
                </div>
            </div>
            <Recaptcha
                sitekey={googleRecaptchaSiteKey}
                badge={"top"}
                size={"normal"}
                on:success={onCaptchaSuccess}
                on:error={onCaptchaError}
                on:expired={onCaptchaExpire}
                on:ready={onCaptchaReady}
            />
            <button
                class="blue-button login-button"
                type="submit"
                disabled={loading && !recaptchaReady}
            >
                Login
            </button>
            <button
                type="button"
                class="google-button button"
                onclick={handleGoogleLogin}
                disabled={loading}
            >
                <svg
                    class="google-icon"
                    viewBox="0 0 48 48"
                    width="20"
                    height="20"
                    xmlns="http://www.w3.org/2000/svg"
                >
                    <path
                        fill="#4285F4"
                        d="M24 9.5c3.2 0 5.7 1.1 7.6 3.2l5.7-5.7C33.4 3.8 29 2 24 2 15.6 2 8.6 6.8 5.2 13.5l6.8 5.3C13.9 14.5 18.4 9.5 24 9.5z"
                    />
                    <path
                        fill="#34A853"
                        d="M46.3 24.5c0-1.4-.1-2.7-.4-4H24v7.6h11.8c-.5 2.6-2 4.8-4.3 6.2l6.8 5.3c4-3.7 6.5-9.1 6.5-15.1z"
                    />
                    <path
                        fill="#FBBC05"
                        d="M12 31.5c-1.7-1.3-2.8-3.2-2.8-5.5s1.1-4.2 2.8-5.5l-6.8-5.3C3.3 17.6 1 21.9 1 26.5s2.3 8.9 6.2 11.8l6.8-5.3z"
                    />
                    <path
                        fill="#EA4335"
                        d="M24 46c6.2 0 11.4-2 15.2-5.5l-6.8-5.3c-1.9 1.3-4.3 2-6.4 2-4.9 0-9-3.3-10.5-7.7l-6.8 5.3C8.6 41.2 15.6 46 24 46z"
                    />
                </svg>
                Login with Google
            </button>
            <button
                class="button forgot-password-button"
                onclick={() => navigate("/forgot-password")}
                >Forgot Password?</button
            >
            <p>
                Don't have an account?
                <button
                    class="sign-up-button themed-text"
                    onclick={() => navigate("/register")}><u>Sign Up</u></button
                >
            </p>
            <div>
                {#if error}
                    <p class="error">{error}</p>
                {/if}
            </div>
        </form>
    </div>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    main {
        width: 100%;
        height: 100%;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: flex-start;
        position: relative;
    }

    .theme-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        height: 2.5rem;
        position: fixed;
        top: 2rem;
        right: 2rem;
    }

    .landing-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        height: 2.5rem;
        position: fixed;
        top: 2rem;
        left: 2rem;
    }

    .main-container {
        display: flex;
        flex-direction: column;
        align-items: center;
        margin-bottom: 2rem;
    }

    .logo {
        max-width: 100px;
        height: auto;
    }

    .login-form {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
        width: 100%;
        padding: 2rem;
        border-radius: 1rem;
        box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        margin-bottom: 4rem;
    }

    .login-title {
        font-size: 1.5rem;
    }

    .form-fields {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: start;
        gap: 10rem;
    }

    .form-fields-column {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .form-group {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 0.5rem;
        position: relative;
    }

    label {
        font-size: 0.7rem;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        position: absolute;
        left: 1rem;
        top: 0.25rem;
        z-index: 1;
    }

    .input-wrapper {
        position: relative;
        width: 100%;
    }

    input[type="email"],
    input[type="password"] {
        padding-top: 1rem;
        padding-right: 2rem;
    }
    input:focus {
        border-color: #00a6ff;
        outline: none;
        box-shadow: 0 0 5px rgba(0, 166, 255, 0.5);
    }

    .google-button {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 0.25rem;
        width: 15rem;
    }

    .google-button:hover {
        background-color: #f5f5f5;
    }

    .google-button:disabled {
        opacity: 0.6;
        cursor: not-allowed;
    }

    .google-icon {
        margin-right: 0.5rem;
    }

    .error {
        color: #ff3333;
        font-size: 1rem;
        margin-top: 1rem;
    }

    .login-button {
        width: 15rem;
    }

    .forgot-password-button {
        width: 15rem;
    }

    .sign-up-button {
        border: none;
        outline: none;
        background: none;
        font-size: 1rem;
        cursor: pointer;
    }

    @media (min-width: v.$breakpoint-tablet) and (max-width: v.$breakpoint-desktop) {
        .login-form {
            max-width: 350px;
            padding: 1.5rem;
        }

        .logo {
            max-width: 130px;
        }

        input {
            font-size: 0.9rem;
            padding: 0.4rem;
        }

        label {
            font-size: 0.9rem;
        }

        .google-button {
            font-size: 1rem;
            padding: 0.6rem;
        }
    }

    @media (max-width: v.$breakpoint-mobile) {
        main {
            padding: 1rem 0;
        }

        .login-form {
            max-width: 400px;
            padding: 1rem;
            gap: 1rem;
        }

        .logo {
            max-width: 100px;
        }

        .form-group {
            gap: 0.3rem;
        }

        input {
            font-size: 0.8rem;
            padding: 0.3rem;
        }

        label {
            font-size: 0.8rem;
        }

        .google-button {
            font-size: 0.9rem;
            padding: 0.5rem;
        }

        .error {
            font-size: 0.9rem;
            margin-top: 0.5rem;
        }
    }
</style>
