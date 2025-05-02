<script lang="ts">
    import LoginPage from "./pages/LoginPage.svelte";
    import RegisterPage from "./pages/RegisterPage.svelte";
    import VerifyRegistrationPage from "./pages/VerifyRegistrationPage.svelte";
    import ForgottenAccountPage from "./pages/ForgottenAccountPage.svelte";
    import MainPage from "./pages/MainPage.svelte";

    import { onMount } from "svelte";
    import { Router, Route, navigate } from "svelte5-router";
    import LandingPage from "./pages/LandingPage.svelte";
    import { checkSession, session } from "./lib/stores";
    import type { SessionData } from "./lib/users";

    let isLoading = true;
    let sessionValue: SessionData | null = null;

    // Subscribe to session updates
    session.subscribe((value) => {
        sessionValue = value;
    });

    onMount(async () => {
        await checkSession();
        isLoading = false;

        // Get the current route using window.location.pathname
        const currentPath = window.location.pathname;

        // Allowed guest routes
        const guestRoutes = ["/login", "/register", "/landing"];

        // Check session and current route
        if (!sessionValue?.accessToken) {
            // If unauthorized, allow guest routes or redirect to /landing
            if (!guestRoutes.includes(currentPath)) {
                navigate("/landing");
            }
        } else if (!sessionValue.isVerified) {
            // If authenticated but not verified, redirect to /verify
            navigate("/verify");
        }
        // If authenticated and verified, respect the current URL (no redirect)
    });

    // Reactive redirect for root path (/)
    $: if (!isLoading) {
        const path = window.location.pathname;
        if (path === "/") {
            if (sessionValue?.accessToken) {
                navigate("/main"); // Redirect authenticated users to /main
            } else {
                navigate("/landing"); // Redirect guests to /landing
            }
        }
    }
</script>

<main>
    <Router>
        <Route path="/login" component={LoginPage} />
        <Route path="/register" component={RegisterPage} />
        <Route path="/verify" component={VerifyRegistrationPage} />
        <Route path="/main" component={MainPage} />
        <Route path="/landing" component={LandingPage} />
        <Route path="/forgot-password" component={ForgottenAccountPage} />
        <Route path="/" redirect="/login" />
    </Router>
</main>

<style lang="scss">
    main {
        max-width: 800px;
        margin: 0 auto;
        padding: 2rem;
    }
</style>
