import { AxiosError } from "axios";
import api, { makeAuthenticatedRequest } from "./api";
import { getUserByUsername } from "./users";

// Define interfaces for request and response data
export interface ThreadData {
    userId: string;
    content: string;
    media?: File[];
    communityId?: string;
    replyPolicy?: string; // e.g., "EVERYONE", "ACCOUNTS_YOU_FOLLOW", "VERIFIED_ACCOUNTS", "ONLY_MENTIONED"
    scheduledAt?: string; // RFC3339 format, e.g., "2025-05-08T10:00:00Z"
    categoryIds?: string; // Comma-separated string of category IDs
    pollQuestion?: string;
    pollOptions?: string; // Comma-separated string of poll options
    hashtags?: string;
    mentions?: string;
}

export interface CreateReplyData {
    userId: string;
    parentThreadId: string;
    content: string;
    media?: File[];
    communityId?: string;
    replyPolicy?: string;
    categoryIds?: string;
    hashtags?: string;
    mentions?: string;
}

export interface CreateRepostData {
    userId: string;
    originalThreadId: string;
    repostText?: string;
    media?: File[];
    communityId?: string;
    replyPolicy?: string;
    categoryIds?: string;
    hashtags?: string;
    mentions?: string;
}

export interface DeleteThreadData {
    userId: string;
    threadId: string;
}

export interface Category {
    id: string;
    name: string;
    description: string;
}

export interface CreateThreadResponse {
    threadId: string;
    message?: string;
}

export interface CreateReplyResponse {
    threadId: string;
    message?: string;
}

export interface CreateRepostResponse {
    threadId: string;
    message?: string;
}

export interface DeleteThreadResponse {
    message?: string;
}

export interface Thread {
    id: string;
    userId: string;
    content: string;
    poll?: {
        id: string;
        question: string;
        options: { id: string; text: string }[];
        percentages?: number[];
        userVotes?: boolean[];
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
    isReplied: boolean;
    isReposted: boolean;
    hashtags: string[];
    mentions: string[];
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
    id: string;
    user_id: string;
    content: string;
    poll?: {
        id: string;
        question: string;
        options: { id: string; text: string }[];
        percentages?: number[];
        user_votes?: boolean[];
    };
    file_urls: string[];
    created_at: string;
    is_advertisement: boolean;
    reply_to_thread_id?: string;
    repost_of_thread_id?: string;
    repost_text?: string;
    categories: string[];
    reply_policy: string;
    like_count: number;
    repost_count: number;
    reply_count: number;
    is_pinned: boolean;
    is_liked: boolean;
    is_bookmarked: boolean;
    community_id?: string;
    is_replied: boolean;
    is_reposted: boolean;
    hashtags: string[];
    mentions: string[];
    bookmark_count: number;
}

export interface GetRepliesResponse {
    replies: Thread[];
    totalCount: number;
}

export interface UnrepostThreadData {
    userId: string;
    threadId: string;
}

export interface UnrepostThreadResponse {
    success: boolean;
    message?: string;
}

// Define interface for trending hashtags response
export interface TrendingHashtag {
    hashtag: string;
    thread_count: number;
}

export interface GetTrendingHashtagsResponse {
    hashtags: TrendingHashtag[];
}

export interface GetReplyThreadsParams {
    userId: string;
    pageSize: number;
    nextPageToken?: string;
    sortBy?: string;
    sortOrder?: string;
    getPinnedFirst?: boolean;
}

export interface GetLikedThreadsParams {
    userId: string;
    pageSize: number;
    nextPageToken?: string;
    sortBy?: string;
    sortOrder?: string;
}

export async function createThread(
    data: ThreadData
): Promise<CreateThreadResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    let updatedContent = data.content || "";

    // Extract hashtags
    const hashtagRegex = /#\w+/g;
    const hashtags: string[] = [];
    let match;
    while ((match = hashtagRegex.exec(data.content)) !== null) {
        const hashtag = match[0].substring(1); // Remove the # prefix
        if (hashtag && !hashtags.includes(hashtag)) {
            hashtags.push(hashtag);
        }
    }
    if (hashtags.length > 0) {
        formData.append("hashtags", hashtags.join(","));
    }

    // Extract and validate mentions
    const mentionRegex = /@(\w+)/g;
    const mentionPromises: Promise<void>[] = [];
    let mentionCount = 0;

    while ((match = mentionRegex.exec(data.content)) !== null) {
        const username = match[1];
        mentionCount++;
        if (username) {
            mentionPromises.push(
                getUserByUsername(username)
                    .then((user) => {
                        // Replace @username with @userId in content
                        const userId = user.userId;
                        updatedContent = updatedContent.replace(
                            `@${username}`,
                            `@${userId}`
                        );
                        // Collect user IDs for mentions field
                        formData.append(
                            "mentions",
                            formData.get("mentions")
                                ? `${formData.get("mentions")},${userId}`
                                : userId
                        );
                    })
                    .catch(() => {
                        // console.warn(
                        //     `Invalid mention @${username}: ${error.message}`
                        // );
                    })
            );
        }
    }

    // Wait for all mention validations to complete
    await Promise.all(mentionPromises);

