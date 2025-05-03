<script lang="ts">
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { navigate } from "svelte5-router";
    import { registerUser } from "../lib/users";
    import { theme, toggleTheme } from "../lib/stores";
    import { ArrowBigLeft, SunMoon } from "lucide-svelte";

    let profilePicturePreview = $state("");
    let bannerPicturePreview = $state("");
    let errorMessage = $state("");
    let loading = $state(false);

    let formData = {
        name: "",
        username: "",
        email: "",
        password: "",
        gender: "",
        dateOfBirth: "",
        securityQuestion: "",
        securityAnswer: "",
        profilePicture: null as File | null,
        banner: null as File | null,
        newsletterSubscribed: false,
    };

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();

        loading = true;
        errorMessage = "";

        if (
            !formData.name ||
            !formData.username ||
            !formData.email ||
            !formData.password ||
            !formData.gender ||
            !formData.dateOfBirth ||
            !formData.securityQuestion ||
            !formData.securityAnswer ||
            !formData.profilePicture ||
            !formData.banner
        ) {
            errorMessage = "All fields are required";
            loading = false;
            return;
        }

        const data = new FormData();
        data.append("name", formData.name);
        data.append("username", formData.username);
        data.append("email", formData.email);
        data.append("password", formData.password);
        data.append("gender", formData.gender);
        data.append("date_of_birth", formData.dateOfBirth);
        data.append("security_question", formData.securityQuestion);
        data.append("security_answer", formData.securityAnswer);
        data.append(
            "newsletter_subscribed",
            formData.newsletterSubscribed.toString()
        );
        data.append("profile_picture", formData.profilePicture);
        data.append("banner", formData.banner);

        try {
            await registerUser(data);
            setTimeout(
                () => navigate("/verify-registration", { replace: true }),
                1000
            );
        } catch (error: any) {
            errorMessage = error.message || "Registration failed";
            console.error("Error:", error);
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
            onclick={toggleTheme}><SunMoon size={25} stroke-width={1} /></button
        >
        <button
            class="button landing-button"
            aria-label="Landing"
            onclick={() => navigate("/landing")}
            ><ArrowBigLeft size={25} stroke-width={1} /></button
        >
        <div class="logo-container">
            {#if $theme === "dark"}
                <img class="logo" src={dark_logo} alt="Dark Logo" />
            {:else}
                <img class="logo" src={light_logo} alt="Light Logo" />
            {/if}
        </div>
        <form onsubmit={handleSubmit} class="register-form">
            <div class="register-title">Register an Account</div>
            <div class="form-fields">
                <div class="form-fields-column">
                    <div class="form-group">
                        <div>Profile Picture</div>
                        <img
                            class="profile-picture"
                            src={profilePicturePreview}
                            alt=""
                        />
                        <input
                            type="file"
                            id="profilePicture"
                            class="form-file"
                            accept="image/*"
                            onchange={(e) => {
                                formData.profilePicture =
                                    (e.target as HTMLInputElement).files?.[0] ||
                                    null;
                                profilePicturePreview = URL.createObjectURL(
                                    formData.profilePicture!
                                );
                            }}
                            required
                        />
                    </div>
                    <div class="form-group">
                        <div>Banner Picture</div>
                        <img
                            class="banner-picture"
                            src={bannerPicturePreview}
                            alt=""
                        />
                        <input
                            type="file"
                            id="banner"
                            class="form-file"
                            accept="image/*"
                            onchange={(e) => {
                                formData.banner =
                                    (e.target as HTMLInputElement).files?.[0] ||
                                    null;
                                bannerPicturePreview = URL.createObjectURL(
                                    formData.banner!
                                );
                            }}
                            required
                        />
                    </div>
                </div>
                <div class="form-fields-column">
                    <div class="form-group">
                        <label for="dateOfBirth">Date of Birth</label>
                        <input
                            type="date"
                            id="dateOfBirth"
                            class="form-input"
                            bind:value={formData.dateOfBirth}
                            required
                        />
                    </div>
                    <div class="form-group">
                        <div class="form-group">
                            <label for="name">Name</label>
                            <input
                                type="text"
                                id="name"
                                class="form-input"
                                bind:value={formData.name}
                                placeholder="Enter your full name"
                                required
                            />
                        </div>
                        <div class="form-group">
                            <label for="username">Username</label>
                            <input
                                type="text"
                                id="username"
                                class="form-input"
                                bind:value={formData.username}
                                placeholder="Choose a username"
                                required
                            />
                        </div>
                        <div class="form-group">
                            <label for="email">Email</label>
                            <input
                                type="email"
                                id="email"
                                class="form-input"
                                bind:value={formData.email}
                                placeholder="Enter your email"
                                required
                            />
                        </div>
                        <div class="form-group">
                            <label for="password">Password</label>
                            <input
                                type="password"
                                id="password"
                                class="form-input"
                                bind:value={formData.password}
                                placeholder="Enter your password"
                                required
                            />
                        </div>
                        <div>
                            <div class="form-subtitle">Gender</div>
                            <div class="form-group">
                                <select
                                    id="gender"
                                    class="form-select"
                                    bind:value={formData.gender}
                                    required
                                >
                                    <option value="" disabled selected
                                        >Select gender</option
                                    >
                                    <option value="male">Male</option>
                                    <option value="female">Female</option>
                                </select>
                            </div>
                        </div>
                    </div>
                    <div>
                        <div class="form-subtitle">Security Question</div>
                        <select
                            id="securityQuestion"
                            class="form-select"
                            bind:value={formData.securityQuestion}
                            required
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
                            <option value="What is your favorite video game?">
                                What is your favorite video game?
                            </option>
                            <option
                                value="What was the name of your first school?"
                            >
                                What was the name of your first school?
                            </option>
                            <option value="What was your childhood nickname?">
                                What was your childhood nickname?
                            </option>
                        </select>
                    </div>

                    <div class="form-group">
                        <label for="securityAnswer">Security Answer</label>
                        <input
                            type="text"
                            id="securityAnswer"
                            class="form-input"
                            bind:value={formData.securityAnswer}
                            placeholder="Enter your answer"
                            required
                        />
                    </div>

                    <div class="form-group">
                        <div class="checkbox">
                            <input
                                class="form-checkbox"
                                type="checkbox"
                                bind:checked={formData.newsletterSubscribed}
                            />
                            <p>Subscribe to Newsletter</p>
                        </div>
                    </div>
                </div>
            </div>

            <button
                type="submit"
                class="blue-button register-button"
                disabled={loading}
            >
                {loading ? "Registering..." : "Register"}
            </button>
        </form>
        <div>
            {#if errorMessage}
                <p class="error">{errorMessage}</p>
            {/if}
        </div>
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

    .landing-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        height: 2.5rem;
        position: absolute;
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
        max-width: 150px;
        height: auto;
    }

    .register-form {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 2rem;
        width: 100%;
        padding: 2rem;
        border-radius: 1rem;
        box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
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

    .form-subtitle {
        width: 100%;
        display: flex;
        justify-content: center;
        align-items: center;
        margin-bottom: 0.5rem;
    }

    .checkbox {
        display: flex;
        font-display: row;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    label {
        font-size: 0.9rem;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        position: absolute;
        left: 1rem;
        top: 0.25rem;
    }

    input[type="file"],
    input[type="text"],
    input[type="date"],
    input[type="email"],
    input[type="password"] {
        padding-top: 1.4rem;
    }

    select {
        padding-top: 10rem;
        width: 20rem;
    }

    input:focus,
    select:focus {
        border-color: #00a6ff;
        outline: none;
        box-shadow: 0 0 5px rgba(0, 166, 255, 0.5);
    }

    .register-button {
        padding: 0.75rem;
        font-size: 1.1rem;
        width: 15rem;
    }

    .register-button:disabled {
        opacity: 0.6;
        cursor: not-allowed;
    }

    .error {
        color: #ff3333;
        font-size: 1rem;
        margin-top: 1rem;
    }

    .profile-picture {
        width: 12rem;
        height: 12rem;
        border-radius: 50%;
    }

    .banner-picture {
        width: 28rem;
        height: 12rem;
        border-radius: 2rem;
        object-fit: cover;
    }

    .register-title {
        font-size: 1.5rem;
    }

    @media (min-width: v.$breakpoint-tablet) and (max-width: v.$breakpoint-desktop) {
        .register-form {
            max-width: 350px;
            padding: 1.5rem;
        }

        .logo {
            max-width: 130px;
        }

        input,
        select {
            font-size: 0.9rem;
            padding: 0.4rem;
        }

        label {
            font-size: 0.9rem;
        }

        .register-button {
            font-size: 1rem;
            padding: 0.6rem;
        }
    }

    @media (max-width: v.$breakpoint-mobile) {
        main {
            padding: 1rem 0;
        }

        .register-form {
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

        input,
        select {
            font-size: 0.8rem;
            padding: 0.3rem;
        }

        label {
            font-size: 0.8rem;
        }

        .register-button {
            font-size: 0.9rem;
            padding: 0.5rem;
        }

        .error {
            font-size: 0.9rem;
            margin-top: 0.5rem;
        }
    }
</style>
