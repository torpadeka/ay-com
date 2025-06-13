<script lang="ts">
    import { ArrowLeft, LucideMessageSquarePlus, Send } from "lucide-svelte";
    import {
        getUserByToken,
        type GetUserByTokenResponse,
        searchUsers,
        type UserInfo,
    } from "../lib/users";
    import {
        createChatRoom,
        getMessages,
        sendMessage,
        getUserChatRooms,
        type ChatRoom,
        type Message,
    } from "../lib/messages";
    import { onMount } from "svelte";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let searchQuery = $state("");
    let isModalOpen = $state(false);
    let searchedUsers = $state<UserInfo[]>([]);
    let selectedUsers = $state<Set<string>>(new Set());
    let chatRooms = $state<ChatRoom[]>([]);
    let selectedChatRoomId = $state<string | null>(null);
    let messages = $state<Message[]>([]);
    let newMessage = $state("");

    onMount(async () => {
        userData = await getUserByToken();
        if (userData) {
            const result = await getUserChatRooms(userData.userId.toString());
            chatRooms = result.chatRooms;
            if (chatRooms && chatRooms.length > 0) {
                selectedChatRoomId = chatRooms[0].chatRoomId;
                await loadMessages(chatRooms[0].chatRoomId);
            }
        }
    });

    async function handleSearch() {
        if (searchQuery.trim()) {
            try {
                const result = await searchUsers(searchQuery);
                searchedUsers = result.users;
            } catch (error) {
                console.error("Search failed:", error);
                searchedUsers = [];
            }
        } else {
            searchedUsers = [];
        }
    }

    function toggleUserSelection(userId: string) {
        console.log("Selecting user:", userId);
        console.log("Selected user:", selectedUsers);
        if (selectedUsers.has(userId)) {
            selectedUsers.delete(userId);
        } else {
            selectedUsers.add(userId);
        }
    }

    async function createNewChat() {
        if (userData && selectedUsers.size > 0) {
            const participantIds = Array.from(selectedUsers);
            participantIds.push(userData.userId.toString()); // Add the current user
            try {
                const request = {
                    creatorId: userData.userId.toString(),
                    participantIds,
                };
                const response = await createChatRoom(request);
                if (response.success) {
                    closeModal();
                    const updatedRooms = await getUserChatRooms(
                        userData.userId.toString()
                    );
                    chatRooms = updatedRooms.chatRooms;
                    selectedChatRoomId = response.chatRoomId;
                    await loadMessages(response.chatRoomId);
                }
            } catch (error) {
                console.error("Failed to create chat room:", error);
            }
        }
    }

    async function loadMessages(chatRoomId: string) {
        try {
            const result = await getMessages(chatRoomId);
            messages = result.messages;
        } catch (error) {
            console.error("Failed to load messages:", error);
            messages = [];
        }
    }

    async function sendNewMessage() {
        if (userData && selectedChatRoomId && newMessage.trim()) {
            try {
                const request = {
                    userId: userData.userId.toString(),
                    chatRoomId: selectedChatRoomId,
                    content: newMessage,
                };
                const response = await sendMessage(request);
                if (response.success) {
                    newMessage = "";
                    await loadMessages(selectedChatRoomId);
                }
            } catch (error) {
                console.error("Failed to send message:", error);
            }
        }
    }

    function openModal() {
        isModalOpen = true;
    }

    function closeModal() {
        isModalOpen = false;
        searchQuery = "";
        searchedUsers = [];
        selectedUsers.clear();
    }

    function selectChatRoom(chatRoomId: string) {
        selectedChatRoomId = chatRoomId;
        loadMessages(chatRoomId);
    }
</script>