    // Update content with validated mentions
    if (mentionCount > 0 && updatedContent !== data.content) {
        formData.append("content", updatedContent);
    } else {
        formData.append("content", data.content);
    }

    if (data.replyPolicy) formData.append("reply_policy", data.replyPolicy);
    if (data.communityId) formData.append("community_id", data.communityId);
    if (data.scheduledAt) formData.append("scheduled_at", data.scheduledAt);
    if (data.categoryIds) formData.append("category_ids", data.categoryIds);
    if (data.pollQuestion) formData.append("poll_question", data.pollQuestion);
    if (data.pollOptions) formData.append("poll_options", data.pollOptions);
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

            const { thread_id: threadId } = response.data;
            return { threadId };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to create thread"
                );
            }
            throw new Error("Failed to create thread");
        }
    });
}

export async function createReply(
    data: CreateReplyData
): Promise<CreateReplyResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("parent_thread_id", data.parentThreadId);

    let updatedContent = data.content || "";

    // Extract hashtags
    const hashtagRegex = /#\w+/g;
    const hashtags: string[] = [];
    let match;
    while ((match = hashtagRegex.exec(data.content)) !== null) {
        const hashtag = match[0].substring(1); // Remove the # prefix
        if (hashtag && !hashtags.includes(hashtag)) {
            hashtags.push(hashtag);
        }
    }
    if (hashtags.length > 0) {
        formData.append("hashtags", hashtags.join(","));
    }

    // Extract and validate mentions
    const mentionRegex = /@(\w+)/g;
    const mentionPromises: Promise<void>[] = [];
    let mentionCount = 0;

    while ((match = mentionRegex.exec(data.content)) !== null) {
        const username = match[1];
        mentionCount++;
        if (username) {
            mentionPromises.push(
                getUserByUsername(username)
                    .then((user) => {
                        // Replace @username with @userId in content
                        const userId = user.userId;
                        updatedContent = updatedContent.replace(
                            `@${username}`,
                            `@${userId}`
                        );
                        // Collect user IDs for mentions field
                        formData.append(
                            "mentions",
                            formData.get("mentions")
                                ? `${formData.get("mentions")},${userId}`
                                : userId
                        );
                    })
                    .catch(() => {
                        // console.warn(
                        //     `Invalid mention @${username}: ${error.message}`
                        // );
                    })
            );
        }
    }

    // Wait for all mention validations to complete
    await Promise.all(mentionPromises);

    // Update content with validated mentions
    if (mentionCount > 0 && updatedContent !== data.content) {
        formData.append("content", updatedContent);
    } else {
        formData.append("content", data.content);
    }

    if (data.replyPolicy) formData.append("reply_policy", data.replyPolicy);
    if (data.hashtags) formData.append("hashtags", data.hashtags);
    if (data.mentions) formData.append("mentions", data.mentions);
    if (data.communityId) formData.append("community_id", data.communityId);
    if (data.categoryIds) formData.append("category_ids", data.categoryIds);
    if (data.media) {
        data.media.forEach((file) => formData.append("media", file));
    }

    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/threads/reply", formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to create reply");
            }

            const { thread_id: threadId } = response.data;
            return { threadId };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to create reply"
                );
            }
            throw new Error("Failed to create reply");
        }
    });
}

export async function createRepost(
    data: CreateRepostData
): Promise<CreateRepostResponse> {
    const formData = new FormData();
    formData.append("user_id", data.userId);
    formData.append("original_thread_id", data.originalThreadId);
    let updatedContent = data.repostText || "";

    if (data.repostText) {
        // Extract hashtags
        const hashtagRegex = /#\w+/g;
        const hashtags: string[] = [];
        let match;
        while ((match = hashtagRegex.exec(data.repostText)) !== null) {
            const hashtag = match[0].substring(1); // Remove the # prefix
            if (hashtag && !hashtags.includes(hashtag)) {
                hashtags.push(hashtag);
            }
        }
        if (hashtags.length > 0) {
            formData.append("hashtags", hashtags.join(","));
        }

        // Extract and validate mentions
        const mentionRegex = /@(\w+)/g;
        const mentionPromises: Promise<void>[] = [];
        let mentionCount = 0;

        while ((match = mentionRegex.exec(data.repostText)) !== null) {
            const username = match[1];
            mentionCount++;
            if (username) {
                mentionPromises.push(
                    getUserByUsername(username)
                        .then((user) => {
                            // Replace @username with @userId in content
                            const userId = user.userId;
                            updatedContent = updatedContent.replace(
                                `@${username}`,
                                `@${userId}`
                            );
                            // Collect user IDs for mentions field
                            formData.append(
                                "mentions",
                                formData.get("mentions")
                                    ? `${formData.get("mentions")},${userId}`
                                    : userId
                            );
                        })
                        .catch(() => {
                            // console.warn(
                            //     `Invalid mention @${username}: ${error.message}`
                            // );
                        })
                );
            }
        }

        // Wait for all mention validations to complete
        await Promise.all(mentionPromises);

        // Update content with validated mentions
        if (
            data.repostText &&
            mentionCount > 0 &&
            updatedContent !== data.repostText
        ) {
            formData.append("repost_text", updatedContent);
        } else if (data.repostText) {
            formData.append("repost_text", data.repostText);
        }
    }

    if (data.replyPolicy) formData.append("reply_policy", data.replyPolicy);
    if (data.hashtags) formData.append("hashtags", data.hashtags);
    if (data.mentions) formData.append("mentions", data.mentions);
    if (data.communityId) formData.append("community_id", data.communityId);
    if (data.categoryIds) formData.append("category_ids", data.categoryIds);
    if (data.media) {
        data.media.forEach((file) => formData.append("media", file));
    }

    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/threads/repost", formData, {
                headers: {
                    "Content-Type": "multipart/form-data",
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });

            if (response.status !== 200) {
                throw new Error("Failed to create repost");
            }

            const { thread_id: threadId } = response.data;
            return { threadId };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to create repost"
                );
            }
            throw new Error("Failed to create repost");
        }
    });
}

