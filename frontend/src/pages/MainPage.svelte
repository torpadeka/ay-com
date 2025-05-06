<script lang="ts">
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import { Ellipsis, House, SunMoon } from "lucide-svelte";
    import { theme, toggleTheme } from "../lib/stores";
    import { onMount } from "svelte";
    import type { GetUserByTokenResponse } from "../models/models";
    import { getUserByToken } from "../lib/users";

    let userData = $state<GetUserByTokenResponse | null>(null);

    onMount(async () => {
        userData = await getUserByToken();
        console.log(userData?.profilePictureUrl);
    });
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
        <div class="left-bar">
            <div class="logo-container">
                {#if $theme === "dark"}
                    <img class="logo" src={dark_logo} alt="Dark Logo" />
                {:else}
                    <img class="logo" src={light_logo} alt="Light Logo" />
                {/if}
            </div>
            <div class="menu-bar">
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Home</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Explore</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Notifications</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Messages</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Bookmarks</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Communities</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Premium</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Profile</div>
                </button>
                <button class="menu-button transparent-button">
                    <House size={25} />
                    <div>Settings</div>
                </button>
            </div>
            <button class="button post-button">Post</button>
            <div class="profile-bar">
                <div class="left-profile-bar">
                    <img
                        src={(userData && userData.profilePictureUrl) || null}
                        alt="#"
                        class="profile-picture"
                    />
                    <div class="profile-names">
                        <div class="full-name">{userData && userData.name}</div>
                        <div class="username pale-text">
                            {userData && userData.username}
                        </div>
                    </div>
                </div>
                <button class="transparent-button right-profile-bar"
                    ><Ellipsis size={20} /></button
                >
            </div>
        </div>
        <div class="mid-bar"></div>
        <div class="right-bar"></div>
    </div>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    .main-container {
        width: 100%;
        height: 100vh;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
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

    .left-bar {
        width: 16rem;
        height: 100vh;
        outline: white;
        display: flex;
        flex-direction: column;
        justify-content: space-between;
        align-items: start;
    }

    .logo {
        max-width: 3.5rem;
        height: auto;
    }

    .menu-bar {
        height: 100%;
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
        gap: 0.5rem;
    }

    .post-button {
        font-weight: bold;
        width: 80%;
        margin: 1rem 1rem;
    }

    .menu-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 1rem;
        font-weight: bold;
        font-size: 1rem;
    }

    .profile-bar {
        width: 100%;
        height: 6rem;
        display: flex;
        flex-direction: row;
        justify-content: space-between;
        align-items: center;
        padding: 1rem 1rem;
        gap: 0.5rem;
    }

    .left-profile-bar {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 0.5rem;
    }

    .username {
        font-size: 0.85rem;
    }

    .profile-picture {
        width: 3rem;
        height: 3rem;
        border-radius: 50%;
        background-color: black;
    }
</style>
