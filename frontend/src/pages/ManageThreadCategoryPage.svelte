<script lang="ts">
    import { onMount } from "svelte";
    import {
        getCategories,
        createCategory,
        updateCategory,
        deleteCategory,
        type Category,
    } from "../lib/threads";

    let categories: Category[] = [];
    let newCategory = { name: "", description: "" };
    let selectedCategory: Category | null = null;
    let error = "";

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
        if (!confirm("Are you sure you want to delete this category?")) return;
        try {
            await deleteCategory(id);
            await loadCategories();
        } catch (err) {
            if (err instanceof Error) error = err.message;
        }
    }

    function selectCategory(category: Category) {
        selectedCategory = { ...category };
    }
</script>

<div class="container mx-auto p-4">
    <h1 class="text-2xl font-bold mb-4">Manage Thread Categories</h1>

    {#if error}
        <div class="bg-red-100 text-red-800 p-2 mb-4">{error}</div>
    {/if}

    <!-- Create Form -->
    <div class="mb-6 p-4 border rounded">
        <h2 class="text-xl mb-2">Add New Category</h2>
        <input
            bind:value={newCategory.name}
            placeholder="Name"
            class="border p-2 mb-2 w-full"
        />
        <textarea
            bind:value={newCategory.description}
            placeholder="Description"
            class="border p-2 mb-2 w-full"
        ></textarea>
        <button
            on:click={createCategoryAction}
            class="bg-blue-500 text-white p-2 rounded">Create</button
        >
    </div>

    <!-- Update Form -->
    {#if selectedCategory}
        <div class="mb-6 p-4 border rounded">
            <h2 class="text-xl mb-2">Edit Category</h2>
            <input
                bind:value={selectedCategory.name}
                placeholder="Name"
                class="border p-2 mb-2 w-full"
            />
            <textarea
                bind:value={selectedCategory.description}
                placeholder="Description"
                class="border p-2 mb-2 w-full"
            ></textarea>
            <button
                on:click={updateCategoryAction}
                class="bg-green-500 text-white p-2 rounded mr-2">Save</button
            >
            <button
                on:click={() => (selectedCategory = null)}
                class="bg-gray-500 text-white p-2 rounded">Cancel</button
            >
        </div>
    {/if}

    <!-- Categories List -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {#if categories.length === 0}
            <div class="text-center p-4 text-gray-500">
                No categories available.
            </div>
        {:else}
            {#each categories as category}
                <div class="border p-4 rounded">
                    <h3 class="font-bold">{category.name}</h3>
                    <p>{category.description}</p>
                    <div class="mt-2">
                        <button
                            on:click={() => selectCategory(category)}
                            class="bg-yellow-500 text-white p-1 rounded mr-2"
                            >Edit</button
                        >
                        <button
                            on:click={() => deleteCategoryAction(category.id)}
                            class="bg-red-500 text-white p-1 rounded"
                            >Delete</button
                        >
                    </div>
                </div>
            {/each}
        {/if}
    </div>
</div>

<style lang="scss">
    .container {
        max-width: 1200px;
    }
</style>
