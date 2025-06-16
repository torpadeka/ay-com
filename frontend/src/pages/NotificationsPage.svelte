<script lang="ts">
    import {
        Heart,
        MessageCircle,
        Repeat2,
        UserPlus,
        AtSign,
        Clock,
    } from "lucide-svelte";
    import { onMount } from "svelte";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";

    const { openThreadReply, openUserProfile } = $props<{
        openThreadReply: (threadId: string) => void;
        openUserProfile: (userId: string) => void;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);
    let selectedTab = $state("all");
    let notifications = $state<Notification[]>([]);
    let mentions = $state<Notification[]>([]);
    let loading = $state(true);

    interface Notification {
        id: string;
        type: "like" | "repost" | "follow" | "mention";
        fromUser: {
            id: string;
            name: string;
            username: string;
            profilePicture: string;
            isVerified?: boolean;
        };
        thread?: {
            id: string;
            content: string;
            excerpt: string;
        };
        createdAt: string;
        isRead: boolean;
    }

    onMount(async () => {
        userData = await getUserByToken();
        await loadNotifications();
        loading = false;
    });

    async function loadNotifications() {
        // Mock notifications data - in real app, this would come from API
        const mockNotifications: Notification[] = [
            {
                id: "1",
                type: "like",
                fromUser: {
                    id: "user1",
                    name: "John Doe",
                    username: "johndoe",
                    profilePicture: "/placeholder.svg?height=40&width=40",
                    isVerified: true,
                },
                thread: {
                    id: "thread1",
                    content: "Just posted about the latest tech trends!",
                    excerpt: "Just posted about the latest tech trends!",
                },
                createdAt: "2024-01-15T10:30:00Z",
                isRead: false,
            },
            {
                id: "2",
                type: "follow",
                fromUser: {
                    id: "user2",
                    name: "Jane Smith",
                    username: "janesmith",
                    profilePicture: "/placeholder.svg?height=40&width=40",
                },
                createdAt: "2024-01-15T09:15:00Z",
                isRead: false,
            },
            {
                id: "3",
                type: "repost",
                fromUser: {
                    id: "user3",
                    name: "Tech Enthusiast",
                    username: "techguru",
                    profilePicture: "/placeholder.svg?height=40&width=40",
                },
                thread: {
                    id: "thread2",
                    content: "Amazing insights on AI development",
                    excerpt: "Amazing insights on AI development",
                },
                createdAt: "2024-01-15T08:45:00Z",
                isRead: true,
            },
            {
                id: "4",
                type: "like",
                fromUser: {
                    id: "user4",
                    name: "Sarah Wilson",
                    username: "sarahw",
                    profilePicture: "/placeholder.svg?height=40&width=40",
                },
                thread: {
                    id: "thread3",
                    content:
                        "Working on some exciting new features for our platform",
                    excerpt: "Working on some exciting new features...",
                },
                createdAt: "2024-01-14T16:20:00Z",
                isRead: true,
            },
            {
                id: "5",
                type: "mention",
                fromUser: {
                    id: "user5",
                    name: "Alex Chen",
                    username: "alexchen",
                    profilePicture: "/placeholder.svg?height=40&width=40",
                },
                thread: {
                    id: "thread4",
                    content: `Hey @${userData?.username || "user"}, what do you think about this new feature?`,
                    excerpt:
                        "Hey @user, what do you think about this new feature?",
                },
                createdAt: "2024-01-14T14:10:00Z",
                isRead: false,
            },
        ];

        // Separate notifications by type
        notifications = mockNotifications.filter((n) => n.type !== "mention");
        mentions = mockNotifications.filter((n) => n.type === "mention");
    }

    function selectTab(tab: string) {
        selectedTab = tab;
    }

    function formatRelativeTime(timestamp: string): string {
        const date = new Date(timestamp);
        if (isNaN(date.getTime())) {
            return "Unknown time";
        }

        const now = new Date();
        const diffMs = now.getTime() - date.getTime();
        const diffSeconds = Math.floor(diffMs / 1000);
        const diffMinutes = Math.floor(diffSeconds / 60);
        const diffHours = Math.floor(diffMinutes / 60);
        const diffDays = Math.floor(diffHours / 24);

        if (diffSeconds < 60) {
            return `${diffSeconds}s`;
        } else if (diffMinutes < 60) {
            return `${diffMinutes}m`;
        } else if (diffHours < 24) {
            return `${diffHours}h`;
        } else if (diffDays < 7) {
            return `${diffDays}d`;
        } else {
            return date.toLocaleDateString("en-US", {
                month: "short",
                day: "numeric",
            });
        }
    }

    function getNotificationIcon(type: string) {
        switch (type) {
            case "like":
                return Heart;
            case "repost":
                return Repeat2;
            case "follow":
                return UserPlus;
            case "mention":
                return AtSign;
            default:
                return MessageCircle;
        }
    }

    function getNotificationColor(type: string): string {
        switch (type) {
            case "like":
                return "#ef4444";
            case "repost":
                return "#22c55e";
            case "follow":
                return "#00a6ff";
            case "mention":
                return "#f59e0b";
            default:
                return "#6b7280";
        }
    }

    function getNotificationText(notification: Notification): string {
        switch (notification.type) {
            case "like":
                return "liked your post";
            case "repost":
                return "reposted your post";
            case "follow":
                return "followed you";
            case "mention":
                return "mentioned you in a post";
            default:
                return "interacted with your content";
        }
    }

    function handleNotificationClick(notification: Notification) {
        // Mark as read (in real app, this would update the backend)
        notification.isRead = true;

        if (notification.type === "mention" && notification.thread) {
            // For mentions, go to the thread where they were mentioned
            openThreadReply(notification.thread.id);
        } else if (notification.thread) {
            // For likes/reposts, go to the thread
            openThreadReply(notification.thread.id);
        } else if (notification.type === "follow") {
            // For follows, go to the user's profile
            openUserProfile(notification.fromUser.id);
        }
    }

    function markAllAsRead() {
        const currentNotifications =
            selectedTab === "all" ? notifications : mentions;
        currentNotifications.forEach((n) => (n.isRead = true));
        // In real app, this would call an API to mark notifications as read
        console.log("Marked all notifications as read");
    }

    // Simulate real-time notifications (in real app, this would be WebSocket or SSE)
    onMount(() => {
        const interval = setInterval(() => {
            // Randomly add a new notification every 30 seconds (for demo purposes)
            if (Math.random() > 0.7) {
                const newNotification: Notification = {
                    id: `new-${Date.now()}`,
                    type: Math.random() > 0.5 ? "like" : "follow",
                    fromUser: {
                        id: `user-${Date.now()}`,
                        name: "New User",
                        username: "newuser",
                        profilePicture: "/placeholder.svg?height=40&width=40",
                    },
                    thread:
                        Math.random() > 0.5
                            ? {
                                  id: `thread-${Date.now()}`,
                                  content: "Your latest post",
                                  excerpt: "Your latest post",
                              }
                            : undefined,
                    createdAt: new Date().toISOString(),
                    isRead: false,
                };

                if (newNotification.type === "mention") {
                    mentions = [newNotification, ...mentions];
                } else {
                    notifications = [newNotification, ...notifications];
                }
            }
        }, 30000);

        return () => clearInterval(interval);
    });
