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
        type Community,
    } from "../lib/communities";
    import { onMount } from "svelte";

    const { communityId, openThreadReply } = $props<{
        communityId: string;
        openThreadReply: (threadId: string) => void;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);
    let community = $state<Community | null>(null);
    let error = $state<string | null>(null);
    let isOwner = $state(false);

    let isModalOpen = $state(false);
    let selectedRole = $state<"MODERATOR" | "MEMBER">("MEMBER");
    let allMembers = $state<
        {
            id: string;
            username: string;
            role: string;
            joinedAt: string;
            profilePictureUrl: string;
            name: string;
        }[]
    >([]); // Store all unfiltered members
    let members = $state<
        {
            id: string;
            username: string;
            role: string;
            joinedAt: string;
            profilePictureUrl: string;
            name: string;
        }[]
    >([]); // Filtered members
    let currentPage = $state(1);
    let pageSize = $state(25);
    let pageSizes = [25, 30, 35];
    let totalPages = $state(1);
    let loadingMembers = $state(false);
    let errorMembers = $state<string | null>(null);
    let searchQuery = $state("");

    onMount(async () => {
        try {
            userData = await getUserByToken();
            if (!userData) throw new Error("User not authenticated");

            const response = await getCommunity(communityId);
            console.log("Fetched Community in Community Detail:", response);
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
            }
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
            console.log("List Members Response", response);
            const initialMembers = response.members || [];
            const memberIds = initialMembers.map((m) => m.userId);
            console.log("Members", memberIds);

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
                // Apply initial filter
                applyFilter(searchQuery);
            }
        } catch (err) {
            errorMembers = "No members found";
            console.error("Error fetching members:", errorMembers);
        } finally {
            loadingMembers = false;
        }
    }

    function applyFilter(query: string) {
        if (!query) {
            members = [...allMembers]; // Show all members if no query
        } else {
            const lowerCaseQuery = query.toLowerCase();
            members = allMembers.filter(
                (member) =>
                    member.name?.toLowerCase().includes(lowerCaseQuery) ||
                    member.username?.toLowerCase().includes(lowerCaseQuery)
            );
        }
    }

    $effect(() => {
        applyFilter(searchQuery); // Reapply filter whenever searchQuery changes
    });

    function openModal() {
        isModalOpen = true;
        fetchMembers();
    }

    function closeModal() {
        isModalOpen = false;
        searchQuery = ""; // Reset search query when closing modal
    }

    function changePage(page: number) {
        currentPage = page;
        fetchMembers(page, pageSize);
    }

    function updatePageSize(size: number) {
        pageSize = size;
        fetchMembers(currentPage, size);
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
            getCommunity(communityId);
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
            fetchMembers(currentPage, pageSize); // Refresh members list
        } catch (error) {
            console.error("Failed to update role:", error);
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
                            <div>{community.memberCount}</div>
                        </div>
                    </div>
                    <div class="categories">
                        {#each community.categories as category}
                            <span class="category-tag">{category.name}</span>
                        {/each}
                    </div>
                    <p>{community.description}</p>
                    <p class="pale-text">
                        {isOwner ? "You Are the Owner" : ""}
                        {!isOwner &&
                        community.userStatus &&
                        community.userStatus.isMember
                            ? "You Are a Member"
                            : ""}
                        {!isOwner &&
                        community.userStatus &&
                        community.userStatus.isMember
                            ? "Membership Pending Approval"
                            : ""}
                    </p>
                    {#if !community.userStatus || (!community.userStatus.isMember && !community.userStatus.isPending)}
                        <button
                            class="blue-button"
                            aria-label="Request Join Community"
                            onclick={(event) => {
                                event.stopPropagation();
                                handleRequestToJoin(community!.id);
                            }}
                        >
                            Request to Join
                        </button>
                    {/if}
                </div>
            </div>
        {:else}
            <p>Community not found</p>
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
                    <div class="search-bar">
                        <input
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
                                        <img
                                            src={member.profilePictureUrl}
                                            alt={member.name}
                                            class="member-icon"
                                        />
                                    {/if}
                                    <span>{member.name || member.username}</span
                                    >
                                    <span class="role">{member.role}</span>
                                    <span class="joined-at"
                                        >{new Date(
                                            member.joinedAt
                                        ).toLocaleDateString()}</span
                                    >
                                    {#if isOwner && member.id !== userData?.userId.toString()}
                                        <button
                                            class="role-button"
                                            onclick={() =>
                                                updateRole(
                                                    member.id,
                                                    member.role === "MODERATOR"
                                                        ? "MEMBER"
                                                        : "MODERATOR"
                                                )}
                                        >
                                            {member.role === "MODERATOR"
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
        padding: 1rem 1rem;
        margin-top: 0.3rem;
        gap: 0.5rem;
    }

    .community-details-header {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 1rem;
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

    .modal-content h2 {
        margin-bottom: 1rem;
        font-size: 1.25rem;
        font-weight: 600;
    }

    .search-bar {
        margin-bottom: 1rem;
    }

    .search-bar input {
        width: 100%;
        padding: 0.5rem;
        border: 1px solid #ccc;
        border-radius: 0.25rem;
        font-size: 1rem;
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
    }

    .member-item {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 0.5rem;
        border-bottom: 1px solid #ccc;
    }

    .member-icon {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        margin-right: 0.5rem;
    }

    .role,
    .joined-at {
        font-size: 0.9rem;
        color: #666;
    }

    .role-button {
        padding: 0.25rem 0.5rem;
        border: 1px solid #ccc;
        border-radius: 0.25rem;
        background-color: #00a6ff;
        color: white;
        cursor: pointer;
    }

    .role-button:hover {
        background-color: #0088cc;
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
</style>
