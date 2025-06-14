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
    name?: string; // Optional for group chats
    is_direct_message: boolean; // True for 1:1 chat, false for group chat
}

export interface CreateChatRoomResponse {
    chat_room_id: string;
    message: string;
}

export interface SendMessageRequest {
    user_id: string;
    chat_room_id: string;
    content: string;
    media_urls?: string[]; // Optional
}

export interface SendMessageResponse {
    message_id: string;
    created_at: string; // RFC3339 format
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
    last_message_at: string; // RFC3339 format
    unread_count: number;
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
 * Sends a message to an existing chat room.
 * @param request - The details of the message to send.
 * @returns A promise resolving to the send message response.
 */
export async function sendMessage(
    request: SendMessageRequest
): Promise<SendMessageResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/chat/send", request, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to send message");
            }

            return response.data as SendMessageResponse;
        } catch (error: unknown) {
            if (error instanceof Error) {
                throw new Error(`Failed to send message: ${error.message}`);
            }
            throw new Error("Failed to send message");
        }
    });

    return result;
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
    )}/chat/ws?user_id=${encodeURIComponent(userId)}&chat_room_id=${encodeURIComponent(chatRoomId)}&token=${encodeURIComponent(session.accessToken)}`;
    const ws = new WebSocket(wsUrl);

    return new Promise((resolve, reject) => {
        ws.onopen = () => {
            console.log("WebSocket connected");
            resolve(ws);
        };
        ws.onmessage = (event) => {
            console.log("WebSocket message received:", event.data);
        };
        ws.onerror = (error) => {
            console.error("WebSocket error:", error);
            reject(new Error(`WebSocket error: ${error}`));
        };
        ws.onclose = () => {
            console.log("WebSocket closed");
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
