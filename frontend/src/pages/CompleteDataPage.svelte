<script lang="ts">
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { navigate } from "svelte5-router";
    import { session, theme, toggleTheme } from "../lib/stores";
    import { SunMoon, X } from "lucide-svelte";
    import {
        completeGoogleUserData,
        getSessionData,
        getUserByToken,
    } from "../lib/users";
    import type { GetUserByTokenResponse } from "../models/models";

    let formData = $state({
        email: "",
        password: "",
        confirmPassword: "",
        securityQuestion: "",
        securityAnswer: "",
        banner: null as File | null,
    });

    let bannerPicturePreview = $state("");
    let errorMessage = $state("");
    let loading = $state(false);

    let errors = $state({
        password: "",
        confirmPassword: "",
        securityQuestion: "",
        securityAnswer: "",
        banner: "",
    });

    function validatePassword(password: string): string {
        const minLength = password.length >= 8;
        const hasUppercase = /[A-Z]/.test(password);
        const hasLowercase = /[a-z]/.test(password);
        const hasNumber = /[0-9]/.test(password);
        const hasSpecialChar = /[!@#$%^&*(),.?":{}|<>]/.test(password);

        if (!minLength) {
            return "Password must be at least 8 characters long";
        }
        if (!hasUppercase) {
            return "Password must contain at least one uppercase letter";
        }
        if (!hasLowercase) {
            return "Password must contain at least one lowercase letter";
        }
        if (!hasNumber) {
            return "Password must contain at least one number";
        }
        if (!hasSpecialChar) {
            return "Password must contain at least one special character";
        }
        return "";
    }

    function validateConfirmPassword(
        password: string,
        confirmPassword: string
    ): string {
        if (password !== confirmPassword) {
            return "Passwords do not match";
        }
        return "";
    }

    function validateForm() {
        if (formData.password !== "")
            errors.password = validatePassword(formData.password);
        if (formData.confirmPassword !== "")
            errors.confirmPassword = validateConfirmPassword(
                formData.password,
                formData.confirmPassword
            );
        errors.banner = formData.banner ? "" : "Banner picture is empty";
    }

    $effect(() => {
        validateForm();
    });

    const handleSubmit = async (e: SubmitEvent) => {
        e.preventDefault();
        validateForm();

        // Check if any validation errors exist
        const hasErrors = Object.values(errors).some((error) => error !== "");
        if (hasErrors) {
            errorMessage = "Please fix the errors before registering";
            loading = false;
            return;
        }

        const response: GetUserByTokenResponse = await getUserByToken();

        const data = new FormData();
        data.append("user_id", response.userId.toString());
        data.append("email", response.email.toString());
        data.append("password", formData.password);
        data.append("security_question", formData.securityQuestion);
        data.append("security_answer", formData.securityAnswer);
        data.append("banner", formData.banner!);

        try {
            await completeGoogleUserData(data);
            await handleCompletionAftermath();
        } catch (error: any) {
            errorMessage = error.message || "Data completion failed";
            console.error("Error:", error);
        } finally {
            loading = false;
        }
    };

    async function handleCompletionAftermath() {
        const sessionData = await getSessionData();
        if (sessionData) {
            const updatedSession = {
                ...sessionData,
                dataComplete: true,
            };
            session.set(updatedSession);
            console.log("Updated session:", session); // Debug log
            setTimeout(() => navigate("/main", { replace: true }), 1000);
        } else {
            throw new Error(
                "Failed to retrieve session data after data completion"
            );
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
        <form onsubmit={handleSubmit} class="complete-data-form">
            <div class="complete-data-title">Complete Your Data</div>
            <div class="form-fields">
                <div class="form-fields-column">
                    <div class="form-group">
                        <div>Banner Picture</div>
                        <img
                            class="banner-picture"
                            src={bannerPicturePreview}
                            alt=""
                        />
                        <div id="banner-input-wrapper" class="input-wrapper">
                            <input
                                type="file"
                                id="banner"
                                class="form-file"
                                accept="image/*"
                                onchange={(e) => {
                                    formData.banner =
                                        (e.target as HTMLInputElement)
                                            .files?.[0] || null;
                                    bannerPicturePreview = formData.banner
                                        ? URL.createObjectURL(formData.banner)
                                        : "";
                                    validateForm();
                                }}
                            />
                            {#if errors.banner}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.banner}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
                    <div class="form-group">
                        <label for="password">Password</label>
                        <div class="input-wrapper">
                            <input
                                type="password"
                                id="password"
                                class="form-input"
                                bind:value={formData.password}
                                placeholder="Enter your password"
                            />
                            {#if errors.password}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.password}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
                    <div class="form-group">
                        <label for="confirmPassword">Confirm Password</label>
                        <div class="input-wrapper">
                            <input
                                type="password"
                                id="confirmPassword"
                                class="form-input"
                                bind:value={formData.confirmPassword}
                                placeholder="Confirm your password"
                            />
                            {#if errors.confirmPassword}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.confirmPassword}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
                    <div>
                        <div class="form-subtitle">Security Question</div>
                        <div class="input-wrapper">
                            <select
                                id="securityQuestion"
                                class="form-select"
                                bind:value={formData.securityQuestion}
                            >
                                <option value="" disabled selected
                                    >Select a question</option
                                >
                                <option
                                    value="What was the name of your first pet?"
                                >
                                    What was the name of your first pet?
                                </option>
                                <option value="What city were you born in?">
                                    What city were you born in?
                                </option>
                                <option
                                    value="What is your favorite video game?"
                                >
                                    What is your favorite video game?
                                </option>
                                <option
                                    value="What was the name of your first school?"
                                >
                                    What was the name of your first school?
                                </option>
                                <option
                                    value="What was your childhood nickname?"
                                >
                                    What was your childhood nickname?
                                </option>
                            </select>
                            {#if errors.securityQuestion}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.securityQuestion}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
                    <div class="form-group">
                        <label for="securityAnswer">Security Answer</label>
                        <div class="input-wrapper">
                            <input
                                type="text"
                                id="securityAnswer"
                                class="form-input"
                                bind:value={formData.securityAnswer}
                                placeholder="Enter your answer"
                            />
                            {#if errors.securityAnswer}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.securityAnswer}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
                </div>
            </div>
            <button class="blue-button" type="submit" disabled={loading}
                >Submit</button
            >
            <div>
                {#if errorMessage}
                    <p class="error">{errorMessage}</p>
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

    .complete-data-form {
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

    .complete-data-title {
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

    select {
        width: 100%;
        display: flex;
        justify-content: center;
        align-items: center;
    }

    .input-wrapper {
        position: relative;
        width: 100%;
    }

    #banner-input-wrapper {
        width: 17rem;
    }

    input[type="password"],
    input[type="text"] {
        padding-top: 1rem;
        padding-right: 2rem;
    }
    input:focus {
        border-color: #00a6ff;
        outline: none;
        box-shadow: 0 0 5px rgba(0, 166, 255, 0.5);
    }

    .error {
        color: #ff3333;
        font-size: 1rem;
        margin-top: 1rem;
    }

    .banner-picture {
        width: 28rem;
        height: 12rem;
        border-radius: 2rem;
        object-fit: cover;
    }

    .error-icon {
        position: absolute;
        right: -2rem;
        top: 50%;
        transform: translateY(-50%);
        cursor: pointer;
    }

    .error-popup {
        display: none;
        position: absolute;
        right: 1.5rem;
        top: 50%;
        transform: translateY(-50%);
        background-color: #ff3333;
        color: white;
        padding: 0.3rem 0.5rem;
        border-radius: 0.3rem;
        font-size: 0.8rem;
        white-space: nowrap;
        z-index: 100;
    }

    .error-icon:hover .error-popup {
        display: block;
    }
</style>
