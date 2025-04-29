<script lang="ts">
    import { navigate } from "svelte5-router";
    import { registerUser, setToken, setUserId } from "../lib/users";
    import FormInput from "../components/FormInput.svelte";
    import FileUpload from "../components/FileUpload.svelte";
    import Button from "../components/Button.svelte";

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

    let errorMessage = "";
    let successMessage = "";
    let loading = false;

    async function handleSubmit() {
        loading = true;
        errorMessage = "";
        successMessage = "";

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
            const { userId, accessToken } = await registerUser(data);
            setToken(accessToken);
            setUserId(userId);
            successMessage =
                "Registration successful! Redirecting to email verification...";
            setTimeout(
                () => navigate("/verify-registration", { replace: true }),
                2000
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
    <h1>Register</h1>
    {#if errorMessage}
        <p class="error">{errorMessage}</p>
    {/if}
    {#if successMessage}
        <p class="success">{successMessage}</p>
    {/if}
    <form on:submit|preventDefault={handleSubmit} class="flex-column">
        <FormInput
            label="Name"
            type="text"
            bind:value={formData.name}
            required
        />
        <FormInput
            label="Username"
            type="text"
            bind:value={formData.username}
            required
        />
        <FormInput
            label="Email"
            type="email"
            bind:value={formData.email}
            required
        />
        <FormInput
            label="Password"
            type="password"
            bind:value={formData.password}
            required
        />
        <FormInput
            label="Gender"
            type="select"
            bind:value={formData.gender}
            options={["male", "female"]}
            required
        />
        <FormInput
            label="Date of Birth"
            type="date"
            bind:value={formData.dateOfBirth}
            required
        />
        <FormInput
            label="Security Question"
            type="text"
            bind:value={formData.securityQuestion}
            required
        />
        <FormInput
            label="Security Answer"
            type="text"
            bind:value={formData.securityAnswer}
            required
        />
        <div class="checkbox-group">
            <FormInput
                label="Subscribe to Newsletter"
                type="checkbox"
                bind:value={formData.newsletterSubscribed}
            />
        </div>
        <FileUpload
            label="Profile Picture"
            accept="image/jpeg,image/png,image/jpg"
            bind:file={formData.profilePicture}
            required
        />
        <FileUpload
            label="Banner Image"
            accept="image/jpeg,image/png,image/jpg"
            bind:file={formData.banner}
            required
        />
        <Button label="Register" {loading} />
    </form>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    main {
        max-width: 500px;
        margin: 0 auto;
        padding: v.$padding-md;
    }

    h1 {
        text-align: center;
        margin-bottom: v.$padding-md;
    }

    .error {
        color: red;
        text-align: center;
        margin-bottom: v.$padding-sm;
    }

    .success {
        color: green;
        text-align: center;
        margin-bottom: v.$padding-sm;
    }

    form {
        display: flex;
        flex-direction: column;
        gap: 1rem;
    }

    .checkbox-group {
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }
</style>
