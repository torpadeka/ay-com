import { AxiosError } from "axios";
import api, { makeAuthenticatedRequest } from "./api";

// Define interfaces for request and response data
export interface ThreadData {
    userId: string;
    content: string;
    media?: File[];
    communityId?: string;
    replyPolicy: string; // e.g., "EVERYONE", "ACCOUNTS_YOU_FOLLOW", "VERIFIED_ACCOUNTS", "ONLY_MENTIONED"
    scheduledAt?: string; // RFC3339 format, e.g., "2025-05-08T10:00:00Z"
    categoryIds?: string; // Comma-separated string of category IDs
    pollQuestion?: string;
    pollOptions?: string; // Comma-separated string of poll options
}

export interface CreateThreadResponse {
    threadId: string;
    message?: string; // Optional, as the backend might not always return a message
}

export interface Thread {
    id: string;
    userId: string;
    content: string;
    poll?: {
        question: string;
        options: string[];
    };
    fileUrls: string[];
    createdAt: string;
    isAdvertisement: boolean;
    replyToThreadId?: string;
    repostOfThreadId?: string;
    repostText?: string;
    categories: string[];
    replyPolicy: string;
    likeCount: number;
    repostCount: number;
    bookmarkCount: number;
    replyCount: number;
    isPinned: boolean;
    isLiked: boolean;
    isBookmarked: boolean;
    communityId?: string;
}

export interface Poll {
    question: string;
    options: string[];
}

export interface GetThreadsResponse {
    threads: Thread[];
    nextPageToken?: string;
}

interface RawThreadResponse {
    id: string; // Changed to string
    user_id: string;
    content: string;
    poll?: {
        question: string;
        options: string[];
    };
    file_urls: string[];
    created_at: string;
    is_advertisement: boolean;
    reply_to_thread_id?: string; // Changed to string
    repost_of_thread_id?: string; // Changed to string
    repost_text?: string;
    categories: string[];
    reply_policy: string;
    like_count: number;
    repost_count: number;
    bookmark_count: number;
    reply_count: number;
    is_pinned: boolean;
    is_liked: boolean;
    is_bookmarked: boolean;
    community_id?: string;
}

export async function createThread(
    data: ThreadData
): Promise<CreateThreadResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("content", data.content);
    formData.append("reply_policy", data.replyPolicy);

    if (data.communityId) formData.append("community_id", data.communityId);
    if (data.scheduledAt) formData.append("scheduled_at", data.scheduledAt);
    if (data.categoryIds) formData.append("category_ids", data.categoryIds);
    if (data.pollQuestion) formData.append("poll_question", data.pollQuestion);
    if (data.pollOptions) formData.append("poll_options", data.pollOptions);

    if (data.media) {
        data.media.forEach((file) => {
            formData.append("media", file);
        });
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

            const { threadId } = response.data;
            return { threadId };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to create thread"
                );
            }
            // Fallback for non-Axios errors (though this should never happen)
            throw new Error("Failed to create thread");
        }
    });
}

export async function getThreads(params: {
    userId: string;
    pageSize: number;
    nextPageToken?: string;
    communityId?: string;
    userIds?: string[];
    sortBy?: string;
    sortOrder?: string;
}): Promise<GetThreadsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    user_id: params.userId,
                    page_size: params.pageSize,
                    next_page_token: params.nextPageToken,
                    community_id: params.communityId,
                    user_ids: params.userIds?.join(","),
                    sort_by: params.sortBy,
                    sort_order: params.sortOrder,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch threads");
            }

            return {
                threads: response.data.threads.map(
                    (thread: RawThreadResponse) => {
                        return {
                            id: thread.id,
                            userId: thread.user_id || "", // Defensive fallback
                            content: thread.content || "",
                            poll: thread.poll
                                ? {
                                      question: thread.poll.question || "",
                                      options: thread.poll.options || [],
                                  }
                                : undefined,
                            fileUrls: thread.file_urls || [],
                            createdAt: thread.created_at || "", // Defensive fallback
                            isAdvertisement: thread.is_advertisement || false,
                            replyToThreadId: thread.reply_to_thread_id,
                            repostOfThreadId: thread.repost_of_thread_id,
                            repostText: thread.repost_text,
                            categories: thread.categories || [],
                            replyPolicy: thread.reply_policy || "",
                            likeCount: thread.like_count ?? 0,
                            repostCount: thread.repost_count ?? 0,
                            bookmarkCount: thread.bookmark_count ?? 0,
                            replyCount: thread.reply_count ?? 0,
                            isPinned: thread.is_pinned || false,
                            isLiked: thread.is_liked || false,
                            isBookmarked: thread.is_bookmarked || false,
                            communityId: thread.community_id,
                        };
                    }
                ),
                nextPageToken: response.data.nextPageToken,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch threads"
                );
            }
            throw new Error("Failed to fetch threads");
        }
    });
}
