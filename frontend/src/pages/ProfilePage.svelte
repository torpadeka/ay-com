<script lang="ts">
    import {
        ArrowLeft,
        Bookmark,
        Heart,
        MessageCircle,
        MoreVertical,
        Pin,
        Repeat2,
    } from "lucide-svelte";
    import {
        getUserById,
        getUserByToken,
        type GetUserByIdResponse,
        type GetUserByTokenResponse,
        getFollowers,
        getFollowing,
        checkFollowStatus,
        followUser,
        unfollowUser,
    } from "../lib/users";
    import { onMount } from "svelte";
    import {
        bookmarkThread,
        castPollVote,
        createRepost,
        deleteThread,
        getCategories,
        getLikedThreads,
        getReplyThreads,
        getThread,
        getThreads,
        likeThread,
        pinThread,
        unbookmarkThread,
        unlikeThread,
        unpinThread,
        unrepostThread,
        type Category,
        type GetThreadsResponse,
        type Thread,
    } from "../lib/threads";

    const { userId, openThreadReply, openUserProfile, key } = $props<{
        userId: string;
        openThreadReply: (threadId: string) => void;
        openUserProfile: (userId: string) => void;
        key: string;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);
    let userProfile = $state<GetUserByIdResponse | null>(null);
    let error = $state("");
    let isFollowing = $state(false);
    let followerCount = $state(0);
    let followingCount = $state(0);

    let selectedProfileTab = $state(1);

    onMount(async () => {
        try {
            const [profileResponse, tokenResponse] = await Promise.all([
                getUserById(userId),
                getUserByToken(),
            ]);
            userProfile = profileResponse;
            userData = tokenResponse;

            // Check follow status if not the current user's profile
            if (userData && userData.userId.toString() !== userId) {
                const followStatus = await checkFollowStatus(userId);
                if (followStatus) {
                    isFollowing = followStatus.is_following;
                    console.log("Updated isFollowing:", isFollowing);
                }
            }

            // Fetch follower and following counts
            const [followers, following] = await Promise.all([
                getFollowers(userId),
                getFollowing(userId),
            ]);
            followerCount = followers ? followers.length : 0;
            followingCount = following ? following.length : 0;
        } catch (err) {
            error = "User profile not found";
        }
    });

    function formatDate(createdAt: string): string {
        const date = new Date(createdAt);
        return date.toLocaleDateString("en-US", {
            year: "numeric",
            month: "long",
            day: "numeric",
        });
    }

    async function handleFollow() {
        if (userData && userId) {
            const response = await followUser(userId);
            if (response && response.success) {
                isFollowing = true;
            }
            const [followers, following] = await Promise.all([
                getFollowers(userId),
                getFollowing(userId),
            ]);
            followerCount = followers ? followers.length : 0;
            followingCount = following ? following.length : 0;
        }
    }

    async function handleUnfollow() {
        if (userData && userId) {
            const response = await unfollowUser(userId);
            if (response && response.success) {
                isFollowing = false;
            }
        }
        const [followers, following] = await Promise.all([
            getFollowers(userId),
            getFollowing(userId),
        ]);
        followerCount = followers ? followers.length : 0;
        followingCount = following ? following.length : 0;
    }

    async function handlePinUnpin(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
            const threadIndex = threads.findIndex((t) => t.id === threadId);
            if (threadIndex === -1) return;

            const thread = { ...threads[threadIndex] };
            thread.isPinned = !thread.isPinned; // Optimistic update
            threads = threads.map((t, i) => (i === threadIndex ? thread : t));

            if (thread.isPinned) {
                await pinThread({
                    userId: userData.userId.toString(),
                    threadId,
                });
            } else {
                await unpinThread({
                    userId: userData.userId.toString(),
                    threadId,
                });
            }
        } catch (error) {
            console.error("Failed to pin/unpin thread:", error);
            // Revert optimistic update on failure
            const threadIndex = threads.findIndex((t) => t.id === threadId);
            if (threadIndex !== -1) {
                const thread = { ...threads[threadIndex] };
                thread.isPinned = !thread.isPinned;
                threads = threads.map((t, i) =>
                    i === threadIndex ? thread : t
                );
            }
        }
    }

    // Thread rendering
    let mediaUrls = $state<{ url: string; threadId: string }[]>([]);
    let loading = $state(true);
    let loadingMore = $state(false);
    let isFetching = $state(false); // Prevent duplicate fetches
    let scrollMessage = $state("");

    let sentinel = $state<HTMLElement | null>(null);
    let observer = $state<IntersectionObserver | null>(null);

    let threads = $state<Thread[]>([]);
    let nextPageToken = $state("");
    let userMap = $state<Map<string, GetUserByTokenResponse>>(new Map());
    let showMoreMenu = $state<Map<string, boolean>>(new Map()); // Track which thread's more menu is open
    let showRepostModal = $state(false);
    let selectedRepostThread = $state("");
    let originalThreadsMap = $state<Map<string, Thread>>(new Map());
    let categories = $state<Category[]>([]);

    async function fetchThreads(nextToken = "") {
        if (!userData?.userId) return;

        try {
            isFetching = true;
            if (nextToken) {
                loadingMore = true;
            }

            let sortBy = "created_at";
            let sortOrder = "DESC";

            if (selectedProfileTab === 1) {
                sortBy = "like_count"; // Sort by likes for "Posts" tab
                sortOrder = "DESC";
            } else if (selectedProfileTab === 2 || selectedProfileTab === 4) {
                sortBy = "created_at"; // Sort by creation date for "Replies" and "Likes" tabs
                sortOrder = "DESC";
            }

            let response: GetThreadsResponse = {
                threads: [],
                nextPageToken: "",
            }; // Initialize with default empty response
            if (selectedProfileTab === 1 || selectedProfileTab === 4) {
                console.log("Fetching 'Posts'");
                response = await getThreads({
                    userId: userId, // Use the profile userId
                    pageSize: 10,
                    nextPageToken: nextToken,
                    sortBy,
                    sortOrder,
                    getPinnedFirst: true,
                });
            } else if (selectedProfileTab === 2) {
                console.log("FETCHING REPLIES!");
                response = await getReplyThreads({
                    userId: userId, // Use the profile userId
                    pageSize: 10,
                    nextPageToken: nextToken,
                    sortBy,
                    sortOrder,
                    getPinnedFirst: true,
                });
            } else if (selectedProfileTab === 3) {
                response = await getLikedThreads({
                    userId: userId,
                    pageSize: 10,
                    nextPageToken: nextToken,
                    sortBy,
                    sortOrder,
                });
            }

            console.log("Response of threads:", response);

            const newThreads = response.threads;

            if (nextToken) {
                threads = [...threads, ...newThreads];
            } else {
                threads = newThreads;
            }
            nextPageToken = response.nextPageToken || "";
            loading = false;

            // Extract media URLs with thread IDs for "Media" tab
            if (selectedProfileTab === 4) {
                const newMediaUrls = newThreads
                    .filter(
                        (thread) =>
                            thread.fileUrls && thread.fileUrls.length > 0
                    )
                    .flatMap((thread) =>
                        thread.fileUrls!.map((url) => ({
                            url,
                            threadId: thread.id,
                        }))
                    );
                if (nextToken) {
                    mediaUrls = [...mediaUrls, ...newMediaUrls];
                } else {
                    mediaUrls = newMediaUrls;
                }
            }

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
            loading = false;
            scrollMessage =
                "You have somehow reached the end of the abyss in AY.com";
        } finally {
            isFetching = false;
            loadingMore = false;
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

    onMount(() => {
        // Define async initialization logic
        async function initialize() {
            userData = await getUserByToken();
            if (userData?.userId) {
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
        selectedProfileTab; // Reference to trigger effect
        threads = []; // Clear existing threads
        nextPageToken = ""; // Ensure fresh fetch
        loading = true; // Show loading state
        scrollMessage = ""; // Clear scroll message
        fetchThreads().then(() => {
            fetchUserDataForThreads(); // Ensure user data is fetched after threads
        });
    });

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

    async function repostThread(threadId: string) {
        if (!userData?.userId || !threadId) return;

        try {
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
                    `<span style="color: #00a6ff;">#${hashtag}</span>`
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
        }
    }
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header-tab">
            <div class="back-button">
                <ArrowLeft onclick={() => window.history.back()} size={20} />
            </div>
            {#if userProfile}
                <div>{userProfile.username}</div>
            {/if}
        </div>
        {#if userProfile}
            <div class="content">
                {#if userProfile.bannerUrl}
                    <img
                        src={userProfile.bannerUrl}
                        alt="User Banner"
                        class="user-banner"
                    />
                {/if}
                {#if userProfile.profilePictureUrl}
                    <img
                        src={userProfile.profilePictureUrl}
                        alt="User Icon"
                        class="user-icon"
                    />
                {/if}
            </div>
            <div class="profile-details">
                <div class="profile-header">
                    <div>
                        <h2>{userProfile.username}</h2>
                        <div class="pale-text">{userProfile.name}</div>
                        <div style="padding: 0.5rem 0;">{userProfile.bio}</div>
                    </div>
                    <div>Joined on {formatDate(userProfile.createdAt)}</div>
                    <div class="profile-metrics">
                        <div>
                            {followingCount}
                            <span class="pale-text">Following</span>
                        </div>
                        <div>
                            {followerCount}
                            <span class="pale-text">Followers</span>
                        </div>
                    </div>
                </div>

                {#if userData && userData.userId.toString() !== userId}
                    {#if isFollowing}
                        <button
                            class="blue-button"
                            onclick={(event) => {
                                event.stopPropagation();
                                handleUnfollow();
                            }}
                            style="width: 10rem;"
                        >
                            Unfollow
                        </button>
                    {:else}
                        <button
                            class="blue-button"
                            onclick={(event) => {
                                event.stopPropagation();
                                handleFollow();
                            }}
                            style="width: 10rem;"
                        >
                            Follow
                        </button>
                    {/if}
                {/if}
            </div>
        {:else}
            <div class="not-found">Profile not found</div>
        {/if}
        <div class="profile-tab">
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 1) selectedProfileTab = 1;
                }}
            >
                <span>Posts</span>
                {#if selectedProfileTab === 1}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 2) selectedProfileTab = 2;
                }}
            >
                <span>Replies</span>
                {#if selectedProfileTab === 2}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 3) selectedProfileTab = 3;
                }}
            >
                <span>Likes</span>
                {#if selectedProfileTab === 3}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 4) selectedProfileTab = 4;
                }}
            >
                <span>Media</span>
                {#if selectedProfileTab === 4}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
        </div>

        {#if selectedProfileTab === 1 || selectedProfileTab === 2 || selectedProfileTab === 3}
            <div class="threads">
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
                                                class={"pin-button pale-text pin" +
                                                    (thread.isPinned
                                                        ? " pinned"
                                                        : "")}
                                                onclick={(event) => {
                                                    event.stopPropagation();
                                                    handlePinUnpin(thread.id);
                                                }}
                                            >
                                                <Pin size={18} />
                                            </button>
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
                                    >
                                        {thread.repostText}
                                    </div>
                                {/if}
                                {#if thread.repostOfThreadId && originalThreadsMap.get(thread.repostOfThreadId)}
                                    {@const originalThread =
                                        originalThreadsMap.get(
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
                                                            )
                                                                ?.profilePictureUrl}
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
                                                    <span class="pale-text"
                                                        >•</span
                                                    >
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
                                                            onkeydown={(
                                                                event
                                                            ) => {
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
                                                            onclick={(
                                                                event
                                                            ) => {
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
                                                <div
                                                    class="thread-media-wrapper"
                                                >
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
                                                                role="button"
                                                                tabindex="0"
                                                                onkeydown={(
                                                                    event
                                                                ) => {
                                                                    if (
                                                                        event.key ===
                                                                            "Enter" ||
                                                                        event.key ===
                                                                            " "
                                                                    ) {
                                                                        event.preventDefault();
                                                                        openThreadReply(
                                                                            thread.id
                                                                        );
                                                                    }
                                                                }}
                                                                onclick={(
                                                                    event
                                                                ) => {
                                                                    event.preventDefault();
                                                                    openThreadReply(
                                                                        thread.id
                                                                    );
                                                                }}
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
                                                                        does not
                                                                        support the
                                                                        video tag.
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
                                                            event.key ===
                                                                "Enter" ||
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
                                                        handleVote(
                                                            thread,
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
                                                                Your browser does
                                                                not support the video
                                                                tag.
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
                                                                cat.id ===
                                                                category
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
                                                (thread.isReplied
                                                    ? "replied"
                                                    : "")}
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
                                                <span>{thread.repostCount}</span
                                                >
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
            </div>
        {/if}

        {#if selectedProfileTab === 4}
            <div class="media-grid">
                {#if loading}
                    <p>Loading media...</p>
                {:else if mediaUrls.length === 0}
                    <p>No media found</p>
                {:else}
                    {#each mediaUrls as url}
                        <div
                            class="media-item-container"
                            role="button"
                            tabindex="0"
                            onkeydown={(event) => {
                                if (
                                    event.key === "Enter" ||
                                    event.key === " "
                                ) {
                                    event.preventDefault();
                                    openThreadReply(url.threadId);
                                }
                            }}
                            onclick={(event) => {
                                event.preventDefault();
                                openThreadReply(url.threadId);
                            }}
                        >
                            {#if getMediaType(url.url) === "image" || getMediaType(url.url) === "gif"}
                                <img
                                    src={url.url}
                                    alt="Media"
                                    class="media-item"
                                />
                            {:else if getMediaType(url.url) === "video"}
                                <video controls class="media-item">
                                    <track kind="captions" />
                                    <source src={url.url} type="video/mp4" />
                                    Your browser does not support the video tag.
                                </video>
                            {/if}
                        </div>
                    {/each}
                {/if}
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

        <div bind:this={sentinel} class="sentinel"></div>
        <div class="scroll-message">{scrollMessage}</div>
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

    .content {
        position: relative;
    }

    .user-icon {
        width: 10rem;
        height: 10rem;
        border-radius: 50%;
        position: absolute;
        z-index: 10;
        left: 1rem;
        top: 7rem;
        border: 1px solid rgb(47, 51, 54);
    }

    .user-banner {
        width: 99.9%;
        height: 15.38rem;
        object-fit: cover;
    }

    .not-found {
        width: 100%;
        padding: 1rem 0;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .profile-details {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        padding: 1.5rem 1rem;
        margin-top: 0.3rem;
        gap: 0.5rem;
    }

    .profile-header {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
    }

    .profile-metrics {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .profile-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .profile-tab-button {
        width: 24.9%;
        height: 100%;
        outline: none;
        border: none;
        cursor: pointer;
        position: relative;
    }

    .profile-tab-marker {
        position: absolute;
        width: 2rem;
        height: 0.2rem;
        background-color: #00a6ff;
        bottom: 0;
        left: 39%;
        border-radius: 1rem;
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
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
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

            .pin-button {
                background: none;
                border: none;
                cursor: pointer;
                padding: 0.25rem;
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

            .pin:hover {
                color: #00a6ff;
            }

            .pinned {
                color: #00a6ff;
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

    .profile-picture {
        width: 2rem;
        height: 2rem;
        border-radius: 50%;
        background-color: black;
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

    .media-grid {
        display: grid;
        grid-template-columns: repeat(3, 1fr);
        width: 100%;
        gap: 0.1rem;

        .media-item-container {
            width: 12rem;
            height: 12rem;
            position: relative;
            overflow: hidden;
            cursor: pointer;
        }

        .media-item {
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            object-fit: cover;
        }

        video.media-item {
            background-color: #000;
        }
    }
</style>
