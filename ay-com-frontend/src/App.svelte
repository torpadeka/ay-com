<script lang="ts">
    import { onMount } from 'svelte';
    import { Router, Route, navigate } from 'svelte5-router';
    import { getUserByToken, setToken, clearToken } from './lib/users';
    import type { GetUserByTokenResponse } from './models/models';
    import LoginPage from './pages/LoginPage.svelte';
    import RegisterPage from './pages/RegisterPage.svelte';
    import VerifyRegistrationPage from './pages/VerifyRegistrationPage.svelte';
    import HomePage from './pages/HomePage.svelte';
    import ForgottenAccountPage from './pages/ForgottenAccountPage.svelte';

    // State variables
    let accessToken: string | null = localStorage.getItem('jwtToken') || null;
    let userData: GetUserByTokenResponse | null = null;
    let errorMessage: string = '';
    
    onMount(async () => {
        if (accessToken) {
            await fetchUserData();
        } else {
            navigate('/login', { replace: true });
        }
    });

    async function fetchUserData() {
        try {
            userData = await getUserByToken();
            if (userData?.registrationVerified) {
                navigate('/dashboard', { replace: true });
            } else {
                navigate('/verify', { replace: true });
            }
        } catch (error: unknown) {
            errorMessage = error instanceof Error ? error.message : 'An error occurred';
            clearToken();
            accessToken = null;
            navigate('/login', { replace: true });
        }
    }

    // Callback for auth success (used by LoginPage and RegisterPage)
    function handleAuthSuccess(token: string) {
        accessToken = token;
        setToken(accessToken);
        fetchUserData();
    }

    // Callback for logout (used by HomePage)
    function handleLogout() {
        clearToken();
        accessToken = null;
        userData = null;
        navigate('/login', { replace: true });
    }

    // Callback for verification success (used by VerifyRegistrationPage)
    function handleVerifySuccess() {
        fetchUserData();
    }
</script>

<main>
    {#if errorMessage}
        <div class="error">{errorMessage}</div>
    {/if}

    <Router>
        <Route path="/login" component={LoginPage} onAuthSuccess={handleAuthSuccess} onNavigate={navigate} />
        <Route path="/register" component={RegisterPage} onAuthSuccess={handleAuthSuccess} onNavigate={navigate} />
        <Route path="/verify" component={VerifyRegistrationPage} userId={userData?.userId} onVerifySuccess={handleVerifySuccess} onNavigate={navigate} />
        <Route path="/dashboard" component={HomePage} userData={userData} onLogout={handleLogout} onNavigate={navigate} />
        <Route path="/forgot-password" component={ForgottenAccountPage} onNavigate={navigate} />
        <Route path="/" redirect="/login" />
    </Router>
</main>

<style lang="scss">
    .error {
        color: red;
        margin-bottom: 1rem;
        text-align: center;
    }

    main {
        max-width: 800px;
        margin: 0 auto;
        padding: 2rem;
    }
</style>