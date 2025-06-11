<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import {
        getUserById,
        getUserByToken,
        type GetUserByIdResponse,
        type GetUserByTokenResponse,
        getFollowers,
        getFollowing,
        checkFollowStatus,
        followUser,
        unfollowUser,
    } from "../lib/users";
    import { onMount } from "svelte";

    const { userId, openThreadReply } = $props<{
        userId: string;
        openThreadReply: (threadId: string) => void;
    }>();

    let userData = $state<GetUserByTokenResponse | null>(null);
    let userProfile = $state<GetUserByIdResponse | null>(null);
    let error = $state("");
    let isFollowing = $state(false);
    let followerCount = $state(0);
    let followingCount = $state(0);

    let selectedProfileTab = $state(1);

    onMount(async () => {
        try {
            const [profileResponse, tokenResponse] = await Promise.all([
                getUserById(userId),
                getUserByToken(),
            ]);
            userProfile = profileResponse;
            userData = tokenResponse;

            // Check follow status if not the current user's profile
            if (userData && userData.userId.toString() !== userId) {
                const followStatus = await checkFollowStatus(userId);
                if (followStatus) {
                    isFollowing = followStatus.is_following;
                    console.log("Updated isFollowing:", isFollowing);
                }
            }

            // Fetch follower and following counts
            const [followers, following] = await Promise.all([
                getFollowers(userId),
                getFollowing(userId),
            ]);
            followerCount = followers ? followers.length : 0;
            followingCount = following ? following.length : 0;
        } catch (err) {
            error = "User profile not found";
        }
    });

    function formatDate(createdAt: string): string {
        const date = new Date(createdAt);
        return date.toLocaleDateString("en-US", {
            year: "numeric",
            month: "long",
            day: "numeric",
        });
    }

    async function handleFollow() {
        if (userData && userId) {
            const response = await followUser(userId);
            if (response && response.success) {
                isFollowing = true;
            }
            const [followers, following] = await Promise.all([
                getFollowers(userId),
                getFollowing(userId),
            ]);
            followerCount = followers ? followers.length : 0;
            followingCount = following ? following.length : 0;
        }
    }

    async function handleUnfollow() {
        if (userData && userId) {
            const response = await unfollowUser(userId);
            if (response && response.success) {
                isFollowing = false;
            }
        }
        const [followers, following] = await Promise.all([
            getFollowers(userId),
            getFollowing(userId),
        ]);
        followerCount = followers ? followers.length : 0;
        followingCount = following ? following.length : 0;
    }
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
            <div class="profile-details">
                <div class="profile-header">
                    <div>
                        <h2>{userProfile.username}</h2>
                        <div class="pale-text">{userProfile.name}</div>
                        <div style="padding: 0.5rem 0;">{userProfile.bio}</div>
                    </div>
                    <div>Joined on {formatDate(userProfile.createdAt)}</div>
                    <div class="profile-metrics">
                        <div>
                            {followingCount}
                            <span class="pale-text">Following</span>
                        </div>
                        <div>
                            {followerCount}
                            <span class="pale-text">Followers</span>
                        </div>
                    </div>
                </div>

                {#if userData && userData.userId.toString() !== userId}
                    {#if isFollowing}
                        <button
                            class="blue-button"
                            onclick={(event) => {
                                event.stopPropagation();
                                handleUnfollow();
                            }}
                            style="width: 10rem;"
                        >
                            Unfollow
                        </button>
                    {:else}
                        <button
                            class="blue-button"
                            onclick={(event) => {
                                event.stopPropagation();
                                handleFollow();
                            }}
                            style="width: 10rem;"
                        >
                            Follow
                        </button>
                    {/if}
                {/if}
            </div>
        {:else}
            <div class="not-found">Profile not found</div>
        {/if}
        <div class="profile-tab">
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 1) selectedProfileTab = 1;
                }}
            >
                <span>Posts</span>
                {#if selectedProfileTab === 1}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 2) selectedProfileTab = 2;
                }}
            >
                <span>Replies</span>
                {#if selectedProfileTab === 2}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 3) selectedProfileTab = 3;
                }}
            >
                <span>Likes</span>
                {#if selectedProfileTab === 3}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
            <button
                class="profile-tab-button themed-background themed-text themed-hover"
                onclick={() => {
                    if (selectedProfileTab !== 4) selectedProfileTab = 4;
                }}
            >
                <span>Media</span>
                {#if selectedProfileTab === 4}
                    <div class="profile-tab-marker"></div>
                {/if}
            </button>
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
        position: relative;
    }

    .user-icon {
        width: 10rem;
        height: 10rem;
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

    .profile-details {
        width: 100%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        padding: 1.5rem 1rem;
        margin-top: 0.3rem;
        gap: 0.5rem;
    }

    .profile-header {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
    }

    .profile-metrics {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .profile-tab {
        width: 100%;
        height: 3rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .profile-tab-button {
        width: 24.9%;
        height: 100%;
        outline: none;
        border: none;
        cursor: pointer;
        position: relative;
    }

    .profile-tab-marker {
        position: absolute;
        width: 2rem;
        height: 0.2rem;
        background-color: #00a6ff;
        bottom: 0;
        left: 39%;
        border-radius: 1rem;
    }
</style>
