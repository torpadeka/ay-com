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
    import {
        getTopUsersByFollowers,
        getUserByToken,
        logout,
    } from "../lib/users";
    import HomePage from "./HomePage.svelte";
    import ThreadDetailPage from "./ThreadDetailPage.svelte";
    import AdminPage from "./AdminPage.svelte";
    import CommunityPage from "./CommunityPage.svelte";
    import CommunityDetailPage from "./CommunityDetailPage.svelte";
    import CreateNewCommunityPage from "./CreateNewCommunityPage.svelte";
    import ProfilePage from "./ProfilePage.svelte";
    import BookmarksPage from "./BookmarksPage.svelte";
    import MessagesPage from "./MessagesPage.svelte";
    import {
        CalendarCheck,
        Image,
        LayoutList,
        List,
        MapPin,
        X,
    } from "lucide-svelte";
    import { getFollowing, type UserInfo } from "../lib/users";
    import {
        createRepost,
        createThread,
        getCategories,
        getTrendingHashtags,
        unrepostThread,
        type Category,
        type GetTrendingHashtagsResponse,
        type Thread,
    } from "../lib/threads";
    import {
        listUserCommunities,
        type Community,
        type ListCommunitiesResponse,
    } from "../lib/communities";
    import ExplorePage from "./ExplorePage.svelte";
    import PremiumPage from "./PremiumPage.svelte";
    import SettingsPage from "./SettingsPage.svelte";
    import NotificationsPage from "./NotificationsPage.svelte";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let displayName = $state<string>("");
    let username = $state<string>("");
    let userIsAdmin = $state<boolean>(false);
    let currentPage = writable("home");
    let isPopupOpen = $state(false);
    let showPostModal = $state(false);

    let threadId = writable<string | undefined>(undefined);
    let communityId = writable<string | undefined>(undefined);
    let selectedHashtag = writable<string | undefined>(undefined);
    let profileUserId = writable<string | undefined>(undefined);
    let topUsersByFollowers = $state<UserInfo[] | null>(null);

    const { params } = $props<{
        page?: string;
        threadId?: string;
        communityId?: string;
        userId?: string;
    }>();

    let communities = $state<Community[]>([]);
    let showCommunityModal = $state(false);
    let selectedCommunityId = $state<string | null>(null);
    let categories = $state<Category[]>([]);
    let showCategoryModal = $state(false);
    let selectedCategories = $state<Category[]>([]);

    let followingUsers = $state<UserInfo[]>([]);

    interface PollDraft {
        question: string;
        options: string[];
    }

    let postInputValue = $state("");
    let textareaElement = $state<HTMLTextAreaElement | null>(null);
    let fileInput = $state<HTMLInputElement | null>(null);
    let selectedFiles = $state<File[]>([]);
    let postPoll = $state<PollDraft | null>(null);

    let repostTextareaElement = $state<HTMLTextAreaElement | null>(null);
    let repostInputValue = $state("");

    let showReplySetting = $state(false);
    let replySetting = $state("Everyone");

    let trendingHashtags: GetTrendingHashtagsResponse | null = $state(null);

    onMount(async () => {
        try {
            const response = await getTrendingHashtags({ limit: 5 });
            trendingHashtags = response;
        } catch (error) {
            console.error("Failed to fetch trending hashtags:", error);
        }
    });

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
        syncPageWithUrl();

        await fetchUserCommunities();
        await fetchFollowingUsers();
        await fetchThreadCategories();
        topUsersByFollowers = await getTopUsersByFollowers(3);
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
        );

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
                    communityId.set(undefined);
                    threadId.set(undefined);
                    if (pathParts[2] === "hashtag" && pathParts[3]) {
                        selectedHashtag.set(params.hashtag || pathParts[3]);
                    } else {
                        selectedHashtag.set("");
                    }
                    console.log(
                        "Rendering Explore Page, hashtag:",
                        $selectedHashtag
                    );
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
            $communityId,
            "selectedHashtag:",
            $selectedHashtag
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

    function openHashtagExplore(hashtagParam: string) {
        selectedHashtag.set(hashtagParam);
        currentPage.set("explore");
        navigateToSection("explore", `/main/explore/hashtag/${hashtagParam}`);
    }

    function openCreateCommunityPage() {
        currentPage.set("create-community");
        navigateToSection("create-community", `/main/communities/create`);
    }

    function togglePopup() {
        showPostModal = !showPostModal;
    }

    function toggleProfilePopup() {
        isPopupOpen = !isPopupOpen;
    }

    async function handleLogout() {
        try {
            await logout();
        } catch (error) {
            console.error("Error Logging Out:", error);
        }
    }

    function adjustTextareaHeight() {
        if (textareaElement) {
            textareaElement.style.height = "1rem";
            const maxHeight = 800;
            const newHeight = Math.min(textareaElement.scrollHeight, maxHeight);
            textareaElement.style.height = `${newHeight}px`;
        }
    }

    $effect(() => {
        if (textareaElement) {
            adjustTextareaHeight();
            const handleInput = () => adjustTextareaHeight();
            textareaElement.addEventListener("input", handleInput);

            return () =>
                textareaElement!.removeEventListener("input", handleInput);
        }
    });

    function toggleReplySetting() {
        showReplySetting = !showReplySetting;
    }

    function setReplySetting(value: string) {
        replySetting = value;
    }

    function mapReplySettingToPolicy(setting: string): string {
        switch (setting) {
            case "People you follow":
                return "ACCOUNTS_YOU_FOLLOW";
            case "Verified accounts":
                return "VERIFIED_ACCOUNTS";
            case "Only mentioned":
                return "ONLY_MENTIONED";
            case "Everyone":
            default:
                return "EVERYONE";
        }
    }

    function togglePollForm() {
        if (postPoll) {
            postPoll = null;
        } else {
            postPoll = {
                question: "",
                options: ["", ""],
            };
            selectedFiles = [];
        }
    }

    function updatePollQuestion(event: Event) {
        const input = event.target as HTMLInputElement;
        if (postPoll) {
            postPoll.question = input.value;
        }
    }

    function updatePollOption(index: number, value: string) {
        if (postPoll) {
            postPoll.options[index] = value;
        }
    }

    function addPollOption() {
        if (postPoll && postPoll.options.length < 4) {
            postPoll.options = [...postPoll.options, ""];
        }
    }

    function removePollOption(index: number) {
        if (postPoll && postPoll.options.length > 2) {
            postPoll.options = postPoll.options.filter((_, i) => i !== index);
        }
    }

    function handleFileSelect(event: Event) {
        const input = event.target as HTMLInputElement;
        if (input.files) {
            const files = Array.from(input.files);
            const validFiles = files.filter((file) => {
                const isValidType = [
                    "image/jpeg",
                    "image/png",
                    "image/gif",
                    "video/mp4",
                    "video/webm",
                ].includes(file.type);
                const isValidSize = file.size <= 50 * 1024 * 1024;
                return isValidType && isValidSize;
            });
            selectedFiles = validFiles.slice(0, 4);
            input.value = "";
        }
    }

    function openFilePicker() {
        if (fileInput) {
            fileInput.click();
        }
    }

    function removeFile(index: number) {
        selectedFiles = selectedFiles.filter((_, i) => i !== index);
    }

    async function fetchFollowingUsers() {
        if (!userData?.userId) return;
        try {
            const following = await getFollowing(userData.userId.toString());
            followingUsers = following || [];
            console.log("User is following these users:", followingUsers);
        } catch (error) {
            console.error("Failed to fetch following users:", error);
        }
    }

    async function fetchUserCommunities() {
        if (!userData?.userId) return;
        try {
            const response: ListCommunitiesResponse = await listUserCommunities(
                userData.userId.toString(),
                1,
                25
            );
            communities = response.communities;
        } catch (error) {
            console.error("Failed to fetch communities:", error);
        }
    }

    async function handleCreateThread() {
        if (!userData?.userId) return;

        try {
            let categoryIds = "";
            selectedCategories.forEach((cat) => {
                if (categoryIds.length === 0) {
                    categoryIds = cat.id;
                } else {
                    categoryIds = categoryIds + ", " + cat.id;
                }
            });

            await createThread({
                userId: userData.userId.toString(),
                content: postInputValue,
                replyPolicy: mapReplySettingToPolicy(replySetting),
                media: selectedFiles,
                pollQuestion: postPoll?.question,
                pollOptions: postPoll?.options.join(","),
                communityId: selectedCommunityId || "",
                categoryIds: categoryIds,
            });
            postInputValue = "";
            selectedFiles = [];
            selectedCommunityId = null;
            adjustTextareaHeight();
            showPostModal = false;
        } catch (error) {
            console.error("Failed to create thread:", error);
        }
    }

    async function fetchThreadCategories() {
        try {
            const threadCategories = await getCategories();
            categories = threadCategories;
        } catch (error) {
            console.log(error);
        }
    }

    function toggleCategory(category: Category) {
        if (selectedCategories.some((c) => c.id === category.id)) {
            selectedCategories = selectedCategories.filter(
                (c) => c.id !== category.id
            );
        } else {
            selectedCategories = [...selectedCategories, category];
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
                <button class="button post-button" onclick={togglePopup}>
                    <span class="post-icon"><PencilLine size={20} /></span>
                    <span class="post-text">Post</span>
                </button>
                <div class="profile-bar">
                    <button
                        class="profile-bar-button themed-hover themed-text"
                        onclick={toggleProfilePopup}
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
                    {#if isPopupOpen && !showPostModal}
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
                <HomePage
                    {openThreadReply}
                    {openUserProfile}
                    {openHashtagExplore}
                />
            {/if}
            {#if $currentPage === "explore"}
                <ExplorePage
                    hashtag={$selectedHashtag || ""}
                    {openThreadReply}
                    {openUserProfile}
                    {openHashtagExplore}
                />
            {/if}
            {#if $currentPage === "notifications"}
                <NotificationsPage {openThreadReply} {openUserProfile} />
            {/if}
            {#if $currentPage === "thread-detail" && $threadId !== undefined && $threadId !== ""}
                <ThreadDetailPage
                    threadId={$threadId}
                    {openThreadReply}
                    {openUserProfile}
                    {openHashtagExplore}
                />
            {/if}
            {#if $currentPage === "communities"}
                <CommunityPage
                    {openCommunityDetail}
                    {openCreateCommunityPage}
                />
            {/if}
            {#if $currentPage === "premium"}
                <PremiumPage />
            {/if}
            {#if $currentPage === "community-detail" && $communityId !== undefined && $communityId !== ""}
                <CommunityDetailPage
                    communityId={$communityId}
                    {openThreadReply}
                    {openUserProfile}
                    {openHashtagExplore}
                />
            {/if}
            {#if $currentPage === "create-community"}
                <CreateNewCommunityPage />
            {/if}
            {#if $currentPage === "profile" && $profileUserId !== undefined && $profileUserId !== ""}
                <ProfilePage
                    userId={$profileUserId}
                    {openThreadReply}
                    {openUserProfile}
                    key={$profileUserId}
                    {openHashtagExplore}
                />
            {/if}
            {#if $currentPage === "settings"}
                <SettingsPage />
            {/if}
            {#if $currentPage === "messages"}
                <MessagesPage />
            {/if}
            {#if $currentPage === "bookmarks"}
                <BookmarksPage
                    {openThreadReply}
                    {openUserProfile}
                    {openHashtagExplore}
                />
            {/if}
        </div>

        {#if $currentPage !== "messages" && $currentPage !== "settings"}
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
                <div class="trending-box pale-border">
                    <div class="ad-title">What's happening</div>
                    {#if trendingHashtags}
                        {#each trendingHashtags.hashtags as hashtag}
                            <div class="trending-hashtag">
                                #{hashtag.hashtag} ({hashtag.thread_count})
                            </div>
                        {/each}
                    {:else}
                        <div class="trending-loading">Loading trends...</div>
                    {/if}
                </div>
                {#if topUsersByFollowers}
                    <div class="top-users-box pale-border">
                        <div class="ad-title">Who to follow</div>
                        {#each topUsersByFollowers as user}
                            <div
                                class="top-user-item"
                                onclick={() => openUserProfile(user.user_id)}
                                role="button"
                                tabindex="0"
                                onkeypress={(e) =>
                                    e.key === "Enter" &&
                                    openUserProfile(user.user_id)}
                            >
                                <img
                                    src={user.profile_picture_url}
                                    alt={user.username}
                                    class="top-user-avatar"
                                />
                                <div class="top-user-info">
                                    <div class="top-user-name">{user.name}</div>
                                    <div class="top-user-username">
                                        @{user.username}
                                    </div>
                                </div>
                            </div>
                        {/each}
                    </div>
                {:else}
                    <div class="top-users-loading">Loading top users...</div>
                {/if}
            </div>
        {/if}
    </div>

    {#if showPostModal}
        <div
            class="modal-overlay"
            onclick={() => (showPostModal = false)}
            role="button"
            tabindex="0"
            onkeypress={(e) => e.key === "Enter" && (showPostModal = false)}
        ></div>
        <div class="modal themed-text themed-background">
            <div class="modal-content">
                <div class="post-thread-menu">
                    <img
                        src={userData && userData.profilePictureUrl}
                        alt="#"
                        class="profile-picture"
                    />
                    <div class="post-thread-input-menu">
                        <textarea
                            class="post-thread-input themed-background themed-text-invert"
                            bind:this={textareaElement}
                            bind:value={postInputValue}
                            placeholder="What's happening?"
                        >
                        </textarea>
                        {#if postPoll}
                            <div
                                class="poll-form themed-background themed-text-invert"
                            >
                                <div class="poll-question">
                                    <input
                                        type="text"
                                        placeholder="Ask a question"
                                        value={postPoll.question}
                                        oninput={updatePollQuestion}
                                        class="poll-input themed-background themed-text-invert"
                                    />
                                </div>
                                <div class="poll-options">
                                    {#each postPoll.options as option, index}
                                        <div class="poll-option">
                                            <input
                                                type="text"
                                                placeholder={`Option ${index + 1}`}
                                                value={option}
                                                oninput={(e) =>
                                                    updatePollOption(
                                                        index,
                                                        (
                                                            e.target as HTMLInputElement
                                                        ).value
                                                    )}
                                                class="poll-input themed-background themed-text-invert"
                                            />
                                            {#if postPoll.options.length > 2}
                                                <button
                                                    class="remove-option-button"
                                                    onclick={() =>
                                                        removePollOption(index)}
                                                >
                                                    <X size={15} />
                                                </button>
                                            {/if}
                                        </div>
                                    {/each}
                                    {#if postPoll.options.length < 4}
                                        <div>
                                            <button
                                                class="add-option-button button"
                                                onclick={addPollOption}
                                            >
                                                Add option
                                            </button>
                                            <button
                                                class="remove-poll-button"
                                                onclick={togglePollForm}
                                            >
                                                Remove Poll
                                            </button>
                                        </div>
                                    {/if}
                                </div>
                            </div>
                        {/if}
                        {#if selectedFiles && selectedFiles.length > 0}
                            <div class="thread-media-wrapper">
                                <div class="thread-media">
                                    {#each selectedFiles as file, index}
                                        <div
                                            class="media-item-container"
                                            class:span-full={selectedFiles.length %
                                                2 !==
                                                0 &&
                                                index ===
                                                    selectedFiles.length - 1}
                                        >
                                            <button
                                                class="remove-post-file-button"
                                                aria-label="Remove File"
                                                onclick={() =>
                                                    removeFile(index)}
                                            >
                                                <X size={15}></X>
                                            </button>
                                            {#if file.type.startsWith("image/")}
                                                <img
                                                    src={URL.createObjectURL(
                                                        file
                                                    )}
                                                    alt="Media"
                                                    class="media-item"
                                                />
                                            {:else if file.type.startsWith("video/")}
                                                <video
                                                    controls
                                                    class="media-item"
                                                >
                                                    <track kind="captions" />
                                                    <source
                                                        src={URL.createObjectURL(
                                                            file
                                                        )}
                                                        type="video/mp4"
                                                    />
                                                    Your browser does not support
                                                    the video tag.
                                                </video>
                                            {/if}
                                        </div>
                                    {/each}
                                </div>
                            </div>
                        {/if}
                        <div class="reply-setting-menu">
                            <button
                                class="reply-setting blue-text"
                                onclick={toggleReplySetting}
                            >
                                {replySetting} can reply
                            </button>
                            {#if showReplySetting}
                                <div
                                    class="reply-setting-popup themed-background themed-text"
                                >
                                    <label>
                                        <input
                                            type="radio"
                                            name="replySetting"
                                            value="Everyone"
                                            checked={replySetting ===
                                                "Everyone"}
                                            onchange={() =>
                                                setReplySetting("Everyone")}
                                        /> Everyone
                                    </label>
                                    <label>
                                        <input
                                            type="radio"
                                            name="replySetting"
                                            value="People you follow"
                                            checked={replySetting ===
                                                "People you follow"}
                                            onchange={() =>
                                                setReplySetting(
                                                    "People you follow"
                                                )}
                                        /> People you follow
                                    </label>
                                    <label>
                                        <input
                                            type="radio"
                                            name="replySetting"
                                            value="Verified accounts"
                                            checked={replySetting ===
                                                "Verified accounts"}
                                            onchange={() =>
                                                setReplySetting(
                                                    "Verified accounts"
                                                )}
                                        /> Verified accounts
                                    </label>
                                    <label>
                                        <input
                                            type="radio"
                                            name="replySetting"
                                            value="Only mentioned"
                                            checked={replySetting ===
                                                "Only mentioned"}
                                            onchange={() =>
                                                setReplySetting(
                                                    "Only mentioned"
                                                )}
                                        /> Only mentioned
                                    </label>
                                    <div class="done-button-container">
                                        <button
                                            class="done-button blue-button"
                                            onclick={toggleReplySetting}
                                            >Done</button
                                        >
                                    </div>
                                </div>
                            {/if}
                        </div>
                        <div class="post-thread-options">
                            <div class="post-thread-options-menu">
                                <button
                                    class="post-thread-options-button transparent-button"
                                    onclick={openFilePicker}
                                    disabled={postPoll !== null}
                                >
                                    <Image size={18} />
                                    <input
                                        type="file"
                                        accept="image/jpeg,image/png,image/gif,video/mp4,video/webm"
                                        multiple
                                        bind:this={fileInput}
                                        onchange={handleFileSelect}
                                        class="hidden"
                                    />
                                </button>
                                <button
                                    class="post-thread-options-button transparent-button"
                                    disabled={selectedFiles.length !== 0 ||
                                        postPoll !== null}
                                    onclick={togglePollForm}
                                >
                                    <LayoutList size={18} />
                                </button>
                                <button
                                    class="post-thread-options-button transparent-button"
                                    onclick={() => (showCommunityModal = true)}
                                    disabled={communities.length === 0}
                                >
                                    <MapPin size={18} />
                                </button>
                                <button
                                    class="post-thread-options-button transparent-button"
                                    onclick={() => {
                                        showCategoryModal = true;
                                    }}
                                    disabled={categories.length === 0}
                                >
                                    <List size={18} />
                                </button>
                                <button
                                    class="post-thread-options-button transparent-button"
                                >
                                    <CalendarCheck size={18} />
                                </button>
                            </div>
                            <button
                                onclick={handleCreateThread}
                                class="post-thread-button button"
                                disabled={postInputValue === "" &&
                                    selectedFiles.length === 0 &&
                                    (!postPoll ||
                                        postPoll.question === "" ||
                                        postPoll.options.some(
                                            (opt) => opt === ""
                                        ))}>Post</button
                            >
                        </div>
                    </div>
                </div>
                {#if showCategoryModal}
                    <div
                        class="modal-overlay"
                        onclick={() => (showCategoryModal = false)}
                        role="button"
                        tabindex="0"
                        onkeypress={(e) =>
                            e.key === "Enter" && (showCategoryModal = false)}
                    ></div>
                    <div class="modal themed-text themed-background">
                        <div class="modal-content">
                            <h3>Select Categories</h3>
                            {#each categories as category}
                                <label>
                                    <input
                                        type="checkbox"
                                        name="category"
                                        value={category.id}
                                        checked={selectedCategories.some(
                                            (c) => c.id === category.id
                                        )}
                                        onchange={() =>
                                            toggleCategory(category)}
                                    />
                                    {category.name}
                                </label>
                            {/each}
                            <div class="modal-actions">
                                <button
                                    class="button"
                                    onclick={() => (selectedCategories = [])}
                                    >Clear</button
                                >
                                <button
                                    class="button"
                                    onclick={() => (showCategoryModal = false)}
                                    >Done</button
                                >
                            </div>
                        </div>
                    </div>
                {/if}
                {#if showCommunityModal}
                    <div
                        class="modal-overlay"
                        onclick={() => (showCommunityModal = false)}
                        role="button"
                        tabindex="0"
                        onkeypress={(e) =>
                            e.key === "Enter" && (showCommunityModal = false)}
                    ></div>
                    <div class="modal themed-text themed-background">
                        <div class="modal-content">
                            <h3>Select a Community</h3>
                            {#each communities as community}
                                <label>
                                    <input
                                        type="radio"
                                        name="community"
                                        value={community.id}
                                        checked={selectedCommunityId ===
                                            community.id}
                                        onchange={() =>
                                            (selectedCommunityId =
                                                community.id)}
                                    />
                                    {community.name}
                                </label>
                            {/each}
                            <div class="modal-actions">
                                <button
                                    class="button"
                                    onclick={() => (selectedCommunityId = null)}
                                    >Remove</button
                                >
                                <button
                                    class="button"
                                    onclick={() => (showCommunityModal = false)}
                                    >Done</button
                                >
                            </div>
                        </div>
                    </div>
                {/if}
            </div>
        </div>
    {/if}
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
        width: 80%;
        font-weight: bold;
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
        margin-bottom: 1rem;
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

    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        background-color: rgba(0, 0, 0, 0.5);
        z-index: 1000;
    }

    .modal {
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        padding: 1.5rem;
        border-radius: 0.25rem;
        z-index: 1001;
        width: 36rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        min-height: 4rem;
    }

    .modal-content {
        display: flex;
        flex-direction: column;
        gap: 0.4rem;
        min-height: 7rem;
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
    }

    .post-thread-menu {
        width: 100%;
        min-height: 6rem;
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: start;
        padding: 0.5rem 0.5rem;
        gap: 1rem;
    }

    .profile-picture {
        width: 2rem;
        height: 2rem;
        border-radius: 50%;
        background-color: black;
    }

    .post-thread-input-menu {
        width: 92%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 0.3rem;
    }

    .post-thread-input {
        width: 100%;
        resize: none;
        max-height: 30rem;
        overflow-y: auto;
        box-sizing: border-box;
        border: none;
        outline: none;
        font-size: 1rem;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        padding-right: 0.5rem;
        padding-top: 0.5rem;
        margin-bottom: 0.5rem;
    }

    .reply-setting-menu {
        position: relative;
    }

    .reply-setting {
        font-size: 0.8rem;
        font-weight: bold;
        outline: none;
        background: none;
        border: none;
        cursor: pointer;
    }

    .reply-setting-popup {
        position: absolute;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        padding: 0.5rem;
        z-index: 10;
        margin-top: 0.25rem;
        width: 15rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;

        label {
            display: block;
            padding: 0.25rem 0.5rem;
            cursor: pointer;

            input {
                margin-right: 0.5rem;
            }
        }

        .done-button-container {
            width: 100%;
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            padding: 0.5rem 0;
        }

        .done-button {
            width: 7rem;
        }
    }

    .post-thread-options {
        width: 95%;
        border-top: 1px solid rgb(47, 51, 54);
        padding-top: 0.4rem;
        display: flex;
        flex-direction: row;
        justify-content: space-between;
        align-items: center;

        .post-thread-options-button {
            color: #00a6ff;
            outline: none;
            border: none;
            background: none;
            padding: 0.25rem 0.3rem;
        }

        .post-thread-options-button:disabled {
            color: #00a6ff;
            outline: none;
            border: none;
            background: none;
            padding: 0.25rem 0.3rem;
            filter: brightness(60%);
            cursor: default;
        }

        .post-thread-options-menu {
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            gap: 0.75rem;
        }
    }

    .post-thread-button {
        font-weight: bold;
    }

    .poll-form {
        width: 95%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 1rem;
        border: 1px solid rgb(47, 51, 54);
        padding: 0.75rem 0.75rem;
        border-radius: 1rem;
    }

    .poll-question {
        width: 100%;
    }

    .poll-options {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 0.5rem;
    }

    .poll-option {
        width: 100%;
        position: relative;
    }

    .remove-option-button {
        position: absolute;
        top: 0.5rem;
        right: 0.5rem;
        z-index: 10;
        display: flex;
        justify-content: center;
        align-items: center;
        width: 1rem;
        height: 1rem;
        outline: none;
        border: none;
        width: 1.25rem;
        height: 1.25rem;
        border-radius: 1rem;
        background-color: white;
        cursor: pointer;
    }

    .poll-input {
        width: 100%;
        resize: none;
        max-height: 30rem;
        box-sizing: border-box;
        border: none;
        outline: none;
        font-size: 1rem;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        padding: 0.5rem 0.5rem;
        padding-right: 2rem;
    }

    .remove-poll-button {
        background-color: red;
        color: white;
        border: none;
        padding: 0.5rem 1rem;
        border-radius: 2rem;
        cursor: pointer;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.4);
    }

    .thread-media-wrapper {
        width: 98%;
        border-radius: 1rem;
        overflow: hidden;
        background-color: #000;
        border: 1px solid rgb(47, 51, 54);
    }

    .thread-media {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        grid-auto-rows: minmax(0, 100%);
        gap: 0.1rem;
        width: 100%;
        padding: 0;

        .remove-post-file-button {
            position: absolute;
            top: 0.5rem;
            right: 0.5rem;
            z-index: 10;
            display: flex;
            justify-content: center;
            align-items: center;
            width: 1rem;
            height: 1rem;
            outline: none;
            border: none;
            width: 1.25rem;
            height: 1.25rem;
            border-radius: 1rem;
            background-color: white;
            cursor: pointer;
        }

        .media-item-container {
            width: 100%;
            height: 100%;
            overflow: hidden;
            position: relative;
        }

        .media-item-container.span-full {
            grid-column: span 2;
        }

        .media-item {
            max-width: 100%;
            width: 100%;
            max-height: 16rem;
            height: 100%;
            object-fit: cover;
            display: block;
        }

        video.media-item {
            background-color: #000;
            max-width: 100%;
            width: 100%;
            max-height: 12rem;
            height: auto;
        }
    }

    .trending-box {
        width: 100%;
        padding: 1rem 1rem;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 0.2rem;
        border-radius: 1rem;
    }

    .trending-hashtag {
        font-size: 0.9rem;
        padding: 0.5rem 0;
        cursor: pointer;
        &:hover {
            color: #00a6ff;
        }
    }

    .trending-loading {
        font-size: 0.9rem;
        padding: 0.5rem 0;
        color: #666;
    }

    .top-users-box {
        width: 100%;
        padding: 1rem;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 0.2rem;
        border-radius: 1rem;
        margin-top: 1rem;
    }

    .top-user-item {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 0;
        cursor: pointer;
    }

    .top-user-avatar {
        width: 2rem;
        height: 2rem;
        border-radius: 50%;
        background-color: #ccc;
    }

    .top-user-info {
        display: flex;
        flex-direction: column;
    }

    .top-user-name {
        font-size: 0.9rem;
        font-weight: bold;
    }

    .top-user-username {
        font-size: 0.7rem;
        color: #666;
    }

    .top-users-loading {
        font-size: 0.9rem;
        padding: 0.5rem 0;
        color: #666;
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
