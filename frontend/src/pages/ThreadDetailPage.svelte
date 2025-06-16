<script lang="ts">
    import {
        ArrowLeft,
        Bookmark,
        Heart,
        Image,
        List,
        MapPin,
        MessageCircle,
        MoreVertical,
        Repeat2,
        X,
    } from "lucide-svelte";
    import {
        getUserByToken,
        getUserById,
        type GetUserByTokenResponse,
    } from "../lib/users";
    import {
        bookmarkThread,
        castPollVote,
        getReplies,
        getThread,
        getCategories,
        likeThread,
        unbookmarkThread,
        unlikeThread,
        type Category,
        type Thread,
        deleteThread,
        createReply,
        createRepost,
        unrepostThread,
    } from "../lib/threads";
    import { onMount } from "svelte";
    import {
        listUserCommunities,
        type Community,
        type ListCommunitiesResponse,
    } from "../lib/communities";

    const { threadId, openThreadReply, openUserProfile, openHashtagExplore } =
        $props<{
            threadId: string;
            openThreadReply: (threadId: string) => void;
            openUserProfile: (userId: string) => void;
            openHashtagExplore: (hashtag: string) => void;
        }>();

    let communities = $state<Community[]>([]);
    let showCommunityModal = $state(false);
    let selectedCommunityId = $state<string | null>(null);
    let showMoreMenu = $state<Map<string, boolean>>(new Map());
    let loading = $state(true);
    let repliesLoading = $state(false);
    let userData = $state<GetUserByTokenResponse | null>(null);
    let thread = $state<Thread | null>(null);
    let threads = $state<Thread[]>([]); // For replies
    let userMap = $state<Map<string, GetUserByTokenResponse>>(new Map());
    let categories = $state<Category[]>([]);
    let categoryMap = $derived.by(() => {
        const map = new Map<string, Category>();
        categories.forEach((cat) => map.set(cat.id, cat));
        return map;
    });

    let showRepostModal = $state(false);
    let selectedRepostThread = $state("");
    let originalThreadsMap = $state<Map<string, Thread>>(new Map());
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

    onMount(async () => {
        userData = await getUserByToken();
        if (userData?.userId) {
            await fetchAllData();
            console.log("Fetched main thread:", thread);
            await fetchUserDataForThreads();
            loading = false;
        }
        console.log("Thread ID:", threadId);
    });

    onMount(() => {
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

    // Watch for threadId changes
    $effect(() => {
        if (userData?.userId && threadId) {
            loading = true;
            fetchAllData().then(() => {
                fetchUserDataForThreads().then(() => {
                    loading = false;
                });
            });
            console.log("threadId changed to to:", threadId);
        }
    });

    async function fetchAllData() {
        try {
            loading = true;
            await Promise.all([
                fetchUserCommunities(),
                fetchThread(),
                fetchReplies(),
                fetchCategories(),
            ]);
        } catch (error) {
            console.error("Failed to fetch all data:", error);
        } finally {
            loading = false;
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

    let postInputValue = $state("");
    let textareaElement = $state<HTMLTextAreaElement | null>(null);
    let fileInput = $state<HTMLInputElement | null>(null);
    let selectedFiles = $state<File[]>([]);
    let showCategoryModal = $state(false);
    let selectedCategories = $state<Category[]>([]);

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
                const isValidSize = file.size <= 50 * 1024 * 1024; // 50 MB limit
                return isValidType && isValidSize;
            });
            selectedFiles = validFiles.slice(0, 4);
            input.value = "";
        }
    }

    function openFilePicker() {
        if (fileInput) fileInput.click();
    }

    function removeFile(index: number) {
        selectedFiles = selectedFiles.filter((_, i) => i !== index);
    }

    async function repostThread(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            const categoryIds = selectedCategories
                .map((cat) => cat.id)
                .join(",");
            await createRepost({
                userId: userData.userId.toString(),
                originalThreadId: threadId,
                repostText: repostInputValue || undefined,
                replyPolicy: "EVERYONE",
                communityId: undefined,
                categoryIds: categoryIds || undefined,
            });

            // Optimistically update main thread
            if (thread?.id === threadId) {
                thread = {
                    ...thread,
                    isReposted: true,
                    repostCount: thread.repostCount + 1,
                };
            }

            // Reset repost modal state
            repostInputValue = "";
            showRepostModal = false;
            selectedRepostThread = "";
            selectedCommunityId = null;
            selectedCategories = [];
        } catch (error) {
            console.error("Failed to repost thread:", error);
            alert("Failed to repost thread. Please try again.");
        }
    }

    async function handleUnrepostThread(threadId: string) {
        if (!userData?.userId) return;

        try {
            // Optimistically update main thread if it matches
            if (thread?.id === threadId) {
                thread = {
                    ...thread,
                    isReposted: false,
                    repostCount: Math.max(0, thread.repostCount - 1),
                };
            }

            // Optimistically update threads and remove user's repost
            threads = threads
                .map((t) => {
                    if (t.id === threadId) {
                        return {
                            ...t,
                            isReposted: false,
                            repostCount: Math.max(0, t.repostCount - 1),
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

            await unrepostThread({
                threadId,
                userId: userData.userId.toString(),
            });

            // Refresh main thread and replies
            await Promise.all([fetchThread()]);
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to unrepost thread:", error);
            alert("Failed to unrepost thread. Please try again.");
        }
    }

    async function handleCreateThread() {
        if (!userData?.userId || !threadId) return;
        try {
            const categoryIds = selectedCategories
                .map((cat) => cat.id)
                .join(",");
            await createReply({
                userId: userData.userId.toString(),
                parentThreadId: threadId,
                content: postInputValue,
                media: selectedFiles,
                categoryIds: categoryIds || undefined,
                replyPolicy: thread?.replyPolicy,
                communityId: selectedCommunityId || undefined,
            });

            // Optimistically update main thread's reply count
            if (thread) {
                thread = {
                    ...thread,
                    replyCount: thread.replyCount + 1,
                    isReplied: true,
                };
            }

            postInputValue = "";
            selectedFiles = [];
            selectedCategories = [];
            selectedCommunityId = null;
            adjustTextareaHeight();

            // Refresh replies and main thread
            await Promise.all([fetchReplies(), fetchThread()]);
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to create reply:", error);
            alert("Failed to create reply. Please try again.");
        }
    }

    async function fetchThread() {
        if (!userData?.userId) return;
        try {
            const newThread = await getThread(
                threadId,
                userData!.userId.toString()
            );
            thread = newThread; // Ensure new object assignment for reactivity

            if (newThread.repostOfThreadId) {
                const newOriginalThreadsMap = new Map(originalThreadsMap);
                if (
                    newThread.repostOfThreadId &&
                    !newOriginalThreadsMap.get(newThread.repostOfThreadId)
                ) {
                    try {
                        const originalThread = await getThread(
                            newThread.repostOfThreadId,
                            userData.userId.toString()
                        );
                        newOriginalThreadsMap.set(
                            newThread.repostOfThreadId,
                            originalThread
                        );
                    } catch (error) {
                        console.error(
                            `Failed to fetch original thread ${newThread.repostOfThreadId}:`,
                            error
                        );
                    }
                }
                originalThreadsMap = newOriginalThreadsMap;
            }
        } catch (error) {
            console.error("Failed to fetch thread:", error);
            // Optionally reset thread to null to indicate failure
            // thread = null;
        }
    }

    async function fetchReplies() {
        if (!userData?.userId) return;
        threads = [];
        try {
            repliesLoading = true;
            const response = await getReplies({
                threadId,
                pageSize: 10,
                page: 1,
                sortBy: "created_at",
                sortOrder: "desc",
                userId: userData.userId.toString(),
            });
            threads = response.replies;
        } catch (error) {
            if (error instanceof Error)
                console.error("Failed to fetch replies:", error.message);
        } finally {
            repliesLoading = false;
        }
    }

    async function fetchCategories() {
        try {
            categories = await getCategories();
        } catch (error) {
            console.error("Failed to fetch categories:", error);
        }
    }

    async function fetchUserDataForThreads() {
        const userIds = new Set<string>();
        if (thread) userIds.add(thread.userId.toString());
        threads.forEach((t) => userIds.add(t.userId.toString()));

        if (thread && thread.repostOfThreadId && originalThreadsMap)
            userIds.add(
                originalThreadsMap
                    .get(thread.repostOfThreadId!)!
                    .userId.toString()
            );

        if (!userIds.size) return;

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
        if (diffSeconds < 60) return `${diffSeconds}s ago`;
        else if (diffMinutes < 60) return `${diffMinutes}m ago`;
        else if (diffHours < 24) return `${diffHours}h ago`;
        else if (diffDays < 7) return `${diffDays}d ago`;
        else
            return date.toLocaleDateString("en-US", {
                month: "short",
                day: "numeric",
            });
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
            if (thread.id === updatedThread.id) {
                thread = updatedThread;
            } else {
                threads = threads.map((t) =>
                    t.id === updatedThread.id ? updatedThread : t
                );
            }
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to cast vote:", error);
        }
    }

    async function handleLike(threadId: string) {
        if (!userData?.userId || !threadId) return;
        try {
            const updatedThread = await likeThread(
                userData.userId.toString(),
                threadId
            );
            if (thread?.id === threadId) thread = updatedThread;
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
                userData.userId.toString(),
                threadId
            );
            if (thread?.id === threadId) thread = updatedThread;
            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to unlike thread:", error);
        }
    }

    async function handleBookmark(threadId: string) {
        if (!userData?.userId || !threadId) return;
        try {
            const updatedThread = await bookmarkThread(
                userData.userId.toString(),
                threadId
            );
            if (thread?.id === threadId) thread = updatedThread;
            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to bookmark thread:", error);
        }
    }

    async function handleUnbookmark(threadId: string) {
        if (!userData?.userId || !threadId) return;
        try {
            const updatedThread = await unbookmarkThread(
                userData.userId.toString(),
                threadId
            );
            if (thread?.id === threadId) thread = updatedThread;
            threads = threads.map((t) =>
                t.id === updatedThread.id ? updatedThread : t
            );
            await fetchUserDataForThreads();
        } catch (error) {
            console.error("Failed to unbookmark thread:", error);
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
            await Promise.all([fetchThread()]);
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
        <div class="header-tab">
            <div class="back-button">
                <ArrowLeft onclick={() => window.history.back()} size={20} />
            </div>
            <div>Post</div>
        </div>
        <div class="threads">
            {#if thread !== null}
                <div
                    class="thread-box"
                    role="button"
                    tabindex="0"
                    onkeydown={(event) => {
                        if (event.key === "Enter" || event.key === " ") {
                            event.preventDefault();
                            openThreadReply(thread!.id);
                        }
                    }}
                    onclick={(event) => {
                        event.preventDefault();
                        openThreadReply(thread!.id);
                    }}
                >
                    {#if userMap.get(thread.userId.toString())}
                        <button
                            style="all: unset;"
                            onclick={(event) => {
                                event.stopPropagation();
                                openUserProfile(thread!.userId);
                            }}
                        >
                            <img
                                src={userMap.get(thread.userId.toString())
                                    ?.profilePictureUrl || "#"}
                                alt="Profile"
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
                                            openUserProfile(thread!.userId);
                                        }}
                                    >
                                        <span class="name"
                                            >{userMap.get(
                                                thread!.userId.toString()
                                            )?.name || "Unknown"}</span
                                        >
                                    </button>
                                    <button
                                        style="all: unset;"
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            openUserProfile(thread!.userId);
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
                                                toggleMoreMenu(thread!.id);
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
                                                            thread!.id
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
                                                    thread!.repostOfThreadId
                                                );
                                            }
                                        }}
                                        onclick={(event) => {
                                            event.preventDefault();
                                            event.stopPropagation();
                                            openThreadReply(
                                                thread!.repostOfThreadId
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
                                                            thread!,
                                                            index
                                                        );
                                                    }
                                                }}
                                                onclick={(event) => {
                                                    event.stopPropagation();
                                                    handleVote(thread!, index);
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
                                                if (!thread!.isReposted) {
                                                    selectedRepostThread =
                                                        thread!.id;
                                                    showRepostModal = true;
                                                } else {
                                                    await handleUnrepostThread(
                                                        thread!.id.toString()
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
                                            if (!thread!.isLiked)
                                                handleLike(thread!.id);
                                            else handleUnlike(thread!.id);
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
                                            if (!thread!.isBookmarked)
                                                handleBookmark(thread!.id);
                                            else handleUnbookmark(thread!.id);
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
            {/if}
        </div>

        {#if loading === false}
            <div class="post-thread-menu">
                <img
                    src={userData?.profilePictureUrl}
                    alt="#"
                    class="profile-picture"
                />
                <div class="post-thread-input-menu">
                    <textarea
                        class="post-thread-input themed-background themed-text-invert"
                        bind:this={textareaElement}
                        bind:value={postInputValue}
                        placeholder="Post your reply"
                    ></textarea>
                    {#if selectedFiles && selectedFiles.length > 0}
                        <div class="thread-media-wrapper">
                            <div class="thread-media">
                                {#each selectedFiles as file, index}
                                    <div
                                        class="media-item-container"
                                        class:span-full={selectedFiles.length %
                                            2 !==
                                            0 &&
                                            index === selectedFiles.length - 1}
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
                                                    src={URL.createObjectURL(
                                                        file
                                                    )}
                                                    type="video/mp4"
                                                />
                                                Your browser does not support the
                                                video tag.
                                            </video>
                                        {/if}
                                    </div>
                                {/each}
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
                                e.key === "Enter" &&
                                (showCommunityModal = false)}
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
                                        onclick={() =>
                                            (selectedCommunityId = null)}
                                        >Remove</button
                                    >
                                    <button
                                        class="button"
                                        onclick={() =>
                                            (showCommunityModal = false)}
                                        >Done</button
                                    >
                                </div>
                            </div>
                        </div>
                    {/if}
                    {#if showCategoryModal}
                        <div
                            class="modal-overlay"
                            onclick={() => (showCategoryModal = false)}
                            role="button"
                            tabindex="0"
                            onkeypress={(e) =>
                                e.key === "Enter" &&
                                (showCategoryModal = false)}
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
                                        onclick={() =>
                                            (selectedCategories = [])}
                                        >Clear</button
                                    >
                                    <button
                                        class="button"
                                        onclick={() =>
                                            (showCategoryModal = false)}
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
                                        onclick={() =>
                                            repostThread(selectedRepostThread)}
                                        >Repost</button
                                    >
                                </div>
                            </div>
                        </div>
                    {/if}
                    <div class="post-thread-options">
                        <div class="post-thread-options-menu">
                            <button
                                class="post-thread-options-button transparent-button"
                                onclick={openFilePicker}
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
                                onclick={() => (showCommunityModal = true)}
                                disabled={communities.length === 0}
                            >
                                <MapPin size={18} />
                            </button>
                            <button
                                class="post-thread-options-button transparent-button"
                                onclick={() => (showCategoryModal = true)}
                                disabled={categories.length === 0}
                            >
                                <List size={18} />
                            </button>
                        </div>
                        <button
                            onclick={handleCreateThread}
                            class="post-button button"
                            disabled={postInputValue === "" &&
                                selectedFiles.length === 0}
                        >
                            Reply
                        </button>
                    </div>
                </div>
            </div>
        {/if}
        <div class="threads">
            {#if loading || repliesLoading}
                {#each Array(3) as _}
                    <div class="thread-box">
                        <div class="skeleton profile-picture"></div>
                        <div class="thread-skeleton-menu">
                            <div class="skeleton top"></div>
                            <div class="skeleton middle"></div>
                            <div class="skeleton bottom"></div>
                        </div>
                    </div>
                {/each}
            {:else}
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
                        onclick={() => {
                            openThreadReply(thread.id);
                        }}
                    >
                        {#if userMap.get(thread.userId.toString())}
                            <img
                                src={userMap.get(thread.userId.toString())
                                    ?.profilePictureUrl}
                                alt="#"
                                class="profile-picture"
                            />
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
                                            ><span class="name"
                                                >{userMap.get(
                                                    thread.userId.toString()
                                                )?.name || "Unknown"}</span
                                            ></button
                                        >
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
                                            ></button
                                        >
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
                                <div class="thread-content themed-text-invert">
                                    {thread.content}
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
                                <div class="thread-options">
                                    <div class="thread-info">
                                        <button
                                            class="reply thread-action pale-text"
                                            onclick={(event) => {
                                                event.stopPropagation();
                                            }}
                                        >
                                            <MessageCircle size={17} />
                                            <span>{thread.replyCount}</span>
                                        </button>
                                        <button
                                            class="repost thread-action pale-text"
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
                                                else
                                                    handleUnbookmark(thread.id);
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
            {/if}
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
    }

    .header-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: center;
        padding: 0 1rem;
        gap: 1rem;
    }

    .back-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        cursor: pointer;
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
        width: 30rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    }

    .modal-content {
        display: flex;
        flex-direction: column;
        gap: 0rem;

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
        animation: skeleton 2s infinite;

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
</style>
