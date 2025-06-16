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
    import NotificationsPage from "./pages/NotificationsPage.svelte";

    let isLoading = $state(true);
    let sessionValue: SessionData | null = $state(null);

    session.subscribe((value) => {
        sessionValue = value;
    });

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
        <Route path="/main" component={MainPage} params={{ page: "home" }} />
        <Route
            path="/main/thread/:threadId"
            component={MainPage}
            params={{ page: "thread-detail" }}
        />
        <Route
            path="/main/communities"
            component={MainPage}
            params={{ page: "communities" }}
        />
        <Route
            path="/main/communities/:communityId"
            component={MainPage}
            params={{ page: "community-detail" }}
        />
        <Route
            path="/main/communities/create"
            component={MainPage}
            params={{ page: "create-community" }}
        />
        <Route
            path="/main/profile/:userId"
            component={MainPage}
            params={{ page: "profile" }}
        />
        <Route
            path="/main/explore"
            component={MainPage}
            params={{ page: "explore" }}
        />
        <Route
            path="/main/explore/hashtag/:hashtag"
            component={MainPage}
            params={{ page: "explore" }}
        />
        <Route
            path="/main/settings"
            component={MainPage}
            params={{ page: "settings" }}
        />
        <Route
            path="/main/notifications"
            component={MainPage}
            params={{ page: "notifications" }}
        />
        <Route
            path="/main/messages"
            component={MainPage}
            params={{ page: "messages" }}
        />
        <Route
            path="/main/bookmarks"
            component={MainPage}
            params={{ page: "bookmarks" }}
        />
        <Route
            path="/main/premium"
            component={MainPage}
            params={{ page: "premium" }}
        />
        <Route
            path="/main/notifications"
            component={NotificationsPage}
            params={{ page: "notifications" }}
        />
        <Route
            path="/main/settings"
            component={MainPage}
            params={{ page: "settings" }}
        />
        <Route
            path="/main/admin"
            component={MainPage}
            params={{ page: "admin" }}
        />
        <Route path="/" redirect="/landing" />
    </Router>
</main>

<style lang="scss">
    main {
        width: 100vw;
        height: 100vh;
    }
</style>
