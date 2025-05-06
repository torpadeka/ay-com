<script lang="ts">
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import {
        Bell,
        Bookmark,
        Ellipsis,
        House,
        Mail,
        Search,
        Settings,
        SunMoon,
        UserPen,
        Users,
    } from "lucide-svelte";
    import { theme, toggleTheme } from "../lib/stores";
    import { onMount } from "svelte";
    import type { GetUserByTokenResponse } from "../models/models";
    import { getUserByToken } from "../lib/users";
    import HomePage from "./HomePage.svelte";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let displayName = $state<string>("");

    onMount(async () => {
        userData = await getUserByToken();
        console.log(userData?.profilePictureUrl);

        if (userData.name.length > 15) {
            displayName = userData.name.substring(0, 15) + "...";
        } else {
            displayName = userData.name;
        }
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
                    <Search size={25} />
                    <div>Explore</div>
                </button>
                <button class="menu-button transparent-button">
                    <Bell size={25} />
                    <div>Notifications</div>
                </button>
                <button class="menu-button transparent-button">
                    <Mail size={25} />
                    <div>Messages</div>
                </button>
                <button class="menu-button transparent-button">
                    <Bookmark size={25} />
                    <div>Bookmarks</div>
                </button>
                <button class="menu-button transparent-button">
                    <Users size={25} />
                    <div>Communities</div>
                </button>
                <button class="menu-button transparent-button">
                    {#if $theme === "dark"}
                        <img
                            class="menu-bar-logo"
                            src={dark_logo}
                            alt="Dark Logo"
                        />
                    {:else}
                        <img
                            class="menu-bar-logo"
                            src={light_logo}
                            alt="Light Logo"
                        />
                    {/if}
                    <div>Premium</div>
                </button>
                <button class="menu-button transparent-button">
                    <UserPen size={25} />
                    <div>Profile</div>
                </button>
                <button class="menu-button transparent-button">
                    <Settings size={25} />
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
                        <div class="full-name">{displayName}</div>
                        <div class="username pale-text">
                            {"@" + (userData && userData.username) || ""}
                        </div>
                    </div>
                </div>
                <button class="transparent-button right-profile-bar"
                    ><Ellipsis size={20} /></button
                >
            </div>
        </div>
        <div class="mid-bar">
            <HomePage />
        </div>
        <div class="right-bar">
            <div class="search">
                <input class="input-bar search-bar" type="text" />
                <div id="search-icon">
                    <Search size={20} />
                </div>
            </div>
            <div class="premium-ad pale-border">
                <div class="ad-title">Subscribe to Premium</div>
                <div class="ad-desc">
                    Subscribe to unlock exclusive AY.com features, and enhance
                    your experience further!
                </div>
                <div class="ad-button blue-button">Subscribe</div>
            </div>
        </div>
    </div>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    .main-container {
        width: 100%;
        height: 100vh;
        display: flex;
        flex-direction: row;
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
        width: 18rem;
        height: 100vh;
        display: flex;
        flex-direction: column;
        justify-content: space-between;
        align-items: start;
        padding-top: 1rem;
    }

    .logo {
        max-width: 3.5rem;
        height: auto;
    }

    .menu-bar-logo {
        width: 1.55rem;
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

    .right-bar {
        width: 20rem;
        height: 100vh;
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
        padding-top: 2rem;
        padding-left: 1rem;
    }

    .search {
        position: relative;
        width: 100%;
        height: 3rem;
    }

    .search-bar {
        width: 100%;
        padding: 0.5rem;
        padding-left: 2rem;
    }

    .search-bar:focus {
        border-color: #00a6ff;
        outline: none;
        box-shadow: 0 0 5px rgba(0, 166, 255, 0.5);
    }

    #search-icon {
        position: absolute;
        left: 0.5rem;
        top: 12%;
    }

    .premium-ad {
        width: 100%;
        padding: 1rem 1rem;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 1rem;
        border-radius: 1rem;
    }

    .ad-title {
        font-size: 1.5rem;
        font-weight: bold;
    }
</style>
