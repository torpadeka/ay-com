<script lang="ts">
    import {
        Bookmark,
        CalendarCheck,
        Heart,
        Image,
        LayoutList,
        List,
        MapPin,
        MessageCircle,
        MoreVertical, // Added for three-dot icon
        Repeat2,
        X,
    } from "lucide-svelte";
    import {
        getUserByToken,
        getUserById,
        type GetUserByTokenResponse,
        getFollowing,
        type UserInfo,
    } from "../lib/users";
    import {
        bookmarkThread,
        castPollVote,
        createRepost,
        createThread,
        deleteThread,
        getCategories,
        getThread,
        getThreads,
        likeThread,
        unbookmarkThread,
        unlikeThread,
        unrepostThread,
        type Category,
        type GetThreadsResponse,
        type Thread,
    } from "../lib/threads";
    import { onMount } from "svelte";
    import {
        listUserCommunities,
        type Community,
        type ListCommunitiesResponse,
    } from "../lib/communities";

    const { openThreadReply, openUserProfile, openHashtagExplore } = $props<{
        openThreadReply: (threadId: string) => void;
        openUserProfile: (userId: string) => void;
        openHashtagExplore: (hashtag: string) => void;
    }>();

    let communities = $state<Community[]>([]);
    let showCommunityModal = $state(false);
    let selectedCommunityId = $state<string | null>(null);
    let categories = $state<Category[]>([]);
    let showCategoryModal = $state(false);
    let selectedCategories = $state<Category[]>([]);

    let loading = $state(true);
    let loadingMore = $state(false);
    let isFetching = $state(false); // Prevent duplicate fetches
    let scrollMessage = $state("");

    let sentinel = $state<HTMLElement | null>(null);
    let observer = $state<IntersectionObserver | null>(null);

    let userData = $state<GetUserByTokenResponse | null>(null);
    let selectedHeaderTab = $state(1);
    let threads = $state<Thread[]>([]);
    let nextPageToken = $state("");
    let userMap = $state<Map<string, GetUserByTokenResponse>>(new Map());
    let showMoreMenu = $state<Map<string, boolean>>(new Map()); // Track which thread's more menu is open
    let showRepostModal = $state(false);
    let selectedRepostThread = $state("");
    let originalThreadsMap = $state<Map<string, Thread>>(new Map());

    let followingUsers = $state<UserInfo[]>([]); // Store followed users

    onMount(() => {
        // Define async initialization logic
        async function initialize() {
            userData = await getUserByToken();
            if (userData?.userId) {
                await fetchUserCommunities();
                await fetchFollowingUsers();
                await fetchThreads(); // Initial fetch
                await fetchUserDataForThreads();
                await fetchThreadCategories();
                loading = false;

                // Set up Intersection Observer
                observer = new IntersectionObserver(
                    (entries) => {
                        if (
                            entries[0].isIntersecting &&
                            nextPageToken &&
                            !isFetching
                        ) {
                            loadMoreThreads();
                        }
                    },
                    { rootMargin: "100px" } // Trigger when sentinel is 100px from viewport
                );
                if (sentinel) {
                    observer.observe(sentinel);
                }
            }
        }

        // Call async function
        initialize().catch((error) => {
            console.error("Failed to initialize:", error);
        });

        // Return cleanup function synchronously
        return () => {
            // Cleanup observer on component unmount
            if (observer && sentinel) {
                observer.unobserve(sentinel);
            }
        };
    });

    interface PollDraft {
        question: string;
        options: string[];
    }

    let postInputValue = $state("");
    let textareaElement = $state<HTMLTextAreaElement | null>(null);
    let fileInput = $state<HTMLInputElement | null>(null);
    let selectedFiles = $state<File[]>([]);
    let postPoll = $state<PollDraft | null>(null);

    function adjustTextareaHeight() {
        if (textareaElement) {
            textareaElement.style.height = "1rem";
            const maxHeight = 800;
            const newHeight = Math.min(textareaElement.scrollHeight, maxHeight);
            textareaElement.style.height = `${newHeight}px`;
        }
    }

    let repostTextareaElement = $state<HTMLTextAreaElement | null>(null);
    let repostInputValue = $state("");

    function adjustRepostTextareaHeight() {
        if (repostTextareaElement) {
            repostTextareaElement.style.height = "1rem";
            const maxHeight = 800;
            const newHeight = Math.min(
                repostTextareaElement.scrollHeight,
                maxHeight
            );
            repostTextareaElement.style.height = `${newHeight}px`;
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

    $effect(() => {
        if (repostTextareaElement) {
            adjustRepostTextareaHeight();
            const handleInput = () => adjustRepostTextareaHeight();
            repostTextareaElement.addEventListener("input", handleInput);

            return () =>
                repostTextareaElement!.removeEventListener(
                    "input",
                    handleInput
                );
        }
    });

    $effect(() => {
        // Explicitly depend on selectedHeaderTab to ensure refetch
        selectedHeaderTab; // Reference to trigger effect
        threads = []; // Clear existing threads
        nextPageToken = ""; // Ensure fresh fetch
        loading = true; // Show loading state
        scrollMessage = ""; // Clear scroll message
        fetchThreads().then(() => {
            fetchUserDataForThreads(); // Ensure user data is fetched after threads
        });
    });
    let showReplySetting = $state(false);
    let replySetting = $state("Everyone");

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
            await fetchThreads();
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to create thread:", error);
        }
    }

    async function repostThread(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            let categoryIds = "";
            selectedCategories.forEach((cat) => {
                if (categoryIds.length === 0) {
                    categoryIds = cat.id;
                } else {
                    categoryIds = categoryIds + ", " + cat.id;
                }
            });

            await createRepost({
                userId: userData.userId.toString(),
                originalThreadId: threadId,
                repostText: repostInputValue || undefined,
                replyPolicy: "EVERYONE",
                communityId: undefined,
                categoryIds: undefined,
            });

            // Reset repost modal state
            repostInputValue = "";
            showRepostModal = false;
            selectedRepostThread = "";
            selectedCommunityId = null;
            selectedCategories = [];

            // Refresh threads to reflect the new repost
            await fetchThreads();
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to repost thread:", error);
            alert("Failed to repost thread. Please try again.");
        }
    }

    async function handleUnrepostThread(threadId: string) {
        if (!userData?.userId) return;

        try {
            await unrepostThread({
                threadId,
                userId: userData.userId.toString(),
            });

            // Optimistically update the thread state
            threads = threads
                .map((t, i) => {
                    if (t.id === threadId) {
                        return {
                            ...t,
                            isReposted: false,
                            repostCount: Math.max(0, t.repostCount - 1), // Ensure repostCount doesn't go negative
                        };
                    }

                    return t;
                })
                .filter(
                    (t) =>
                        !(
                            t.repostOfThreadId === threadId &&
                            t.userId === userData!.userId.toString()
                        )
                );

            // Optionally, refetch the thread to ensure consistency
            // const updatedThread = await getThread(threadId, userData.userId.toString());
            // threads = threads.map((t) => (t.id === threadId ? updatedThread : t));
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to unrepost thread:", error);
            alert("Failed to unrepost thread. Please try again.");
        }
    }

    async function fetchThreads(nextToken = "") {
        if (!userData?.userId) return;

        try {
            isFetching = true;
            if (nextToken) {
                loadingMore = true;
            }

            // For "Following" tab, pass followed user IDs or empty array if none
            const userIds =
                selectedHeaderTab === 2
                    ? followingUsers.map((user) => user.user_id) // Use user_id instead of userId
                    : undefined;

            if (selectedHeaderTab === 2 && (!userIds || userIds.length === 0)) {
                threads = []; // Ensure no threads are shown
                nextPageToken = ""; // Reset pagination
                loading = false; // Hide skeleton
                loadingMore = false; // Stop loading more
                isFetching = false; // Allow future fetches
                scrollMessage = "You haven't followed anyone!";
                return; // Exit early
            }

            console.log("FETCHING WITH userIds:", userIds);
            console.log("followingUsers:", followingUsers);

            const response: GetThreadsResponse = await getThreads({
                userId: userData.userId.toString(),
                pageSize: 10,
                nextPageToken: nextToken,
                userIds: userIds || undefined, // Pass undefined for "For You"
            });

            console.log("FETCHING THREADS RESPONSE:", response);

            const userCommunityIds = new Set(communities.map((c) => c.id));
            const newThreads = response.threads.filter(
                (thread) =>
                    !thread.communityId ||
                    userCommunityIds.has(thread.communityId)
            );

            if (nextToken) {
                threads = [...threads, ...newThreads];
            } else {
                threads = newThreads;
            }
            nextPageToken = response.nextPageToken || "";
            loading = false; // Hide skeleton after successful fetch

            const repostThreads = newThreads.filter(
                (thread) => thread.repostOfThreadId
            );
            const newOriginalThreadsMap = new Map(originalThreadsMap);
            for (const thread of repostThreads) {
                if (
                    thread.repostOfThreadId &&
                    !newOriginalThreadsMap.get(thread.repostOfThreadId)
                ) {
                    try {
                        const originalThread = await getThread(
                            thread.repostOfThreadId,
                            userData.userId.toString()
                        );
                        newOriginalThreadsMap.set(
                            thread.repostOfThreadId,
                            originalThread
                        );
                    } catch (error) {
                        console.error(
                            `Failed to fetch original thread ${thread.repostOfThreadId}:`,
                            error
                        );
                    }
                }
            }
            originalThreadsMap = newOriginalThreadsMap;
        } catch (error) {
            console.error("Failed to fetch threads:", error);
            loading = false; // Hide skeleton on error
        } finally {
            isFetching = false;
            loadingMore = false;
            scrollMessage =
                "You have somehow reached the end of the abyss in AY.com";
        }
    }
    // Function to load more threads
    async function loadMoreThreads() {
        if (nextPageToken && !isFetching) {
            await fetchThreads(nextPageToken);
            await fetchUserDataForThreads();
        }
    }

    async function fetchUserDataForThreads() {
        if (!threads.length) return;

        const userIds = new Set([
            ...threads.map((thread) => thread.userId.toString()),
            ...threads
                .filter((thread) => thread.repostOfThreadId)
                .map(
                    (thread) =>
                        originalThreadsMap
                            .get(thread.repostOfThreadId!)
                            ?.userId.toString() || ""
                )
                .filter((userId) => userId), // Remove empty strings
        ]);

        const newMap = new Map(userMap);
        for (const userId of userIds) {
            if (!newMap.get(userId)) {
                try {
                    const user = await getUserById(userId);
                    newMap.set(userId, user);
                } catch (error) {
                    console.error(`Failed to fetch user ${userId}:`, error);
                }
            }
        }
        userMap = newMap;
    }

    async function fetchThreadCategories() {
        try {
            const threadCategories = await getCategories();
            categories = threadCategories;
        } catch (error) {
            console.log(error);
        }
    }

    function formatRelativeTime(timestamp: string): string {
        const date = new Date(timestamp);
        if (isNaN(date.getTime())) {
            console.error("Invalid date for timestamp:", timestamp);
            return "Unknown time";
        }

        const now = new Date();
        const diffMs = now.getTime() - date.getTime();
        const diffSeconds = Math.floor(diffMs / 1000);
        const diffMinutes = Math.floor(diffSeconds / 60);
        const diffHours = Math.floor(diffMinutes / 60);
        const diffDays = Math.floor(diffHours / 24);

        if (diffSeconds < 60) {
            return `${diffSeconds}s ago`;
        } else if (diffMinutes < 60) {
            return `${diffMinutes}m ago`;
        } else if (diffHours < 24) {
            return `${diffHours}h ago`;
        } else if (diffDays < 7) {
            return `${diffDays}d ago`;
        } else {
            return date.toLocaleDateString("en-US", {
                month: "short",
                day: "numeric",
            });
        }
    }

    function getMediaType(url: string): "image" | "gif" | "video" | "unknown" {
        const extension = url.split(".").pop()?.toLowerCase();
        if (!extension) return "unknown";

        const imageExtensions = ["jpg", "jpeg", "png"];
        const videoExtensions = ["mp4", "webm", "ogg"];

        if (extension === "gif") return "gif";
        if (imageExtensions.includes(extension)) return "image";
        if (videoExtensions.includes(extension)) return "video";
        return "unknown";
    }

    async function handleVote(thread: Thread, optionIndex: number) {
        if (!userData?.userId || !thread?.poll) return;

        try {
            const pollId = thread.poll.id;
            const pollOptionId = thread.poll.options[optionIndex].id;
            const updatedThread = await castPollVote(
                userData.userId.toString(),
                pollId,
                pollOptionId
            );

            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to cast vote:", error);
        }
    }

    async function handleLike(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            const updatedThread = await likeThread(
                userData?.userId.toString(),
                threadId
            );

            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to like thread:", error);
        }
    }

    async function handleUnlike(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            const updatedThread = await unlikeThread(
                userData?.userId.toString(),
                threadId
            );

            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to like thread:", error);
        }
    }

    async function handleBookmark(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            const updatedThread = await bookmarkThread(
                userData?.userId.toString(),
                threadId
            );

            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to like thread:", error);
        }
    }

    async function handleUnbookmark(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            const updatedThread = await unbookmarkThread(
                userData?.userId.toString(),
                threadId
            );

            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to like thread:", error);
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

    function toggleMoreMenu(threadId: string) {
        showMoreMenu = new Map(showMoreMenu);
        showMoreMenu.set(threadId, !showMoreMenu.get(threadId));
    }

    async function handleDeleteThread(threadId: string) {
        if (!userData?.userId) return;

        try {
            await deleteThread({
                userId: userData.userId.toString(),
                threadId,
            });
            threads = threads.filter((t) => t.id !== threadId);
            showMoreMenu = new Map(showMoreMenu);
            showMoreMenu.delete(threadId);
        } catch (error) {
            console.error("Failed to delete thread:", error);
            alert("Failed to delete thread. Please try again.");
        }
    }

    function formatThreadContent(
        content: string,
        hashtags: string[],
        mentions: string[],
        userMap: Map<string, GetUserByTokenResponse>
    ): string {
        let formattedContent = content;

        // Handle hashtags
        if (hashtags && hashtags.length > 0) {
            hashtags.forEach((hashtag) => {
                const regex = new RegExp(`#${hashtag}\\b`, "gi");
                formattedContent = formattedContent.replace(
                    regex,
                    `<span style="color: #00a6ff;" class="hashtag-link" hashtag="${hashtag}">#${hashtag}</span>`
                );
            });
        }

        // Handle mentions
        if (mentions && mentions.length > 0) {
            mentions.forEach((mentionId) => {
                const user = userMap.get(mentionId);
                if (user && user.username) {
                    const regex = new RegExp(`@${mentionId}\\b`, "gi");
                    formattedContent = formattedContent.replace(
                        regex,
                        `<span style="color: #00a6ff;" class="mention-link" data-user-id="${mentionId}">@${user.username}</span>`
                    );
                }
            });
        }

        return formattedContent;
    }

    function handleMentionClick(event: MouseEvent) {
        const target = event.target as HTMLElement;
        if (target.classList.contains("mention-link")) {
            const userId = target.getAttribute("data-user-id");
            if (userId) {
                openUserProfile(userId);
                event.stopPropagation(); // Prevent the click from bubbling to the div
            }
        } else if (target.classList.contains("hashtag-link")) {
            const hashtag = target.getAttribute("hashtag");
            if (hashtag) {
                openHashtagExplore(hashtag);
                event.stopPropagation(); // Prevent the click from bubbling to the div
            }
        }
    }
</script>

<main>
    <div class="main-container hide-scrollbar">
        <!-- Header and post-thread-menu unchanged -->
        <div class="header-tab">
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedHeaderTab !== 1) selectedHeaderTab = 1;
                }}
            >
                <span>For You</span>
                {#if selectedHeaderTab === 1}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedHeaderTab !== 2) selectedHeaderTab = 2;
                }}
            >
                <span>Following</span>
                {#if selectedHeaderTab === 2}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
        </div>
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
                    <div class="poll-form themed-background themed-text-invert">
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
                                                (e.target as HTMLInputElement)
                                                    .value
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
                                        0 && index === selectedFiles.length - 1}
                                >
                                    <button
                                        class="remove-post-file-button"
                                        aria-label="Remove File"
                                        onclick={() => removeFile(index)}
                                    >
                                        <X size={15}></X>
                                    </button>
                                    {#if file.type.startsWith("image/")}
                                        <img
                                            src={URL.createObjectURL(file)}
                                            alt="Media"
                                            class="media-item"
                                        />
                                    {:else if file.type.startsWith("video/")}
                                        <video controls class="media-item">
                                            <track kind="captions" />
                                            <source
                                                src={URL.createObjectURL(file)}
                                                type="video/mp4"
                                            />
                                            Your browser does not support the video
                                            tag.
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
                                    checked={replySetting === "Everyone"}
                                    onchange={() => setReplySetting("Everyone")}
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
                                        setReplySetting("People you follow")}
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
                                        setReplySetting("Verified accounts")}
                                /> Verified accounts
                            </label>
                            <label>
                                <input
                                    type="radio"
                                    name="replySetting"
                                    value="Only mentioned"
                                    checked={replySetting === "Only mentioned"}
                                    onchange={() =>
                                        setReplySetting("Only mentioned")}
                                /> Only mentioned
                            </label>
                            <div class="done-button-container">
                                <button
                                    class="done-button blue-button"
                                    onclick={toggleReplySetting}>Done</button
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
                        class="post-button button"
                        disabled={postInputValue === "" &&
                            selectedFiles.length === 0 &&
                            (!postPoll ||
                                postPoll.question === "" ||
                                postPoll.options.some((opt) => opt === ""))}
                        >Post</button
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
                                onchange={() => toggleCategory(category)}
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
        {#if showRepostModal}
            <div
                class="modal-overlay"
                onclick={() => (showRepostModal = false)}
                role="button"
                tabindex="0"
                onkeypress={(e) =>
                    e.key === "Enter" && (showRepostModal = false)}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-content">
                    <div>Repost Thread</div>
                    <textarea
                        class="post-thread-input themed-background themed-text-invert"
                        bind:this={repostTextareaElement}
                        bind:value={repostInputValue}
                        placeholder="Add something to say?"
                    >
                    </textarea>
                    <div class="repost-button">
                        <button
                            class="blue-button"
                            onclick={() => repostThread(selectedRepostThread)}
                            >Repost</button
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
                                checked={selectedCommunityId === community.id}
                                onchange={() =>
                                    (selectedCommunityId = community.id)}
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
        <div class="threads">
            {#if loading === true}
                <div class="thread-box">
                    <div class="skeleton profile-picture"></div>
                    <div class="thread-skeleton-menu">
                        <div class="skeleton top"></div>
                        <div class="skeleton middle"></div>
                        <div class="skeleton bottom"></div>
                    </div>
                </div>
                <div class="thread-box">
                    <div class="skeleton profile-picture"></div>
                    <div class="thread-skeleton-menu">
                        <div class="skeleton top"></div>
                        <div class="skeleton middle"></div>
                        <div class="skeleton bottom"></div>
                    </div>
                </div>
                <div class="thread-box">
                    <div class="skeleton profile-picture"></div>
                    <div class="thread-skeleton-menu">
                        <div class="skeleton top"></div>
                        <div class="skeleton middle"></div>
                        <div class="skeleton bottom"></div>
                    </div>
                </div>
            {/if}
            {#each threads as thread}
                <div
                    class="thread-box"
                    role="button"
                    tabindex="0"
                    onkeydown={(event) => {
                        if (event.key === "Enter" || event.key === " ") {
                            event.preventDefault();
                            openThreadReply(thread.id);
                        }
                    }}
                    onclick={(event) => {
                        event.preventDefault();
                        openThreadReply(thread.id);
                    }}
                >
                    {#if userMap.get(thread.userId.toString())}
                        <button
                            style="all: unset;"
                            onclick={(event) => {
                                event.stopPropagation();
                                openUserProfile(thread.userId);
                            }}
                        >
                            <img
                                src={userMap.get(thread.userId.toString())
                                    ?.profilePictureUrl || "#"}
                                alt=""
                                class="profile-picture"
                            />
                        </button>
                        <div class="thread-box-menu">
                            <div class="thread-header">
                                <div
                                    class="thread-owner-info themed-text-invert"
                                >
                                    <button
                                        style="all: unset;"
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            openUserProfile(thread.userId);
                                        }}
                                    >
                                        <span class="name"
                                            >{userMap.get(
                                                thread.userId.toString()
                                            )?.name || "Unknown"}</span
                                        >
                                    </button>
                                    <button
                                        style="all: unset;"
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            openUserProfile(thread.userId);
                                        }}
                                    >
                                        <span class="username pale-text"
                                            >@{userMap.get(
                                                thread.userId.toString()
                                            )?.username || "unknown"}</span
                                        >
                                    </button>
                                    <span class="pale-text">•</span>
                                    <span class="time pale-text"
                                        >{formatRelativeTime(
                                            thread.createdAt
                                        )}</span
                                    >
                                </div>
                                {#if userData?.userId.toString() === thread.userId}
                                    <div class="more-menu">
                                        <button
                                            class="more-button pale-text"
                                            onclick={(event) => {
                                                event.stopPropagation();
                                                toggleMoreMenu(thread.id);
                                            }}
                                        >
                                            <MoreVertical size={18} />
                                        </button>
                                        {#if showMoreMenu.get(thread.id)}
                                            <div
                                                class="more-popup themed-background themed-text"
                                            >
                                                <button
                                                    class="delete-button"
                                                    onclick={(event) => {
                                                        event.stopPropagation();
                                                        handleDeleteThread(
                                                            thread.id
                                                        );
                                                    }}
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        {/if}
                                    </div>
                                {/if}
                            </div>
                            {#if thread.repostText}
                                <div
                                    class="thread-content themed-text-invert"
                                    onclick={handleMentionClick}
                                    role="button"
                                    tabindex="0"
                                    onkeydown={(event) => {
                                        if (
                                            event.key === "Enter" ||
                                            event.key === " "
                                        ) {
                                            event.preventDefault();
                                            event.stopPropagation();
                                        }
                                    }}
                                >
                                    {@html formatThreadContent(
                                        thread.repostText,
                                        thread.hashtags,
                                        thread.mentions,
                                        userMap
                                    )}
                                </div>
                            {/if}
                            {#if thread.repostOfThreadId && originalThreadsMap.get(thread.repostOfThreadId)}
                                {@const originalThread = originalThreadsMap.get(
                                    thread.repostOfThreadId
                                )!}
                                {#if userMap.get(originalThread.userId.toString())}
                                    <div
                                        class="original-thread-box"
                                        role="button"
                                        tabindex="0"
                                        onkeydown={(event) => {
                                            if (
                                                event.key === "Enter" ||
                                                event.key === " "
                                            ) {
                                                event.preventDefault();
                                                openThreadReply(
                                                    thread.repostOfThreadId
                                                );
                                            }
                                        }}
                                        onclick={(event) => {
                                            event.preventDefault();
                                            event.stopPropagation();
                                            openThreadReply(
                                                thread.repostOfThreadId
                                            );
                                        }}
                                    >
                                        <div class="original-thread-header">
                                            <div
                                                class="original-thread-owner-info themed-text-invert"
                                            >
                                                <button
                                                    style="all: unset;"
                                                    onclick={(event) => {
                                                        event.stopPropagation();
                                                        openUserProfile(
                                                            originalThread.userId
                                                        );
                                                    }}
                                                >
                                                    <img
                                                        src={userMap.get(
                                                            originalThread.userId.toString()
                                                        )?.profilePictureUrl}
                                                        alt="#"
                                                        class="profile-picture"
                                                    />
                                                </button>
                                                <button
                                                    style="all: unset;"
                                                    onclick={(event) => {
                                                        event.stopPropagation();
                                                        openUserProfile(
                                                            originalThread.userId
                                                        );
                                                    }}
                                                >
                                                    <span class="name"
                                                        >{userMap.get(
                                                            originalThread.userId.toString()
                                                        )?.name ||
                                                            "Unknown"}</span
                                                    >
                                                    <span
                                                        class="username pale-text"
                                                        >@{userMap.get(
                                                            originalThread.userId.toString()
                                                        )?.username ||
                                                            "unknown"}</span
                                                    >
                                                </button>
                                                <span class="pale-text">•</span>
                                                <span class="time pale-text"
                                                    >{formatRelativeTime(
                                                        originalThread.createdAt
                                                    )}</span
                                                >
                                            </div>
                                        </div>
                                        <div
                                            class="thread-content themed-text-invert"
                                            onclick={handleMentionClick}
                                            role="button"
                                            tabindex="0"
                                            onkeydown={(event) => {
                                                if (
                                                    event.key === "Enter" ||
                                                    event.key === " "
                                                ) {
                                                    event.preventDefault();
                                                    event.stopPropagation();
                                                }
                                            }}
                                        >
                                            {@html formatThreadContent(
                                                originalThread.content,
                                                originalThread.hashtags,
                                                originalThread.mentions,
                                                userMap
                                            )}
                                        </div>
                                        {#if originalThread.poll}
                                            <div class="thread-poll">
                                                <div
                                                    class="thread-poll-question thread-poll-option-item-text"
                                                >
                                                    {originalThread.poll
                                                        .question}
                                                </div>
                                                {#each originalThread.poll.options as option, index}
                                                    <div
                                                        role="button"
                                                        tabindex="0"
                                                        onkeydown={(event) => {
                                                            if (
                                                                event.key ===
                                                                    "Enter" ||
                                                                event.key ===
                                                                    " "
                                                            ) {
                                                                event.preventDefault();
                                                                event.stopPropagation();
                                                                handleVote(
                                                                    originalThread,
                                                                    index
                                                                );
                                                            }
                                                        }}
                                                        onclick={(event) => {
                                                            event.stopPropagation();
                                                            handleVote(
                                                                originalThread,
                                                                index
                                                            );
                                                        }}
                                                        class="thread-poll-option-wrapper"
                                                    >
                                                        <div
                                                            class="thread-poll-option themed-background"
                                                        >
                                                            <div
                                                                class="thread-poll-option-item"
                                                            >
                                                                <span
                                                                    class="thread-poll-option-item themed-text"
                                                                    >{option.text}</span
                                                                >
                                                                <span
                                                                    class="themed-text"
                                                                    >{originalThread
                                                                        .poll
                                                                        .percentages?.[
                                                                        index
                                                                    ] ||
                                                                        0}%</span
                                                                >
                                                            </div>
                                                            <div
                                                                class={"thread-poll-option-fill " +
                                                                    (originalThread
                                                                        .poll
                                                                        .userVotes &&
                                                                    originalThread
                                                                        .poll
                                                                        .userVotes[
                                                                        index
                                                                    ]
                                                                        ? "voted"
                                                                        : "")}
                                                                style={`width: ${originalThread.poll.percentages?.[index] ?? 0}%;`}
                                                            ></div>
                                                        </div>
                                                    </div>
                                                {/each}
                                            </div>
                                        {/if}
                                        {#if originalThread.fileUrls && originalThread.fileUrls.length > 0}
                                            <div class="thread-media-wrapper">
                                                <div class="thread-media">
                                                    {#each originalThread.fileUrls as url, index}
                                                        <div
                                                            class="media-item-container"
                                                            class:span-full={originalThread
                                                                .fileUrls
                                                                .length %
                                                                2 !==
                                                                0 &&
                                                                index ===
                                                                    originalThread
                                                                        .fileUrls
                                                                        .length -
                                                                        1}
                                                        >
                                                            {#if getMediaType(url) === "image" || getMediaType(url) === "gif"}
                                                                <img
                                                                    src={url}
                                                                    alt="Media"
                                                                    class="media-item"
                                                                />
                                                            {:else if getMediaType(url) === "video"}
                                                                <video
                                                                    controls
                                                                    class="media-item"
                                                                >
                                                                    <track
                                                                        kind="captions"
                                                                    />
                                                                    <source
                                                                        src={url}
                                                                        type="video/mp4"
                                                                    />
                                                                    Your browser
                                                                    does not support
                                                                    the video tag.
                                                                </video>
                                                            {/if}
                                                        </div>
                                                    {/each}
                                                </div>
                                            </div>
                                        {/if}
                                        {#if originalThread.categories && originalThread.categories.length > 0}
                                            <div class="categories">
                                                {#each originalThread.categories as category}
                                                    {#if categories.length > 0}
                                                        <span
                                                            class="category-tag"
                                                            >{categories.filter(
                                                                (cat) =>
                                                                    cat.id ===
                                                                    category
                                                            )[0].name}</span
                                                        >
                                                    {/if}
                                                {/each}
                                            </div>
                                        {/if}
                                    </div>
                                {/if}
                            {:else}
                                <div
                                    class="thread-content themed-text-invert"
                                    onclick={handleMentionClick}
                                    role="button"
                                    tabindex="0"
                                    onkeydown={(event) => {
                                        if (
                                            event.key === "Enter" ||
                                            event.key === " "
                                        ) {
                                            event.preventDefault();
                                            event.stopPropagation();
                                        }
                                    }}
                                >
                                    {@html formatThreadContent(
                                        thread.content,
                                        thread.hashtags,
                                        thread.mentions,
                                        userMap
                                    )}
                                </div>
                                {#if thread.poll}
                                    <div class="thread-poll">
                                        <div
                                            class="thread-poll-question thread-poll-option-item-text"
                                        >
                                            {thread.poll.question}
                                        </div>
                                        {#each thread.poll.options as option, index}
                                            <div
                                                role="button"
                                                tabindex="0"
                                                onkeydown={(event) => {
                                                    if (
                                                        event.key === "Enter" ||
                                                        event.key === " "
                                                    ) {
                                                        event.preventDefault();
                                                        event.stopPropagation();
                                                        handleVote(
                                                            thread,
                                                            index
                                                        );
                                                    }
                                                }}
                                                onclick={(event) => {
                                                    event.stopPropagation();
                                                    handleVote(thread, index);
                                                }}
                                                class="thread-poll-option-wrapper"
                                            >
                                                <div
                                                    class="thread-poll-option themed-background"
                                                >
                                                    <div
                                                        class="thread-poll-option-item"
                                                    >
                                                        <span
                                                            class="thread-poll-option-item themed-text"
                                                            >{option.text}</span
                                                        >
                                                        <span
                                                            class="themed-text"
                                                            >{thread.poll
                                                                .percentages?.[
                                                                index
                                                            ] || 0}%</span
                                                        >
                                                    </div>
                                                    <div
                                                        class={"thread-poll-option-fill " +
                                                            (thread.poll
                                                                .userVotes &&
                                                            thread.poll
                                                                .userVotes[
                                                                index
                                                            ]
                                                                ? "voted"
                                                                : "")}
                                                        style={`width: ${thread.poll.percentages?.[index] ?? 0}%;`}
                                                    ></div>
                                                </div>
                                            </div>
                                        {/each}
                                    </div>
                                {/if}
                                {#if thread.fileUrls && thread.fileUrls.length > 0}
                                    <div class="thread-media-wrapper">
                                        <div class="thread-media">
                                            {#each thread.fileUrls as url, index}
                                                <div
                                                    class="media-item-container"
                                                    class:span-full={thread
                                                        .fileUrls.length %
                                                        2 !==
                                                        0 &&
                                                        index ===
                                                            thread.fileUrls
                                                                .length -
                                                                1}
                                                >
                                                    {#if getMediaType(url) === "image" || getMediaType(url) === "gif"}
                                                        <img
                                                            src={url}
                                                            alt="Media"
                                                            class="media-item"
                                                        />
                                                    {:else if getMediaType(url) === "video"}
                                                        <video
                                                            controls
                                                            class="media-item"
                                                        >
                                                            <track
                                                                kind="captions"
                                                            />
                                                            <source
                                                                src={url}
                                                                type="video/mp4"
                                                            />
                                                            Your browser does not
                                                            support the video tag.
                                                        </video>
                                                    {/if}
                                                </div>
                                            {/each}
                                        </div>
                                    </div>
                                {/if}
                                {#if thread.categories && thread.categories.length > 0}
                                    <div class="categories">
                                        {#each thread.categories as category}
                                            {#if categories.length > 0}
                                                <span class="category-tag"
                                                    >{categories.filter(
                                                        (cat) =>
                                                            cat.id === category
                                                    )[0].name}</span
                                                >
                                            {/if}
                                        {/each}
                                    </div>
                                {/if}
                            {/if}
                            <div class="thread-options">
                                <div class="thread-info">
                                    <button
                                        class={"reply thread-action pale-text " +
                                            (thread.isReplied ? "replied" : "")}
                                        onclick={(event) => {
                                            event.stopPropagation();
                                        }}
                                    >
                                        <MessageCircle size={17} />
                                        <span>{thread.replyCount}</span>
                                    </button>
                                    {#if !thread.repostOfThreadId}
                                        <button
                                            class={"repost thread-action pale-text " +
                                                (thread.isReposted
                                                    ? "reposted"
                                                    : "")}
                                            onclick={async (event) => {
                                                event.stopPropagation();
                                                if (!thread.isReposted) {
                                                    selectedRepostThread =
                                                        thread.id;
                                                    showRepostModal = true;
                                                } else {
                                                    await handleUnrepostThread(
                                                        thread.id.toString()
                                                    );
                                                }
                                            }}
                                        >
                                            <Repeat2 size={20} />
                                            <span>{thread.repostCount}</span>
                                        </button>
                                    {/if}
                                    <button
                                        class={"like thread-action pale-text " +
                                            (thread.isLiked ? "liked" : "")}
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            if (!thread.isLiked)
                                                handleLike(thread.id);
                                            else handleUnlike(thread.id);
                                        }}
                                    >
                                        <Heart size={17} />
                                        <span>{thread.likeCount}</span>
                                    </button>
                                </div>
                                <div>
                                    <button
                                        class={"bookmark thread-action pale-text " +
                                            (thread.isBookmarked
                                                ? "bookmarked"
                                                : "")}
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            if (!thread.isBookmarked)
                                                handleBookmark(thread.id);
                                            else handleUnbookmark(thread.id);
                                        }}
                                    >
                                        <Bookmark size={20} />
                                        <span>{thread.bookmarkCount}</span>
                                    </button>
                                </div>
                            </div>
                        </div>
                    {/if}
                </div>
            {/each}

            <div bind:this={sentinel} class="sentinel"></div>

            {#if loadingMore}
                <!-- Loading skeletons for additional threads -->
                <div class="thread-box">
                    <div class="skeleton profile-picture"></div>
                    <div class="thread-skeleton-menu">
                        <div class="skeleton top"></div>
                        <div class="skeleton middle"></div>
                        <div class="skeleton bottom"></div>
                    </div>
                </div>
                <div class="thread-box">
                    <div class="skeleton profile-picture"></div>
                    <div class="thread-skeleton-menu">
                        <div class="skeleton top"></div>
                        <div class="skeleton middle"></div>
                        <div class="skeleton bottom"></div>
                    </div>
                </div>
            {/if}

            <div class="scroll-message">{scrollMessage}</div>
        </div>
    </div>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    .main-container {
        width: 36rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        position: relative;
    }

    .header-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .header-tab-button {
        width: 49.8%;
        height: 100%;
        outline: none;
        border: none;
        cursor: pointer;
        position: relative;
    }

    .header-tab-marker {
        position: absolute;
        width: 4rem;
        height: 0.2rem;
        background-color: #00a6ff;
        bottom: 0;
        left: 38.8%;
        border-radius: 1rem;
    }

    .post-thread-menu {
        width: 100%;
        min-height: 6rem;
        border-bottom: 1px solid rgb(47, 51, 54);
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

        h3 {
            margin-bottom: 1rem;
            font-size: 1.25rem;
            font-weight: 600;
        }

        label {
            display: block;
            padding: 0.5rem;
            cursor: pointer;

            input {
                margin-right: 0.5rem;
            }
        }
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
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

    .post-button {
        font-weight: bold;
    }

    .thread-skeleton-menu {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 1rem;
    }

    @keyframes skeleton {
        0% {
            background-color: rgb(139, 145, 149);
        }
        50% {
            background-color: rgb(182, 190, 196);
        }
        100% {
            background-color: rgb(139, 145, 149);
        }
    }

    .skeleton {
        background-color: rgb(139, 145, 149);
        animation-name: skeleton;
        animation-duration: 2s;
        animation-iteration-count: infinite;

        &.profile-picture {
            width: 2rem;
            height: 2rem;
            border-radius: 50%;
        }

        &.top {
            width: 10rem;
            height: 0.75rem;
            border-radius: 1rem;
            margin-top: 0.5rem;
        }

        &.middle {
            width: 28rem;
            height: 0.75rem;
            border-radius: 1rem;
        }

        &.bottom {
            width: 30rem;
            height: 10rem;
            border-radius: 1rem;
        }
    }

    .threads {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;

        .thread-box {
            cursor: pointer;
            width: 100%;
            min-height: 6rem;
            border-bottom: 1px solid rgb(47, 51, 54);
            display: flex;
            flex-direction: row;
            justify-content: start;
            align-items: start;
            padding: 0.5rem 0.5rem;
            gap: 1rem;
            position: relative;

            .thread-box-menu {
                width: 90%;
                display: flex;
                flex-direction: column;
                justify-content: center;
                align-items: start;
                gap: 0.3rem;
            }

            .thread-header {
                width: 100%;
                display: flex;
                flex-direction: row;
                justify-content: space-between;
                align-items: center;
            }

            .original-thread-header {
                width: 100%;
                display: flex;
                flex-direction: row;
                justify-content: space-between;
                align-items: center;
            }

            .more-menu {
                position: relative;
            }

            .more-button {
                background: none;
                border: none;
                cursor: pointer;
                padding: 0.25rem;
            }

            .more-popup {
                position: absolute;
                top: 1.5rem;
                right: 0;
                border: 1px solid rgb(47, 51, 54);
                border-radius: 0.5rem;
                padding: 0.5rem;
                z-index: 10;
                box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
                width: 10rem;
                display: flex;
                flex-direction: column;
            }

            .delete-button {
                background: none;
                border: none;
                cursor: pointer;
                padding: 0.5rem;
                text-align: left;
                color: rgb(255, 90, 90);
                font-size: 0.9rem;
                font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;

                &:hover {
                    background-color: rgba(255, 90, 90, 0.1);
                }
            }

            .thread-info {
                display: flex;
                flex-direction: row;
                justify-content: center;
                align-items: center;
                gap: 1rem;
            }

            .thread-poll {
                width: 98%;
                height: 100%;
                border: 1px solid rgb(45, 48, 51);
                border-radius: 1rem;
                padding: 0.5rem 0.5rem;
                cursor: default;

                .thread-poll-option-wrapper {
                    cursor: pointer;
                }

                .thread-poll-option {
                    width: 100%;
                    height: 100%;
                    border: 1px solid rgb(45, 48, 51);
                    border-radius: 0.5rem;
                    padding: 0.5rem 0.5rem;
                    margin-top: 0.5rem;
                    position: relative;
                    cursor: pointer;
                    z-index: -2;
                }

                .thread-poll-option-item-text {
                    display: flex;
                    flex-direction: row;
                    justify-content: space-between;
                    align-items: center;
                    padding: 0 0.5rem;
                }

                .thread-poll-option-item {
                    display: flex;
                    flex-direction: row;
                    justify-content: space-between;
                    align-items: center;
                    gap: 1rem;
                    padding: 0 0.25rem;
                    pointer-events: none;
                }

                .thread-poll-option-fill {
                    height: 100%;
                    position: absolute;
                    top: 0;
                    left: 0;
                    background-color: rgb(119, 119, 119);
                    z-index: -1;
                    pointer-events: none;
                    border-radius: 0.45rem;

                    &.voted {
                        background-color: #00a6ff;
                    }
                }
            }

            .thread-content {
                width: 100%;
                word-wrap: break-word;
                margin-bottom: 0.5rem;
                padding-right: 0.5rem;
            }

            .thread-action {
                display: flex;
                flex-direction: row;
                justify-content: center;
                align-items: center;
                gap: 0.2rem;
                font-size: 0.8rem;
                background: none;
                outline: none;
                border: none;
                cursor: pointer;
            }

            .thread-options {
                padding-top: 0.5rem;
                width: 100%;
                display: flex;
                flex-direction: row;
                justify-content: space-between;
                align-items: center;
                padding-right: 1rem;
            }

            .reply:hover {
                color: #00a6ff;
            }

            .replied {
                color: #00a6ff;
            }

            .repost:hover {
                color: rgb(135, 208, 26);
            }

            .reposted {
                color: rgb(135, 208, 26);
            }

            .like:hover {
                color: rgb(255, 90, 90);
            }

            .liked {
                color: rgb(255, 90, 90);
            }

            .bookmark:hover {
                color: #00a6ff;
            }

            .bookmarked {
                color: #00a6ff;
            }
        }

        .thread-owner-info {
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            flex-wrap: wrap;
            gap: 0.4rem;

            .name {
                font-weight: bold;
            }
        }

        .original-thread-owner-info {
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: start;
            flex-wrap: wrap;
            gap: 0.8rem;

            .name {
                font-weight: bold;
            }
        }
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

    .categories {
        display: flex;
        flex-direction: row;
        gap: 0.5rem;
        flex-wrap: wrap;
    }

    .category-tag {
        display: inline-block;
        padding: 0.25rem 0.5rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        font-size: 0.9rem;
    }

    .repost-button {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: end;
        align-items: center;
    }

    .original-thread-box {
        border: 1px solid rgb(47, 51, 54);
        border-radius: 1rem;
        padding: 1rem;
        width: 100%;
    }

    .sentinel {
        height: 1px; /* Minimal height to avoid affecting layout */
    }

    .scroll-message {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        padding: 1rem 0;
    }

    .modal {
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        padding: 1.5rem;
        border-radius: 0.25rem;
        z-index: 1001;
        width: 32rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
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
</style>
