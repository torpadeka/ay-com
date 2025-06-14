<script lang="ts">
    import {
        ArrowLeft,
        ArrowUpFromLine,
        Boxes,
        LucideMessageSquarePlus,
        Send,
        X,
        FileBadge, // Import X icon for remove button
    } from "lucide-svelte";
    import {
        getUserByToken,
        getUserById,
        type GetUserByTokenResponse,
        searchUsers,
        type UserInfo,
    } from "../lib/users";
    import {
        createChatRoom,
        getMessages,
        getUserChatRooms,
        connectToWebSocket,
        getChatRoomParticipants,
        type Message,
        type ChatRoomSummary,
        sendMessage,
    } from "../lib/messages";
    import { onMount, onDestroy } from "svelte";

    interface ExtendedChatRoomSummary extends ChatRoomSummary {
        otherParticipant?: GetUserByTokenResponse;
    }

    let userData = $state<GetUserByTokenResponse | null>(null);
    let searchQuery = $state("");
    let isModalOpen = $state(false);
    let searchedUsers = $state<UserInfo[]>([]);
    let selectedUsers = $state<Map<string, boolean>>(new Map());
    let chatRooms = $state<ExtendedChatRoomSummary[]>([]);
    let selectedChatRoomId = $state<string | null>(null);
    let messages = $state<Message[]>([]);
    let newMessage = $state("");
    let selectedFiles = $state<File[]>([]);
    let ws: WebSocket | null = $state(null);
    let userProfiles = $state<Map<string, GetUserByTokenResponse>>(new Map());
    let fileInput: HTMLInputElement | null = $state(null);

    onMount(async () => {
        userData = await getUserByToken();
        if (userData) {
            const result = await getUserChatRooms(userData.userId.toString());
            chatRooms = result.chat_rooms as ExtendedChatRoomSummary[];
            await fetchChatRoomParticipants();
        } else {
            console.error("User data not loaded");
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
                searchedUsers = result.users.filter(
                    (user) => user.user_id !== userData?.userId.toString()
                );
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
            let name: string | undefined = undefined;
            if (participantIds.length > 2) {
                const names = await Promise.all(
                    participantIds
                        .filter((id) => id !== userData!.userId.toString())
                        .map(async (id) => {
                            let profile = userProfiles.get(id);
                            if (!profile) {
                                profile = await getUserById(id);
                                if (profile) userProfiles.set(id, profile);
                            }
                            return (
                                profile?.name || profile?.username || "Unknown"
                            );
                        })
                );
                name = names.join(", ");
            }
            try {
                const request = {
                    creator_id: userData.userId.toString(),
                    participant_ids: participantIds,
                    name,
                    is_direct_message: participantIds.length === 2,
                };
                const response = await createChatRoom(request);
                if (response.chat_room_id) {
                    closeModal();
                    const updatedRooms = await getUserChatRooms(
                        userData.userId.toString()
                    );
                    chatRooms = updatedRooms.chat_rooms.map((room) => {
                        const existingRoom = chatRooms.find(
                            (r) => r.chat_room_id === room.chat_room_id
                        );
                        return existingRoom || room;
                    }) as ExtendedChatRoomSummary[];
                    await fetchChatRoomParticipants();
                    selectedChatRoomId = response.chat_room_id;
                    if (userData) {
                        await loadMessages(
                            response.chat_room_id,
                            userData.userId.toString()
                        );
                        connectWebSocket(response.chat_room_id);
                    }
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

    async function sendNewMessage() {
        if (!userData || !selectedChatRoomId) {
            console.error(
                "Cannot send message: userData or selectedChatRoomId is null",
                { userData, selectedChatRoomId }
            );
            return;
        }
        try {
            const request = {
                user_id: userData.userId.toString(),
                chat_room_id: selectedChatRoomId,
                content: newMessage.trim() || "",
                files: selectedFiles as File[], // Explicitly cast to File[]
            };
            console.log("Sending message with request:", request);
            await sendMessage(request);
            newMessage = "";
            selectedFiles = [];
            if (userData) {
                await loadMessages(
                    selectedChatRoomId,
                    userData.userId.toString()
                );
            }
        } catch (error) {
            console.error("Failed to send message:", error);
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

    async function fetchChatRoomParticipants() {
        if (userData) {
            const promises = chatRooms.map(async (chatRoom) => {
                if (chatRoom.is_direct_message) {
                    const result = await getChatRoomParticipants(
                        chatRoom.chat_room_id,
                        userData!.userId.toString()
                    );
                    const otherParticipantId = result.participant_ids.find(
                        (id) => id !== userData!.userId.toString()
                    );
                    if (otherParticipantId) {
                        let profile = userProfiles.get(otherParticipantId);
                        if (!profile) {
                            profile = await getUserById(otherParticipantId);
                            if (profile)
                                userProfiles.set(otherParticipantId, profile);
                        }
                        return { ...chatRoom, otherParticipant: profile };
                    }
                }
                return chatRoom;
            });
            chatRooms = (await Promise.all(
                promises
            )) as ExtendedChatRoomSummary[];
        }
    }

    function handleFileChange(event: Event) {
        const target = event.target as HTMLInputElement;
        if (target.files) {
            selectedFiles = Array.from(target.files) as File[]; // Explicitly cast to File[]
        }
    }

    function triggerFileInput() {
        if (fileInput) {
            fileInput.click();
        } else {
            console.error("fileInput is not bound");
        }
    }

    function removeFile(index: number) {
        selectedFiles = selectedFiles.filter((_, i) => i !== index);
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
                {#each chatRooms as chatRoom (chatRoom.chat_room_id)}
                    <div
                        class={"chat-room-item themed-hover " +
                            (selectedChatRoomId === chatRoom.chat_room_id
                                ? "themed-selected"
                                : "")}
                        onclick={() => selectChatRoom(chatRoom.chat_room_id)}
                        role="button"
                        tabindex="0"
                        onkeypress={(e) =>
                            e.key === "Enter" &&
                            selectChatRoom(chatRoom.chat_room_id)}
                    >
                        {#if chatRoom.is_direct_message && chatRoom.otherParticipant}
                            <img
                                src={chatRoom.otherParticipant
                                    .profilePictureUrl || "/default-avatar.png"}
                                alt="#"
                                class="user-icon"
                            />
                            <span
                                >{chatRoom.otherParticipant.name ||
                                    chatRoom.otherParticipant.username}</span
                            >
                        {:else}
                            <div class="user-icon group">
                                <Boxes size={20} />
                            </div>
                            <span>{chatRoom.name || "Unnamed Group"}</span>
                        {/if}
                    </div>
                {/each}
            </div>
        </div>
        <div class="right-bar">
            {#if selectedChatRoomId}
                <div class="messages-container">
                    <div class="messages">
                        {#each messages as message (message.id)}
                            {#if message.user_id === userData?.userId.toString()}
                                <div class="message">
                                    <div
                                        class="message-bubble"
                                        class:self={message.user_id ===
                                            userData?.userId.toString()}
                                    >
                                        <span>{message.content}</span>
                                        {#if message.media_urls && message.media_urls.length > 0}
                                            {#each message.media_urls as url}
                                                <img
                                                    src={url}
                                                    alt="Attached media"
                                                    class="media-preview"
                                                />
                                            {/each}
                                        {/if}
                                    </div>
                                    <div class="message-icon">
                                        <img
                                            src={message.user_id ===
                                            userData?.userId.toString()
                                                ? userData.profilePictureUrl
                                                : userProfiles.get(
                                                      message.user_id
                                                  )?.profilePictureUrl}
                                            alt="#"
                                            class="user-icon"
                                        />
                                    </div>
                                </div>
                            {:else}
                                <div class="message">
                                    <div class="message-icon">
                                        <img
                                            src={message.user_id ===
                                            userData?.userId.toString()
                                                ? userData.profilePictureUrl
                                                : userProfiles.get(
                                                      message.user_id
                                                  )?.profilePictureUrl}
                                            alt="#"
                                            class="user-icon"
                                        />
                                    </div>
                                    <div
                                        class="message-bubble"
                                        class:self={message.user_id ===
                                            userData?.userId.toString()}
                                    >
                                        <span>{message.content}</span>
                                        {#if message.media_urls && message.media_urls.length > 0}
                                            {#each message.media_urls as url}
                                                <img
                                                    src={url}
                                                    alt="Attached media"
                                                    class="media-preview"
                                                />
                                            {/each}
                                        {/if}
                                    </div>
                                </div>
                            {/if}
                        {/each}
                    </div>
                    <div class="file-list">
                        {#if selectedFiles.length > 0}
                            {#each selectedFiles as file, index (index)}
                                <div class="file-item">
                                    <FileBadge size={20} />
                                    <span class="file-name">{file.name}</span>
                                    <button
                                        class="remove-file"
                                        onclick={() => removeFile(index)}
                                    >
                                        <X size={16} />
                                    </button>
                                </div>
                            {/each}
                        {/if}
                    </div>
                    <div class="message-input">
                        <input
                            type="text"
                            bind:value={newMessage}
                            placeholder="Type a message..."
                            class="input-bar"
                            onkeydown={(e) =>
                                e.key === "Enter" && sendNewMessage()}
                        />
                        <button
                            onclick={triggerFileInput}
                            class="blue-button"
                            title="Attach files"
                            aria-label="Upload Files"
                        >
                            <ArrowUpFromLine size={20} />
                        </button>
                        <input
                            type="file"
                            multiple
                            bind:this={fileInput}
                            onchange={handleFileChange}
                            class="file-input"
                        />
                        <button
                            onclick={sendNewMessage}
                            disabled={!newMessage.trim() &&
                                selectedFiles.length === 0}
                            class="blue-button"
                        >
                            <Send size={20} />
                        </button>
                    </div>
                </div>
            {:else}
                <div class="message-list-placeholder">
                    Select a chat room to start messaging.
                </div>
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
                        </div>
                    {/if}
                    {#if searchedUsers.length > 0}
                        <div class="user-list">
                            {#each searchedUsers as user}
                                <div
                                    class="user-item themed-hover"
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
                        <div class="create-chat-container">
                            <button
                                class="create-chat-button blue-button"
                                onclick={createNewChat}
                                disabled={selectedUsers.size === 0}
                            >
                                Create Chat
                            </button>
                        </div>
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
        width: 20rem;
        height: 100%;
        border-right: 1px solid rgb(47, 51, 54);
        display: flex;
        flex-direction: column;
        padding-top: 3rem;
        position: relative;
    }

    .right-bar {
        width: 32rem;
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
        gap: 0.2rem;
    }

    .user-item {
        width: 100%;
        display: flex;
        justify-content: start;
        align-items: center;
        padding: 0.5rem 0.5rem;
        gap: 0.4rem;
        cursor: pointer;
    }

    .user-item.selected {
        border: 2px solid #1da1f2;
        border-radius: 1rem;
    }

    .create-chat-container {
        width: 100%;
        display: flex;
        justify-content: end;
        align-items: center;
    }

    .user-icon {
        width: 30px;
        height: 30px;
        border-radius: 50%;
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .user-icon,
    .group {
        border: 1px solid rgb(47, 51, 54);
    }

    .chat-rooms {
        flex-grow: 1;
        overflow-y: auto;
    }

    .chat-room-item {
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: center;
        gap: 0.5rem;
        padding: 0.5rem 1rem;
        cursor: pointer;
        border-bottom: 1px solid rgb(47, 51, 54);

        &:hover {
            background-color: #f1f1f1;
        }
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

    .message {
        display: flex;
        justify-content: start;
        align-items: center;
        gap: 0.5rem;
        margin: 0.5rem;
    }

    .message-icon {
        display: flex;
        flex-direction: row;
        justify-content: center;
        align-items: center;
    }

    .message-bubble {
        max-width: 70%;
        padding: 0.5rem 1rem;
        border-radius: 0.5rem;
        border: 1px solid rgb(47, 51, 54);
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
        justify-content: center;
        align-items: center;
    }

    .message-input input[type="text"] {
        flex-grow: 1;
        padding: 0.5rem;
        border-radius: 0.25rem;
    }

    .message-input .file-input {
        display: none; // Hide the file input
    }

    .message-list-placeholder {
        width: 100%;
        height: 100%;
        display: flex;
        justify-content: center;
        align-items: center;
    }

    .media-preview {
        max-width: 100px;
        max-height: 100px;
        margin-top: 0.5rem;
        border-radius: 0.25rem;
    }

    .file-list {
        padding: 0.5rem 1rem;
        max-height: 100px;
        overflow-y: auto;
        border-bottom: 1px solid rgb(47, 51, 54);
    }

    .file-item {
        display: flex;
        align-items: center;
        gap: 0.5rem;
        margin-bottom: 0.25rem;
        padding: 0.25rem;
        background-color: #f9f9f9;
        border-radius: 0.25rem;
    }

    .file-name {
        flex-grow: 1;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
    }

    .remove-file {
        background: none;
        border: none;
        cursor: pointer;
        color: #dc3545;
        padding: 0;
    }
</style>
