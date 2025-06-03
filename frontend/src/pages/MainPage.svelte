<script lang="ts">
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import {
        Bell,
        Bookmark,
        Ellipsis,
        House,
        Mail,
        PencilLine,
        Search,
        Settings,
        SunMoon,
        UserCog,
        UserPen,
        Users,
    } from "lucide-svelte";
    import { theme, toggleTheme } from "../lib/stores";
    import { onMount } from "svelte";
    import type { GetUserByTokenResponse } from "../lib/users";
    import { getUserByToken } from "../lib/users";
    import HomePage from "./HomePage.svelte";
    import ThreadDetailPage from "./ThreadDetailPage.svelte";
    import AdminPage from "./AdminPage.svelte";
    import CommunityPage from "./CommunityPage.svelte";

    const { threadId } = $props<{ id: string }>();

    let userData = $state<GetUserByTokenResponse | null>(null);
    let displayName = $state<string>("");
    let username = $state<string>("");
    let userIsAdmin = $state<boolean>(false);

    onMount(async () => {
        userData = await getUserByToken();
        console.log(userData?.profilePictureUrl);

        if (userData.name.length > 14) {
            displayName = userData.name.substring(0, 14) + "...";
        } else {
            displayName = userData.name;
        }

        if (userData.username.length > 20) {
            username = userData.username.substring(0, 20) + "...";
        } else {
            username = userData.username;
        }

        if (userData.isAdmin) {
        }
    });

    let currentPage = $state("home");

    onMount(() => {
        if (threadId !== undefined && threadId !== "") {
            currentPage = "thread-detail";
        }
    });
</script>

