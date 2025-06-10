<script lang="ts">
    import { onMount } from "svelte";
    import {
        getCategories,
        createCategory,
        updateCategory,
        deleteCategory,
        type Category,
    } from "../lib/threads";

    let categories: Category[] = $state([]);
    let newCategory = $state({ name: "", description: "" });
    let selectedCategory: Category | null = $state(null);
    let error = $state("");

    onMount(async () => {
        await loadCategories();
    });

    async function loadCategories() {
        try {
            categories = await getCategories();
            // Clear error if load is successful, even if categories is empty
            error = "";
        } catch (err) {
            if (err instanceof Error) error = err.message;
        }
    }

    async function createCategoryAction() {
        try {
            await createCategory(newCategory);
            newCategory = { name: "", description: "" };
            await loadCategories();
        } catch (err) {
            if (err instanceof Error) error = err.message;
        }
    }

    async function updateCategoryAction() {
        if (!selectedCategory) return;
        try {
            await updateCategory(selectedCategory.id, selectedCategory);
            selectedCategory = null;
            await loadCategories();
        } catch (err) {
            if (err instanceof Error) error = err.message;
        }
    }

    async function deleteCategoryAction(id: string) {
        try {
            await deleteCategory(id);
            await loadCategories();
        } catch (err) {
            if (err instanceof Error) error = err.message;
        }
    }

    function selectCategory(category: Category) {
        selectedCategory = category;
    }
</script>

<div class="main-container">
    <div class="title">Manage Thread Categories</div>

    <!-- Create Form -->
    <div class="create-category-box">
        <div class="subtitle">Add New Category</div>
        <input
            bind:value={newCategory.name}
            placeholder="Name"
            class="generic-input"
        />
        <textarea
            bind:value={newCategory.description}
            placeholder="Description"
            class="generic-input"
        ></textarea>
        <button onclick={createCategoryAction} class="blue-button"
            >Create</button
        >
    </div>

    {#if error}
        <div class="">{error}</div>
    {/if}

    <div class="category-list">
        <div class="subtitle">Categories List</div>
        {#if categories.length === 0}
            <div>No categories available.</div>
        {:else}
            {#each categories as category}
                <div>
                    {#if selectedCategory !== category}
                        <div class="category-list-items">
                            <h3 class="">{category.name}</h3>
                            <p>{category.description}</p>
                        </div>
                    {/if}

                    {#if selectedCategory === category}
                        <div class="edit-form">
                            <input
                                bind:value={selectedCategory.name}
                                placeholder="Name"
                                class="generic-input"
                            />
                            <textarea
                                bind:value={selectedCategory.description}
                                placeholder="Description"
                                class="generic-input"
                            ></textarea>
                        </div>
                    {/if}

                    <div class="actions">
                        {#if selectedCategory !== category}
                            <button
                                onclick={() => selectCategory(category)}
                                class="button">Edit</button
                            >

                            <button
                                onclick={() =>
                                    deleteCategoryAction(category.id)}
                                class="button">Delete</button
                            >
                        {/if}
                        {#if selectedCategory === category}
                            <button
                                onclick={updateCategoryAction}
                                class="button">Save</button
                            >
                            <button
                                onclick={() => (selectedCategory = null)}
                                class="button">Cancel</button
                            >
                        {/if}
                    </div>
                </div>
            {/each}
        {/if}
    </div>
</div>

<style lang="scss">
    .main-container {
        max-width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 1rem 0;
    }

    textarea {
        width: 15rem;
        resize: none;
        height: 4rem;
    }

    input {
        width: 15rem;
        height: 2rem;
    }

    .title {
        width: 100%;
        font-weight: bold;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        padding-bottom: 1rem;
    }

    .subtitle {
        font-weight: bold;
    }

    .create-category-box {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 1rem 0;
        gap: 1rem;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .category-list {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 1rem 0;
        gap: 0.2rem;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .edit-form {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        gap: 1rem;
        padding: 1rem 0;
    }

    .category-list-items {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 1rem 0;
        gap: 0.2rem;
    }

    .actions {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 0.2rem;
    }
</style>