<main>
    <div class="main-container">
        <div class="left-bar">
            <div class="header-tab">
                <div class="left-header-tab">
                    <div class="back-button">
                        <ArrowLeft
                            onclick={() => window.history.back()}
                            size={20}
                        />
                    </div>
                    <div>Messages</div>
                </div>
                <div
                    class="right-header-tab"
                    onclick={openModal}
                    role="button"
                    tabindex="0"
                    onkeypress={(e) => e.key === "Enter" && closeModal()}
                >
                    <LucideMessageSquarePlus />
                </div>
            </div>
            <div class="chat-rooms">
                {#each chatRooms as chatRoom}
                    <div
                        class="chat-room-item"
                        class:selected={selectedChatRoomId ===
                            chatRoom.chatRoomId}
                        onclick={() => selectChatRoom(chatRoom.chatRoomId)}
                        role="button"
                        tabindex="0"
                        onkeypress={(e) =>
                            e.key === "Enter" &&
                            selectChatRoom(chatRoom.chatRoomId)}
                    >
                        {chatRoom.name ||
                            chatRoom.participantIds
                                .filter(
                                    (id) => id !== userData?.userId.toString()
                                )
                                .join(", ")}
                    </div>
                {/each}
            </div>
        </div>
        <div class="right-bar">
            {#if selectedChatRoomId}
                <div class="messages-container">
                    <div class="messages">
                        {#each messages as message}
                            <div
                                class="message-bubble"
                                class:self={message.userId ===
                                    userData?.userId.toString()}
                            >
                                {message.content}
                            </div>
                        {/each}
                    </div>
                    <div class="message-input">
                        <input
                            type="text"
                            bind:value={newMessage}
                            placeholder="Type a message..."
                            onkeydown={(e) =>
                                e.key === "Enter" && sendNewMessage()}
                        />
                        <button
                            onclick={sendNewMessage}
                            disabled={!newMessage.trim()}
                        >
                            <Send size={20} />
                        </button>
                    </div>
                </div>
            {:else}
                <p>Select a chat room to start messaging.</p>
            {/if}
        </div>

        {#if isModalOpen}
            <div
                class="modal-overlay"
                onclick={closeModal}
                role="button"
                tabindex="0"
                onkeypress={(e) => e.key === "Enter" && closeModal()}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-content">
                    <h2>New Message</h2>
                    <div>
                        <input
                            class="input-bar search-bar"
                            type="text"
                            placeholder="Search people..."
                            bind:value={searchQuery}
                            oninput={handleSearch}
                        />
                    </div>
                    {#if Array.from(selectedUsers).length > 0}
                        <div class="selected-users">
                            {#each searchedUsers as user}
                                {#if selectedUsers.has(user.user_id)}
                                    <img
                                        src={user.profile_picture_url ||
                                            "/default-avatar.png"}
                                        alt={user.name || user.username}
                                        class="selected-user-icon"
                                    />
                                {/if}
                            {/each}
                        </div>
                    {/if}
                    {#if searchedUsers.length > 0}
                        <div class="user-list">
                            {#each searchedUsers as user}
                                <div
                                    class="user-item"
                                    class:selected={selectedUsers.has(
                                        user.user_id
                                    )}
                                    onclick={() =>
                                        toggleUserSelection(user.user_id)}
                                    role="button"
                                    tabindex="0"
                                    onkeypress={(e) =>
                                        e.key === "Enter" &&
                                        toggleUserSelection(user.user_id)}
                                >
                                    {#if user.profile_picture_url}
                                        <img
                                            src={user.profile_picture_url}
                                            alt="#"
                                            class="user-icon"
                                        />
                                    {/if}
                                    <span>{user.name || user.username}</span>
                                </div>
                            {/each}
                        </div>
                        <button
                            class="create-chat-button blue-button"
                            onclick={createNewChat}
                            disabled={selectedUsers.size === 0}
                        >
                            Create Chat
                        </button>
                    {:else if searchQuery.trim() && searchedUsers.length === 0}
                        <p>No users found.</p>
                    {/if}
                </div>
            </div>
        {/if}
    </div>
</main>

<style lang="scss">
    .main-container {
        width: 52rem;
        height: 100vh;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .left-bar {
        width: 24rem;
        height: 100%;
        border-right: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: column;
    }

    .right-bar {
        width: 28rem;
        height: 100%;
        display: flex;
        flex-direction: column;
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

    .left-header-tab {
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: center;
        gap: 1rem;
    }

    .right-header-tab {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .back-button {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
        cursor: pointer;
    }

    .modal {
        position: fixed;
        top: 50%;
        left: 50%;
        transform: translate(-50%, -50%);
        padding: 1.5rem;
        border-radius: 0.25rem;
        z-index: 1001;
        width: 32rem;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    }

    .modal-content h2 {
        margin-bottom: 1rem;
        font-size: 1.25rem;
        font-weight: 600;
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

    .search-bar {
        width: 100%;
        margin-bottom: 1rem;
        padding-left: 0.5rem;
    }

    .selected-users {
        display: flex;
        flex-direction: row;
        gap: 0.5rem;
        margin-bottom: 1rem;
        flex-wrap: wrap;
    }

    .selected-user-icon {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        border: 2px solid #1da1f2;
    }

    .user-list {
        overflow-y: auto;
        margin-bottom: 1rem;
        width: 100%;
        padding: 0.5rem 1rem;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: start;
        max-height: 20rem;
    }

    .user-item {
        display: flex;
        justify-content: center;
        align-items: center;
        padding: 0.5rem 0;
        gap: 0.4rem;
        cursor: pointer;
        &:hover {
            background-color: #e1e1e1;
        }
    }

    .user-item.selected {
        background-color: #d1e7dd;
    }

    .user-icon {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        margin-right: 0.5rem;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .chat-rooms {
        flex-grow: 1;
        overflow-y: auto;
    }

    .chat-room-item {
        padding: 0.5rem 1rem;
        cursor: pointer;
        &:hover {
            background-color: #f1f1f1;
        }
    }

    .chat-room-item.selected {
        background-color: #e0e0e0;
        font-weight: bold;
    }

    .messages-container {
        flex-grow: 1;
        display: flex;
        flex-direction: column;
        padding: 1rem;
    }

    .messages {
        flex-grow: 1;
        overflow-y: auto;
        padding: 1rem 0;
    }

    .message-bubble {
        max-width: 70%;
        padding: 0.5rem 1rem;
        margin: 0.5rem 0;
        border-radius: 0.5rem;
        background-color: #e9ecef;
    }

    .message-bubble.self {
        margin-left: auto;
        background-color: #1da1f2;
        color: white;
    }

    .message-input {
        display: flex;
        gap: 0.5rem;
        padding: 0.5rem;
        border-top: 1px solid rgb(47, 51, 54);
    }

    .message-input input {
        flex-grow: 1;
        padding: 0.5rem;
        border: 1px solid #ccc;
        border-radius: 0.25rem;
    }

    .message-input button {
        padding: 0.5rem;
        background-color: #1da1f2;
        color: white;
        border: none;
        border-radius: 0.25rem;
        cursor: pointer;
        &:disabled {
            background-color: #cccccc;
            cursor: not-allowed;
        }
    }
</style>
