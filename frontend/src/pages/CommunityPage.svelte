<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import {
        createCommunity,
        listCommunityCategories,
    } from "../lib/communities";
    import { onMount } from "svelte";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";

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
    let communityCategories: string[] = $state([]); // Array to store multiple category IDs
    let communityBanner: File | null = null;
    let communityRules = $state("");

    let currentCategoryPage = 1;
    let pageCategorySize = 25;
    let pageCategorySizes = [25, 30, 35];

    let categories: { id: string; name: string }[] = $state([]);
    let loadingCategories = $state(true);
    let errorCategories = $state("");
    let totalPages = 1;

    // Fetch categories on component mount
    onMount(async () => {
        loadingCategories = true;
        errorCategories = "";
        listCommunityCategories(currentCategoryPage, pageCategorySize)
            .then((response) => {
                categories = response.categories.map((cat) => ({
                    id: cat.id,
                    name: cat.name,
                }));
                totalPages = response.pagination.total_pages;
                loadingCategories = false;
            })
            .catch((error) => {
                console.error("Failed to fetch categories:", error);
                errorCategories = "Failed to load categories!";
                loadingCategories = false;
            });
    });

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
        communityCategories = []; // Reset to empty array
        communityBanner = null;
        communityRules = "";
    }

    async function handleCreateCommunity(event: SubmitEvent) {
        event.preventDefault();
        if (!communityName.trim()) {
            console.error("Community name is required!");
            return;
        }

        if (!userData || !userData.userId) {
            console.error("User data is not loaded to create a community!");
            return;
        }

        if (!communityIcon) {
            console.error("Community icon is required!");
            return;
        }

        if (!communityBanner) {
            console.error("Community banner is required!");
            return;
        }

        if (communityDescription.length === 0) {
            console.error("Community description is required!");
            return;
        }

        if (communityRules.length === 0) {
            console.error("Community rule is required!");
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
        } catch (error) {
            console.error("Failed to create community:", error);
        }
    }

    // Function to remove a selected category
    function removeCategory(categoryId: string) {
        communityCategories = communityCategories.filter(
            (id) => id !== categoryId
        );
    }

    let selectedHeaderTab = $state(1);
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
            <button class="blue-button" onclick={openModal}>Create</button>
        </div>
        <div class="selection-tab">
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
            <button
                class="header-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedHeaderTab !== 3) selectedHeaderTab = 3;
                }}
            >
                <span>For You</span>
                {#if selectedHeaderTab === 3}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
        </div>

        <div class="community-list">
            <p>
                Joined Communities, Pending Requests, and Available Communities
                will be listed here.
            </p>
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
                                            <option value={category.id}>
                                                {category.name}
                                            </option>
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

    .main-container {
        width: 36rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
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
        width: 33.22%;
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

    .back-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        cursor: pointer;
    }

    .community-list {
        padding: 1rem;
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

    select.form-input {
        height: 6rem; /* Increased height for better visibility of multiple selections */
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

    /* Responsive breakpoints */
    @media (max-width: 1024px) {
        /* Tablet */
        .main-container {
            width: 100%;
            max-width: 48rem;
        }
    }

    @media (max-width: 768px) {
        /* Mobile */
        .main-container {
            width: 100%;
        }
        .header-tab {
            padding: 0 0.5rem;
        }
        .modal {
            max-width: 20rem;
        }
    }
</style>