export async function unrepostThread(
    data: UnrepostThreadData
): Promise<UnrepostThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/unrepost",
                {
                    user_id: data.userId,
                    thread_id: data.threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "application/json",
                    },
                    withCredentials: true,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to unrepost thread");
            }

            const { success } = response.data;
            return {
                success,
                message: success ? "Thread unreposted successfully" : undefined,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to unrepost thread"
                );
            }
            throw new Error("Failed to unrepost thread");
        }
    });
}

export async function deleteThread(
    data: DeleteThreadData
): Promise<DeleteThreadResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.delete("/threads/delete", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                    "Content-Type": "application/json",
                },
                withCredentials: true,
                data: {
                    user_id: data.userId,
                    thread_id: data.threadId,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to delete thread");
            }

            return {
                message: response.data.message || "Thread deleted successfully",
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to delete thread"
                );
            }
            throw new Error("Failed to delete thread");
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
    getPinnedFirst?: boolean; // New parameter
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
                    get_pinned_first: params.getPinnedFirst, // Pass the new parameter
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch threads");
            }

            if (response.data.threads)
                return {
                    threads: response.data.threads.map(
                        (thread: RawThreadResponse) => ({
                            id: thread.id,
                            userId: thread.user_id || "",
                            content: thread.content || "",
                            poll: thread.poll
                                ? {
                                      id: thread.poll.id || "",
                                      question: thread.poll.question || "",
                                      options:
                                          thread.poll.options.map((opt) => ({
                                              id: opt.id,
                                              text: opt.text,
                                          })) || [],
                                      percentages:
                                          thread.poll.percentages || [],
                                      userVotes: thread.poll.user_votes || [],
                                  }
                                : undefined,
                            fileUrls: thread.file_urls || [],
                            createdAt: thread.created_at || "",
                            isAdvertisement: thread.is_advertisement,
                            replyToThreadId: thread.reply_to_thread_id,
                            repostOfThreadId: thread.repost_of_thread_id,
                            repostText: thread.repost_text,
                            categories: thread.categories || [],
                            replyPolicy: thread.reply_policy || "",
                            likeCount: thread.like_count ?? 0,
                            repostCount: thread.repost_count ?? 0,
                            bookmarkCount: thread.bookmark_count ?? 0,
                            replyCount: thread.reply_count ?? 0,
                            isPinned: thread.is_pinned,
                            isLiked: thread.is_liked,
                            isBookmarked: thread.is_bookmarked,
                            communityId: thread.community_id,
                            isReplied: thread.is_replied,
                            isReposted: thread.is_reposted,
                            hashtags: thread.hashtags || [],
                            mentions: thread.mentions || [],
                        })
                    ),
                    nextPageToken: response.data.nextPageToken,
                };
            else
                return {
                    threads: [],
                    nextPageToken: response.data.next_page_token,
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

export async function getThread(
    threadId: string,
    userId: string
): Promise<Thread> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get(`/threads/${threadId}`, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    user_id: userId,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch thread");
            }

            const thread: RawThreadResponse = response.data.thread;
            return {
                id: thread.id,
                userId: thread.user_id || "",
                content: thread.content || "",
                poll: thread.poll
                    ? {
                          id: thread.poll.id || "",
                          question: thread.poll.question || "",
                          options:
                              thread.poll.options.map((opt) => ({
                                  id: opt.id,
                                  text: opt.text,
                              })) || [],
                          percentages: thread.poll.percentages || [],
                          userVotes: thread.poll.user_votes || [],
                      }
                    : undefined,
                fileUrls: thread.file_urls || [],
                createdAt: thread.created_at || "",
                isAdvertisement: thread.is_advertisement,
                replyToThreadId: thread.reply_to_thread_id,
                repostOfThreadId: thread.repost_of_thread_id,
                repostText: thread.repost_text,
                categories: thread.categories || [],
                replyPolicy: thread.reply_policy || "",
                likeCount: thread.like_count ?? 0,
                repostCount: thread.repost_count ?? 0,
                bookmarkCount: thread.bookmark_count ?? 0,
                replyCount: thread.reply_count ?? 0,
                isPinned: thread.is_pinned,
                isLiked: thread.is_liked,
                isBookmarked: thread.is_bookmarked,
                communityId: thread.community_id,
                isReplied: thread.is_replied,
                isReposted: thread.is_reposted,
                hashtags: thread.hashtags || [],
                mentions: thread.mentions || [],
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch thread"
                );
            }
            throw new Error("Failed to fetch thread");
        }
    });
}

