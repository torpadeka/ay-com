import api, { makeAuthenticatedRequest } from "./api";

// Define interfaces for request and response data
export interface ThreadData {
    userId: string;
    content: string;
    media?: File[];
}

export interface UpdateThreadData {
    userId: string;
    threadId: string;
    content?: string;
    media?: File[];
}

export interface ReplyData {
    userId: string;
    parentThreadId: string;
    content: string;
    media?: File[];
}

export interface RepostData {
    userId: string;
    originalThreadId: string;
}

export interface LikeThreadData {
    userId: string;
    threadId: string;
}

export interface BookmarkThreadData {
    userId: string;
    threadId: string;
}

export interface DeleteThreadData {
    userId: string;
    threadId: string;
}

export interface PinThreadData {
    userId: string;
    threadId: string;
}

export interface SendThreadInMessageData {
    userId: string;
    threadId: string;
    recipientId: string;
}

export interface GetThreadsParams {
    userId: string;
    tab: string;
    pageSize: number;
    nextPageToken?: string;
}

export interface GetRepliesParams {
    threadId: string;
    pageSize: number;
    page?: number;
    sortBy?: string;
    sortOrder?: string;
}

// Generic response interfaces (adjust based on your proto definitions)
export interface CreateThreadResponse {
    threadId: string;
    message: string;
}

export interface UpdateThreadResponse {
    threadId: string;
    message: string;
}

export interface CreateReplyResponse {
    replyId: string;
    message: string;
}

export interface CreateRepostResponse {
    repostId: string;
    message: string;
}

export interface LikeThreadResponse {
    message: string;
}

export interface UnlikeThreadResponse {
    message: string;
}

export interface BookmarkThreadResponse {
    message: string;
}

export interface UnbookmarkThreadResponse {
    message: string;
}

export interface DeleteThreadResponse {
    message: string;
}

export interface PinThreadResponse {
    message: string;
}

export interface UnpinThreadResponse {
    message: string;
}

export interface SendThreadInMessageResponse {
    message: string;
}

export interface GetThreadResponse {
    threadId: string;
    userId: string;
    content: string;
    fileUrls: string[];
    // Add other fields as per your proto definition
}

export interface GetThreadsResponse {
    threads: GetThreadResponse[];
    nextPageToken: string;
}

export interface GetRepliesResponse {
    replies: GetThreadResponse[];
    // Add pagination info if applicable
}

export interface GetThreadMediaResponse {
    threadId: string;
    fileUrls: string[];
}

// Thread-related API methods

// Create a new thread
export async function createThread(data: ThreadData): Promise<CreateThreadResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("content", data.content);
    if (data.media) {
        data.media.forEach((file) => formData.append("media", file));
    }

    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/threads/create", formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to create thread");
            }

            const { threadId, message } = response.data;
            return { threadId, message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to create thread");
        }
    });
}

// Update an existing thread
export async function updateThread(data: UpdateThreadData): Promise<UpdateThreadResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("thread_id", data.threadId);
    if (data.content) {
        formData.append("content", data.content);
    }
    if (data.media) {
        data.media.forEach((file) => formData.append("media", file));
    }

    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/update`, formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to update thread");
            }

            const { threadId, message } = response.data;
            return { threadId, message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to update thread");
        }
    });
}

// Create a reply to a thread
export async function createReply(data: ReplyData): Promise<CreateReplyResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("parent_thread_id", data.parentThreadId);
    formData.append("content", data.content);
    if (data.media) {
        data.media.forEach((file) => formData.append("media", file));
    }

    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/reply`, formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to create reply");
            }

            const { replyId, message } = response.data;
            return { replyId, message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to create reply");
        }
    });
}

// Create a repost of a thread
export async function createRepost(data: RepostData): Promise<CreateRepostResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/repost`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to create repost");
            }

            const { repostId, message } = response.data;
            return { repostId, message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to create repost");
        }
    });
}

// Like a thread
export async function likeThread(data: LikeThreadData): Promise<LikeThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/like`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to like thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to like thread");
        }
    });
}

// Unlike a thread
export async function unlikeThread(data: LikeThreadData): Promise<UnlikeThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/unlike`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to unlike thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to unlike thread");
        }
    });
}

// Bookmark a thread
export async function bookmarkThread(data: BookmarkThreadData): Promise<BookmarkThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/bookmark`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to bookmark thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to bookmark thread");
        }
    });
}

// Unbookmark a thread
export async function unbookmarkThread(data: BookmarkThreadData): Promise<UnbookmarkThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/unbookmark`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to unbookmark thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to unbookmark thread");
        }
    });
}

// Delete a thread
export async function deleteThread(data: DeleteThreadData): Promise<DeleteThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.delete(`/threads/${data.threadId}`, {
                data,
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to delete thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to delete thread");
        }
    });
}

// Pin a thread
export async function pinThread(data: PinThreadData): Promise<PinThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/pin`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to pin thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to pin thread");
        }
    });
}

// Unpin a thread
export async function unpinThread(data: PinThreadData): Promise<UnpinThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/unpin`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to unpin thread");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to unpin thread");
        }
    });
}

// Send a thread in a message
export async function sendThreadInMessage(data: SendThreadInMessageData): Promise<SendThreadInMessageResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(`/threads/send-message`, data, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to send thread in message");
            }

            const { message } = response.data;
            return { message };
        } catch (error: any) {
            throw new Error(error.response?.data?.error || "Failed to send thread in message");
        }
    });
}

// Get a specific thread (public route)
export async function getThread(threadId: string): Promise<GetThreadResponse> {
    try {
        const response = await api.get(`/threads/${threadId}`);

        if (response.status !== 200) {
            throw new Error("Failed to fetch thread");
        }

        return response.data;
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Failed to fetch thread");
    }
}

// Get threads for a user (public route)
export async function getThreads(params: GetThreadsParams): Promise<GetThreadsResponse> {
    try {
        const response = await api.get(`/threads`, {
            params: {
                user_id: params.userId,
                tab: params.tab,
                page_size: params.pageSize,
                next_page_token: params.nextPageToken,
            },
        });

        if (response.status !== 200) {
            throw new Error("Failed to fetch threads");
        }

        return response.data;
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Failed to fetch threads");
    }
}

// Get replies for a thread (public route)
export async function getReplies(params: GetRepliesParams): Promise<GetRepliesResponse> {
    try {
        const response = await api.get(`/threads/${params.threadId}/replies`, {
            params: {
                page_size: params.pageSize,
                page: params.page,
                sort_by: params.sortBy,
                sort_order: params.sortOrder,
            },
        });

        if (response.status !== 200) {
            throw new Error("Failed to fetch replies");
        }

        return response.data;
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Failed to fetch replies");
    }
}

// Get media for a thread (public route)
export async function getThreadMedia(threadId: string): Promise<GetThreadMediaResponse> {
    try {
        const response = await api.get(`/threads/${threadId}/media`);

        if (response.status !== 200) {
            throw new Error("Failed to fetch thread media");
        }

        return response.data;
    } catch (error: any) {
        throw new Error(error.response?.data?.error || "Failed to fetch thread media");
    }
}