</script>

<main>
    <div class="main-container hide-scrollbar">
        <!-- Header -->
        <div class="header">
            <div class="header-content">
                <h1 class="page-title themed-text">Notifications</h1>
                <button
                    class="mark-read-button transparent-button"
                    onclick={markAllAsRead}
                    title="Mark all as read"
                >
                    Mark all as read
                </button>
            </div>
        </div>

        <!-- Tabs -->
        <div class="header-tab">
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => selectTab("all")}
            >
                <span>All</span>
                {#if selectedTab === "all"}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => selectTab("mentions")}
            >
                <span>Mentions</span>
                {#if selectedTab === "mentions"}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
        </div>

        <!-- Notifications Content -->
        <div class="notifications-content">
            {#if loading}
                <!-- Loading skeleton -->
                <div class="loading-skeleton">
                    {#each Array(5) as _}
                        <div class="notification-skeleton">
                            <div class="skeleton-avatar"></div>
                            <div class="skeleton-content">
                                <div class="skeleton-line short"></div>
                                <div class="skeleton-line long"></div>
                                <div class="skeleton-line medium"></div>
                            </div>
                        </div>
                    {/each}
                </div>
            {:else if selectedTab === "all"}
                {#if notifications.length === 0}
                    <div class="empty-state">
                        <div class="empty-icon">
                            <MessageCircle size={48} />
                        </div>
                        <h3 class="themed-text">Nothing to see here — yet</h3>
                        <p class="themed-text-invert">
                            When someone likes, reposts, or follows you, you'll
                            see it here.
                        </p>
                    </div>
                {:else}
                    <div class="notifications-list">
                        {#each notifications as notification}
                            {@const SvelteComponent = getNotificationIcon(
                                notification.type
                            )}
                            <div
                                class="notification-item {notification.isRead
                                    ? 'read'
                                    : 'unread'}"
                                onclick={() =>
                                    handleNotificationClick(notification)}
                                role="button"
                                tabindex="0"
                                onkeydown={(e) =>
                                    e.key === "Enter" &&
                                    handleNotificationClick(notification)}
                            >
                                <div
                                    class="notification-icon"
                                    style="color: {getNotificationColor(
                                        notification.type
                                    )}"
                                >
                                    <SvelteComponent size={20} />
                                </div>

                                <div class="notification-content">
                                    <div class="notification-header">
                                        <img
                                            src={notification.fromUser
                                                .profilePicture ||
                                                "/placeholder.svg"}
                                            alt={"#"}
                                            class="user-avatar"
                                        />
                                        <div class="notification-text">
                                            <span class="user-name themed-text">
                                                {notification.fromUser.name}
                                                {#if notification.fromUser.isVerified}
                                                    <span class="verified-badge"
                                                        >✓</span
                                                    >
                                                {/if}
                                            </span>
                                            <span
                                                class="action-text themed-text-invert"
                                            >
                                                {getNotificationText(
                                                    notification
                                                )}
                                            </span>
                                            <span class="time-text pale-text">
                                                {formatRelativeTime(
                                                    notification.createdAt
                                                )}
                                            </span>
                                        </div>
                                    </div>

                                    {#if notification.thread}
                                        <div class="thread-preview">
                                            <p
                                                class="thread-excerpt themed-text-invert"
                                            >
                                                {notification.thread.excerpt}
                                            </p>
                                        </div>
                                    {/if}
                                </div>

                                {#if !notification.isRead}
                                    <div class="unread-indicator"></div>
                                {/if}
                            </div>
                        {/each}
                    </div>
                {/if}
            {:else if mentions.length === 0}
                <div class="empty-state">
                    <div class="empty-icon">
                        <AtSign size={48} />
                    </div>
                    <h3 class="themed-text">No mentions yet</h3>
                    <p class="themed-text-invert">
                        When someone mentions you in a post, you'll see it here.
                    </p>
                </div>
            {:else}
                <div class="notifications-list">
                    {#each mentions as notification}
                        <div
                            class="notification-item {notification.isRead
                                ? 'read'
                                : 'unread'}"
                            onclick={() =>
                                handleNotificationClick(notification)}
                            role="button"
                            tabindex="0"
                            onkeydown={(e) =>
                                e.key === "Enter" &&
                                handleNotificationClick(notification)}
                        >
                            <div
                                class="notification-icon"
                                style="color: {getNotificationColor(
                                    notification.type
                                )}"
                            >
                                <AtSign size={20} />
                            </div>

                            <div class="notification-content">
                                <div class="notification-header">
                                    <img
                                        src={notification.fromUser
                                            .profilePicture ||
                                            "/placeholder.svg"}
                                        alt={"#"}
                                        class="user-avatar"
                                    />
                                    <div class="notification-text">
                                        <span class="user-name themed-text">
                                            {notification.fromUser.name}
                                            {#if notification.fromUser.isVerified}
                                                <span class="verified-badge"
                                                    >✓</span
                                                >
                                            {/if}
                                        </span>
                                        <span
                                            class="action-text themed-text-invert"
                                        >
                                            mentioned you
                                        </span>
                                        <span class="time-text pale-text">
                                            {formatRelativeTime(
                                                notification.createdAt
                                            )}
                                        </span>
                                    </div>
                                </div>

                                {#if notification.thread}
                                    <div class="thread-preview mention-preview">
                                        <p
                                            class="thread-excerpt themed-text-invert"
                                        >
                                            {notification.thread.excerpt}
                                        </p>
                                    </div>
                                {/if}
                            </div>

                            {#if !notification.isRead}
                                <div class="unread-indicator"></div>
                            {/if}
                        </div>
                    {/each}
                </div>
            {/if}
        </div>
    </div>
</main>

<style lang="scss">
    .main-container {
        width: 36rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        position: relative;
    }

    .header {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        align-items: center;
        padding: 0 1rem;
        position: sticky;
        top: 0;
        background: inherit;
        z-index: 10;
    }

    .header-content {
        width: 100%;
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .page-title {
        font-size: 1.25rem;
        font-weight: bold;
    }

    .mark-read-button {
        font-size: 0.85rem;
        color: #00a6ff;
        padding: 0.5rem 1rem;
        border-radius: 2rem;

        &:hover {
            background-color: rgba(0, 166, 255, 0.1);
        }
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
        width: 50%;
        height: 100%;
        outline: none;
        border: none;
        cursor: pointer;
        position: relative;
        font-weight: 600;
    }

    .header-tab-marker {
        position: absolute;
        width: 4rem;
        height: 0.2rem;
        background-color: #00a6ff;
        bottom: 0;
        left: 50%;
        transform: translateX(-50%);
        border-radius: 1rem;
    }

    .notifications-content {
        width: 100%;
        min-height: calc(100vh - 6rem);
    }

    .loading-skeleton {
        padding: 1rem;
    }

    .notification-skeleton {
        display: flex;
        gap: 1rem;
        padding: 1rem 0;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .skeleton-avatar {
        width: 2.5rem;
        height: 2.5rem;
        border-radius: 50%;
        background-color: rgb(139, 145, 149);
        animation: skeleton 2s infinite;
    }

    .skeleton-content {
        flex: 1;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
    }

    .skeleton-line {
        height: 0.75rem;
        background-color: rgb(139, 145, 149);
        border-radius: 0.375rem;
        animation: skeleton 2s infinite;

        &.short {
            width: 30%;
        }

        &.medium {
            width: 60%;
        }

        &.long {
            width: 90%;
        }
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

    .empty-state {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        padding: 4rem 2rem;
        text-align: center;
    }

    .empty-icon {
        color: #666;
        margin-bottom: 1rem;
    }

    .empty-state h3 {
        font-size: 1.5rem;
        font-weight: bold;
        margin: 0 0 0.5rem 0;
    }

    .empty-state p {
        font-size: 0.95rem;
        margin: 0;
        max-width: 24rem;
        line-height: 1.4;
    }

    .notifications-list {
        display: flex;
        flex-direction: column;
    }

    .notification-item {
        display: flex;
        align-items: flex-start;
        gap: 1rem;
        padding: 1rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        cursor: pointer;
        transition: background-color 0.2s;
        position: relative;

        &:hover {
            background-color: rgba(255, 255, 255, 0.02);
        }

        &.unread {
            background-color: rgba(0, 166, 255, 0.03);
        }
    }

    .notification-icon {
        flex-shrink: 0;
        margin-top: 0.25rem;
    }

    .notification-content {
        flex: 1;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
    }

    .notification-header {
        display: flex;
        align-items: flex-start;
        gap: 0.75rem;
    }

    .user-avatar {
        width: 2.5rem;
        height: 2.5rem;
        border-radius: 50%;
        flex-shrink: 0;
    }

    .notification-text {
        display: flex;
        flex-direction: column;
        gap: 0.25rem;
    }

    .user-name {
        font-weight: 600;
        font-size: 0.95rem;
        display: flex;
        align-items: center;
        gap: 0.25rem;
    }

    .verified-badge {
        color: #00a6ff;
        font-size: 0.8rem;
    }

    .action-text {
        font-size: 0.9rem;
    }

    .time-text {
        font-size: 0.8rem;
    }

    .thread-preview {
        margin-top: 0.5rem;
        padding: 0.75rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        background-color: rgba(255, 255, 255, 0.01);

        &.mention-preview {
            border-left: 3px solid #f59e0b;
        }
    }

    .thread-excerpt {
        margin: 0;
        font-size: 0.9rem;
        line-height: 1.4;
    }

    .unread-indicator {
        position: absolute;
        top: 1rem;
        right: 1rem;
        width: 0.5rem;
        height: 0.5rem;
        background-color: #00a6ff;
        border-radius: 50%;
    }

    @media (max-width: 768px) {
        .main-container {
            width: 100%;
        }

        .header {
            padding: 0 0.5rem;
        }

        .notification-item {
            padding: 0.75rem 0.5rem;
        }

        .notification-header {
            gap: 0.5rem;
        }

        .user-avatar {
            width: 2rem;
            height: 2rem;
        }

        .empty-state {
            padding: 3rem 1rem;
        }
    }
</style>
