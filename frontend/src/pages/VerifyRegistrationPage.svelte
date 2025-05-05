<script lang="ts">
    import { onMount } from "svelte";
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { navigate } from "svelte5-router";
    import { theme, toggleTheme } from "../lib/stores";
    import { ArrowBigLeft, SunMoon } from "lucide-svelte";
    import api from "../lib/api";
    import { getSessionData } from "../lib/users";

    let code: string = $state("");
    let error: string = $state("");
    let success: string = $state("");
    let loading: boolean = $state(false);
    let userId: string = $state("");

    onMount(async () => {
        // Check if user is already verified or logged in
        try {
            const response = await getSessionData();
            const accessToken = response?.accessToken;
            const userId = response?.userId;
            const isVerified = response?.isVerified;

            if (accessToken && userId) {
                if (!isVerified) {
                    navigate("/verify");
                } else {
                    navigate("/main");
                }
            }
        } catch (err: unknown) {
            error =
                err instanceof Error ? err.message : "Failed to check session";
            console.error(error);
            navigate("/login");
        }
    });

    async function handleVerify(e: SubmitEvent) {
        e.preventDefault();

        if (!code) {
            error = "Please enter the verification code.";
            return;
        }

        if (!userId) {
            error = "User session not found. Please log in again.";
            navigate("/login");
            return;
        }

        loading = true;
        error = "";
        success = "";

        try {
            const response = await api.post("/api/verify", {
                userId,
                verificationCode: code,
            });
            if (response.data.success) {
                success = response.data.message || "Verification successful!";
                // Update session cookies with isVerified=true
                await api.get("/session", { withCredentials: true });
                setTimeout(() => navigate("/main"), 1500); // Redirect after a brief delay
            } else {
                error =
                    response.data.message ||
                    "Verification failed. Please try again.";
            }
        } catch (err: unknown) {
            error =
                err instanceof Error
                    ? err.message
                    : "An error occurred during verification";
            console.error("Verification error:", error);
        } finally {
            loading = false;
        }
    }

    async function handleResendCode() {
        if (!userId) {
            error = "User session not found. Please log in again.";
            navigate("/login");
            return;
        }

        loading = true;
        error = "";
        success = "";

        try {
            const response = await api.post("/api/resend", { userId });
            if (response.data.success) {
                success =
                    response.data.message ||
                    "A new verification code has been sent to your email.";
            } else {
                error =
                    response.data.message ||
                    "Failed to resend verification code.";
            }
        } catch (err: unknown) {
            error =
                err instanceof Error
                    ? err.message
                    : "An error occurred while resending the code";
            console.error("Resend error:", error);
        } finally {
            loading = false;
        }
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
        <div class="logo-container">
            {#if $theme === "dark"}
                <img class="logo" src={dark_logo} alt="Dark Logo" />
            {:else}
                <img class="logo" src={light_logo} alt="Light Logo" />
            {/if}
        </div>
        <form onsubmit={handleVerify} class="verify-form">
            <div class="verify-title">Verify Your Account</div>
            <div class="form-fields">
                <div class="form-fields-column">
                    <div class="form-group">
                        <label for="code">Verification Code</label>
                        <div class="input-wrapper">
                            <input
                                type="text"
                                id="code"
                                class="form-input"
                                bind:value={code}
                                placeholder="Enter your 6-digit code"
                                maxlength="6"
                                pattern="[0-9]{6}"
                                required
                            />
                        </div>
                    </div>
                </div>
            </div>
            <button type="submit" disabled={loading}>Verify</button>
            <button
                type="button"
                class="resend-button"
                onclick={handleResendCode}
                disabled={loading}
            >
                Resend Code
            </button>
            <div>
                {#if error}
                    <p class="error">{error}</p>
                {/if}
                {#if success}
                    <p class="success">{success}</p>
                {/if}
            </div>
        </form>
        <p>
            Back to login?
            <button onclick={() => navigate("/login")}>Login</button>
        </p>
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
        position: absolute;
        top: 2rem;
        right: 2rem;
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

    .verify-form {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
        width: 100%;
        padding: 2rem;
        border-radius: 1rem;
        box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        background-color: #fff;
    }

    .verify-title {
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
        width: 100%;
    }

    label {
        font-size: 0.7rem;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        position: absolute;
        left: 1rem;
        top: 0.25rem;
        z-index: 1;
        color: #333;
    }

    .input-wrapper {
        position: relative;
        width: 100%;
    }

    input {
        padding: 0.5rem;
        width: 100%;
        border: 1px solid #ccc;
        border-radius: 4px;
        background-color: #fff;
        font-size: 1rem;
        box-sizing: border-box;
    }

    .form-input {
        padding-top: 1rem;
        padding-right: 2rem;
        width: 100%;
        border: 2px solid #555;
        border-radius: 6px;
        background-color: #f9f9f9;
        font-size: 1rem;
        transition:
            border-color 0.3s,
            box-shadow 0.3s;
    }

    .form-input:focus {
        border-color: #00a6ff;
        outline: none;
        box-shadow: 0 0 5px rgba(0, 166, 255, 0.5);
    }

    .resend-button {
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 0.5rem;
        width: 15rem;
        padding: 0.75rem;
        background-color: #f0f0f0;
        color: #333;
        border: 1px solid #d3d3d3;
        border-radius: 4px;
        cursor: pointer;
        font-size: 1.1rem;
    }

    .resend-button:hover {
        background-color: #e0e0e0;
    }

    .resend-button:disabled {
        opacity: 0.6;
        cursor: not-allowed;
    }

    .error {
        color: #ff3333;
        font-size: 1rem;
        margin-top: 1rem;
    }

    .success {
        color: #28a745;
        font-size: 1rem;
        margin-top: 1rem;
    }

    @media (min-width: v.$breakpoint-tablet) and (max-width: v.$breakpoint-desktop) {
        .verify-form {
            max-width: 350px;
            padding: 1.5rem;
        }

        .logo {
            max-width: 130px;
        }

        .form-input {
            font-size: 0.9rem;
            padding: 0.4rem;
        }

        label {
            font-size: 0.9rem;
        }

        .resend-button {
            font-size: 1rem;
            padding: 0.6rem;
        }
    }

    @media (max-width: v.$breakpoint-mobile) {
        main {
            padding: 1rem 0;
        }

        .verify-form {
            max-width: 300px;
            padding: 1rem;
            gap: 1rem;
        }

        .logo {
            max-width: 100px;
        }

        .form-group {
            gap: 0.3rem;
        }

        .form-input {
            font-size: 0.8rem;
            padding: 0.3rem;
        }

        label {
            font-size: 0.8rem;
        }

        .resend-button {
            font-size: 0.9rem;
            padding: 0.5rem;
        }

        .error,
        .success {
            font-size: 0.9rem;
            margin-top: 0.5rem;
        }
    }
</style>