export async function getReplies(params: {
    threadId: string;
    pageSize: number;
    page?: number;
    sortBy?: string;
    sortOrder?: string;
    userId: string;
}): Promise<GetRepliesResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get(
                `/threads/${params.threadId}/replies`,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                    params: {
                        page_size: params.pageSize,
                        page: params.page,
                        sort_by: params.sortBy,
                        sort_order: params.sortOrder,
                        user_id: params.userId,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch replies");
            }
            return {
                replies: response.data.replies.map(
                    (thread: RawThreadResponse) => ({
                        id: thread.id,
                        userId: thread.user_id || "",
                        content: thread.content || "",
                        poll: thread.poll
                            ? {
                                  id: thread.poll.id || "",
                                  question: thread.poll.question || "",
                                  options:
                                      thread.poll.options.map((opt) => ({
                                          id: opt.id,
                                          text: opt.text,
                                      })) || [],
                                  percentages: thread.poll.percentages || [],
                                  userVotes: thread.poll.user_votes || [],
                              }
                            : undefined,
                        fileUrls: thread.file_urls || [],
                        createdAt: thread.created_at || "",
                        isAdvertisement: thread.is_advertisement,
                        replyToThreadId: thread.reply_to_thread_id,
                        repostOfThreadId: thread.repost_of_thread_id,
                        repostText: thread.repost_text,
                        categories: thread.categories || [],
                        replyPolicy: thread.reply_policy || "",
                        likeCount: thread.like_count ?? 0,
                        repostCount: thread.repost_count ?? 0,
                        bookmarkCount: thread.bookmark_count ?? 0,
                        replyCount: thread.reply_count ?? 0,
                        isPinned: thread.is_pinned,
                        isLiked: thread.is_liked,
                        isBookmarked: thread.is_bookmarked,
                        communityId: thread.community_id,
                        isReplied: thread.is_replied,
                        isReposted: thread.is_reposted,
                        hashtags: thread.hashtags || [],
                        mentions: thread.mentions || [],
                    })
                ),
                totalCount: response.data.totalCount || 0,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch replies"
                );
            }
            throw new Error("Failed to fetch replies");
        }
    });
}

export async function castPollVote(
    userId: string,
    pollId: string,
    pollOptionId: string
): Promise<Thread> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/poll/vote",
                {
                    user_id: userId,
                    poll_id: pollId,
                    poll_option_id: pollOptionId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            const rawThread = response.data.thread as RawThreadResponse;
            return {
                id: rawThread.id || "",
                userId: rawThread.user_id || "",
                content: rawThread.content || "",
                poll: rawThread.poll
                    ? {
                          id: rawThread.poll.id || "",
                          question: rawThread.poll.question || "",
                          options:
                              rawThread.poll.options.map((opt) => ({
                                  id: opt.id,
                                  text: opt.text,
                              })) || [],
                          percentages: rawThread.poll.percentages || [],
                          userVotes: rawThread.poll.user_votes || [],
                      }
                    : undefined,
                fileUrls: rawThread.file_urls || [],
                createdAt: rawThread.created_at || "",
                isAdvertisement: rawThread.is_advertisement || false,
                replyToThreadId: rawThread.reply_to_thread_id,
                repostOfThreadId: rawThread.repost_of_thread_id,
                repostText: rawThread.repost_text,
                categories: rawThread.categories || [],
                replyPolicy: rawThread.reply_policy || "",
                likeCount: rawThread.like_count ?? 0,
                repostCount: rawThread.repost_count ?? 0,
                bookmarkCount: rawThread.bookmark_count ?? 0,
                replyCount: rawThread.reply_count ?? 0,
                isPinned: rawThread.is_pinned || false,
                isLiked: rawThread.is_liked || false,
                isBookmarked: rawThread.is_bookmarked || false,
                communityId: rawThread.community_id,
                isReplied: rawThread.is_replied,
                isReposted: rawThread.is_reposted,
                hashtags: rawThread.hashtags || [],
                mentions: rawThread.mentions || [],
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to cast vote"
                );
            }
            throw new Error("Failed to cast vote");
        }
    });
}

export async function likeThread(
    userId: string,
    threadId: string
): Promise<Thread> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/like",
                {
                    user_id: userId,
                    thread_id: threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            const rawThread = response.data.thread as RawThreadResponse;
            return {
                id: rawThread.id || "",
                userId: rawThread.user_id || "",
                content: rawThread.content || "",
                poll: rawThread.poll
                    ? {
                          id: rawThread.poll.id || "",
                          question: rawThread.poll.question || "",
                          options:
                              rawThread.poll.options.map((opt) => ({
                                  id: opt.id,
                                  text: opt.text,
                              })) || [],
                          percentages: rawThread.poll.percentages || [],
                          userVotes: rawThread.poll.user_votes || [],
                      }
                    : undefined,
                fileUrls: rawThread.file_urls || [],
                createdAt: rawThread.created_at || "",
                isAdvertisement: rawThread.is_advertisement || false,
                replyToThreadId: rawThread.reply_to_thread_id,
                repostOfThreadId: rawThread.repost_of_thread_id,
                repostText: rawThread.repost_text,
                categories: rawThread.categories || [],
                replyPolicy: rawThread.reply_policy || "",
                likeCount: rawThread.like_count ?? 0,
                repostCount: rawThread.repost_count ?? 0,
                bookmarkCount: rawThread.bookmark_count ?? 0,
                replyCount: rawThread.reply_count ?? 0,
                isPinned: rawThread.is_pinned || false,
                isLiked: rawThread.is_liked || false,
                isBookmarked: rawThread.is_bookmarked || false,
                communityId: rawThread.community_id,
                isReplied: rawThread.is_replied,
                isReposted: rawThread.is_reposted,
                hashtags: rawThread.hashtags || [],
                mentions: rawThread.mentions || [],
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to like thread"
                );
            }
            throw new Error("Failed to like thread");
        }
    });
}

