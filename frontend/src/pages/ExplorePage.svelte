<script lang="ts">
    let selectedHeaderTab = $state(1);
    let hasSearched = $state(false);
    let searchQuery = $state("");
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="filter-section themed-background themed-text">
            <input
                type="text"
                bind:value={searchQuery}
                placeholder="Search"
                class="search-input themed-background themed-text"
                oninput={() => {}}
            />
        </div>

        {#if hasSearched}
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
        {/if}
    </div>
</main>

<style lang="scss">
    .main-container {
        width: 36rem;
        min-height: 100vh;
        max-height: 100vh;
        overflow: scroll;
        margin: 0 auto;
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
</style>
