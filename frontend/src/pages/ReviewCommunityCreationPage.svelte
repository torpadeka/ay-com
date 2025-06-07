<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import {
        listUnapprovedCommunities,
        updateCommunityStatus,
        type Community,
        type PaginationResponse,
    } from "../lib/communities"; // Updated to use SvelteKit alias
    import { getUserById, type GetUserByIdResponse } from "../lib/users"; // Import from users.ts
    import { onMount } from "svelte";

    // Reactive store for unapproved communities
    let unapprovedCommunities: Community[] = $state([]);
    let pagination: PaginationResponse = $state({
        page: 1,
        page_size: 25,
        total_pages: 1,
        total_items: 0,
    });
    let loading = $state(true);
    let error: string | null = $state(null);
    let creatorData: Record<string, GetUserByIdResponse | null> = $state({}); // Map creatorId to user data

    // Fetch unapproved communities on component mount
    async function fetchUnapprovedCommunities(
        page: number = 1,
        pageSize: number = 25
    ) {
        loading = true;
        error = null;
        try {
            const result = await listUnapprovedCommunities(page, pageSize);
            unapprovedCommunities = result.communities;
            pagination = result.pagination;
            console.log("Fetched communities:", unapprovedCommunities);

            // Fetch user data for each unique creator
            const creatorIds = [
                ...new Set(unapprovedCommunities.map((c) => c.creatorId)),
            ];
            const fetchPromises = creatorIds.map(async (id) => {
                try {
                    const user = await getUserById(id);
                    creatorData[id] = user;
                } catch (err) {
                    console.error(`Failed to fetch user ${id}:`, err);
                    creatorData[id] = null; // Handle failure gracefully
                }
            });
            await Promise.all(fetchPromises);
            creatorData = { ...creatorData }; // Trigger reactivity
        } catch (err) {
            error =
                err instanceof Error
                    ? err.message
                    : "Failed to fetch unapproved communities";
            console.error("Fetch error:", error);
        } finally {
            loading = false;
        }
    }

    async function handleApprove(communityId: string) {
        try {
            await updateCommunityStatus(communityId, "APPROVED");
            await fetchUnapprovedCommunities(); // Refresh the list
        } catch (err) {
            error =
                err instanceof Error
                    ? err.message
                    : "Failed to approve community";
            console.error("Approve error:", error);
        }
    }

    async function handleReject(communityId: string) {
        try {
            await updateCommunityStatus(communityId, "REJECTED");
            await fetchUnapprovedCommunities(); // Refresh the list
        } catch (err) {
            error =
                err instanceof Error
                    ? err.message
                    : "Failed to reject community";
            console.error("Reject error:", error);
        }
    }

    // Call the fetch function when the component mounts
    onMount(() => {
        fetchUnapprovedCommunities();
    });
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="content">
            <div class="review-community-menu">
                <div class="title">Review Community Creation Requests</div>
                <div class="pending-communities">
                    {#if loading}
                        <p>Loading...</p>
                    {:else if error}
                        <p class="error">{error}</p>
                    {:else if unapprovedCommunities.length === 0}
                        <p>No pending communities found.</p>
                    {:else}
                        <div class="pending-communities-grid">
                            {#each unapprovedCommunities as community}
                                <div class="community-card themed-text">
                                    <h3>{community.name}</h3>
                                    <p>{community.description}</p>
                                    <p>
                                        Creator:
                                        {#if creatorData[community.creatorId]}
                                            {creatorData[community.creatorId]
                                                ?.name ||
                                                creatorData[community.creatorId]
                                                    ?.username ||
                                                community.creatorId}
                                        {:else}
                                            {community.creatorId} (Loading...)
                                        {/if}
                                    </p>
                                    <p>Status: {community.status}</p>
                                    {#if community.iconUrl}
                                        <img
                                            src={community.iconUrl}
                                            alt="Community Icon"
                                            class="community-icon"
                                        />
                                    {/if}
                                    <div class="categories">
                                        <strong>Categories:</strong>
                                        {#each community.categories as category}
                                            <span class="category-tag"
                                                >{category.name}</span
                                            >
                                        {/each}
                                    </div>
                                    <div class="approval-menu">
                                        <button
                                            onclick={() =>
                                                handleApprove(community.id)}
                                            class="blue-button">Approve</button
                                        >
                                        <button
                                            onclick={() =>
                                                handleReject(community.id)}
                                            class="button">Reject</button
                                        >
                                    </div>
                                </div>
                            {/each}
                        </div>
                        <div class="pagination">
                            <button
                                class="button"
                                onclick={() =>
                                    fetchUnapprovedCommunities(
                                        pagination.page - 1,
                                        pagination.page_size
                                    )}
                                disabled={pagination.page <= 1}
                            >
                                Previous
                            </button>
                            <span
                                >Page {pagination.page} of {pagination.total_pages}</span
                            >
                            <button
                                class="button"
                                onclick={() =>
                                    fetchUnapprovedCommunities(
                                        pagination.page + 1,
                                        pagination.page_size
                                    )}
                                disabled={pagination.page >=
                                    pagination.total_pages}
                            >
                                Next
                            </button>
                        </div>
                    {/if}
                </div>
            </div>
        </div>
    </div>
</main>

<style lang="scss">
    @use "../styles/variables.scss" as v;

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
        width: 100%;
        display: flex;
        flex-direction: column;
        gap: 1rem;
    }

    .title {
        font-weight: bold;
    }

    .review-community-menu {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 0.5rem 0.5rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        gap: 1rem;
    }

    .pending-communities {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .pending-communities-grid {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        flex-wrap: wrap;
        gap: 0.5rem;
    }

    .community-card {
        height: 100%;
        border: 1px solid rgb(47, 51, 54);
        padding: 1rem;
        border-radius: 4px;

        h3 {
            margin: 0 0 0.5rem 0;
            font-size: 1.2rem;
        }

        p {
            margin: 0.25rem 0;
        }

        .community-icon {
            max-width: 100px;
            max-height: 100px;
            object-fit: cover;
            margin-top: 0.5rem;
            border-radius: 1rem;
        }

        .categories {
            margin-top: 0.5rem;
        }

        .category-tag {
            display: inline-block;
            padding: 0.25rem 0.5rem;
            border-radius: 12px;
            margin-right: 0.5rem;
            font-size: 0.9rem;
        }

        .approval-menu {
            width: 100%;
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            gap: 1rem;
            margin: 0.5rem 0;
        }
    }

    .pagination {
        display: flex;
        justify-content: center;
        gap: 1rem;
        margin-top: 1rem;

        span {
            align-self: center;
        }
    }

    .error {
        color: red;
        text-align: center;
    }
</style>