export async function unlikeThread(
    userId: string,
    threadId: string
): Promise<Thread> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/unlike",
                {
                    user_id: userId,
                    thread_id: threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            const rawThread = response.data.thread as RawThreadResponse;
            return {
                id: rawThread.id || "",
                userId: rawThread.user_id || "",
                content: rawThread.content || "",
                poll: rawThread.poll
                    ? {
                          id: rawThread.poll.id || "",
                          question: rawThread.poll.question || "",
                          options:
                              rawThread.poll.options.map((opt) => ({
                                  id: opt.id,
                                  text: opt.text,
                              })) || [],
                          percentages: rawThread.poll.percentages || [],
                          userVotes: rawThread.poll.user_votes || [],
                      }
                    : undefined,
                fileUrls: rawThread.file_urls || [],
                createdAt: rawThread.created_at || "",
                isAdvertisement: rawThread.is_advertisement || false,
                replyToThreadId: rawThread.reply_to_thread_id,
                repostOfThreadId: rawThread.repost_of_thread_id,
                repostText: rawThread.repost_text,
                categories: rawThread.categories || [],
                replyPolicy: rawThread.reply_policy || "",
                likeCount: rawThread.like_count ?? 0,
                repostCount: rawThread.repost_count ?? 0,
                bookmarkCount: rawThread.bookmark_count ?? 0,
                replyCount: rawThread.reply_count ?? 0,
                isPinned: rawThread.is_pinned || false,
                isLiked: rawThread.is_liked || false,
                isBookmarked: rawThread.is_bookmarked || false,
                communityId: rawThread.community_id,
                isReplied: rawThread.is_replied,
                isReposted: rawThread.is_reposted,
                hashtags: rawThread.hashtags || [],
                mentions: rawThread.mentions || [],
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to unlike thread"
                );
            }
            throw new Error("Failed to unlike thread");
        }
    });
}

export async function bookmarkThread(
    userId: string,
    threadId: string
): Promise<Thread> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/bookmark",
                {
                    user_id: userId,
                    thread_id: threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            const rawThread = response.data.thread as RawThreadResponse;
            return {
                id: rawThread.id || "",
                userId: rawThread.user_id || "",
                content: rawThread.content || "",
                poll: rawThread.poll
                    ? {
                          id: rawThread.poll.id || "",
                          question: rawThread.poll.question || "",
                          options:
                              rawThread.poll.options.map((opt) => ({
                                  id: opt.id,
                                  text: opt.text,
                              })) || [],
                          percentages: rawThread.poll.percentages || [],
                          userVotes: rawThread.poll.user_votes || [],
                      }
                    : undefined,
                fileUrls: rawThread.file_urls || [],
                createdAt: rawThread.created_at || "",
                isAdvertisement: rawThread.is_advertisement || false,
                replyToThreadId: rawThread.reply_to_thread_id,
                repostOfThreadId: rawThread.repost_of_thread_id,
                repostText: rawThread.repost_text,
                categories: rawThread.categories || [],
                replyPolicy: rawThread.reply_policy || "",
                likeCount: rawThread.like_count ?? 0,
                repostCount: rawThread.repost_count ?? 0,
                bookmarkCount: rawThread.bookmark_count ?? 0,
                replyCount: rawThread.reply_count ?? 0,
                isPinned: rawThread.is_pinned || false,
                isLiked: rawThread.is_liked || false,
                isBookmarked: rawThread.is_bookmarked || false,
                communityId: rawThread.community_id,
                isReplied: rawThread.is_replied,
                isReposted: rawThread.is_reposted,
                hashtags: rawThread.hashtags || [],
                mentions: rawThread.mentions || [],
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to bookmark thread"
                );
            }
            throw new Error("Failed to bookmark thread");
        }
    });
}

