<script lang="ts">
    import {
        ArrowLeft,
        Bookmark,
        Heart,
        MessageCircle,
        MoreVertical,
        Repeat2,
        UserRound,
    } from "lucide-svelte";
    import {
        getUserByToken,
        getUserById,
        type GetUserByTokenResponse,
        getFollowers,
    } from "../lib/users";
    import {
        getCommunity,
        listCommunityMembers,
        requestToJoinCommunity,
        updateMemberRole,
        listJoinRequests,
        updateJoinRequest,
        type Community,
    } from "../lib/communities";
    import { onMount } from "svelte";
    import {
        bookmarkThread,
        castPollVote,
        createRepost,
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

    const { communityId, openThreadReply, openUserProfile, openHashtagExplore } = $props<{
        communityId: string;
        openThreadReply: (threadId: string) => void;
        openUserProfile: (userId: string) => void;
        openHashtagExplore: (hashtag: string) => void;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);
    let community = $state<Community | null>(null);
    let error = $state<string | null>(null);
    let isOwner = $state(false);
    let manageMembersAuthorized = $state(false);

    let isModalOpen = $state(false);
    let selectedRole = $state<"MODERATOR" | "MEMBER">("MEMBER");
    let allMembers = $state<
        {
            userId: string;
            username: string;
            role: string;
            joinedAt: any;
            profilePictureUrl: string;
            name: string;
        }[]
    >([]);
    let members = $state<
        {
            userId: string;
            username: string;
            role: string;
            joinedAt: any;
            profilePictureUrl: string;
            name: string;
        }[]
    >([]);
    let joinRequests = $state<any[]>([]);
    let currentPage = $state(1);
    let joinRequestsPage = $state(1);
    let pageSize = $state(25);
    let joinRequestsPageSize = $state(25);
    let pageSizes = [25, 30, 35];
    let totalPages = $state(1);
    let joinRequestsTotalPages = $state(1);
    let loadingMembers = $state(false);
    let loadingJoinRequests = $state(false);
    let errorMembers = $state<string | null>(null);
    let errorJoinRequests = $state<string | null>(null);
    let searchQuery = $state("");
    let joinRequestsSearchQuery = $state("");

    // New state for top members
    let topMembers = $state<
        {
            userId: string;
            username: string;
            name: string;
            profilePictureUrl: string;
            followerCount: number;
        }[]
    >([]);
    let loadingTopMembers = $state(false);
    let errorTopMembers = $state<string | null>(null);

    let selectedCommunityTab = $state(1);

    onMount(async () => {
        try {
            userData = await getUserByToken();
            if (!userData) throw new Error("User not authenticated");

            const response = await getCommunity(
                communityId,
                userData.userId.toString()
            );
            community = response.community;

            const ownerResponse = await listCommunityMembers(
                communityId,
                "OWNER",
                1,
                25
            );
            const owner = ownerResponse.members?.[0];
            if (owner && userData.userId.toString() === owner.userId) {
                isOwner = true;
                manageMembersAuthorized = true;
            }

            const moderatorResponse = await listCommunityMembers(
                communityId,
                "MODERATOR",
                1,
                35
            );

            moderatorResponse.members.forEach((member) => {
                if (member.userId === userData?.userId.toString()) {
                    manageMembersAuthorized = true;
                }
            });

            // Fetch top members initially if on "Top" tab
            if (selectedCommunityTab === 1) {
                await fetchTopMembers();
            }
        } catch (err) {
            error =
                err instanceof Error ? err.message : "Failed to load community";
            console.error("Error fetching community:", error);
        }
    });

    async function fetchTopMembers() {
        if (!communityId || !userData?.userId) return;
        loadingTopMembers = true;
        errorTopMembers = null;
        try {
            // Fetch all members with a high page_size
            const roles = ["OWNER", "MODERATOR", "MEMBER"];
            let allMembers: {
                userId: string;
                username: string;
                role: string;
                joinedAt: any;
            }[] = [];

            console.log("Fetching every community member..");

            const response = await listCommunityMembers(
                communityId,
                undefined,
                1,
                35 // High page_size to get all members
            );
            allMembers = [...allMembers, ...(response.members || [])];

            console.log("Fetched every community member:", allMembers);

            // Remove duplicates (if any) by userId
            const uniqueMembers = Array.from(
                new Map(allMembers.map((m) => [m.userId, m])).values()
            );

            if (uniqueMembers.length === 0) {
                topMembers = [];
                return;
            }

            // Fetch user profiles
            const memberIds = uniqueMembers.map((m) => m.userId);
            const memberDetails = await Promise.all(
                memberIds.map((id) =>
                    getUserById(id.toString()).catch((err) => {
                        console.error(`Failed to fetch user ${id}:`, err);
                        return null;
                    })
                )
            );

            let followers: Map<string, number> = new Map();
            uniqueMembers.forEach(async (member) => {
                let response = await getFollowers(member.userId);
                if (response) followers.set(member.userId, response.length);
            });

            // Combine member data with profile details and sort by followerCount
            topMembers = uniqueMembers
                .map((member, index) => {
                    const userDetail = memberDetails[index];
                    if (!userDetail) return null;

                    return {
                        userId: member.userId,
                        username: userDetail.username || member.username,
                        name: userDetail.name || member.username,
                        profilePictureUrl: userDetail.profilePictureUrl || "",
                        followerCount: followers.get(member.userId) || 0, // Adjust if field name differs
                    };
                })
                .filter((m): m is NonNullable<typeof m> => m !== null)
                .sort((a, b) => b.followerCount - a.followerCount)
                .slice(0, 3); // Take top 3
        } catch (err) {
            errorTopMembers = "Failed to load top members";
            console.error("Error fetching top members:", err);
        } finally {
            loadingTopMembers = false;
        }
    }

    async function fetchMembers(
        page: number = currentPage,
        size: number = pageSize
    ) {
        if (!communityId || !userData?.userId) return;
        loadingMembers = true;
        errorMembers = null;
        try {
            const response = await listCommunityMembers(
                communityId,
                selectedRole,
                page,
                size
            );
            const initialMembers = response.members || [];
            const memberIds = initialMembers.map((m) => m.userId);
            if (memberIds.length !== 0) {
                const memberDetails = await Promise.all(
                    memberIds.map((id) => getUserById(id.toString()))
                );
                allMembers = initialMembers.map((member) => {
                    const userDetail = memberDetails.find(
                        (d) => d.userId.toString() === member.userId
                    );
                    return {
                        ...member,
                        profilePictureUrl: userDetail?.profilePictureUrl || "",
                        name: userDetail?.name || member.username,
                    };
                });
                totalPages = response.pagination.total_pages;
                console.log("TOTAL PAGES IN MEMBERS LIST:", totalPages);
                applyFilter(searchQuery);
            }
        } catch (err) {
            errorMembers = "No members found";
            console.error("Error fetching members:", errorMembers);
        } finally {
            loadingMembers = false;
        }
    }

    async function fetchJoinRequests(
        page: number = joinRequestsPage,
        size: number = joinRequestsPageSize,
        query: string = joinRequestsSearchQuery
    ) {
        if (!communityId || !userData?.userId) return;
        loadingJoinRequests = true;
        errorJoinRequests = null;
        try {
            const response = await listJoinRequests(communityId, page, size);
            const joinRequestIds = response.joinRequests.map((jr) => jr.userId);
            const userDetails = await Promise.all(
                joinRequestIds.map((id) => getUserById(id.toString()))
            );
            joinRequests = response.joinRequests.map((jr) => {
                const userDetail = userDetails.find(
                    (d) => d.userId.toString() === jr.userId
                );
                return {
                    ...jr,
                    username: userDetail?.username || "",
                    name: userDetail?.name || "",
                    profilePictureUrl: userDetail?.profilePictureUrl || "",
                };
            });
            console.log("LIST COMMUNITY JOIN REQUESTS RESPONSE:", response);
            joinRequestsTotalPages = response.pagination.total_pages;
            applyJoinRequestsFilter(query);
        } catch (err) {
            errorJoinRequests = "No join requests found";
            console.error("Error fetching join requests:", errorJoinRequests);
        } finally {
            loadingJoinRequests = false;
        }
    }

    function applyFilter(query: string) {
        if (!query) {
            members = [...allMembers];
        } else {
            const lowerCaseQuery = query.toLowerCase();
            members = allMembers.filter(
                (member) =>
                    member.name?.toLowerCase().includes(lowerCaseQuery) ||
                    member.username?.toLowerCase().includes(lowerCaseQuery)
            );
        }
    }

    function applyJoinRequestsFilter(query: string) {
        if (!query) {
            joinRequests = joinRequests.sort((a, b) => {
                if (a.status === "PENDING" && b.status !== "PENDING") return -1;
                if (a.status !== "PENDING" && b.status === "PENDING") return 1;
                return 0;
            });
        } else {
            const lowerCaseQuery = query.toLowerCase();
            joinRequests = joinRequests
                .filter(
                    (jr) =>
                        jr.name?.toLowerCase().includes(lowerCaseQuery) ||
                        jr.username?.toLowerCase().includes(lowerCaseQuery)
                )
                .sort((a, b) => {
                    if (a.status === "PENDING" && b.status !== "PENDING")
                        return -1;
                    if (a.status !== "PENDING" && b.status === "PENDING")
                        return 1;
                    return 0;
                });
        }
    }

    $effect(() => {
        applyFilter(searchQuery);
        applyJoinRequestsFilter(joinRequestsSearchQuery);
        // Fetch top members when switching to "Top" tab
        if (selectedCommunityTab === 1) {
            fetchTopMembers();
        }
    });

    function openModal() {
        isModalOpen = true;
        fetchMembers();
    }

    function closeModal() {
        isModalOpen = false;
        searchQuery = "";
    }

    function changePage(page: number) {
        currentPage = page;
        fetchMembers(page, pageSize);
    }

    function changeJoinRequestsPage(page: number) {
        joinRequestsPage = page;
        fetchJoinRequests(page, joinRequestsPageSize);
    }

    function updatePageSize(size: number) {
        pageSize = size;
        fetchMembers(currentPage, size);
    }

    function updateJoinRequestsPageSize(size: number) {
        joinRequestsPageSize = size;
        fetchJoinRequests(joinRequestsPage, size);
    }

    function switchRole(role: "MODERATOR" | "MEMBER") {
        selectedRole = role;
        currentPage = 1;
        fetchMembers(1, pageSize);
    }

    async function handleRequestToJoin(communityId: string) {
        try {
            if (!userData) {
                console.error("User not authenticated?");
                return;
            }
            await requestToJoinCommunity(
                communityId,
                userData.userId.toString()
            );
            if (community) community.userStatus.isPending = true;
            await getCommunity(communityId, userData.userId.toString());
        } catch (error) {
            console.error("Request to join error:", error);
        }
    }

    async function updateRole(
        memberId: string,
        newRole: "MODERATOR" | "MEMBER"
    ) {
        if (!communityId || !userData?.userId || !isOwner) return;
        try {
            await updateMemberRole(communityId, memberId, newRole);
            fetchMembers(currentPage, pageSize);
        } catch (error) {
            console.error("Failed to update role:", error);
        }
    }

    async function handleJoinRequestAction(
        joinRequestId: string,
        status: "APPROVED" | "REJECTED"
    ) {
        try {
            await updateJoinRequest(communityId, joinRequestId, status);
            fetchJoinRequests(joinRequestsPage, joinRequestsPageSize);
            if (community)
                await getCommunity(communityId, userData!.userId.toString());
        } catch (error) {
            console.error(
                `Failed to ${status.toLowerCase()} join request:`,
                error
            );
        }
    }

    let creatorName = $state<string | null>(null);
    let moderators = $state<
        {
            userId: string;
            username: string;
            name: string;
            profilePictureUrl: string;
        }[]
    >([]);
    let loadingAbout = $state(false);
    let errorAbout = $state<string | null>(null);

    $effect(() => {
        if (selectedCommunityTab === 4 && community && userData?.userId) {
            async function fetchAboutData() {
                loadingAbout = true;
                errorAbout = null;
                console.log(
                    "Fetching about data for community:",
                    community?.id
                );
                try {
                    const creator = community
                        ? await getUserById(community.creatorId)
                        : null;
                    console.log("Creator fetched:", creator);
                    creatorName = creator ? creator.username : "Unknown";

                    const moderatorResponse = await listCommunityMembers(
                        communityId,
                        "MODERATOR",
                        1,
                        50
                    );

                    console.log("Moderator response:", moderatorResponse);
                    if (
                        moderatorResponse.members &&
                        moderatorResponse.members.length > 0
                    ) {
                        const moderatorIds = moderatorResponse.members.map(
                            (m) => m.userId
                        );
                        const moderatorDetails = await Promise.all(
                            moderatorIds.map((id) => getUserById(id))
                        );
                        moderators = moderatorResponse.members.map(
                            (member, index) => ({
                                userId: member.userId,
                                username:
                                    moderatorDetails[index]?.username ||
                                    member.username,
                                name:
                                    moderatorDetails[index]?.name ||
                                    member.username,
                                profilePictureUrl:
                                    moderatorDetails[index]
                                        ?.profilePictureUrl || "",
                            })
                        );
                    } else {
                        moderators = []; // Explicitly set to empty array if no moderators
                    }
                } catch (err) {
                    errorAbout = "Failed to load community details";
                    console.error("Error fetching about data:", err);
                } finally {
                    loadingAbout = false;
                }
            }
            fetchAboutData();
        }
    });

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

            if (selectedCommunityTab === 1) {
                sortBy = "like_count"; // Sort by likes for "Top" tab
                sortOrder = "DESC";
            } else if (
                selectedCommunityTab === 2 ||
                selectedCommunityTab === 3
            ) {
                sortBy = "created_at"; // Sort by creation date for "Latest" and "Media" tabs
                sortOrder = "DESC";
            }

            const response: GetThreadsResponse = await getThreads({
                userId: userData.userId.toString(),
                pageSize: 10,
                nextPageToken: nextToken,
                userIds: undefined,
                communityId: communityId,
                sortBy,
                sortOrder,
            });

            const newThreads = response.threads;

            if (nextToken) {
                threads = [...threads, ...newThreads];
            } else {
                threads = newThreads;
            }
            nextPageToken = response.nextPageToken || "";
            loading = false;

            // Extract media URLs with thread IDs for "Media" tab
            if (selectedCommunityTab === 3) {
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
        selectedCommunityTab; // Reference to trigger effect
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
            {#if community}
                <div>{community.name}</div>
            {/if}
        </div>
        {#if community}
            <div class="content">
                {#if community.bannerUrl}
                    <img
                        src={community.bannerUrl}
                        alt="Community Banner"
                        class="community-banner"
                    />
                {/if}
                {#if community.iconUrl}
                    <img
                        src={community.iconUrl}
                        alt="Community Icon"
                        class="community-icon"
                    />
                {/if}
                <div class="community-details">
                    <div class="community-details-header">
                        <div>
                            <h2>{community.name}</h2>
                        </div>
                        <div
                            class="community-members"
                            role="button"
                            tabindex="0"
                            onclick={openModal}
                            onkeypress={(e) => e.key === "Enter" && openModal()}
                        >
                            <UserRound size={20} />
                            <div>{community.memberCount} Members</div>
                        </div>
                    </div>
                    <div class="categories">
                        {#each community.categories as category}
                            <span class="category-tag">{category.name}</span>
                        {/each}
                    </div>
                    <p>{community.description}</p>
                    {#if !community.userStatus.isMember && !community.userStatus.isPending}
                        <button
                            class="blue-button"
                            onclick={(event) => {
                                event.stopPropagation();
                                handleRequestToJoin(community!.id);
                            }}
                            style="width: 10rem;"
                        >
                            Request to Join
                        </button>
                    {:else if isOwner}
                        <p class="pale-text">You are The Owner</p>
                    {:else if community.userStatus.isPending}
                        <p class="pale-text">Membership Pending Approval</p>
                    {:else if community.userStatus.isMember}
                        <p class="pale-text">You Are a Member</p>
                    {/if}
                </div>
            </div>
        {:else}
            <div class="not-found">Community not found</div>
        {/if}

        {#if isModalOpen}
            <div
                class="modal-overlay"
                onclick={closeModal}
                role="button"
                tabindex="0"
                onkeypress={(e) => e.key === "Enter" && closeModal()}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-content">
                    <h2>Community Members</h2>
                    <div>
                        <input
                            class="input-bar search-bar"
                            type="text"
                            placeholder="Search by name or username..."
                            bind:value={searchQuery}
                        />
                    </div>
                    <div class="tab-selection">
                        <button
                            class="tab-button themed-background themed-text themed-hover"
                            class:active={selectedRole === "MEMBER"}
                            onclick={() => switchRole("MEMBER")}
                        >
                            Members
                        </button>
                        <button
                            class="tab-button themed-background themed-text themed-hover"
                            class:active={selectedRole === "MODERATOR"}
                            onclick={() => switchRole("MODERATOR")}
                        >
                            Moderators
                        </button>
                    </div>
                    {#if loadingMembers}
                        <p>Loading members...</p>
                    {:else if errorMembers}
                        <p class="error pale-text">{errorMembers}</p>
                    {:else if members.length === 0}
                        <p>None found</p>
                    {:else}
                        <div class="member-list">
                            {#each members as member}
                                <div class="member-item">
                                    {#if member.profilePictureUrl}
                                        <button
                                            class="member-icon"
                                            style="all: unset; cursor: pointer;"
                                            onclick={(event) => {
                                                event.stopPropagation();
                                                openUserProfile(member.userId);
                                            }}
                                        >
                                            <img
                                                src={member.profilePictureUrl}
                                                alt={member.name}
                                                class="member-icon"
                                            />
                                        </button>
                                    {/if}
                                    <span>{member.name || member.username}</span
                                    >
                                    {#if isOwner && member.userId !== userData?.userId.toString()}
                                        <button
                                            class="button"
                                            onclick={() =>
                                                updateRole(
                                                    member.userId,
                                                    selectedRole === "MODERATOR"
                                                        ? "MEMBER"
                                                        : "MODERATOR"
                                                )}
                                        >
                                            {selectedRole === "MODERATOR"
                                                ? "Demote to Member"
                                                : "Promote to Moderator"}
                                        </button>
                                    {/if}
                                </div>
                            {/each}
                        </div>
                        <div class="pagination">
                            <select
                                bind:value={pageSize}
                                onchange={() => updatePageSize(pageSize)}
                            >
                                {#each pageSizes as size}
                                    <option value={size}>{size} per page</option
                                    >
                                {/each}
                            </select>
                            <button
                                class="button"
                                onclick={() => changePage(currentPage - 1)}
                                disabled={currentPage <= 1}
                            >
                                Previous
                            </button>
                            <span>Page {currentPage} of {totalPages}</span>
                            <button
                                class="button"
                                onclick={() => changePage(currentPage + 1)}
                                disabled={currentPage >= totalPages}
                            >
                                Next
                            </button>
                        </div>
                    {/if}
                    <div class="modal-actions">
                        <button
                            type="button"
                            class="button"
                            onclick={closeModal}>Close</button
                        >
                    </div>
                </div>
            </div>
        {/if}

        <div class="community-tab">
            <button
                class="community-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedCommunityTab !== 1) selectedCommunityTab = 1;
                }}
            >
                <span>Top</span>
                {#if selectedCommunityTab === 1}
                    <div class="community-tab-marker"></div>
                {/if}
            </button>
            <button
                class="community-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedCommunityTab !== 2) selectedCommunityTab = 2;
                }}
            >
                <span>Latest</span>
                {#if selectedCommunityTab === 2}
                    <div class="community-tab-marker"></div>
                {/if}
            </button>
            <button
                class="community-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedCommunityTab !== 3) selectedCommunityTab = 3;
                }}
            >
                <span>Media</span>
                {#if selectedCommunityTab === 3}
                    <div class="community-tab-marker"></div>
                {/if}
            </button>
            <button
                class="community-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedCommunityTab !== 4) selectedCommunityTab = 4;
                }}
            >
                <span>About</span>
                {#if selectedCommunityTab === 4}
                    <div class="community-tab-marker"></div>
                {/if}
            </button>
            <button
                class={"community-tab-button themed-background themed-text" +
                    (manageMembersAuthorized ? " themed-hover" : "")}
                onclick={async () => {
                    if (selectedCommunityTab !== 5) selectedCommunityTab = 5;
                    await fetchJoinRequests();
                }}
                disabled={!manageMembersAuthorized}
            >
                <span class={manageMembersAuthorized ? "" : "pale-text"}
                    >Members</span
                >
                {#if selectedCommunityTab === 5}
                    <div class="community-tab-marker"></div>
                {/if}
            </button>
        </div>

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

        {#if selectedCommunityTab === 1}
            <div class="top-members-content">
                <h2>Top Members</h2>
                {#if loadingTopMembers}
                    <p>Loading top members...</p>
                {:else if errorTopMembers}
                    <p class="error pale-text">{errorTopMembers}</p>
                {:else if topMembers.length === 0}
                    <p>No members found</p>
                {:else}
                    <div class="member-list">
                        {#each topMembers as member}
                            <div class="member-item">
                                {#if member.profilePictureUrl}
                                    <button
                                        style="all: unset; cursor: pointer;"
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            openUserProfile(member.userId);
                                        }}
                                    >
                                        <img
                                            src={member.profilePictureUrl}
                                            alt={member.name}
                                            class="member-icon"
                                        />
                                    </button>
                                {/if}
                                <div class="member-info">
                                    <span class="member-name"
                                        >{member.name || member.username}</span
                                    >
                                    <span class="member-username pale-text"
                                        >@{member.username}</span
                                    >
                                    <span class="member-followers pale-text"
                                        >{member.followerCount} followers</span
                                    >
                                </div>
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>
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

        {#if selectedCommunityTab === 2}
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

        {#if selectedCommunityTab === 4}
            <div class="about-content">
                {#if loadingAbout}
                    <p>Loading community details...</p>
                {:else if errorAbout}
                    <p class="error pale-text">{errorAbout}</p>
                {:else if community}
                    <div class="about-section">
                        <h3>Creator</h3>
                        <p>{creatorName || "Unknown"}</p>
                    </div>
                    <div class="about-section">
                        <h3>Creation Date</h3>
                        <p>
                            {new Date(community.createdAt).toLocaleDateString(
                                "en-US",
                                {
                                    month: "short",
                                    day: "numeric",
                                }
                            )}
                        </p>
                    </div>
                    <div class="about-section">
                        <h3>Community Rules</h3>
                        {#if community.rules}
                            <p>{community.rules}</p>
                        {:else}
                            <p class="pale-text">No rules specified.</p>
                        {/if}
                    </div>
                    <div class="about-section">
                        <h3>Moderators</h3>
                        {#if moderators.length === 0}
                            <p class="pale-text">No moderators found.</p>
                        {:else}
                            <ul class="moderator-list">
                                {#each moderators as moderator}
                                    <li>
                                        <button
                                            class="moderator-link"
                                            onclick={(event) => {
                                                event.stopPropagation();
                                                openUserProfile(
                                                    moderator.userId
                                                );
                                            }}
                                        >
                                            {#if moderator.profilePictureUrl}
                                                <img
                                                    src={moderator.profilePictureUrl}
                                                    alt={moderator.name}
                                                    class="moderator-icon"
                                                />
                                            {/if}
                                            <span
                                                >{moderator.name ||
                                                    moderator.username}</span
                                            >
                                        </button>
                                    </li>
                                {/each}
                            </ul>
                        {/if}
                    </div>
                {:else}
                    <p class="pale-text">Community not found.</p>
                {/if}
            </div>
        {/if}

        {#if selectedCommunityTab === 5}
            <div>
                <div class="manage-members-content">
                    <h2>Join Requests</h2>
                    <div class="manage-members-list">
                        {#if loadingJoinRequests}
                            <p>Loading join requests...</p>
                        {:else if errorJoinRequests}
                            <p class="error pale-text">{errorJoinRequests}</p>
                        {:else if joinRequests.filter((req) => req.status !== "APPROVED").length === 0}
                            <p>No join requests found</p>
                        {:else}
                            <div class="member-list">
                                {#each joinRequests as jr (jr.id)}
                                    {#if jr.status !== "APPROVED"}
                                        <div class="member-item">
                                            <div class="member-item-data">
                                                {#if jr.profilePictureUrl}
                                                    <img
                                                        src={jr.profilePictureUrl}
                                                        alt=""
                                                        class="member-icon"
                                                    />
                                                {/if}
                                                <span
                                                    >{jr.name ||
                                                        jr.username}</span
                                                >
                                            </div>
                                            <div class="member-item-status">
                                                <span class="status"
                                                    >{jr.status}</span
                                                >
                                                <span class="joined-at"
                                                    >{new Date(
                                                        jr.requestedAt.seconds *
                                                            1000 +
                                                            jr.requestedAt
                                                                .nanos /
                                                                1000000
                                                    ).toLocaleDateString()}</span
                                                >
                                            </div>
                                            <div class="join-request-options">
                                                {#if jr.status === "PENDING"}
                                                    <button
                                                        class="blue-button"
                                                        onclick={() =>
                                                            handleJoinRequestAction(
                                                                jr.id,
                                                                "APPROVED"
                                                            )}
                                                    >
                                                        Approve
                                                    </button>
                                                    <button
                                                        class="blue-button"
                                                        onclick={() =>
                                                            handleJoinRequestAction(
                                                                jr.id,
                                                                "REJECTED"
                                                            )}
                                                    >
                                                        Reject
                                                    </button>
                                                {/if}
                                            </div>
                                        </div>
                                    {/if}
                                {/each}
                            </div>
                            <div class="pagination">
                                <select
                                    bind:value={joinRequestsPageSize}
                                    onchange={() =>
                                        updateJoinRequestsPageSize(
                                            joinRequestsPageSize
                                        )}
                                >
                                    {#each pageSizes as size}
                                        <option value={size}
                                            >{size} per page</option
                                        >
                                    {/each}
                                </select>
                                <button
                                    class="button"
                                    onclick={() =>
                                        changeJoinRequestsPage(
                                            joinRequestsPage - 1
                                        )}
                                    disabled={joinRequestsPage <= 1}
                                >
                                    Previous
                                </button>
                                <span
                                    >Page {joinRequestsPage} of {joinRequestsTotalPages}</span
                                >
                                <button
                                    class="button"
                                    onclick={() =>
                                        changeJoinRequestsPage(
                                            joinRequestsPage + 1
                                        )}
                                    disabled={joinRequestsPage >=
                                        joinRequestsTotalPages}
                                >
                                    Next
                                </button>
                            </div>
                        {/if}
                    </div>
                </div>
            </div>
        {/if}

        {#if selectedCommunityTab === 3}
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

    .modal-content h2 {
        margin-bottom: 1rem;
        font-size: 1.25rem;
        font-weight: 600;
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

    .search-bar {
        width: 10rem;
        margin-bottom: 1rem;
        padding-left: 0.5rem;
    }

    .community-icon {
        width: 10rem;
        border-radius: 50%;
        position: absolute;
        z-index: 10;
        left: 1rem;
        top: 7rem;
        border: 1px solid rgb(47, 51, 54);
    }

    .community-banner {
        width: 99.9%;
        height: 15.38rem;
        object-fit: cover;
    }

    .community-details {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        padding: 1.5rem 1rem;
        margin-top: 0.3rem;
        gap: 0.5rem;
    }

    .community-details-header {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
    }

    .community-members {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 0.2rem;
        cursor: pointer;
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

    .manage-members-content {
        width: 100%;
        padding: 1rem 1rem;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
    }

    .manage-members-list {
        width: 100%;
        padding: 1rem;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
    }

    .search-bar {
        width: 80%;
    }

    .tab-selection {
        display: flex;
        gap: 0.5rem;
        margin-bottom: 1rem;
    }

    .tab-button {
        padding: 0.5rem 1rem;
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        background-color: #e0e0e0;
    }

    .tab-button.active {
        background-color: #00a6ff;
        color: white;
    }

    .member-list {
        overflow-y: auto;
        margin-bottom: 1rem;
        width: 100%;
        padding: 0.5rem 0;
    }

    .member-item {
        display: flex;
        justify-content: center;
        align-items: center;
        padding: 0.5rem 0;
        gap: 0.4rem;
    }

    .member-icon {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        margin-right: 0.5rem;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .joined-at,
    .status {
        font-size: 0.9rem;
        color: #666;
    }

    .pagination {
        display: flex;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .pagination select {
        padding: 0.25rem;
        border: 1px solid #ccc;
        border-radius: 0.25rem;
    }

    .pagination button:disabled {
        cursor: not-allowed;
        opacity: 0.5;
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
        margin-top: 1rem;
    }

    .member-item-data {
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: center;
        gap: 0.5rem;
        width: 9rem;
    }

    .member-item-status {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 0.3rem;
    }

    .join-request-options {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 0.2rem;
    }

    .blue-button {
        background-color: #00a6ff;
        color: white;
        border: none;
        padding: 0.25rem 0.5rem;
        border-radius: 0.25rem;
        cursor: pointer;
    }

    .blue-button:hover {
        background-color: #0088cc;
    }

    .blue-button:disabled {
        background-color: #cccccc;
        cursor: not-allowed;
    }

    .not-found {
        width: 100%;
        padding: 1rem 0;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .community-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .community-tab-button {
        width: 19.93%;
        height: 100%;
        outline: none;
        border: none;
        cursor: pointer;
        position: relative;
    }

    .community-tab-button:disabled {
        width: 19.93%;
        height: 100%;
        outline: none;
        border: none;
        cursor: default;
        position: relative;
    }

    .community-tab-marker {
        position: absolute;
        width: 2rem;
        height: 0.2rem;
        background-color: #00a6ff;
        bottom: 0;
        left: 36%;
        border-radius: 1rem;
    }

    .top-members-content {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 1rem 0;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .about-content {
        padding: 1rem;
        display: flex;
        flex-direction: column;
        gap: 1.5rem;
    }

    .about-section {
        display: flex;
        flex-direction: column;
        gap: 0.5rem;

        h3 {
            font-size: 1.1rem;
            font-weight: 600;
            margin: 0;
        }

        p {
            margin: 0;
            font-size: 0.95rem;
            line-height: 1.4;
        }
    }

    .moderator-list {
        list-style: none;
        padding: 0;
        margin: 0;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;

        li {
            display: flex;
            align-items: center;
        }
    }

    .moderator-link {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        background: none;
        border: none;
        cursor: pointer;
        font-size: 0.95rem;
        color: inherit;
        text-decoration: none;

        &:hover {
            text-decoration: underline;
        }
    }

    .moderator-icon {
        width: 1.5rem;
        height: 1.5rem;
        border-radius: 50%;
        object-fit: cover;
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

    .repost-button {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: end;
        align-items: center;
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
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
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
