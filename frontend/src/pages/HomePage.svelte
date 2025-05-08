<script lang="ts">
    import { CalendarCheck, Image, LayoutList, MapPin } from "lucide-svelte";
    import { getUserByToken } from "../lib/users";
    import type { GetUserByTokenResponse } from "../models/models";
    import { onMount } from "svelte";
    import { navigate } from "svelte5-router";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let selectedHeaderTab = $state(1);

    onMount(async () => {
        userData = await getUserByToken();
    });

    let postInputValue = $state("");
    let textareaElement = $state<HTMLTextAreaElement | null>(null);

    function adjustTextareaHeight() {
        if (textareaElement) {
            textareaElement.style.height = "auto";
            const maxHeight = 800;
            const newHeight = Math.min(textareaElement.scrollHeight, maxHeight);
            textareaElement.style.height = `${newHeight}px`;
        }
    }

    $effect(() => {
        if (textareaElement) {
            adjustTextareaHeight();
            const handleInput = () => adjustTextareaHeight();
            textareaElement.addEventListener("input", handleInput);

            return () =>
                textareaElement!.removeEventListener("input", handleInput);
        }
    });

    let showReplySetting = $state(false);
    let replySetting = $state("Everyone");

    function toggleReplySetting() {
        showReplySetting = !showReplySetting;
    }

    function setReplySetting(value: string) {
        replySetting = value;
    }

    function closeReplySetting(event: MouseEvent) {
        if (!(event.target as HTMLElement).closest(".reply-setting-popup")) {
            showReplySetting = false;
        }
    }
</script>

<main>
    <div class="main-container hide-scrollbar">
        <div class="header-tab">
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
                ><span>Following</span>
                {#if selectedHeaderTab === 2}
                    <div class="header-tab-marker"></div>
                {/if}
            </button>
        </div>
        <div class="post-thread-menu">
            <img
                src={userData && userData.profilePictureUrl}
                alt="#"
                class="profile-picture"
            />
            <div class="post-thread-input-menu">
                <textarea
                    class="post-thread-input themed-background themed-text-invert"
                    bind:this={textareaElement}
                    bind:value={postInputValue}
                    placeholder="What's happening?"
                >
                </textarea>
                <div class="reply-setting-menu">
                    <button
                        class="reply-setting blue-text"
                        onclick={toggleReplySetting}
                    >
                        {replySetting} can reply
                    </button>
                    {#if showReplySetting}
                        <div
                            class="reply-setting-popup themed-background themed-text"
                        >
                            <label>
                                <input
                                    type="radio"
                                    name="replySetting"
                                    value="Everyone"
                                    checked={replySetting === "Everyone"}
                                    onchange={() => setReplySetting("Everyone")}
                                /> Everyone
                            </label>
                            <label>
                                <input
                                    type="radio"
                                    name="replySetting"
                                    value="People you follow"
                                    checked={replySetting ===
                                        "People you follow"}
                                    onchange={() =>
                                        setReplySetting("People you follow")}
                                /> People you follow
                            </label>
                            <label>
                                <input
                                    type="radio"
                                    name="replySetting"
                                    value="Verified accounts"
                                    checked={replySetting ===
                                        "Verified accounts"}
                                    onchange={() =>
                                        setReplySetting("Verified accounts")}
                                /> Verified accounts
                            </label>
                            <label>
                                <input
                                    type="radio"
                                    name="replySetting"
                                    value="Only mentioned"
                                    checked={replySetting === "Only mentioned"}
                                    onchange={() =>
                                        setReplySetting("Only mentioned")}
                                /> Only mentioned
                            </label>
                            <div class="done-button-container">
                                <button
                                    class="done-button blue-button"
                                    onclick={toggleReplySetting}>Done</button
                                >
                            </div>
                        </div>
                    {/if}
                </div>
                <div class="post-thread-options">
                    <div class="post-thread-options-menu">
                        <button class="post-thread-options-button">
                            <Image size={18} />
                        </button>
                        <button class="post-thread-options-button">
                            <LayoutList size={18} />
                        </button>
                        <button class="post-thread-options-button">
                            <CalendarCheck size={18} />
                        </button>
                        <button class="post-thread-options-button">
                            <MapPin size={18} />
                        </button>
                    </div>
                    <button class="post-button button">
                        Post
                    </button>
                </div>
            </div>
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
        justify-content: center;
        align-items: center;
    }

    .header-tab-button {
        width: 49.8%;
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

    .post-thread-menu {
        width: 100%;
        min-height: 6rem;
        border-bottom: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: start;
        padding: 0.5rem 0.5rem;
        gap: 1rem;
    }

    .profile-picture {
        width: 2rem;
        height: 2rem;
        border-radius: 50%;
        background-color: black;
    }

    .post-thread-input-menu {
        padding-top: 0.5rem;
        width: 90%;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        gap: 0.3rem;
    }

    .post-thread-input {
        width: 100%;
        resize: none;
        max-height: 30rem;
        overflow-y: auto;
        box-sizing: border-box;
        border: none;
        outline: none;
        font-size: 1rem;
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        padding-right: 0.5rem;
    }

    .reply-setting-menu {
        position: relative;
    }

    .reply-setting {
        font-size: 0.8rem;
        font-weight: bold;
        outline: none;
        background: none;
        border: none;
        cursor: pointer;
    }

    .reply-setting-popup {
        position: absolute;
        border: 1px solid rgb(47, 51, 54);
        border-radius: 0.5rem;
        padding: 0.5rem;
        z-index: 10;
        margin-top: 0.25rem;
        width: 15rem;
        box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;

        label {
            display: block;
            padding: 0.25rem 0.5rem;
            cursor: pointer;

            input {
                margin-right: 0.5rem;
            }
        }

        .done-button-container {
            width: 100%;
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            padding: 0.5rem 0;
        }

        .done-button {
            width: 7rem;
        }
    }

    .post-thread-options {
        width: 95%;
        border-top: 1px solid rgb(47, 51, 54);
        padding-top: 0.4rem;
        display: flex;
        flex-direction: row;
        justify-content: space-between;
        align-items: center;

        .post-thread-options-button {
            color: #00a6ff;
            outline: none;
            border: none;
            background: none;
        }

        .post-thread-options-menu {
            display: flex;
            flex-direction: row;
            justify-content: center;
            align-items: center;
            gap: 0.75rem;
        }
    }

    .post-button {
        font-weight: bold;
    }
</style>
