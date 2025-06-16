<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import {
        listCommunities,
        listCommunityCategories,
        requestToJoinCommunity,
        type ListCommunitiesResponse,
        type CommunityCategory,
    } from "../lib/communities";
    import { onMount } from "svelte";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";

    const { openCommunityDetail, openCreateCommunityPage } = $props<{
        openCommunityDetail: (communityId: string) => void;
        openCreateCommunityPage: () => void;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);

    onMount(async () => {
        userData = await getUserByToken();
    });

    // Community list state
    let categories = $state<CommunityCategory[]>([]);
    let searchQuery = $state("");
    let selectedCategoryIds = $state<string[]>([]);
    let communities = $state<any[]>([]);
    let currentPage = $state(1);
    let pageSize = $state(25);
    let pageSizes = [25, 30, 35];
    let totalCommunityPages = $state(1);
    let loadingCommunities = $state(true);
    let errorCommunities = $state("");

    onMount(async () => {
        userData = await getUserByToken();
        try {
            const categoryResponse = await listCommunityCategories(1, 35); // Fetch up to 100 categories
            categories = categoryResponse.categories;
        } catch (error) {
            console.error("Failed to fetch categories:", error);
        }
    });

    // Fetch communities based on selected tab
    async function fetchCommunities(
        page: number = currentPage,
        size: number = pageSize
    ) {
        if (!userData?.userId) {
            errorCommunities = "User not authenticated";
            loadingCommunities = false;
            return;
        }
        loadingCommunities = true;
        errorCommunities = "";
        try {
            let response: ListCommunitiesResponse | null = null;
            const userId = userData?.userId?.toString();
            console.log("Sending userId to backend:", userId);
            if (selectedHeaderTab === 1) {
                response = await listCommunities(
                    userId,
                    "AVAILABLE",
                    page,
                    size,
                    searchQuery,
                    selectedCategoryIds
                );
            } else if (selectedHeaderTab === 2) {
                console.log("Fetching Joined Communities with Search Query:", searchQuery)
                response = await listCommunities(
                    userId,
                    "JOINED",
                    page,
                    size,
                    searchQuery,
                    selectedCategoryIds
                );
            } else if (selectedHeaderTab === 3) {
                console.log("Fetching Pending Joined Communities with Search Query:", searchQuery)
                response = await listCommunities(
                    userId,
                    "PENDING_JOIN",
                    page,
                    size,
                    searchQuery,
                    selectedCategoryIds
                );
            }

            if (response) {
                console.log("Communities response:", response);
                communities = response.communities.map((community) => ({
                    ...community,
                    isOwner:
                        userData?.userId.toString() === community.creatorId,
                }));
                totalCommunityPages = response.pagination.total_pages;
            }
        } catch (error) {
            errorCommunities =
                error instanceof Error
                    ? error.message
                    : "Failed to fetch communities";
            console.error("Fetch error:", errorCommunities);
        } finally {
            loadingCommunities = false;
        }
    }

    // Handle page size change
    function updatePageSize(size: number) {
        pageSize = size;
        fetchCommunities(currentPage, pageSize);
    }

    // Handle page change
    function changePage(page: number) {
        currentPage = page;
        fetchCommunities(page, pageSize);
    }

    // Function to handle requesting to join a community
    async function handleRequestToJoin(communityId: string) {
        if (!userData?.userId) {
            errorCommunities = "User not authenticated";
            return;
        }
        try {
            await requestToJoinCommunity(
                communityId,
                userData.userId.toString()
            );
            // Refresh the community list to update userStatus
            fetchCommunities(currentPage, pageSize);
        } catch (error) {
            errorCommunities =
                error instanceof Error
                    ? error.message
                    : "Failed to request to join community";
            console.error("Request to join error:", errorCommunities);
        }
    }

    let selectedHeaderTab = $state(1);

    // Fetch communities on mount and tab change
    $effect(() => {
        fetchCommunities(currentPage, pageSize);
    });
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header-tab">
            <div class="header-left-tab">
                <div class="back-button">
                    <ArrowLeft
                        onclick={() => window.history.back()}
                        size={20}
                    />
                </div>
                <div>Communities</div>
            </div>
            <button class="blue-button" onclick={openCreateCommunityPage}
                >Create Community</button
            >
        </div>
        <div class="selection-tab">
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedHeaderTab !== 1) selectedHeaderTab = 1;
                }}
            >
                <span>All</span>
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
                <span>Joined</span>
                {#if selectedHeaderTab === 2}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedHeaderTab !== 3) selectedHeaderTab = 3;
                }}
            >
                <span>Pending</span>
                {#if selectedHeaderTab === 3}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
        </div>

        <div class="filter-section themed-background themed-text">
            <input
                type="text"
                bind:value={searchQuery}
                placeholder="Search communities..."
                class="search-input themed-background themed-text"
                oninput={() => {
                    currentPage = 1; // Reset to page 1 on search
                    fetchCommunities();
                }}
            />
            <select
                multiple
                bind:value={selectedCategoryIds}
                class="category-select themed-background themed-text"
                onchange={() => {
                    currentPage = 1; // Reset to page 1 on category change
                    fetchCommunities();
                }}
            >
                {#each categories as category}
                    <option value={category.id}>{category.name}</option>
                {/each}
            </select>
        </div>

        <div class="community-list">
            {#if communities.length === 0}
                <p style="margin-top: 1rem;">No communities found.</p>
            {:else}
                <div class="community-grid">
                    {#each communities as community}
                        <div
                            role="button"
                            onclick={() => openCommunityDetail(community.id)}
                            class="community-card themed-text"
                            tabindex="0"
                            onkeydown={(event) => {
                                if (
                                    event.key === "Enter" ||
                                    event.key === " "
                                ) {
                                    event.preventDefault();
                                    openCommunityDetail(community.id);
                                }
                            }}
                        >
                            <img
                                src={community.iconUrl}
                                alt="{community.name} Icon"
                                class="community-icon"
                            />
                            <h3>{community.name}</h3>
                            <p class="themed-text">{community.description}</p>
                            <div class="categories">
                                {#each community.categories as category}
                                    <span class="category-tag"
                                        >{category.name}</span
                                    >
                                {/each}
                            </div>
                            {#if community.isOwner}
                                <p class="pale-text">You Are the Owner</p>
                            {:else if community.userStatus}
                                {#if !community.userStatus.isMember && !community.userStatus.isPending}
                                    <button
                                        class="blue-button"
                                        onclick={(event) => {
                                            event.stopPropagation();
                                            handleRequestToJoin(community.id);
                                        }}
                                        style="width: 10rem;"
                                    >
                                        Request to Join
                                    </button>
                                {:else if community.userStatus.isPending}
                                    <p class="pale-text">
                                        Membership Pending Approval
                                    </p>
                                {:else if community.userStatus.isMember}
                                    <p class="pale-text">You Are a Member</p>
                                {/if}
                            {:else}
                                <button
                                    class="blue-button"
                                    onclick={() =>
                                        handleRequestToJoin(community.id)}
                                >
                                    Request to Join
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
                            <option value={size}>{size} per page</option>
                        {/each}
                    </select>
                    <button
                        class="button"
                        onclick={() => changePage(currentPage - 1)}
                        disabled={currentPage <= 1}
                    >
                        Previous
                    </button>
                    <span>Page {currentPage} of {totalCommunityPages}</span>
                    <button
                        class="button"
                        onclick={() => changePage(currentPage + 1)}
                        disabled={currentPage >= totalCommunityPages}
                    >
                        Next
                    </button>
                </div>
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
        margin: 0 auto;
    }

    .header-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: space-between;
        align-items: center;
        padding: 0 1rem;
    }

    .header-left-tab {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .selection-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .header-tab-button {
        width: 33.2%;
        height: 100%;
        outline: none;
        border: none;
        cursor: pointer;
        position: relative;
    }

    .header-tab-marker {
        position: absolute;
        width: 2.6rem;
        height: 0.2rem;
        background-color: #00a6ff;
        bottom: 0;
        left: 38.8%;
        border-radius: 1rem;
    }

    .back-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        cursor: pointer;
    }

    .community-list {
        width: 100%;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        border-top: 1px solid rgb(47, 51, 54);
    }

    .community-grid {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        width: 100%;
    }

    .community-card {
        width: 100%;
        border-bottom: 1px solid rgb(47, 51, 54);
        padding: 1rem;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;

        h3 {
            margin: 0;
            font-size: 1.2rem;
            font-weight: 600;
        }

        .community-icon {
            width: 50px;
            height: 50px;
            object-fit: cover;
            border-radius: 50%;
        }

        .categories {
            margin-top: 0.5rem;
            display: flex;
            flex-direction: row;
            align-items: center;
            justify-content: start;
            gap: 0.3rem;
            flex-wrap: wrap;
        }

        .category-tag {
            display: inline-block;
            padding: 0.25rem 0.5rem;
            border: 1px solid rgb(47, 51, 54);
            border-radius: 0.5rem;
            font-size: 0.9rem;
        }
    }

    .pagination {
        display: flex;
        justify-content: center;
        align-items: center;
        gap: 1rem;
        padding: 1rem;

        select {
            padding: 0.25rem 0.5rem;
            border: 1px solid #ccc;
            border-radius: 1rem;
        }

        span {
            font-size: 0.9rem;
        }
    }

    /* Responsive breakpoints */
    @media (max-width: 1024px) {
        .main-container {
            width: 100%;
            max-width: 48rem;
        }
        .community-grid {
            grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
        }
    }

    @media (max-width: 768px) {
        .main-container {
            width: 100%;
        }
        .header-tab {
            padding: 0 0.5rem;
        }
        .community-grid {
            grid-template-columns: 1fr;
        }
    }

    .filter-section {
        width: 98%;
        padding: 1rem;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
    }

    .search-input {
        padding: 0.5rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        font-size: 0.95rem;
        width: 100%;
        box-sizing: border-box;

        &:focus {
            outline: none;
            border-color: #00a6ff;
        }
    }

    .category-select {
        padding: 0.5rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        font-size: 0.95rem;
        width: 100%;
        height: 6rem; /* Fixed height for multi-select */
        box-sizing: border-box;

        &:focus {
            outline: none;
            border-color: #00a6ff;
        }
    }
</style>
