<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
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
            <button class="blue-button">Create</button>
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

    .back-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        cursor: pointer;
    }
</style>
