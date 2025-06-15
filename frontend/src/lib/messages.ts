import api, { makeAuthenticatedRequest } from "./api";
import { getSessionData } from "./users";

// Interfaces for message-related responses
export interface Message {
    id: string;
    user_id: string;
    chat_room_id: string;
    content: string;
    media_urls: string[];
    created_at: string;
    is_read: boolean;
    is_unsent: boolean;
}

export interface CreateChatRoomRequest {
    creator_id: string;
    participant_ids: string[];
    name?: string;
    is_direct_message: boolean;
}

export interface CreateChatRoomResponse {
    chat_room_id: string;
    message: string;
}

export interface SendMessageRequest {
    user_id: string;
    chat_room_id: string;
    content: string;
    media_urls?: string[]; // Optional array of URLs, populated by the backend
}

export interface SendMessageResponse {
    message_id: string;
    created_at: string;
}

export interface AddParticipantRequest {
    chat_room_id: string;
    user_id: string;
}

export interface AddParticipantResponse {
    message: string;
}

export interface RemoveParticipantRequest {
    chat_room_id: string;
    user_id: string;
}

export interface RemoveParticipantResponse {
    message: string;
}

export interface GetMessagesResponse {
    messages: Message[];
}

export interface GetUserChatRoomsResponse {
    chat_rooms: ChatRoomSummary[];
}

export interface ChatRoomSummary {
    chat_room_id: string;
    name: string;
    is_direct_message: boolean;
    last_message: string;
    last_message_at: string;
    unread_count: number;
}

export interface UnsendMessageRequest {
    message_id: string;
    user_id: string;
}

export interface UnsendMessageResponse {
    message: string;
}

export interface SearchMessagesResponse {
    messages: Message[];
}

// New interface for spam prediction request and response
export interface PredictionRequest {
    text: string;
}

export interface PredictionResponse {
    text: string;
    prediction: string;
    error?: string;
}

// Functions to interact with Messages API endpoints

/**
 * Creates a new chat room (1:1 DM or group chat).
 * @param request - The details for creating a chat room.
 * @returns A promise resolving to the created chat room response.
 */
export async function createChatRoom(
    request: CreateChatRoomRequest
): Promise<CreateChatRoomResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/chat/rooms", request, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to create chat room");
            }

            return response.data as CreateChatRoomResponse;
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(`Failed to create chat room: ${error.message}`);
            }
            throw new Error("Failed to create chat room");
        }
    });

    return result;
}

/**
 * Sends a message to an existing chat room, including optional file uploads handled by the backend.
 * @param request - The details of the message to send, including files if any.
 * @returns A promise resolving to the send message response.
 */
export async function sendMessage(
    request: SendMessageRequest & { files?: File[] }
): Promise<SendMessageResponse> {
    const { user_id, chat_room_id, content, files = [] } = request;
    if (!user_id || !chat_room_id || (!content && !files)) {
        throw new Error("user_id, chat_room_id, and content are required");
    }

    // Check for spam before sending
    if (content) {
        const predictionRequest: PredictionRequest = { text: content };
        const prediction = await makeAuthenticatedRequest(
            async (accessToken) => {
                try {
                    const response = await api.post(
                        "/predict-spam",
                        predictionRequest,
                        {
                            headers: {
                                Authorization: `Bearer ${accessToken}`,
                                "Content-Type": "application/json",
                            },
                        }
                    );

                    if (response.status !== 200) {
                        throw new Error(
                            `Failed to predict spam: ${response.statusText}`
                        );
                    }

                    return response.data as PredictionResponse;
                } catch (error: unknown) {
                    if (error instanceof Error) {
                        throw new Error(
                            `Failed to predict spam: ${error.message}`
                        );
                    }
                    throw new Error("Failed to predict spam");
                }
            }
        );

        if (prediction.prediction.toLowerCase() === "spam") {
            throw new Error("Message blocked due to spam detection");
        }
    }

    const formData = new FormData();
    formData.append("user_id", user_id);
    formData.append("chat_room_id", chat_room_id);
    formData.append("content", content);
    files.forEach((file) => {
        formData.append("files", file);
    });

    return await makeAuthenticatedRequest(async (accessToken) => {
        const response = await api.post("/chat/send", formData, {
            headers: {
                Authorization: `Bearer ${accessToken}`,
                "Content-Type": "multipart/form-data",
            },
        });
        if (response.status !== 200) {
            throw new Error("Failed to send message");
        }
        return response.data as SendMessageResponse;
    });
}

/**
 * Adds a participant to an existing chat room.
 * @param roomId - The ID of the chat room.
 * @param request - The details for adding a participant.
 * @returns A promise resolving to the add participant response.
 */
export async function addParticipant(
    roomId: string,
    request: AddParticipantRequest
): Promise<AddParticipantResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                `/chat/rooms/${roomId}/participants`,
                request,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to add participant");
            }

            return response.data as AddParticipantResponse;
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(`Failed to add participant: ${error.message}`);
            }
            throw new Error("Failed to add participant");
        }
    });

    return result;
}

/**
 * Removes a participant from an existing chat room.
 * @param roomId - The ID of the chat room.
 * @param userId - The ID of the user to remove.
 * @param request - The details for removing a participant.
 * @returns A promise resolving to the remove participant response.
 */