<main>
    <div class="main-container">
        <div class="left-bar hide-scrollbar">
            <div class="left-top-bar">
                <div class="logo-container">
                    {#if $theme === "dark"}
                        <img class="logo" src={dark_logo} alt="Dark Logo" />
                    {:else}
                        <img class="logo" src={light_logo} alt="Light Logo" />
                    {/if}
                    <button
                        class="button theme-button"
                        aria-label="Theme"
                        onclick={toggleTheme}
                    >
                        <span class="regular-sunmoon"
                            ><SunMoon size={25} stroke-width={1} /></span
                        >
                        <span class="small-sunmoon"
                            ><SunMoon size={18} stroke-width={1} /></span
                        >
                    </button>
                </div>
                <div class="menu-bar">
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "home" ? "color: #00a6ff;" : ""}
                        onclick={() => {
                            if (currentPage !== "home") currentPage = "home";
                        }}
                    >
                        <House size={25} />
                        <div class="menu-text">Home</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "explore"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "explore")
                                currentPage = "explore";
                        }}
                    >
                        <Search size={25} />
                        <div class="menu-text">Explore</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "notifications"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "notifications")
                                currentPage = "notifications";
                        }}
                    >
                        <Bell size={25} />
                        <div class="menu-text">Notifications</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "messages"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "messages")
                                currentPage = "messages";
                        }}
                    >
                        <Mail size={25} />
                        <div class="menu-text">Messages</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "bookmarks"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "bookmarks")
                                currentPage = "bookmarks";
                        }}
                    >
                        <Bookmark size={25} />
                        <div class="menu-text">Bookmarks</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "communities"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "communities")
                                currentPage = "communities";
                        }}
                    >
                        <Users size={25} />
                        <div class="menu-text">Communities</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "premium"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "premium")
                                currentPage = "premium";
                        }}
                    >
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
                        <div class="menu-text">Premium</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "profile"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "profile")
                                currentPage = "profile";
                        }}
                    >
                        <UserPen size={25} />
                        <div class="menu-text">Profile</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={currentPage === "settings"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (currentPage !== "settings")
                                currentPage = "settings";
                        }}
                    >
                        <Settings size={25} />
                        <div class="menu-text">Settings</div>
                    </button>
                    {#if userIsAdmin}
                        <button
                            class="menu-button transparent-button"
                            style={currentPage === "admin"
                                ? "color: #00a6ff;"
                                : ""}
                            onclick={() => {
                                if (currentPage !== "admin")
                                    currentPage = "admin";
                            }}
                        >
                            <UserCog size={25} />
                            <div class="menu-text">Admin</div>
                        </button>
                    {/if}
                </div>
            </div>
            <div class="left-bottom-bar">
                <button class="button post-button">
                    <span class="post-icon"><PencilLine size={20} /></span>
                    <span class="post-text">Post</span>
                </button>
                <div class="profile-bar">
                    <button class="profile-bar-button themed-hover themed-text">
                        <div class="left-profile-bar">
                            <img
                                src={userData && userData.profilePictureUrl}
                                alt="#"
                                class="profile-picture"
                            />
                            <div class="profile-names">
                                <div class="full-name">{displayName}</div>
                                <div class="username pale-text">
                                    {"@" + username}
                                </div>
                            </div>
                        </div>
                        <div class="right-profile-bar">
                            <Ellipsis size={20} />
                        </div>
                    </button>
                </div>
            </div>
        </div>
        <div class="mid-bar">
            {#if currentPage === "admin"}
                <AdminPage />
            {/if}
            {#if currentPage === "home"}
                <HomePage />
            {/if}
            {#if currentPage === "thread-detail" && threadId !== undefined && threadId !== ""}
                <ThreadDetailPage />
            {/if}
            {#if currentPage === "communities"}
                <CommunityPage />
            {/if}
        </div>
        <div class="right-bar hide-scrollbar">
            <div class="search">
                <input class="input-bar search-bar" type="text" />
                <div id="search-icon">
                    <Search size={20} />
                </div>
            </div>
            {#if userData && !userData.isPremium}
                <div class="premium-ad pale-border">
                    <div class="ad-title">Subscribe to Premium</div>
                    <div class="ad-desc">
                        Subscribe to unlock exclusive AY.com features, and
                        enhance your experience further!
                    </div>
                    <button
                        class="ad-button blue-button"
                        onclick={() => {
                            currentPage = "premium";
                        }}
                    >
                        Subscribe
                    </button>
                </div>
            {/if}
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
        margin-bottom: 0.5rem;
    }

    .left-bar {
        width: 14rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        display: flex;
        flex-direction: column;
        justify-content: space-between;
        align-items: start;
        padding-top: 1rem;
    }

    .left-top-bar {
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
    }

    .left-bottom-bar {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
    }

    .logo {
        max-width: 3.5rem;
        height: auto;
    }

    .logo-container {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: space-between;
        padding-right: 1rem;
        align-items: center;
    }

    .small-sunmoon {
        display: none;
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
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .post-icon {
        display: none;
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
        gap: 0.5rem;
    }

    .profile-bar-button {
        background: none;
        outline: none;
        border: none;
        width: 95%;
        display: flex;
        flex-direction: row;
        justify-content: space-between;
        align-items: center;
        border-radius: 1rem;
        padding-left: 0.7rem;
        padding-right: 1rem;
        gap: 0.3rem;
        cursor: pointer;
    }

    .left-profile-bar {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 0.5rem;
    }

    .profile-names {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
    }

    .username {
        font-size: 0.7rem;
    }

    .full-name {
        font-size: 0.9rem;
        font-weight: bold;
    }

    .profile-picture {
        width: 2rem;
        height: 2rem;
        border-radius: 50%;
        background-color: black;
    }

    .mid-bar {
        width: 36rem;
        border-left: 1px solid rgb(47, 51, 54);
        border-right: 1px solid rgb(47, 51, 54);
    }

    .right-bar {
        width: 16rem;
        min-height: 100vh;
        max-height: 100vh;
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
        padding-top: 2rem;
        padding-left: 1rem;
        padding-right: 0.5rem;
        overflow: scroll;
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
        gap: 0.2rem;
        border-radius: 1rem;
    }

    .ad-title {
        font-size: 1rem;
        font-weight: bold;
    }

    .ad-desc {
        font-size: 0.8rem;
    }

    .ad-button {
        font-size: 0.8rem;
        margin-top: 0.2rem;
    }

    @media (min-width: v.$breakpoint-tablet) and (max-width: v.$breakpoint-desktop) {
        .logo-container {
            display: flex;
            flex-direction: column;
            justify-content: center;
            padding-right: 0;
            margin-bottom: 1rem;
            align-items: center;
        }

        .regular-sunmoon {
            display: none;
        }

        .small-sunmoon {
            display: block;
        }

        .theme-button {
            width: 2rem;
            height: 2rem;
            margin-bottom: 0;
        }

        .left-bar {
            min-width: 2rem;
            width: 4rem;
            align-items: center;
        }

        .menu-text {
            display: none;
        }

        .post-icon {
            display: block;
        }

        .post-text {
            display: none;
        }

        .post-button {
            font-weight: bold;
            width: 2.25rem;
            margin-top: 1rem;
            margin-bottom: 1rem;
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

        .profile-bar-button {
            padding-left: 0;
            padding-right: 0;
            width: 2.5rem;
        }

        .right-profile-bar {
            display: none;
        }

        .profile-names {
            display: none;
        }

        .profile-bar {
            gap: 0;
            padding-left: 0rem;
            padding-right: 0rem;
            display: flex;
            flex-direction: row;
            align-items: center;
            justify-content: center;
            padding-bottom: 0.5rem;
        }
    }

    @media (max-width: v.$breakpoint-mobile) {
        .logo-container {
            display: flex;
            flex-direction: column;
            justify-content: center;
            padding-right: 0;
            margin-bottom: 1rem;
            align-items: center;
        }

        .regular-sunmoon {
            display: none;
        }

        .small-sunmoon {
            display: block;
        }

        .theme-button {
            width: 2rem;
            height: 2rem;
            margin-bottom: 0;
        }

        .left-bar {
            min-width: 2rem;
            width: 4rem;
            align-items: center;
        }

        .menu-text {
            display: none;
        }

        .post-icon {
            display: block;
        }

        .post-text {
            display: none;
        }

        .post-button {
            font-weight: bold;
            width: 2.25rem;
            margin-top: 1rem;
            margin-bottom: 1rem;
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

        .right-profile-bar {
            display: none;
        }

        .profile-names {
            display: none;
        }

        .profile-bar {
            gap: 0;
            padding-left: 0rem;
            padding-right: 0rem;
            display: flex;
            flex-direction: row;
            align-items: center;
            justify-content: center;
            padding-bottom: 0.5rem;
        }

        .right-bar {
            display: none;
        }
    }
</style>
