<script lang="ts">
    import "./styles/global.scss";
    import { onMount } from "svelte";
    import { Router, Route, navigate } from "svelte5-router";
    import { checkSession, session, theme } from "./lib/stores";
    import type { SessionData } from "./lib/users";
    import LoginPage from "./pages/LoginPage.svelte";
    import RegisterPage from "./pages/RegisterPage.svelte";
    import VerifyRegistrationPage from "./pages/VerifyRegistrationPage.svelte";
    import MainPage from "./pages/MainPage.svelte";
    import LandingPage from "./pages/LandingPage.svelte";
    import ForgottenPasswordPage from "./pages/ForgottenPasswordPage.svelte";

    let isLoading = $state(true);
    let sessionValue: SessionData | null = $state(null);

    // Subscribe to session updates
    session.subscribe((value) => {
        sessionValue = value;
    });

    // Subscribe to theme updates and apply to <html>
    theme.subscribe((value) => {
        document.documentElement.classList.remove("theme-light", "theme-dark");
        document.documentElement.classList.add(`theme-${value}`);
    });

    onMount(async () => {
        await checkSession();
        isLoading = false;

        const currentPath = window.location.pathname;
        const guestRoutes = [
            "/login",
            "/register",
            "/landing",
            "/forgot-password",
        ];

        // Handle navigation based on session state
        if (!sessionValue?.accessToken) {
            if (!guestRoutes.includes(currentPath)) {
                navigate("/landing");
            }
        } else if (!sessionValue.isVerified) {
            if (currentPath !== "/verify") {
                navigate("/verify");
            }
        } else if (guestRoutes.includes(currentPath)) {
            navigate("/main");
        }
    });

    // React to path changes and session updates
    $effect(() => {
        if (!isLoading) {
            const path = window.location.pathname;
            if (path === "/") {
                if (sessionValue?.accessToken) {
                    if (sessionValue.isVerified) {
                        navigate("/main");
                    } else {
                        navigate("/verify");
                    }
                } else {
                    navigate("/landing");
                }
            }
        }
    });
</script>

<main>
    <Router>
        <Route path="/login" component={LoginPage} />
        <Route path="/register" component={RegisterPage} />
        <Route path="/verify" component={VerifyRegistrationPage} />
        <Route path="/main" component={MainPage} />
        <Route path="/landing" component={LandingPage} />
        <Route path="/forgot-password" component={ForgottenPasswordPage} />
        <Route path="/" redirect="/landing" />
    </Router>
</main>

<style lang="scss">
    main {
        width: 100vw;
        height: 100vh;
    }
</style>