export async function unbookmarkThread(
    userId: string,
    threadId: string
): Promise<Thread> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/unbookmark",
                {
                    user_id: userId,
                    thread_id: threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    withCredentials: true,
                }
            );

            const rawThread = response.data.thread as RawThreadResponse;
            return {
                id: rawThread.id || "",
                userId: rawThread.user_id || "",
                content: rawThread.content || "",
                poll: rawThread.poll
                    ? {
                          id: rawThread.poll.id || "",
                          question: rawThread.poll.question || "",
                          options:
                              rawThread.poll.options.map((opt) => ({
                                  id: opt.id,
                                  text: opt.text,
                              })) || [],
                          percentages: rawThread.poll.percentages || [],
                          userVotes: rawThread.poll.user_votes || [],
                      }
                    : undefined,
                fileUrls: rawThread.file_urls || [],
                createdAt: rawThread.created_at || "",
                isAdvertisement: rawThread.is_advertisement || false,
                replyToThreadId: rawThread.reply_to_thread_id,
                repostOfThreadId: rawThread.repost_of_thread_id,
                repostText: rawThread.repost_text,
                categories: rawThread.categories || [],
                replyPolicy: rawThread.reply_policy || "",
                likeCount: rawThread.like_count ?? 0,
                repostCount: rawThread.repost_count ?? 0,
                bookmarkCount: rawThread.bookmark_count ?? 0,
                replyCount: rawThread.reply_count ?? 0,
                isPinned: rawThread.is_pinned || false,
                isLiked: rawThread.is_liked || false,
                isBookmarked: rawThread.is_bookmarked || false,
                communityId: rawThread.community_id,
                isReplied: rawThread.is_replied,
                isReposted: rawThread.is_reposted,
                hashtags: rawThread.hashtags || [],
                mentions: rawThread.mentions || [],
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to unbookmark thread"
                );
            }
            throw new Error("Failed to unbookmark thread");
        }
    });
}

export async function getCategories(): Promise<Category[]> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads/categories", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });
            if (response.status !== 200) {
                throw new Error("Failed to fetch categories");
            }
            const categoriesData = response.data.categories || [];
            return categoriesData.map((cat: Category) => ({
                id: cat.id,
                name: cat.name,
                description: cat.description,
            }));
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch categories"
                );
            }
            throw new Error("Failed to fetch categories");
        }
    });
}

export async function createCategory(category: {
    name: string;
    description: string;
}): Promise<void> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post("/threads/categories", category, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                    "Content-Type": "application/json",
                },
                withCredentials: true,
            });
            if (response.status !== 200) {
                throw new Error("Failed to create category");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to create category"
                );
            }
            throw new Error("Failed to create category");
        }
    });
}

export async function updateCategory(
    id: string,
    category: { name: string; description: string }
): Promise<void> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.put(
                `/threads/categories/${id}`,
                category,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "application/json",
                    },
                    withCredentials: true,
                }
            );
            if (response.status !== 200) {
                throw new Error("Failed to update category");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to update category"
                );
            }
            throw new Error("Failed to update category");
        }
    });
}

export async function deleteCategory(id: string): Promise<void> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.delete(`/threads/categories/${id}`, {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
            });
            if (response.status !== 200) {
                throw new Error("Failed to delete category");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to delete category"
                );
            }
            throw new Error("Failed to delete category");
        }
    });
}

export interface GetBookmarkedThreadsParams {
    userId: string;
    pageSize: number;
    nextPageToken?: string;
    sortBy?: string;
    sortOrder?: string;
    searchQuery?: string;
}

export async function getBookmarkedThreads(
    params: GetBookmarkedThreadsParams
): Promise<GetThreadsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads/bookmarks", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    user_id: params.userId,
                    page_size: params.pageSize,
                    next_page_token: params.nextPageToken,
                    sort_by: params.sortBy,
                    sort_order: params.sortOrder,
                    search: params.searchQuery,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch bookmarked threads");
            }

            return {
                threads: response.data.threads.map(
                    (thread: RawThreadResponse) => ({
                        id: thread.id,
                        userId: thread.user_id || "",
                        content: thread.content || "",
                        poll: thread.poll
                            ? {
                                  id: thread.poll.id || "",
                                  question: thread.poll.question || "",
                                  options:
                                      thread.poll.options.map((opt) => ({
                                          id: opt.id,
                                          text: opt.text,
                                      })) || [],
                                  percentages: thread.poll.percentages || [],
                                  userVotes: thread.poll.user_votes || [],
                              }
                            : undefined,
                        fileUrls: thread.file_urls || [],
                        createdAt: thread.created_at || "",
                        isAdvertisement: thread.is_advertisement,
                        replyToThreadId: thread.reply_to_thread_id,
                        repostOfThreadId: thread.repost_of_thread_id,
                        repostText: thread.repost_text,
                        categories: thread.categories || [],
                        replyPolicy: thread.reply_policy || "",
                        likeCount: thread.like_count ?? 0,
                        repostCount: thread.repost_count ?? 0,
                        bookmarkCount: thread.bookmark_count ?? 0,
                        replyCount: thread.reply_count ?? 0,
                        isPinned: thread.is_pinned,
                        isLiked: thread.is_liked,
                        isBookmarked: thread.is_bookmarked,
                        communityId: thread.community_id,
                        isReplied: thread.is_replied,
                        isReposted: thread.is_reposted,
                        hashtags: thread.hashtags || [],
                        mentions: thread.mentions || [],
                    })
                ),
                nextPageToken: response.data.nextPageToken,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch bookmarked threads"
                );
            }
            throw new Error("Failed to fetch bookmarked threads");
        }
    });
}

