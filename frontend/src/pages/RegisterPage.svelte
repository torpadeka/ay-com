<script lang="ts">
    import { onDestroy } from "svelte";
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { navigate } from "svelte5-router";
    import {
        checkRegistrationAvailability,
        getSessionData,
        registerUser,
    } from "../lib/users";
    import { session, theme, toggleTheme } from "../lib/stores";
    import { ArrowBigLeft, SunMoon, X } from "lucide-svelte";

    // State for form data
    let formData = $state({
        name: "",
        username: "",
        email: "",
        password: "",
        confirmPassword: "",
        gender: "",
        dateOfBirth: "",
        securityQuestion: "",
        securityAnswer: "",
        profilePicture: null as File | null,
        banner: null as File | null,
        newsletterSubscribed: false,
    });

    let profilePicturePreview = $state("");
    let bannerPicturePreview = $state("");
    let errorMessage = $state("");
    let loading = $state(false);

    // State for validation errors
    let errors = $state({
        name: "",
        username: "",
        email: "",
        password: "",
        confirmPassword: "",
        gender: "",
        dateOfBirth: "",
        securityQuestion: "",
        securityAnswer: "",
        profilePicture: "",
        banner: "",
    });

    // State for availability check
    let availabilityCheck = $state({
        emailAvailable: null as boolean | null,
        usernameAvailable: null as boolean | null,
    });

    // Validation Functions
    function validateName(name: string): string {
        if (name.length <= 4) {
            return "Name must be more than 4 characters";
        }
        if (!/^[a-zA-Z\s]+$/.test(name)) {
            return "Name must not contain symbols or numbers";
        }
        return "";
    }

    function validateEmail(email: string): string {
        const emailPattern = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$/;
        if (!emailPattern.test(email)) {
            return "Email must be in the format name@domain.com";
        }
        if (availabilityCheck.emailAvailable === false && email !== "") {
            return "Email is already in use";
        }
        return "";
    }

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

    function validateGender(gender: string): string {
        if (gender !== "male" && gender !== "female") {
            return "Gender must be male or female";
        }
        return "";
    }

    function validateAge(dateOfBirth: string): string {
        if (!dateOfBirth) {
            return "Date of birth is empty!";
        }
        const dob = new Date(dateOfBirth);
        const today = new Date();
        const age = today.getFullYear() - dob.getFullYear();
        const monthDiff = today.getMonth() - dob.getMonth();
        const dayDiff = today.getDate() - dob.getDate();

        // Adjust age if birthday hasn't occurred this year
        let adjustedAge = age;
        if (monthDiff < 0 || (monthDiff === 0 && dayDiff < 0)) {
            adjustedAge--;
        }

        if (adjustedAge < 13) {
            return "You must be at least 13 years old";
        }
        return "";
    }

    // Validate all fields
    function validateForm() {
        if (formData.name !== "") errors.name = validateName(formData.name);
        if (formData.username !== "")
            errors.username =
                availabilityCheck.usernameAvailable === false &&
                formData.username !== ""
                    ? "Username is already taken"
                    : "";
        if (formData.email !== "") errors.email = validateEmail(formData.email);
        if (formData.password !== "")
            errors.password = validatePassword(formData.password);
        if (formData.confirmPassword !== "")
            errors.confirmPassword = validateConfirmPassword(
                formData.password,
                formData.confirmPassword
            );
        if (formData.gender !== "")
            errors.gender = validateGender(formData.gender);
        errors.dateOfBirth = validateAge(formData.dateOfBirth);
        errors.profilePicture = formData.profilePicture
            ? ""
            : "Profile picture is empty";
        errors.banner = formData.banner ? "" : "Banner picture is empty";
    }

    // Debounced function to check availability
    let availabilityTimeout: NodeJS.Timeout;
    async function checkAvailability() {
        clearTimeout(availabilityTimeout);
        availabilityTimeout = setTimeout(async () => {
            const result = await checkRegistrationAvailability(
                formData.email,
                formData.username
            );
            if (result) {
                availabilityCheck.emailAvailable = result.emailAvailable;
                availabilityCheck.usernameAvailable = result.usernameAvailable;
                validateForm(); // Re-validate after availability check
            }
        }, 1000);
    }

    // Watch for changes in form fields
    $effect(() => {
        if (formData.email || formData.username) {
            checkAvailability();
        }
        validateForm();
    });

    // Cleanup on component unmount
    onDestroy(() => {
        clearTimeout(availabilityTimeout);
    });

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();

        loading = true;
        errorMessage = "";

        validateForm();

        // Check if any validation errors exist
        const hasErrors = Object.values(errors).some((error) => error !== "");
        if (hasErrors) {
            errorMessage = "Please fix the errors before registering";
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
        data.append("profile_picture", formData.profilePicture!);
        data.append("banner", formData.banner!);

        try {
            await registerUser(data);
            await handleRegisterAftermath();
        } catch (error: any) {
            errorMessage = error.message || "Registration failed";
            console.error("Error:", error);
        } finally {
            loading = false;
        }
    }

    async function handleRegisterAftermath() {
        const sessionData = await getSessionData();
        if (sessionData) {
            // Update the session store with the retrieved session data
            session.set(sessionData);
            setTimeout(() => navigate("/verify", { replace: true }), 1000);
        } else {
            throw new Error(
                "Failed to retrieve session data after registration"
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
                        <div class="input-wrapper">
                            <input
                                type="file"
                                id="profilePicture"
                                class="form-file"
                                accept="image/*"
                                onchange={(e) => {
                                    formData.profilePicture =
                                        (e.target as HTMLInputElement)
                                            .files?.[0] || null;
                                    profilePicturePreview =
                                        formData.profilePicture
                                            ? URL.createObjectURL(
                                                  formData.profilePicture
                                              )
                                            : "";
                                    validateForm();
                                }}
                            />
                            {#if errors.profilePicture}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.profilePicture}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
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
                </div>
                <div class="form-fields-column">
                    <div class="form-group">
                        <label for="dateOfBirth">Date of Birth</label>
                        <div class="input-wrapper">
                            <input
                                type="date"
                                id="dateOfBirth"
                                class="form-input"
                                bind:value={formData.dateOfBirth}
                            />
                            {#if errors.dateOfBirth}
                                <div class="error-icon">
                                    <X size={16} color="#ff3333" />
                                    <span class="error-popup"
                                        >{errors.dateOfBirth}</span
                                    >
                                </div>
                            {/if}
                        </div>
                    </div>
                    <div class="form-group">
                        <div class="form-group">
                            <label for="name">Name</label>
                            <div class="input-wrapper">
                                <input
                                    type="text"
                                    id="name"
                                    class="form-input"
                                    bind:value={formData.name}
                                    placeholder="Enter your full name"
                                />
                                {#if errors.name}
                                    <div class="error-icon">
                                        <X size={16} color="#ff3333" />
                                        <span class="error-popup"
                                            >{errors.name}</span
                                        >
                                    </div>
                                {/if}
                            </div>
                        </div>
                        <div class="form-group">
                            <label for="username">Username</label>
                            <div class="input-wrapper">
                                <input
                                    type="text"
                                    id="username"
                                    class="form-input"
                                    bind:value={formData.username}
                                    placeholder="Choose a username"
                                />
                                {#if errors.username}
                                    <div class="error-icon">
                                        <X size={16} color="#ff3333" />
                                        <span class="error-popup"
                                            >{errors.username}</span
                                        >
                                    </div>
                                {/if}
                            </div>
                        </div>
                        <div class="form-group">
                            <label for="email">Email</label>
                            <div class="input-wrapper">
                                <input
                                    type="email"
                                    id="email"
                                    class="form-input"
                                    bind:value={formData.email}
                                    placeholder="Enter your email"
                                />
                                {#if errors.email}
                                    <div class="error-icon">
                                        <X size={16} color="#ff3333" />
                                        <span class="error-popup"
                                            >{errors.email}</span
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
                            <label for="confirmPassword">Confirm Password</label
                            >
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
                            <div class="form-subtitle">Gender</div>
                            <div class="form-group">
                                <div class="input-wrapper">
                                    <select
                                        id="gender"
                                        class="form-select"
                                        bind:value={formData.gender}
                                    >
                                        <option value="" disabled selected
                                            >Select gender</option
                                        >
                                        <option value="male">Male</option>
                                        <option value="female">Female</option>
                                    </select>
                                    {#if errors.gender}
                                        <div class="error-icon">
                                            <X size={16} color="#ff3333" />
                                            <span class="error-popup"
                                                >{errors.gender}</span
                                            >
                                        </div>
                                    {/if}
                                </div>
                            </div>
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

    .register-form {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
        width: 70rem;
        padding: 2rem;
        border-radius: 1rem;
        box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
        margin-bottom: 4rem;
    }

    .form-fields {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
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

    #banner-input-wrapper {
        width: 17rem;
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

    input[type="file"],
    input[type="text"],
    input[type="date"],
    input[type="email"],
    input[type="password"] {
        padding-top: 1rem;
        padding-right: 2rem;
    }

    select {
        padding-top: 10rem;
        width: 20rem; 
        padding-right: 2rem;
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
            max-width: 500px;
            padding: 1.5rem;
        }

        .logo {
            max-width: 130px;
        }

        input,
        select {
            font-size: 0.9rem;
            padding: 0.4rem;
            padding-right: 2rem;
        }

        label {
            font-size: 0.9rem;
        }

        .register-button {
            font-size: 1rem;
            padding: 0.6rem;
        }

        .error-popup {
            font-size: 0.7rem;
        }

        .form-fields {
            display: flex;
            flex-direction: column;
            justify-content: center;
            align-items: center;
            gap: 2rem;
        }
    }

    @media (max-width: v.$breakpoint-mobile) {
        .form-fields {
            display: flex;
            flex-direction: column;
            justify-content: center;
            align-items: center;
            gap: 2rem;
        }

        main {
            padding: 1rem 0;
        }

        .banner-picture {
            width: 14rem;
            height: 6rem;
        }

        .register-form {
            max-width: 400px;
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
            padding-right: 2rem;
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

        .error-popup {
            font-size: 0.6rem;
        }
    }
</style>