export async function removeParticipant(
    roomId: string,
    userId: string,
    request: RemoveParticipantRequest
): Promise<RemoveParticipantResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                `/chat/rooms/${roomId}/participants/${userId}`,
                request,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to remove participant");
            }

            return response.data as RemoveParticipantResponse;
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(
                    `Failed to remove participant: ${error.message}`
                );
            }
            throw new Error("Failed to remove participant");
        }
    });

    return result;
}

/**
 * Retrieves messages from a chat room.
 * @param roomId - The ID of the chat room.
 * @param userId - The ID of the user.
 * @returns A promise resolving to the get messages response.
 */
export async function getMessages(
    roomId: string,
    userId: string
): Promise<GetMessagesResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get(`/chat/rooms/${roomId}/messages`, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params: {
                    user_id: userId, // Include user_id as query param
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch messages");
            }

            return {
                messages: response.data.messages as Message[],
            };
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(`Failed to fetch messages: ${error.message}`);
            }
            throw new Error("Failed to fetch messages");
        }
    });

    return result;
}

/**
 * Establishes a WebSocket connection for real-time chat.
 * @param userId - The ID of the user.
 * @param chatRoomId - The ID of the chat room.
 * @returns A WebSocket object for real-time communication.
 */
export async function connectToWebSocket(
    userId: string,
    chatRoomId: string
): Promise<WebSocket> {
    const session = await getSessionData();
    if (!session) {
        throw new Error("No session found for WebSocket connection!");
    }

    const wsUrl = `${import.meta.env.VITE_API_BASE_URL.replace(
        "http",
        "ws"
    )}/chat/ws?user_id=${encodeURIComponent(
        userId
    )}&chat_room_id=${encodeURIComponent(
        chatRoomId
    )}&token=${encodeURIComponent(session.accessToken)}`;
    const ws = new WebSocket(wsUrl);

    return new Promise((resolve, reject) => {
        ws.onopen = () => {
            // console.log("WebSocket connected");
            resolve(ws);
        };
        ws.onmessage = () => {
            // console.log("WebSocket message received:", event.data);
        };
        ws.onerror = (error) => {
            // console.error("WebSocket error:", error);
            reject(new Error(`WebSocket error: ${error}`));
        };
        ws.onclose = () => {
            // console.log("WebSocket closed");
        };
    });
}

/**
 * Retrieves a user's current chat rooms.
 * @param userId - The ID of the user.
 * @returns A promise resolving to the get user chat rooms response.
 */
export async function getUserChatRooms(
    userId: string
): Promise<GetUserChatRoomsResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: { [key: string]: string } = {
                user_id: userId,
            };
            const response = await api.get("/chat/rooms/user", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params,
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch user chat rooms");
            }

            return {
                chat_rooms: response.data.chat_rooms as ChatRoomSummary[],
            };
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(
                    `Failed to fetch user chat rooms: ${error.message}`
                );
            }
            throw new Error("Failed to fetch user chat rooms");
        }
    });

    return result;
}

/**
 * Retrieves the participant IDs of a chat room.
 * @param roomId - The ID of the chat room.
 * @param userId - The ID of the user.
 * @returns A promise resolving to an object with participant IDs and a message.
 */
export async function getChatRoomParticipants(
    roomId: string,
    userId: string
): Promise<{ participant_ids: string[]; message: string }> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get(
                `/chat/rooms/${roomId}/participants`,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    params: {
                        user_id: userId,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch chat room participants");
            }

            return response.data as {
                participant_ids: string[];
                message: string;
            };
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(
                    `Failed to fetch chat room participants: ${error.message}`
                );
            }
            throw new Error("Failed to fetch chat room participants");
        }
    });

    return result;
}

/**
 * Unsends a message if within 1 minute of sending (only by the sender).
 * @param messageId - The ID of the message to unsend.
 * @param userId - The ID of the user requesting the unsend.
 * @returns A promise resolving to the unsend message response.
 */
export async function unsendMessage(
    messageId: string,
    userId: string
): Promise<UnsendMessageResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                `/chat/unsend/${messageId}`, // Match the route
                null, // No body needed
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    params: {
                        user_id: userId, // Send user_id as query parameter
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error(
                    `Failed to unsend message: ${response.statusText}`
                );
            }

            return response.data as UnsendMessageResponse;
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(`Failed to unsend message: ${error.message}`);
            }
            throw new Error("Failed to unsend message");
        }
    });

    return result;
}

/**
 * Searches for messages in a chat room based on a query.
 * @param roomId - The ID of the chat room.
 * @param userId - The ID of the user.
 * @param searchQuery - The search term to look for in messages.
 * @returns A promise resolving to the search messages response.
 */
export async function searchMessages(
    roomId: string,
    userId: string,
    searchQuery: string
): Promise<SearchMessagesResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get(`/chat/search/${roomId}`, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params: {
                    user_id: userId,
                    search_query: searchQuery,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to search messages");
            }

            return {
                messages: response.data.messages as Message[],
            };
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(`Failed to search messages: ${error.message}`);
            }
            throw new Error("Failed to search messages");
        }
    });

    return result;
}
