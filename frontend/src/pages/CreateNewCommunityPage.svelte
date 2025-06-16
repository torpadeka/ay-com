<script lang="ts">
    import {
        createCommunity,
        listCommunityCategories,
    } from "../lib/communities";
    import { getUserByToken, type GetUserByTokenResponse } from "../lib/users";
    import { onMount } from "svelte";
    import { navigate } from "svelte5-router";

    let userData = $state<GetUserByTokenResponse | null>(null);

    onMount(async () => {
        userData = await getUserByToken();
    });

    // Form data
    let communityName = $state("");
    let communityDescription = $state("");
    let communityIcon: File | null = $state(null);
    let communityCategories: string[] = $state([]);
    let communityBanner: File | null = $state(null);
    let communityRules = $state("");

    let categories: { id: string; name: string }[] = $state([]);
    let loadingCategories = $state(true);
    let errorCategories = $state("");
    let totalPages = 1;

    let currentCategoryPage = 1;
    let pageCategorySize = 25;
    let pageCategorySizes = [25, 30, 35];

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

    let createCommunityError = $state("");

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
            navigate("/main/communities");
        } catch (error) {
            console.error("Failed to create community:", error);
            createCommunityError = "Failed to create community";
        }
    }

    // Function to remove a selected category
    function removeCategory(categoryId: string) {
        communityCategories = communityCategories.filter(
            (id) => id !== categoryId
        );
    }
</script>

<main>
    <div class="main-content hide-scrollbar">
        <h2>Request Create New Community</h2>
        <form onsubmit={handleCreateCommunity}>
            <div class="create-community-form">
                <div>
                    <div class="form-group">
                        <label for="community-name">Community Name</label>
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
                        <label for="community-description">Description</label>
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
                                    (e.target as HTMLInputElement).files?.[0] ||
                                    null)}
                            class="form-file"
                        />
                    </div>
                </div>
                <div>
                    <div class="form-group">
                        <label for="community-categories">Categories</label>
                        <select
                            id="community-categories"
                            bind:value={communityCategories}
                            class="form-input"
                            multiple
                        >
                            {#if loadingCategories}
                                <option disabled>Loading categories...</option>
                            {:else if errorCategories}
                                <option disabled>{errorCategories}</option>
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
                                            <span class="themed-background">
                                                {categories.find(
                                                    (cat) =>
                                                        cat.id === categoryId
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
                                    (e.target as HTMLInputElement).files?.[0] ||
                                    null)}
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
            <div class="messages">
                <div class="error">{createCommunityError}</div>
                <div class="pale-text info-text">
                    The creation request will first be reviewed by an admin for
                    approval
                </div>
                <button class="blue-button" type="submit">Request</button>
            </div>
        </form>
    </div>
</main>

<style>
    textarea {
        resize: none;
    }

    .main-content {
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: center;
        width: 36rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        gap: 1rem;
        padding: 1rem 0;
    }

    .create-community-form {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 0rem;
        overflow: hide;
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
        width: 20rem;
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

    .error {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        color: red;
    }

    .messages {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }
</style>
