<script lang="ts">
    import { writable } from "svelte/store";
    import light_logo from "../assets/ay-light.png";
    import dark_logo from "../assets/ay-dark.png";
    import {
        Bell,
        Bookmark,
        Crown,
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
    import { getUserByToken, logout } from "../lib/users";
    import HomePage from "./HomePage.svelte";
    import ThreadDetailPage from "./ThreadDetailPage.svelte";
    import AdminPage from "./AdminPage.svelte";
    import CommunityPage from "./CommunityPage.svelte";
    import CommunityDetailPage from "./CommunityDetailPage.svelte";
    import CreateNewCommunityPage from "./CreateNewCommunityPage.svelte";
    import ProfilePage from "./ProfilePage.svelte";
    import BookmarksPage from "./BookmarksPage.svelte";
    import MessagesPage from "./MessagesPage.svelte";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let displayName = $state<string>("");
    let username = $state<string>("");
    let userIsAdmin = $state<boolean>(false);
    let currentPage = writable("home");
    let isPopupOpen = $state(false);

    let threadId = writable<string | undefined>(undefined);
    let communityId = writable<string | undefined>(undefined);
    let profileUserId = writable<string | undefined>(undefined);

    const { params } = $props<{
        page?: string;
        threadId?: string;
        communityId?: string;
        userId?: string;
    }>();

    onMount(async () => {
        userData = await getUserByToken();
        console.log(userData?.profilePictureUrl);

        if (userData?.name.length > 13) {
            displayName = userData.name.substring(0, 13) + "...";
        } else {
            displayName = userData?.name || "";
        }

        if (userData?.username.length > 20) {
            username = userData.username.substring(0, 20) + "...";
        } else {
            username = userData?.username || "";
        }

        userIsAdmin = userData?.isAdmin || false;
        syncPageWithUrl(); // Sync page on mount
    });

    onMount(() => {
        syncPageWithUrl();

        window.addEventListener("popstate", syncPageWithUrl);

        return () => {
            window.removeEventListener("popstate", syncPageWithUrl);
        };
    });

    function syncPageWithUrl() {
        const path = window.location.pathname.replace(/\/+$/, "");
        const pathParts = path.split("/").filter((part) => part !== "");

        console.log(
            "syncPageWithUrl called with path:",
            path,
            "pathParts:",
            pathParts,
            "params:",
            params
        ); // Debug log

        if (pathParts[0] === "main" && pathParts.length > 1) {
            switch (pathParts[1]) {
                case "thread":
                    currentPage.set(params.page || "thread-detail");
                    threadId.set(params.threadId || pathParts[2]);
                    communityId.set(undefined);
                    console.log(
                        "Set threadId to:",
                        $threadId,
                        "currentPage:",
                        $currentPage
                    );
                    break;
                case "communities":
                    if (pathParts[2]) {
                        if (pathParts[2] === "create") {
                            currentPage.set(params.page || "create-community");
                            communityId.set(undefined);
                            threadId.set(undefined);
                            console.log("Rendering Create Community Page");
                        } else {
                            currentPage.set(params.page || "community-detail");
                            communityId.set(params.communityId || pathParts[2]);
                            threadId.set(undefined);
                            console.log(
                                "Set communityId to:",
                                $communityId,
                                "currentPage:",
                                $currentPage
                            );
                        }
                    } else {
                        currentPage.set(params.page || "communities");
                        communityId.set(undefined);
                        threadId.set(undefined);
                    }
                    break;
                case "profile":
                    currentPage.set(params.page || "profile");
                    profileUserId.set(params.userId || pathParts[2]);
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "explore":
                    currentPage.set(params.page || "explore");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "notifications":
                    currentPage.set(params.page || "notifications");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "messages":
                    currentPage.set(params.page || "messages");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "bookmarks":
                    currentPage.set(params.page || "bookmarks");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "premium":
                    currentPage.set(params.page || "premium");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "settings":
                    currentPage.set(params.page || "settings");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                case "admin":
                    currentPage.set(params.page || "admin");
                    threadId.set(undefined);
                    communityId.set(undefined);
                    break;
                default:
                    if (params.threadId) {
                        currentPage.set("thread-detail");
                        threadId.set(params.threadId);
                        communityId.set(undefined);
                        console.log(
                            "Set threadId to:",
                            $threadId,
                            "currentPage:",
                            $currentPage,
                            "from params"
                        );
                    } else {
                        currentPage.set("home");
                        threadId.set(undefined);
                        communityId.set(undefined);
                    }
                    break;
            }
        } else {
            currentPage.set("home");
            threadId.set(undefined);
            communityId.set(undefined);
        }
        console.log(
            "After syncPageWithUrl: currentPage:",
            $currentPage,
            "threadId:",
            $threadId,
            "communityId:",
            $communityId
        );
    }

    function navigateToSection(page: string, path: string) {
        currentPage.set(page);
        window.history.pushState({}, "", path);
        console.log("Navigated to path:", path);
    }

    function openThreadReply(threadIdParam: string) {
        threadId.set(threadIdParam);
        currentPage.set("thread-detail");
        navigateToSection("thread-detail", `/main/thread/${threadIdParam}`);
    }

    function openCommunityDetail(communityIdParam: string) {
        communityId.set(communityIdParam);
        currentPage.set("community-detail");
        navigateToSection(
            "community-detail",
            `/main/communities/${communityIdParam}`
        );
    }

    function openUserProfile(userIdParam: string) {
        profileUserId.set(userIdParam);
        currentPage.set("profile");
        navigateToSection("profile", `/main/profile/${userIdParam}`);
    }

    function openCreateCommunityPage() {
        currentPage.set("create-community");
        navigateToSection("create-community", `/main/communities/create`);
    }

    function togglePopup() {
        isPopupOpen = !isPopupOpen;
    }

    async function handleLogout() {
        try {
            await logout();
        } catch (error) {
            console.error("Error Logging Out:", error);
        }
    }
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
                        style={$currentPage === "home" ? "color: #00a6ff;" : ""}
                        onclick={() => navigateToSection("home", "/main")}
                    >
                        <House size={25} />
                        <div class="menu-text">Home</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "explore"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection("explore", "/main/explore")}
                    >
                        <Search size={25} />
                        <div class="menu-text">Explore</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "notifications"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection(
                                "notifications",
                                "/main/notifications"
                            )}
                    >
                        <Bell size={25} />
                        <div class="menu-text">Notifications</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "messages"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection("messages", "/main/messages")}
                    >
                        <Mail size={25} />
                        <div class="menu-text">Messages</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "bookmarks"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection("bookmarks", "/main/bookmarks")}
                    >
                        <Bookmark size={25} />
                        <div class="menu-text">Bookmarks</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "communities"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection(
                                "communities",
                                "/main/communities"
                            )}
                    >
                        <Users size={25} />
                        <div class="menu-text">Communities</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "premium"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection("premium", "/main/premium")}
                    >
                        <Crown size={25} />
                        <div class="menu-text">Premium</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "profile"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() => {
                            if (userData && userData.userId)
                                openUserProfile(userData?.userId.toString());
                        }}
                    >
                        <UserPen size={25} />
                        <div class="menu-text">Profile</div>
                    </button>
                    <button
                        class="menu-button transparent-button"
                        style={$currentPage === "settings"
                            ? "color: #00a6ff;"
                            : ""}
                        onclick={() =>
                            navigateToSection("settings", "/main/settings")}
                    >
                        <Settings size={25} />
                        <div class="menu-text">Settings</div>
                    </button>
                    {#if userIsAdmin}
                        <button
                            class="menu-button transparent-button"
                            style={$currentPage === "admin"
                                ? "color: #00a6ff;"
                                : ""}
                            onclick={() =>
                                navigateToSection("admin", "/main/admin")}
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
                    <button
                        class="profile-bar-button themed-hover themed-text"
                        onclick={togglePopup}
                    >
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
                    {#if isPopupOpen}
                        <div class="logout-popup themed-background">
                            <button
                                class="logout-button themed-hover themed-text"
                                onclick={async () => {
                                    isPopupOpen = false;
                                    handleLogout();
                                }}
                            >
                                Logout
                            </button>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
        <div class="mid-bar">
            {#if $currentPage === "admin"}
                <AdminPage />
            {/if}
            {#if $currentPage === "home"}
                <HomePage {openThreadReply} {openUserProfile} />
            {/if}
            {#if $currentPage === "thread-detail" && $threadId !== undefined && $threadId !== ""}
                <ThreadDetailPage
                    threadId={$threadId}
                    {openThreadReply}
                    {openUserProfile}
                />
            {/if}
            {#if $currentPage === "communities"}
                <CommunityPage
                    {openCommunityDetail}
                    {openCreateCommunityPage}
                />
            {/if}
            {#if $currentPage === "community-detail" && $communityId !== undefined && $communityId !== ""}
                <CommunityDetailPage
                    communityId={$communityId}
                    {openThreadReply}
                    {openUserProfile}
                />
            {/if}
            {#if $currentPage === "create-community"}
                <CreateNewCommunityPage />
            {/if}
            {#if $currentPage === "profile" && $profileUserId !== undefined && $profileUserId !== ""}
                <ProfilePage userId={$profileUserId} {openThreadReply} />
            {/if}
            {#if $currentPage === "messages"}
                <MessagesPage />
            {/if}
            {#if $currentPage === "bookmarks"}
                <BookmarksPage {openThreadReply} {openUserProfile} />
            {/if}
        </div>

        {#if $currentPage !== "messages"}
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
                            onclick={() =>
                                navigateToSection("premium", "/main/premium")}
                        >
                            Subscribe
                        </button>
                    </div>
                {/if}
            </div>
        {/if}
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
        position: relative; /* Needed for absolute positioning of popup */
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
        min-width: 36rem;
        height: 100%;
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

    /* New Logout Popup Styles */
    .logout-popup {
        position: absolute;
        top: -2rem; /* Position above the profile bar */
        left: 50%;
        transform: translateX(0%);
        width: 6rem;
        border: 1px solid #ccc; /* Default border, adjust via theme if needed */
        border-radius: 0.5rem;
        padding: 0.5rem;
        z-index: 1000;
        text-align: center;
    }

    .logout-button {
        width: 100%;
        padding: 0.5rem;
        border: none;
        background: none;
        cursor: pointer;
        font-size: 0.9rem;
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
            justify-content: center;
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

        .logout-popup {
            top: -2.5rem; /* Adjust for smaller profile bar */
            width: 4rem;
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

        .logout-popup {
            top: -2.5rem;
            width: 4rem;
        }
    }
</style>
