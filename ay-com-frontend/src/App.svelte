<script lang="ts">
    import { onMount } from 'svelte';
    import LoginPage from './pages/LoginPage.svelte'; // Component for login
    import RegisterPage from './pages/RegisterPage.svelte'; // Component for registration
    import VerifyRegistrationPage from './pages/VerifyRegistrationPage.svelte'; // Component for verification
    import HomePage from './pages/HomePage.svelte'; // Component for authenticated users
    import ForgottenAccountPage from './pages/ForgottenAccountPage.svelte'; // Component for password reset flow

    // State to manage the current route and user data
    let currentRoute = 'login'; // Default route
    let accessToken = localStorage.getItem('accessToken') || null;
    let userData : JSON = null;
    let errorMessage = '';

    // Check user status on mount
    onMount(async () => {
        if (accessToken) {
            await fetchUserData();
        } else {
            currentRoute = 'login';
        }
    });

    // Function to fetch user data from /api/user
    async function fetchUserData() {
        try {
            const response = await fetch('http://localhost:8080/api/user', {
                method: 'GET',
                headers: {
                    'Authorization': `Bearer ${accessToken}`,
                    'Content-Type': 'application/json',
                },
            });

            if (response.ok) {
                userData = await response.json();
                // Route based on registration verification status
                if (userData.registrationVerified) {
                    currentRoute = 'dashboard';
                } else {
                    currentRoute = 'verify';
                }
            } else {
                const errorData = await response.json();
                errorMessage = errorData.error || 'Failed to fetch user data';
                // If token is invalid, clear it and redirect to login
                if (response.status === 401) {
                    localStorage.removeItem('accessToken');
                    accessToken = null;
                    currentRoute = 'login';
                }
            }
        } catch (error) {
            errorMessage = 'Network error: ' + error.message;
            localStorage.removeItem('accessToken');
            accessToken = null;
            currentRoute = 'login';
        }
    }

    // Handle successful login or registration
    function handleAuthSuccess(event) {
        accessToken = event.detail.accessToken;
        localStorage.setItem('accessToken', accessToken);
        fetchUserData();
    }

    // Handle logout
    function handleLogout() {
        localStorage.removeItem('accessToken');
        accessToken = null;
        userData = null;
        currentRoute = 'login';
    }

    // Handle route changes
    function navigate(route) {
        currentRoute = route;
        errorMessage = '';
    }
</script>

<main>
    {#if errorMessage}
        <div class="error">{errorMessage}</div>
    {/if}

    {#if currentRoute === 'login'}
        <LoginPage on:authSuccess={handleAuthSuccess} on:navigate={e => navigate(e.detail)} />
    {:else if currentRoute === 'register'}
        <RegisterPage on:authSuccess={handleAuthSuccess} on:navigate={e => navigate(e.detail)} />
    {:else if currentRoute === 'verify'}
        <VerifyRegistrationPage userId={userData?.userId} on:verifySuccess={() => fetchUserData()} on:navigate={e => navigate(e.detail)} />
    {:else if currentRoute === 'dashboard'}
        <HomePage userData={userData} on:logout={handleLogout} on:navigate={e => navigate(e.detail)} />
    {:else if currentRoute === 'forgot-password'}
        <ForgottenAccountPage on:navigate={e => navigate(e.detail)} />
    {/if}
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