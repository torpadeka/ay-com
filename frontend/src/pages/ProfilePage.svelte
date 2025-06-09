<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import { getUserById, type GetUserByIdResponse } from "../lib/users";
    import { onMount } from "svelte";

    const { userId, openThreadReply } = $props<{
        userId: string;
        openThreadReply: (threadId: string) => void;
    }>();

    let userProfile = $state<GetUserByIdResponse | null>(null);
    let error = $state("");

    onMount(async () => {
        try {
            const response = await getUserById(userId);
            userProfile = response;
        } catch (error) {
            error = "User profile not found";
        }
    });
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header-tab">
            <div class="back-button">
                <ArrowLeft onclick={() => window.history.back()} size={20} />
            </div>
            {#if userProfile}
                <div>{userProfile.username}</div>
            {/if}
        </div>
        {#if userProfile}
            <div class="content">
                {#if userProfile.bannerUrl}
                    <img
                        src={userProfile.bannerUrl}
                        alt="User Banner"
                        class="user-banner"
                    />
                {/if}
                {#if userProfile.profilePictureUrl}
                    <img
                        src={userProfile.profilePictureUrl}
                        alt="User Icon"
                        class="user-icon"
                    />
                {/if}
            </div>
        {:else}
            <div class="not-found">Profile not found</div>
        {/if}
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
        position: relative;
    }

    .user-icon {
        width: 10rem;
        border-radius: 50%;
        position: absolute;
        z-index: 10;
        left: 1rem;
        top: 7rem;
        border: 1px solid rgb(47, 51, 54);
    }

    .user-banner {
        width: 99.9%;
        height: 15.38rem;
        object-fit: cover;
    }

    .not-found {
        width: 100%;
        padding: 1rem 0;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }
</style>
