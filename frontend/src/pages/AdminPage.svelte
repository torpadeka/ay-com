<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import ReviewCommunityCreationPage from "./ReviewCommunityCreationPage.svelte";
    import ManageThreadCategoryPage from "./ManageThreadCategoryPage.svelte";

    let selectedPage = $state(0);
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header-tab">
            <div class="back-button">
                <ArrowLeft
                    onclick={() => {
                        if (selectedPage === 0) window.history.back();
                        else selectedPage = 0;
                    }}
                    size={20}
                />
            </div>
            <div>Admin</div>
        </div>
        <div class="content">
            {#if selectedPage === 0}
                <div class="actions-menu">
                    <div class="actions-menu-title">Available Actions</div>
                    <div class="action-box">
                        <div class="action-box-title">Communities</div>
                        <div>
                            <button
                                onclick={() => (selectedPage = 1)}
                                class="button"
                                >Review Community Creation Requests</button
                            >
                            <button
                                onclick={() => (selectedPage = 2)}
                                class="button"
                                >Manage Community Categories</button
                            >
                        </div>
                    </div>
                    <div class="action-box">
                        <div class="action-box-title">Threads</div>
                        <div>
                            <button
                                onclick={() => (selectedPage = 3)}
                                class="button">Manage Thread Categories</button
                            >
                        </div>
                    </div>
                </div>
            {/if}
            {#if selectedPage === 1}
                <ReviewCommunityCreationPage />
            {/if}
            {#if selectedPage === 3}
                <ManageThreadCategoryPage />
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
        width: 100%;
    }

    .actions-menu {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        padding: 1rem 1.5rem;
        width: 100%;
        gap: 1rem;
    }

    .actions-menu-title {
        font-size: 1.3rem;
        font-weight: bold;
    }

    .action-box {
        display: flex;
        flex-direction: column;
        justify-content: start;
        align-items: start;
        gap: 0.5rem;
        width: 100%;
    }

    .action-box-title {
        font-size: 1.1rem;
    }
</style>