export async function getTrendingHashtags(params: {
    limit?: number;
    timeRange?: string;
}): Promise<GetTrendingHashtagsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads/trending-hashtags", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    limit: params.limit || 5, // Default to 5, capped at 5 by backend
                    time_range: params.timeRange,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch trending hashtags");
            }

            return {
                hashtags: response.data.hashtags.map(
                    (hashtag: TrendingHashtag) => ({
                        hashtag: hashtag.hashtag || "",
                        thread_count: hashtag.thread_count || 0,
                    })
                ),
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch trending hashtags"
                );
            }
            throw new Error("Failed to fetch trending hashtags");
        }
    });
}

export async function getReplyThreads(
    params: GetReplyThreadsParams
): Promise<GetThreadsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads/replies", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    user_id: params.userId,
                    page_size: params.pageSize,
                    next_page_token: params.nextPageToken,
                    sort_by: params.sortBy,
                    sort_order: params.sortOrder,
                    get_pinned_first: params.getPinnedFirst, // Pass the new parameter
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch reply threads");
            }

            if (response.data.threads)
                return {
                    threads: response.data.threads.map(
                        (thread: RawThreadResponse) => ({
                            id: thread.id,
                            userId: thread.user_id || "",
                            content: thread.content || "",
                            poll: thread.poll
                                ? {
                                      id: thread.poll.id || "",
                                      question: thread.poll.question || "",
                                      options:
                                          thread.poll.options.map((opt) => ({
                                              id: opt.id,
                                              text: opt.text,
                                          })) || [],
                                      percentages:
                                          thread.poll.percentages || [],
                                      userVotes: thread.poll.user_votes || [],
                                  }
                                : undefined,
                            fileUrls: thread.file_urls || [],
                            createdAt: thread.created_at || "",
                            isAdvertisement: thread.is_advertisement,
                            replyToThreadId: thread.reply_to_thread_id,
                            repostOfThreadId: thread.repost_of_thread_id,
                            repostText: thread.repost_text,
                            categories: thread.categories || [],
                            replyPolicy: thread.reply_policy || "",
                            likeCount: thread.like_count ?? 0,
                            repostCount: thread.repost_count ?? 0,
                            bookmarkCount: thread.bookmark_count ?? 0,
                            replyCount: thread.reply_count ?? 0,
                            isPinned: thread.is_pinned,
                            isLiked: thread.is_liked,
                            isBookmarked: thread.is_bookmarked,
                            communityId: thread.community_id,
                            isReplied: thread.is_replied,
                            isReposted: thread.is_reposted,
                            hashtags: thread.hashtags || [],
                            mentions: thread.mentions || [],
                        })
                    ),
                    nextPageToken: response.data.nextPageToken,
                };
            else
                return {
                    threads: [],
                    nextPageToken: response.data.next_page_token,
                };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch reply threads"
                );
            }
            throw new Error("Failed to fetch reply threads");
        }
    });
}

export async function getLikedThreads(
    params: GetLikedThreadsParams
): Promise<GetThreadsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads/liked", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    user_id: params.userId,
                    page_size: params.pageSize,
                    next_page_token: params.nextPageToken,
                    sort_by: params.sortBy,
                    sort_order: params.sortOrder,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch liked threads");
            }

            if (response.data.threads)
                return {
                    threads: response.data.threads.map(
                        (thread: RawThreadResponse) => ({
                            id: thread.id,
                            userId: thread.user_id || "",
                            content: thread.content || "",
                            poll: thread.poll
                                ? {
                                      id: thread.poll.id || "",
                                      question: thread.poll.question || "",
                                      options:
                                          thread.poll.options.map((opt) => ({
                                              id: opt.id,
                                              text: opt.text,
                                          })) || [],
                                      percentages:
                                          thread.poll.percentages || [],
                                      userVotes: thread.poll.user_votes || [],
                                  }
                                : undefined,
                            fileUrls: thread.file_urls || [],
                            createdAt: thread.created_at || "",
                            isAdvertisement: thread.is_advertisement,
                            replyToThreadId: thread.reply_to_thread_id,
                            repostOfThreadId: thread.repost_of_thread_id,
                            repostText: thread.repost_text,
                            categories: thread.categories || [],
                            replyPolicy: thread.reply_policy || "",
                            likeCount: thread.like_count ?? 0,
                            repostCount: thread.repost_count ?? 0,
                            bookmarkCount: thread.bookmark_count ?? 0,
                            replyCount: thread.reply_count ?? 0,
                            isPinned: thread.is_pinned,
                            isLiked: thread.is_liked,
                            isBookmarked: thread.is_bookmarked,
                            communityId: thread.community_id,
                            isReplied: thread.is_replied,
                            isReposted: thread.is_reposted,
                            hashtags: thread.hashtags || [],
                            mentions: thread.mentions || [],
                        })
                    ),
                    nextPageToken: response.data.nextPageToken,
                };
            else
                return {
                    threads: [],
                    nextPageToken: response.data.nextPageToken,
                };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch liked threads"
                );
            }
            throw new Error("Failed to fetch liked threads");
        }
    });
}

export interface PinThreadData {
    userId: string;
    threadId: string;
}

export interface PinThreadResponse {
    success: boolean;
    message?: string;
}

export interface UnpinThreadData {
    userId: string;
    threadId: string;
}

export interface UnpinThreadResponse {
    success: boolean;
    message?: string;
}

