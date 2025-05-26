<script lang="ts">
    import "./styles/global.scss";
    import { onMount } from "svelte";
    import { Router, Route, navigate } from "svelte5-router";
    import { checkSession, session, theme } from "./lib/stores";
    import { startSessionRefresh, type SessionData } from "./lib/users";
    import LoginPage from "./pages/LoginPage.svelte";
    import RegisterPage from "./pages/RegisterPage.svelte";
    import VerifyRegistrationPage from "./pages/VerifyRegistrationPage.svelte";
    import MainPage from "./pages/MainPage.svelte";
    import LandingPage from "./pages/LandingPage.svelte";
    import ForgottenPasswordPage from "./pages/ForgottenPasswordPage.svelte";
    import CompleteDataPage from "./pages/CompleteDataPage.svelte";
    import ThreadDetailPage from "./pages/ThreadDetailPage.svelte";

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
        console.log("Checking session...");
        await checkSession();
        console.log("Starting session refresh...");
        const refreshIntervalId = await startSessionRefresh();
        console.log(
            "Session refresh started with interval ID:",
            refreshIntervalId
        );
        isLoading = false;
    });

    // React to session changes and handle navigation
    $effect(() => {
        if (!isLoading && sessionValue !== undefined) {
            const currentPath = window.location.pathname;
            const guestRoutes = [
                "/login",
                "/register",
                "/landing",
                "/forgot-password",
            ];

            if (!sessionValue?.accessToken) {
                if (!guestRoutes.includes(currentPath)) {
                    navigate("/landing");
                }
            } else if (!sessionValue.isVerified) {
                if (currentPath !== "/verify") {
                    navigate("/verify");
                }
            } else if (!sessionValue.dataComplete) {
                if (currentPath !== "/complete-data") {
                    navigate("/complete-data");
                }
            } else if (
                guestRoutes.includes(currentPath) ||
                currentPath === "/"
            ) {
                navigate("/main");
            }
        }
    });

    // Handle root path redirection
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
        <Route path="/landing" component={LandingPage} />
        <Route path="/forgot-password" component={ForgottenPasswordPage} />
        <Route path="/complete-data" component={CompleteDataPage} />
        <Route path="/main" component={MainPage} />
        <Route path="/main/:threadId" component={MainPage} />
        <Route path="/" redirect="/landing" />
    </Router>
</main>

<style lang="scss">
    main {
        width: 100vw;
        height: 100vh;
    }
</style>
