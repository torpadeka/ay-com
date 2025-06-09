<script lang="ts">
    import { ArrowLeft, UserRound } from "lucide-svelte";
    import {
        getUserByToken,
        getUserById,
        type GetUserByTokenResponse,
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

    const { communityId, openThreadReply, openUserProfile } = $props<{
        communityId: string;
        openThreadReply: (threadId: string) => void;
        openUserProfile: (userId: string) => void;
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
        } catch (err) {
            error =
                err instanceof Error ? err.message : "Failed to load community";
            console.error("Error fetching community:", error);
        }
    });

    async function fetchMembers(
        page: number = currentPage,
        size: number = pageSize,
        query: string = searchQuery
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
        if (!communityId || !userData?.userId || !isOwner) return;
        loadingJoinRequests = true;
        errorJoinRequests = null;
        try {
            const response = await listJoinRequests(communityId, page, size);
            console.log("RAW JOIN REQUESTS RESPONSE:", response);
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
        if (!isOwner) return;
        try {
            await updateJoinRequest(communityId, joinRequestId, status);
            fetchJoinRequests(joinRequestsPage, joinRequestsPageSize); // Refresh join requests
            if (community)
                await getCommunity(communityId, userData!.userId.toString()); // Refresh community data
        } catch (error) {
            console.error(
                `Failed to ${status.toLowerCase()} join request:`,
                error
            );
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
                                            {console.log(
                                                "ROLE" + member.role + "."
                                            )}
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
                                                {#if isOwner && jr.status === "PENDING"}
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
        max-height: 20rem;
        overflow-y: auto;
        margin-bottom: 1rem;
        width: 100%;
    }

    .member-item {
        display: flex;
        justify-content: center;
        align-items: center;
        padding: 0.5rem;
        gap: 1rem;
    }

    .member-icon {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        margin-right: 0.5rem;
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
</style>
