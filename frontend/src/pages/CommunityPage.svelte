<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import {
        createCommunity,
        listCommunities,
        listCommunityCategories,
        requestToJoinCommunity,
        type ListCommunitiesResponse,
        type Community,
    } from "../lib/communities";
    import { onMount } from "svelte";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";

    const { openCommunityDetail } = $props<{
        openCommunityDetail: (communityId: string) => void;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);

    onMount(async () => {
        userData = await getUserByToken();
    });

    // Modal state
    let isModalOpen = $state(false);

    // Form data
    let communityName = $state("");
    let communityDescription = $state("");
    let communityIcon: File | null = $state(null);
    let communityCategories: string[] = $state([]);
    let communityBanner: File | null = $state(null);
    let communityRules = $state("");

    let createCommunityError = $state("");

    let currentCategoryPage = 1;
    let pageCategorySize = 25;
    let pageCategorySizes = [25, 30, 35];

    let categories: { id: string; name: string }[] = $state([]);
    let loadingCategories = $state(true);
    let errorCategories = $state("");
    let totalPages = 1;

    // Community list state
    let communities = $state<Community[]>([]);
    let currentPage = $state(1);
    let pageSize = $state(25);
    let pageSizes = [25, 30, 35];
    let totalCommunityPages = $state(1);
    let loadingCommunities = $state(true);
    let errorCommunities = $state("");

    // Fetch categories on component mount
    onMount(async () => {
        loadingCategories = true;
        errorCategories = "";
        const response = await listCommunityCategories(
            currentCategoryPage,
            pageCategorySize
        );
        categories = response.categories.map((cat) => ({
            id: cat.id,
            name: cat.name,
        }));
        totalPages = response.pagination.total_pages;
        loadingCategories = false;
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
                    size
                );
            } else if (selectedHeaderTab === 2) {
                response = await listCommunities(userId, "JOINED", page, size);
            } else if (selectedHeaderTab === 3) {
                response = await listCommunities(
                    userId,
                    "PENDING_JOIN",
                    page,
                    size
                );
            }
            if (response) {
                console.log("Communities response:", response);
                communities = response.communities;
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

    // Function to handle modal open
    function openModal() {
        isModalOpen = true;
    }

    // Function to handle modal close
    function closeModal() {
        isModalOpen = false;
        communityName = "";
        communityDescription = "";
        communityIcon = null;
        communityCategories = [];
        communityBanner = null;
        communityRules = "";
    }

    async function handleCreateCommunity(event: SubmitEvent) {
        event.preventDefault();
        if (!communityName.trim()) {
            createCommunityError = "Community name is required!";
            return;
        }

        if (!userData || !userData.userId) {
            createCommunityError =
                "User data is not loaded to create a community!";
            return;
        }

        if (!communityIcon) {
            createCommunityError = "Community icon is required!";
            return;
        }

        if (!communityBanner) {
            createCommunityError = "Community banner is required!";
            return;
        }

        if (communityDescription.length === 0) {
            createCommunityError = "Community description is required!";
            return;
        }

        if (communityRules.length === 0) {
            createCommunityError = "Community rule is required!";
            return;
        }

        try {
            const response = await createCommunity(
                communityName,
                communityDescription,
                userData.userId.toString(),
                communityRules,
                communityCategories,
                communityIcon || undefined,
                communityBanner || undefined
            );
            console.log("Community created successfully:", response);
            closeModal();
            fetchCommunities(currentPage, pageSize); // Refresh community list
        } catch (error) {
            console.error("Failed to create community:", error);
            createCommunityError = "Failed to create community";
        }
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

    // Function to remove a selected category
    function removeCategory(categoryId: string) {
        communityCategories = communityCategories.filter(
            (id) => id !== categoryId
        );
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
            <button class="blue-button" onclick={openModal}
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
                            {#if community.userStatus}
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

    {#if isModalOpen}
        <div
            class="modal-overlay"
            onkeydown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    closeModal();
                }
            }}
            onclick={closeModal}
            role="button"
            tabindex={0}
        ></div>
        <div class="modal themed-text themed-background">
            <div class="modal-content">
                <h2>Request Create New Community</h2>
                <form onsubmit={handleCreateCommunity}>
                    <div class="create-community-form">
                        <div>
                            <div class="form-group">
                                <label for="community-name"
                                    >Community Name</label
                                >
                                <input
                                    type="text"
                                    id="community-name"
                                    bind:value={communityName}
                                    placeholder="Enter community name"
                                    required
                                    class="form-input"
                                />
                            </div>
                            <div class="form-group">
                                <label for="community-description"
                                    >Description</label
                                >
                                <textarea
                                    id="community-description"
                                    bind:value={communityDescription}
                                    placeholder="Enter community description"
                                    class="form-input"
                                ></textarea>
                            </div>
                            <div class="form-group">
                                <label for="community-icon">Icon</label>
                                <input
                                    type="file"
                                    id="community-icon"
                                    accept="image/*"
                                    onchange={(e) =>
                                        (communityIcon =
                                            (e.target as HTMLInputElement)
                                                .files?.[0] || null)}
                                    class="form-file"
                                />
                            </div>
                        </div>
                        <div>
                            <div class="form-group">
                                <label for="community-categories"
                                    >Categories</label
                                >
                                <select
                                    id="community-categories"
                                    bind:value={communityCategories}
                                    class="form-input"
                                    multiple
                                >
                                    {#if loadingCategories}
                                        <option disabled
                                            >Loading categories...</option
                                        >
                                    {:else if errorCategories}
                                        <option disabled
                                            >{errorCategories}</option
                                        >
                                    {:else}
                                        {#each categories as category}
                                            <option value={category.id}
                                                >{category.name}</option
                                            >
                                        {/each}
                                    {/if}
                                </select>
                                <small
                                    >Hold Ctrl (Cmd on Mac) to select multiple
                                    categories</small
                                >
                                {#if communityCategories.length > 0}
                                    <div class="selected-categories">
                                        <strong>Selected Categories:</strong>
                                        <div class="selected-categories-list">
                                            {#each communityCategories as categoryId}
                                                {#if categories.find((cat) => cat.id === categoryId)}
                                                    <span
                                                        class="themed-background"
                                                    >
                                                        {categories.find(
                                                            (cat) =>
                                                                cat.id ===
                                                                categoryId
                                                        )?.name}
                                                        <button
                                                            type="button"
                                                            class="remove-btn"
                                                            onclick={() =>
                                                                removeCategory(
                                                                    categoryId
                                                                )}
                                                        >
                                                            ×
                                                        </button>
                                                    </span>
                                                {/if}
                                            {/each}
                                        </div>
                                    </div>
                                {/if}
                            </div>
                            <div class="form-group">
                                <label for="community-banner">Banner</label>
                                <input
                                    type="file"
                                    id="community-banner"
                                    accept="image/*"
                                    onchange={(e) =>
                                        (communityBanner =
                                            (e.target as HTMLInputElement)
                                                .files?.[0] || null)}
                                    class="form-file"
                                />
                            </div>
                            <div class="form-group">
                                <label for="community-rules">Rules</label>
                                <textarea
                                    id="community-rules"
                                    bind:value={communityRules}
                                    placeholder="Enter community rules"
                                    class="form-input"
                                ></textarea>
                            </div>
                        </div>
                    </div>
                    <div class="error">{createCommunityError}</div>
                    <div class="pale-text info-text">
                        The creation request will first be reviewed by an admin
                        for approval
                    </div>
                    <div class="modal-actions">
                        <button
                            type="button"
                            class="button"
                            onclick={closeModal}>Cancel</button
                        >
                        <button type="submit" class="blue-button"
                            >Request</button
                        >
                    </div>
                </form>
            </div>
        </div>
    {/if}
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

    textarea {
        resize: none;
    }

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
        width: 50rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);

        .info-text {
            font-size: 0.8rem;
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            margin: 1rem 0;
        }
    }

    .modal-content h2 {
        margin-bottom: 1rem;
        font-size: 1.25rem;
        font-weight: 600;
    }

    .create-community-form {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: start;
        gap: 2rem;
    }

    .form-group {
        margin-bottom: 1rem;
    }

    .form-group label {
        display: block;
        margin-bottom: 0.25rem;
        font-weight: 500;
    }

    .form-input,
    .form-file {
        width: 100%;
        padding: 0.5rem;
        border: 1px solid #ccc;
        border-radius: 0.25rem;
    }

    .form-input:focus {
        border-color: #00a6ff;
        outline: none;
        box-shadow: 0 0 5px rgba(0, 166, 255, 0.5);
    }

    select.form-input {
        height: 6rem;
        min-height: 2rem;
    }

    small {
        display: block;
        margin-top: 0.25rem;
        font-size: 0.75rem;
        color: #666;
    }

    .selected-categories {
        margin-top: 0.5rem;
    }

    .selected-categories strong {
        display: block;
        margin-bottom: 0.25rem;
    }

    .selected-categories-list {
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: center;
        flex-wrap: wrap;
        gap: 1rem;
    }

    .remove-btn {
        background: none;
        border: none;
        color: #d33;
        font-size: 1rem;
        cursor: pointer;
        padding: 0;
        line-height: 1;
    }

    .modal-actions {
        display: flex;
        justify-content: flex-end;
        gap: 1rem;
    }

    .error {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        color: red;
    }

    .blue-button {
        padding: 0.5rem 1rem;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.25rem;
        background-color: #1da1f2;
        color: #fff;
        cursor: pointer;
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
        .modal {
            max-width: 20rem;
        }
    }
</style>
