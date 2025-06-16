<script lang="ts">
    import {
        ArrowLeft,
        ArrowUpFromLine,
        Boxes,
        LucideMessageSquarePlus,
        Send,
        X,
        FileBadge,
        FileAxis3D,
        FileSpreadsheet,
        MoreVertical,
        Search,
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
        unsendMessage,
        addParticipant,
        removeParticipant,
        searchMessages,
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
    let showParticipantModal = $state<{
        open: boolean;
        chatRoomId: string | null;
    }>({
        open: false,
        chatRoomId: null,
    });
    let participants = $state<string[]>([]);
    let showSearchModal = $state<{ open: boolean; results: Message[] }>({
        open: false,
        results: [],
    });

    let showSpamModal = $state(false);

    onMount(async () => {
        userData = await getUserByToken();
        if (userData) {
            const result = await getUserChatRooms(userData.userId.toString());
            chatRooms = result.chat_rooms as ExtendedChatRoomSummary[];
            chatRooms.forEach(async (room) => {
                await fetchChatRoomParticipants(room.chat_room_id);
            });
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
                files: selectedFiles as File[],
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
            if (
                error instanceof Error &&
                error.message === "Message blocked due to spam detection"
            ) {
                console.log("SPAM DETECTED");
                showSpamModal = true;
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
                        console.log("New message received:", message);
                        if (message.is_unsent) {
                            messages = messages.filter(
                                (m) => m.id !== message.id
                            );
                        } else {
                            messages = [...messages, message];
                        }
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

    async function fetchChatRoomParticipants(chatRoomId?: string) {
        const idToFetch = chatRoomId || selectedChatRoomId;
        if (userData && idToFetch) {
            try {
                const result = await getChatRoomParticipants(
                    idToFetch,
                    userData.userId.toString()
                );
                console.log("FETCHED PARTICIPANTS:", result);
                participants = result.participant_ids;

                // Fetch profiles for all participants and store in userProfiles
                const profilePromises = result.participant_ids.map(
                    async (participantId) => {
                        if (!userProfiles.has(participantId)) {
                            const profile = await getUserById(participantId);
                            if (profile) {
                                userProfiles.set(participantId, profile);
                            }
                        }
                    }
                );
                await Promise.all(profilePromises);

                const promises = chatRooms.map(async (chatRoom) => {
                    if (chatRoom.is_direct_message) {
                        const otherParticipantId = result.participant_ids.find(
                            (id) => id !== userData!.userId.toString()
                        );
                        if (otherParticipantId) {
                            let profile = userProfiles.get(otherParticipantId);
                            if (!profile) {
                                profile = await getUserById(otherParticipantId);
                                if (profile)
                                    userProfiles.set(
                                        otherParticipantId,
                                        profile
                                    );
                            }
                            return { ...chatRoom, otherParticipant: profile };
                        }
                    }
                    return chatRoom;
                });
                chatRooms = (await Promise.all(
                    promises
                )) as ExtendedChatRoomSummary[];
            } catch (error) {
                console.error("Failed to fetch chat room participants:", error);
            }
        }
    }

    function handleFileChange(event: Event) {
        const target = event.target as HTMLInputElement;
        if (target.files) {
            selectedFiles = Array.from(target.files) as File[];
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

    function getMediaType(url: string): "image" | "gif" | "video" | "unknown" {
        const extension = url.split(".").pop()?.toLowerCase();
        if (!extension) return "unknown";
        const imageExtensions = ["jpg", "jpeg", "png"];
        const videoExtensions = ["mp4", "webm", "ogg"];
        if (extension === "gif") return "gif";
        if (imageExtensions.includes(extension)) return "image";
        if (videoExtensions.includes(extension)) return "video";
        return "unknown";
    }

    async function handleUnsendMessage(messageId: string) {
        try {
            await unsendMessage(messageId, userData!.userId.toString());
            messages = messages.filter((m) => m.id !== messageId);
        } catch (error) {
            console.error("Failed to unsend message:", error);
            if (userData && selectedChatRoomId) {
                await loadMessages(
                    selectedChatRoomId,
                    userData.userId.toString()
                );
            }
        }
    }

    function isWithinLastMinute(createdAt: string): boolean {
        const messageTime = new Date(createdAt);
        const now = new Date();
        const diffMs = now.getTime() - messageTime.getTime();
        return diffMs < 60000; // 1 minute = 60,000 ms
    }

    function truncateName(name: string | undefined): string {
        if (!name) return "Unnamed";
        return name.length > 24 ? name.slice(0, 24) + "..." : name;
    }

    async function addNewParticipant(userId: string) {
        if (showParticipantModal.chatRoomId && userData) {
            try {
                await addParticipant(showParticipantModal.chatRoomId, {
                    chat_room_id: showParticipantModal.chatRoomId,
                    user_id: userId,
                });
                await fetchChatRoomParticipants(
                    showParticipantModal.chatRoomId
                );
            } catch (error) {
                console.error("Failed to add participant:", error);
            }
        }
    }

    async function removeParticipantFromChat(userId: string) {
        if (showParticipantModal.chatRoomId && userData) {
            try {
                await removeParticipant(
                    showParticipantModal.chatRoomId,
                    userId,
                    {
                        chat_room_id: showParticipantModal.chatRoomId,
                        user_id: userId,
                    }
                );
                await fetchChatRoomParticipants(
                    showParticipantModal.chatRoomId
                );
                if (userId === userData.userId.toString()) {
                    selectedChatRoomId = null; // Leave the chat if user removes themselves
                }
            } catch (error) {
                console.error("Failed to remove participant:", error);
            }
        }
    }

    async function openParticipantModal(chatRoomId: string) {
        await fetchChatRoomParticipants(chatRoomId);
        showParticipantModal = { open: true, chatRoomId };
    }

    function closeParticipantModal() {
        showParticipantModal = { open: false, chatRoomId: null };
    }

    async function openSearchModal() {
        if (selectedChatRoomId && userData) {
            showSearchModal = { open: true, results: [] }; // Open modal without results initially
        }
    }

    function closeSearchModal() {
        showSearchModal = { open: false, results: [] };
        searchQuery = "";
    }

    async function handleSearchMessages() {
        if (selectedChatRoomId && userData && searchQuery.trim()) {
            try {
                const results = await searchMessages(
                    selectedChatRoomId,
                    userData.userId.toString(),
                    searchQuery
                );
                showSearchModal.results = results.messages;
            } catch (error) {
                console.error("Search messages failed:", error);
                showSearchModal.results = [];
            }
        } else if (!searchQuery.trim()) {
            showSearchModal.results = []; // Clear results if input is empty
        }
    }

    function goToMessage(message: Message) {
        selectedChatRoomId = message.chat_room_id;
        if (userData) {
            loadMessages(message.chat_room_id, userData.userId.toString());
            connectWebSocket(message.chat_room_id);
            closeSearchModal();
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
                {#each chatRooms as chatRoom (chatRoom.chat_room_id)}
                    <div
                        class="chat-room-item themed-hover {selectedChatRoomId ===
                        chatRoom.chat_room_id
                            ? 'themed-selected'
                            : ''}"
                        onclick={() => selectChatRoom(chatRoom.chat_room_id)}
                        role="button"
                        tabindex="0"
                        onkeypress={(e) =>
                            e.key === "Enter" &&
                            selectChatRoom(chatRoom.chat_room_id)}
                    >
                        <div class="chat-room-info">
                            {#if chatRoom.is_direct_message && chatRoom.otherParticipant}
                                <img
                                    src={chatRoom.otherParticipant
                                        .profilePictureUrl ||
                                        "/default-avatar.png"}
                                    alt="#"
                                    class="user-icon"
                                />
                                <span
                                    >{truncateName(
                                        chatRoom.otherParticipant.name ||
                                            chatRoom.otherParticipant.username
                                    )}</span
                                >
                            {:else}
                                <div class="user-icon group">
                                    <Boxes size={20} />
                                </div>
                                <span>{truncateName(chatRoom.name)}</span>
                            {/if}
                        </div>

                        <div class="more-menu">
                            <button
                                style="all: unset; display: flex; justify-content: center; align-items: center;"
                                class="more-button pale-text"
                                onclick={(event) => {
                                    event.stopPropagation();
                                    openParticipantModal(chatRoom.chat_room_id);
                                }}
                            >
                                <MoreVertical size={18} />
                            </button>
                        </div>
                    </div>
                {/each}
            </div>
        </div>
        <div class="right-bar">
            {#if selectedChatRoomId}
                <div class="messages-container">
                    <button
                        class="search-button blue-button"
                        onclick={openSearchModal}
                    >
                        <Search size={20} />
                    </button>
                    <div class="messages">
                        {#each messages as message (message.id)}
                            {#if message.user_id === userData?.userId.toString()}
                                {#if message.media_urls && message.media_urls.length > 0}
                                    <div class="message-media-container-self">
                                        {#if isWithinLastMinute(message.created_at) && !message.content}
                                            <button
                                                class="unsend-button"
                                                onclick={() =>
                                                    handleUnsendMessage(
                                                        message.id
                                                    )}>Unsend</button
                                            >
                                        {/if}
                                        <div class="message-media-wrapper">
                                            <div class="message-media">
                                                {#each message.media_urls as url, index}
                                                    <div
                                                        class="media-item-container"
                                                        class:span-full={message
                                                            .media_urls.length %
                                                            2 !==
                                                            0 &&
                                                            index ===
                                                                message
                                                                    .media_urls
                                                                    .length -
                                                                    1}
                                                    >
                                                        {#if getMediaType(url) === "image" || getMediaType(url) === "gif"}
                                                            <img
                                                                src={url}
                                                                alt="Media"
                                                                class="media-item"
                                                            />
                                                        {:else if getMediaType(url) === "video"}
                                                            <video
                                                                controls
                                                                class="media-item"
                                                            >
                                                                <track
                                                                    kind="captions"
                                                                />
                                                                <source
                                                                    src={url}
                                                                    type="video/mp4"
                                                                />
                                                                Your browser does
                                                                not support the video
                                                                tag.
                                                            </video>
                                                        {:else}
                                                            <div
                                                                class="media-item media-file themed-background"
                                                                onclick={() =>
                                                                    window.open(
                                                                        url
                                                                    )}
                                                                role="button"
                                                                tabindex="0"
                                                                onkeydown={(
                                                                    event
                                                                ) => {
                                                                    if (
                                                                        event.key ===
                                                                            "Enter" ||
                                                                        event.key ===
                                                                            " "
                                                                    )
                                                                        window.open(
                                                                            url
                                                                        );
                                                                }}
                                                            >
                                                                <FileSpreadsheet
                                                                    size={100}
                                                                />
                                                            </div>
                                                        {/if}
                                                    </div>
                                                {/each}
                                            </div>
                                        </div>
                                    </div>
                                {/if}
                                {#if message.content}
                                    <div class="message" class:self={true}>
                                        <small class="timestamp"
                                            >{new Date(
                                                message.created_at
                                            ).toLocaleTimeString()}</small
                                        >
                                        <div
                                            class="message-bubble"
                                            class:self={message.user_id ===
                                                userData?.userId.toString()}
                                        >
                                            <span>{message.content}</span>
                                        </div>
                                        {#if isWithinLastMinute(message.created_at)}
                                            <button
                                                class="unsend-button"
                                                onclick={() =>
                                                    handleUnsendMessage(
                                                        message.id
                                                    )}>Unsend</button
                                            >
                                        {/if}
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
                                {/if}
                            {:else}
                                {#if message.media_urls && message.media_urls.length > 0}
                                    <div class="message-media-container">
                                        <div class="message-media-wrapper">
                                            <div class="message-media">
                                                {#each message.media_urls as url, index}
                                                    <div
                                                        class="media-item-container"
                                                        class:span-full={message
                                                            .media_urls.length %
                                                            2 !==
                                                            0 &&
                                                            index ===
                                                                message
                                                                    .media_urls
                                                                    .length -
                                                                    1}
                                                    >
                                                        {#if getMediaType(url) === "image" || getMediaType(url) === "gif"}
                                                            <img
                                                                src={url}
                                                                alt="Media"
                                                                class="media-item"
                                                            />
                                                        {:else if getMediaType(url) === "video"}
                                                            <video
                                                                controls
                                                                class="media-item"
                                                            >
                                                                <track
                                                                    kind="captions"
                                                                />
                                                                <source
                                                                    src={url}
                                                                    type="video/mp4"
                                                                />
                                                                Your browser does
                                                                not support the video
                                                                tag.
                                                            </video>
                                                        {:else}
                                                            <div
                                                                class="media-item media-file themed-background"
                                                                onclick={() =>
                                                                    window.open(
                                                                        url
                                                                    )}
                                                                role="button"
                                                                tabindex="0"
                                                                onkeydown={(
                                                                    event
                                                                ) => {
                                                                    if (
                                                                        event.key ===
                                                                            "Enter" ||
                                                                        event.key ===
                                                                            " "
                                                                    )
                                                                        window.open(
                                                                            url
                                                                        );
                                                                }}
                                                            >
                                                                <FileSpreadsheet
                                                                    size={100}
                                                                />
                                                            </div>
                                                        {/if}
                                                    </div>
                                                {/each}
                                            </div>
                                        </div>
                                    </div>
                                {/if}
                                {#if message.content}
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
                                        </div>
                                        <small class="timestamp"
                                            >{new Date(
                                                message.created_at
                                            ).toLocaleTimeString()}</small
                                        >
                                    </div>
                                {/if}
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
                                >Create Chat</button
                            >
                        </div>
                    {:else if searchQuery.trim() && searchedUsers.length === 0}
                        <p>No users found.</p>
                    {/if}
                </div>
            </div>
        {/if}

        {#if showParticipantModal.open}
            <div
                class="modal-overlay"
                onclick={closeParticipantModal}
                role="button"
                tabindex="0"
                onkeypress={(e) => e.key === "Enter" && closeParticipantModal()}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-content">
                    <h3>Manage Participants</h3>
                    <div class="user-list">
                        {#each participants as participantId}
                            {#if userProfiles.get(participantId)}
                                <div class="user-item themed-hover">
                                    <img
                                        src={userProfiles.get(participantId)
                                            ?.profilePictureUrl ||
                                            "/default-avatar.png"}
                                        alt="#"
                                        class="user-icon"
                                    />
                                    <span
                                        >{truncateName(
                                            userProfiles.get(participantId)
                                                ?.name ||
                                                userProfiles.get(participantId)
                                                    ?.username
                                        )}</span
                                    >
                                    {#if participantId !== userData?.userId.toString()}
                                        <button
                                            class="delete-button button"
                                            onclick={() =>
                                                removeParticipantFromChat(
                                                    participantId
                                                )}>Remove</button
                                        >
                                    {:else}
                                        <div style="width: 3rem;"></div>
                                    {/if}
                                </div>
                            {/if}
                        {/each}
                    </div>
                    <div>
                        <input
                            class="input-bar search-bar"
                            type="text"
                            placeholder="Add participant..."
                            bind:value={searchQuery}
                            oninput={handleSearch}
                        />
                        {#if searchedUsers.length > 0}
                            <div class="user-list">
                                {#each searchedUsers as user}
                                    {#if !participants.includes(user.user_id)}
                                        <div
                                            class="user-item themed-hover"
                                            onclick={() =>
                                                addNewParticipant(user.user_id)}
                                            role="button"
                                            tabindex="0"
                                            onkeypress={(e) =>
                                                e.key === "Enter" &&
                                                addNewParticipant(user.user_id)}
                                        >
                                            {#if user.profile_picture_url}
                                                <img
                                                    src={user.profile_picture_url}
                                                    alt="#"
                                                    class="user-icon"
                                                />
                                            {/if}
                                            <span
                                                >{user.name ||
                                                    user.username}</span
                                            >
                                        </div>
                                    {/if}
                                {/each}
                            </div>
                        {:else if searchQuery.trim() && searchedUsers.length === 0}
                            <p>No users found.</p>
                        {/if}
                    </div>
                    <div class="modal-actions">
                        <button class="button" onclick={closeParticipantModal}
                            >Done</button
                        >
                    </div>
                </div>
            </div>
        {/if}

        {#if showSearchModal.open}
            <div
                class="modal-overlay"
                onclick={closeSearchModal}
                role="button"
                tabindex="0"
                onkeypress={(e) => e.key === "Enter" && closeSearchModal()}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-content">
                    <h3>Search Messages</h3>
                    <div>
                        <input
                            class="input-bar search-bar"
                            type="text"
                            placeholder="Search messages..."
                            bind:value={searchQuery}
                            oninput={handleSearchMessages}
                        />
                    </div>
                    {#if showSearchModal.results.length > 0}
                        <div class="user-list">
                            {#each showSearchModal.results as message}
                                <div
                                    class="user-item themed-hover"
                                    onclick={() => goToMessage(message)}
                                    role="button"
                                    tabindex="0"
                                    onkeypress={(e) =>
                                        e.key === "Enter" &&
                                        goToMessage(message)}
                                >
                                    <span
                                        >{message.content ||
                                            "Media message"}</span
                                    >
                                    <small
                                        >{new Date(
                                            message.created_at
                                        ).toLocaleTimeString()}</small
                                    >
                                </div>
                            {/each}
                        </div>
                    {:else if searchQuery.trim() && showSearchModal.results.length === 0}
                        <p>No messages found.</p>
                    {/if}
                    <div class="modal-actions">
                        <button class="button" onclick={closeSearchModal}
                            >Done</button
                        >
                    </div>
                </div>
            </div>
        {/if}

        {#if showSpamModal}
            <div
                class="modal-overlay"
                onclick={() => (showSpamModal = false)}
                role="button"
                tabindex="0"
                onkeypress={(e) => e.key === "Enter" && (showSpamModal = false)}
            ></div>
            <div class="modal themed-text themed-background">
                <div class="modal-content">
                    <h3>Spam Detected</h3>

                    <p style="padding: 1rem 0;">
                        Your message was flagged as spam by spAYm detection, and
                        not sent.
                    </p>

                    <div class="modal-actions">
                        <button
                            class="button"
                            onclick={() => (showSpamModal = false)}
                            >I Understand</button
                        >
                    </div>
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
        justify-content: space-between;
        align-items: center;
        padding: 0.5rem 0.5rem;
        gap: 1rem;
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

    .chat-room-info {
        display: flex;
        justify-content: center;
        align-items: center;
        gap: 1rem;
    }

    .chat-room-item {
        display: flex;
        flex-direction: row;
        justify-content: space-between;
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
        position: relative;
    }

    .search-button {
        position: absolute;
        top: 0.5rem;
        right: 1rem;
        z-index: 100;
    }

    .messages {
        flex-grow: 1;
        overflow-y: scroll;
        max-height: 100%;
        padding: 0.5rem 1rem;
    }

    .message-media-container-self {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: end;
        align-items: center;
        padding-right: 2.7rem;
        margin: 0.5rem 0;
        position: relative;
    }

    .message-media-container {
        width: 100%;
        display: flex;
        flex-direction: row;
        justify-content: start;
        align-items: center;
        padding-left: 2.7rem;
        margin: 0.5rem 0;
    }

    .message-media-wrapper {
        width: 70%;
        border-radius: 1rem;
        overflow: hidden;
        background-color: #000;
        border: 1px solid rgb(47, 51, 54);
    }

    .message-media {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        grid-auto-rows: minmax(0, 100%);
        gap: 0.1rem;
        width: 100%;
        padding: 0;
    }

    .media-item-container {
        width: 100%;
        height: 100%;
        overflow: hidden;
        position: relative;
    }

    .media-item-container.span-full {
        grid-column: span 2;
    }

    .media-item {
        max-width: 100%;
        width: 100%;
        max-height: 16rem;
        height: 100%;
        object-fit: cover;
        display: block;
    }

    .media-file {
        display: flex;
        justify-content: center;
        align-items: center;
        cursor: pointer;
    }

    video.media-item {
        background-color: #000;
        max-width: 100%;
        width: 100%;
        max-height: 12rem;
        height: auto;
    }

    .message {
        display: flex;
        justify-content: start;
        align-items: center;
        gap: 0.5rem;
        margin: 1rem;
        position: relative;
    }

    .message.self {
        display: flex;
        justify-content: end;
        align-items: center;
        gap: 0.5rem;
        margin: 1rem;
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
        position: relative;
    }

    .message-bubble.self {
        background-color: #1da1f2;
        color: white;
    }

    .timestamp {
        display: block;
        font-size: 0.75rem;
        color: #666;
        margin-top: 0.25rem;
    }

    .unsend-button {
        all: unset;
        position: absolute;
        bottom: -1rem;
        right: 2.5rem;
        cursor: pointer;
        font-size: 0.65rem;
    }

    .unsend-button:hover {
        text-decoration: underline;
    }

    .message-input {
        display: flex;
        gap: 0.5rem;
        padding: 0.5rem;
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

    .file-list {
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
        height: 2rem;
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