export async function pinThread(data: PinThreadData): Promise<void> {
    makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/pin",
                {
                    user_id: data.userId,
                    thread_id: data.threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "application/json",
                    },
                    withCredentials: true,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to pin thread");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to pin thread"
                );
            }
            throw new Error("Failed to pin thread");
        }
    });
}

export async function unpinThread(data: UnpinThreadData): Promise<void> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.post(
                "/threads/unpin",
                {
                    user_id: data.userId,
                    thread_id: data.threadId,
                },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "application/json",
                    },
                    withCredentials: true,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to unpin thread");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to unpin thread"
                );
            }
            throw new Error("Failed to unpin thread");
        }
    });
}

export interface GetThreadsByHashtagParams {
    hashtag: string;
    pageSize: number;
    nextPageToken?: string;
}

export async function getThreadsByHashtag(
    params: GetThreadsByHashtagParams
): Promise<GetThreadsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response = await api.get("/threads/hashtag", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    hashtag: params.hashtag,
                    page_size: params.pageSize,
                    next_page_token: params.nextPageToken,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch threads by hashtag");
            }

            if (response.data.threads) {
                return {
                    threads: response.data.threads.map(
                        (thread: RawThreadResponse) => ({
                            id: thread.id,
                            userId: thread.user_id || "",
                            content: thread.content || "",
                            poll: thread.poll
                                ? {
                                      id: thread.poll.id || "",
                                      question: thread.poll.question || "",
                                      options:
                                          thread.poll.options.map((opt) => ({
                                              id: opt.id,
                                              text: opt.text,
                                          })) || [],
                                      percentages:
                                          thread.poll.percentages || [],
                                      userVotes: thread.poll.user_votes || [],
                                  }
                                : undefined,
                            fileUrls: thread.file_urls || [],
                            createdAt: thread.created_at || "",
                            isAdvertisement: thread.is_advertisement,
                            replyToThreadId: thread.reply_to_thread_id,
                            repostOfThreadId: thread.repost_of_thread_id,
                            repostText: thread.repost_text,
                            categories: thread.categories || [],
                            replyPolicy: thread.reply_policy || "",
                            likeCount: thread.like_count ?? 0,
                            repostCount: thread.repost_count ?? 0,
                            bookmarkCount: thread.bookmark_count ?? 0,
                            replyCount: thread.reply_count ?? 0,
                            isPinned: thread.is_pinned,
                            isLiked: thread.is_liked,
                            isBookmarked: thread.is_bookmarked,
                            communityId: thread.community_id,
                            isReplied: thread.is_replied,
                            isReposted: thread.is_reposted,
                            hashtags: thread.hashtags || [],
                            mentions: thread.mentions || [],
                        })
                    ),
                    nextPageToken: response.data.nextPageToken,
                };
            } else {
                return {
                    threads: [],
                    nextPageToken: response.data.nextPageToken,
                };
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch threads by hashtag"
                );
            }
            throw new Error("Failed to fetch threads by hashtag");
        }
    });
}

export interface ExploreThreadsResponse {
    threads: Thread[];
}

export async function exploreThreads(params: {
    userId: string;
    tab: string;
    searchQuery: string;
}): Promise<ExploreThreadsResponse> {
    return makeAuthenticatedRequest(async (accessToken) => {
        console.log("FETCHING EXPLORE THREADS");
        try {
            const response = await api.get("/threads/explore", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                withCredentials: true,
                params: {
                    user_id: params.userId,
                    tab: params.tab,
                    search_query: params.searchQuery,
                },
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch threads");
            }

            if (response.data.threads)
                return {
                    threads: response.data.threads.map(
                        (thread: RawThreadResponse) => ({
                            id: thread.id,
                            userId: thread.user_id || "",
                            content: thread.content || "",
                            poll: thread.poll
                                ? {
                                      id: thread.poll.id || "",
                                      question: thread.poll.question || "",
                                      options:
                                          thread.poll.options.map((opt) => ({
                                              id: opt.id,
                                              text: opt.text,
                                          })) || [],
                                      percentages:
                                          thread.poll.percentages || [],
                                      userVotes: thread.poll.user_votes || [],
                                  }
                                : undefined,
                            fileUrls: thread.file_urls || [],
                            createdAt: thread.created_at || "",
                            isAdvertisement: thread.is_advertisement,
                            replyToThreadId: thread.reply_to_thread_id,
                            repostOfThreadId: thread.repost_of_thread_id,
                            repostText: thread.repost_text,
                            categories: thread.categories || [],
                            replyPolicy: thread.reply_policy || "",
                            likeCount: thread.like_count ?? 0,
                            repostCount: thread.repost_count ?? 0,
                            bookmarkCount: thread.bookmark_count ?? 0,
                            replyCount: thread.reply_count ?? 0,
                            isPinned: thread.is_pinned,
                            isLiked: thread.is_liked,
                            isBookmarked: thread.is_bookmarked,
                            communityId: thread.community_id,
                            isReplied: thread.is_replied,
                            isReposted: thread.is_reposted,
                            hashtags: thread.hashtags || [],
                            mentions: thread.mentions || [],
                        })
                    ),
                    nextPageToken: response.data.nextPageToken,
                };
            else
                return {
                    threads: [],
                    nextPageToken: response.data.next_page_token,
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
