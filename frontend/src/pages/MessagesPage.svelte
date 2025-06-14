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
        getUserChatRooms,
        connectToWebSocket,
        type Message,
        type ChatRoomSummary,
    } from "../lib/messages";
    import { onMount, onDestroy } from "svelte";

    let userData = $state<GetUserByTokenResponse | null>(null);
    let searchQuery = $state("");
    let isModalOpen = $state(false);
    let searchedUsers = $state<UserInfo[]>([]);
    let selectedUsers = $state<Map<string, boolean>>(new Map());
    let chatRooms = $state<ChatRoomSummary[]>([]);
    let selectedChatRoomId = $state<string | null>(null);
    let messages = $state<Message[]>([]);
    let newMessage = $state("");
    let ws: WebSocket | null = $state(null);

    onMount(async () => {
        userData = await getUserByToken();
        if (userData) {
            const result = await getUserChatRooms(userData.userId.toString());
            console.log("CHAT ROOMS FETCHED:", result);
            chatRooms = result.chat_rooms;
        }
    });

    onDestroy(() => {
        if (ws) {
            ws.close();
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
        const newSelectedUsers = new Map(selectedUsers);
        if (newSelectedUsers.has(userId)) {
            newSelectedUsers.delete(userId);
        } else {
            newSelectedUsers.set(userId, true);
        }
        selectedUsers = newSelectedUsers;
    }

    async function createNewChat() {
        if (userData && selectedUsers.size > 0) {
            const participantIds = Array.from(selectedUsers.keys());
            participantIds.push(userData.userId.toString());
            try {
                const request = {
                    creator_id: userData.userId.toString(),
                    participant_ids: participantIds,
                    is_direct_message: participantIds.length === 2,
                };
                const response = await createChatRoom(request);
                if (response.chat_room_id) {
                    closeModal();
                    const updatedRooms = await getUserChatRooms(
                        userData.userId.toString()
                    );
                    chatRooms = updatedRooms.chat_rooms;
                    selectedChatRoomId = response.chat_room_id;
                    await loadMessages(
                        response.chat_room_id,
                        userData.userId.toString()
                    );
                    connectWebSocket(response.chat_room_id);
                } else {
                    console.error("Create chat failed:", response);
                }
            } catch (error) {
                console.error("Failed to create chat room:", error);
            }
        }
    }

    async function loadMessages(chatRoomId: string, userId: string) {
        try {
            const result = await getMessages(chatRoomId, userId);
            messages = result.messages;
            console.log("MESSAGES FETCHED:", messages);
        } catch (error) {
            console.error("Failed to load messages:", error);
            messages = [];
        }
    }

    function sendNewMessage() {
        if (
            userData &&
            selectedChatRoomId &&
            newMessage.trim() &&
            ws &&
            ws.readyState === WebSocket.OPEN
        ) {
            try {
                const request = {
                    user_id: userData.userId.toString(),
                    chat_room_id: selectedChatRoomId,
                    content: newMessage,
                };
                ws.send(JSON.stringify(request));
                newMessage = "";
            } catch (error) {
                console.error("Failed to send message via WebSocket:", error);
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
        selectedUsers = new Map();
    }

    function selectChatRoom(chatRoomId: string) {
        selectedChatRoomId = chatRoomId;
        if (userData) {
            loadMessages(chatRoomId, userData.userId.toString());
            connectWebSocket(chatRoomId);
        }
    }

    function connectWebSocket(chatRoomId: string) {
        if (ws) {
            ws.close();
        }
        if (userData && chatRoomId) {
            connectToWebSocket(userData.userId.toString(), chatRoomId)
                .then((webSocket) => {
                    ws = webSocket;
                    console.log(
                        "WebSocket connected for chatRoomId:",
                        chatRoomId
                    );
                    ws.onmessage = (event) => {
                        const message: Message = JSON.parse(event.data);
                        messages = [...messages, message];
                        console.log("New message received:", message);
                    };
                    ws.onclose = () => {
                        ws = null;
                        console.log(
                            "WebSocket closed for chatRoomId:",
                            chatRoomId
                        );
                    };
                    ws.onerror = (error) => {
                        console.error(
                            "WebSocket error for chatRoomId:",
                            chatRoomId,
                            error
                        );
                    };
                })
                .catch((error) => {
                    console.error(
                        "Failed to connect WebSocket for chatRoomId:",
                        chatRoomId,
                        error
                    );
                });
        }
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
                            chatRoom.chat_room_id}
                        onclick={() => selectChatRoom(chatRoom.chat_room_id)}
                        role="button"
                        tabindex="0"
                        onkeypress={(e) =>
                            e.key === "Enter" &&
                            selectChatRoom(chatRoom.chat_room_id)}
                    >
                        {chatRoom.name}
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
                                class:self={message.user_id ===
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
                                        alt="#"
                                        class="selected-user-icon"
                                    />
                                {/if}
                            {/each}
                            <!-- Debug log -->
                            <p>
                                Selected users count: {Array.from(selectedUsers)
                                    .length}
                            </p>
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
        padding-top: 3rem;
        position: relative;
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
        position: absolute;
        top: 0;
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
        padding: 0.5rem 0;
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
        padding: 0.5rem 0.5rem;
        gap: 0.4rem;
        cursor: pointer;
        &:hover {
            background-color: #e1e1e1;
        }
    }

    .user-item.selected {
        border: 2px solid #1da1f2;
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
        height: 100%;
    }

    .messages {
        flex-grow: 1;
        overflow-y: scroll;
        max-height: 100%;
        padding: 0.5rem 1rem;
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
