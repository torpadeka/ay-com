import { AxiosError, type AxiosResponse } from "axios";
import api, { makeAuthenticatedRequest } from "./api";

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

// Response interface for getting threads in a community
export interface GetCommunityThreadsResponse {
    threads: Thread[];
    nextPageToken: string;
}

// Response interface for creating a thread in a community
export interface CreateThreadInCommunityResponse {
    threadId: string;
}

export interface CommunityCategory {
    id: string;
    name: string;
    description: string;
}

export interface UserStatus {
    isMember: boolean;
    isPending: boolean;
}

// Interface for PaginationRequest based on the proto file
export interface PaginationRequest {
    page: number;
    page_size: number;
}

// Interface for PaginationResponse based on the proto file
export interface PaginationResponse {
    page: number;
    page_size: number;
    total_pages: number;
    total_items: number;
}

// Response interface for listing community categories
export interface ListCommunityCategoriesResponse {
    categories: CommunityCategory[];
    pagination: PaginationResponse;
}

export interface CreateCommunityResponse {
    communityId: string;
}

export interface Community {
    id: string;
    name: string;
    description: string;
    iconUrl: string;
    bannerUrl: string;
    rules: string;
    creatorId: string;
    createdAt: string; // Adjust based on Timestamp serialization
    status: string;
    categories: CommunityCategory[];
    memberCount: number;
    userStatus: UserStatus;
}

export interface ListCommunitiesResponse {
    communities: Community[];
    pagination: PaginationResponse;
}

export interface GetCommunityResponse {
    community: Community;
}

export interface RawMember {
    id: string;
    user_id: string;
    role: string; // e.g., "MODERATOR" or "MEMBER"
    joined_at: string;
}

export interface Member {
    id: string;
    userId: string;
    username: string;
    role: string; // e.g., "MODERATOR" or "MEMBER"
    joinedAt: string;
}

export interface ListCommunityMembersResponse {
    members: Member[];
    pagination: PaginationResponse;
}

export interface RawCommunityJoinRequest {
    id: string;
    community_id: string;
    user_id: string;
    requested_at: {
        seconds: number;
        nanos: number;
    };
    status: string;
}

export interface CommunityJoinRequest {
    id: string;
    communityId: string;
    userId: string;
    requestedAt: {
        seconds: number;
        nanos: number;
    };
    status: string;
}

// Function to get threads for a specific community
export async function getCommunityThreads(
    communityId: string,
    userId: string,
    pageSize?: number,
    requestNextPageToken?: string,
    sortBy?: string,
    sortOrder?: string
): Promise<GetCommunityThreadsResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: Record<string, string> = {
                user_id: userId,
                community_id: communityId,
            };

            if (pageSize) params.page_size = pageSize.toString();
            if (requestNextPageToken)
                params.next_page_token = requestNextPageToken;
            if (sortBy) params.sort_by = sortBy;
            if (sortOrder) params.sort_order = sortOrder;

            const response: AxiosResponse = await api.get("/threads", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params,
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch community threads");
            }

            const { threads, nextPageToken } = response.data;

            // Map the response to the Thread interface
            const mappedThreads: Thread[] = threads.map(
                (thread: RawThreadResponse) => ({
                    id: thread.id || "",
                    userId: thread.user_id || "",
                    content: thread.content || "",
                    poll: thread.poll
                        ? {
                              id: thread.poll.id || "",
                              question: thread.poll.question || "",
                              options:
                                  thread.poll.options?.map((opt) => ({
                                      id: opt.id || "",
                                      text: opt.text || "",
                                  })) || [],
                              percentages: thread.poll.percentages || [],
                              userVotes: thread.poll.user_votes || [],
                          }
                        : undefined,
                    fileUrls: thread.file_urls || [],
                    createdAt: thread.created_at || "",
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
                    isReplied: thread.is_replied || false,
                    isReposted: thread.is_reposted || false,
                    hashtags: thread.hashtags || [],
                    mentions: thread.mentions || [],
                })
            );

            return {
                threads: mappedThreads,
                nextPageToken: nextPageToken || "",
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch community threads"
                );
            }
            throw new Error("Failed to fetch community threads");
        }
    });

    return result;
}

// Function to create a thread in a community
export async function createThreadInCommunity(
    userId: string,
    content: string,
    communityId: string,
    media?: File[],
    replyPolicy?: string,
    scheduledAt?: string,
    categoryIds?: number[],
    pollQuestion?: string,
    pollOptions?: string[],
    hashtags?: string[],
    mentions?: string[]
): Promise<CreateThreadInCommunityResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const formData = new FormData();
            formData.append("user_id", userId);
            formData.append("content", content);
            formData.append("community_id", communityId);

            if (media && media.length > 0) {
                media.forEach((file) => {
                    formData.append("media", file);
                });
            }

            if (replyPolicy) formData.append("reply_policy", replyPolicy);
            if (scheduledAt) formData.append("scheduled_at", scheduledAt);
            if (categoryIds && categoryIds.length > 0) {
                formData.append("category_ids", categoryIds.join(","));
            }
            if (pollQuestion) {
                formData.append("poll_question", pollQuestion);
                if (pollOptions && pollOptions.length >= 2) {
                    formData.append("poll_options", pollOptions.join(","));
                } else {
                    throw new Error(
                        "At least 2 poll options are required when providing a poll question"
                    );
                }
            }
            if (hashtags && hashtags.length > 0) {
                formData.append("hashtags", hashtags.join(","));
            }
            if (mentions && mentions.length > 0) {
                formData.append("mentions", mentions.join(","));
            }

            const response: AxiosResponse = await api.post(
                "/threads",
                formData,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "multipart/form-data",
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to create thread in community");
            }

            const { thread_id } = response.data;

            return {
                threadId: thread_id,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to create thread in community"
                );
            }
            throw new Error("Failed to create thread in community");
        }
    });

    return result;
}

export async function listCommunityCategories(
    page: number = 1,
    pageSize: number = 25
): Promise<ListCommunityCategoriesResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: Record<string, string> = {
                page: page.toString(),
                page_size: pageSize.toString(),
            };

            const response: AxiosResponse = await api.get(
                "/communities/categories",
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    params,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch community categories");
            }

            const data = response.data;
            const categories = data.categories || []; // Default to empty array if missing
            const pagination = data.pagination || {
                page: 1,
                page_size: 25,
                total_pages: 1,
                total_items: 0,
            }; // Default pagination if missing

            return {
                categories: categories.map((cat: CommunityCategory) => ({
                    id: cat.id || "",
                    name: cat.name || "",
                    description: cat.description || "",
                })),
                pagination: {
                    page: pagination.page || 1,
                    page_size: pagination.page_size || 25,
                    total_pages: pagination.total_pages || 1,
                    total_items: pagination.total_items || 0,
                },
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch community categories"
                );
            }
            throw new Error("Failed to fetch community categories");
        }
    });

    return result;
}

// Add the new function below the existing ones
export async function createCommunity(
    name: string,
    description: string,
    creatorId: string,
    rules: string,
    categoryIds: string[],
    icon?: File,
    banner?: File
): Promise<CreateCommunityResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const formData = new FormData();
            formData.append("name", name);
            formData.append("description", description);
            formData.append("creator_id", creatorId);
            formData.append("rules", rules);
            if (categoryIds && categoryIds.length > 0) {
                formData.append("category_ids", categoryIds.join(","));
            }
            if (icon) {
                formData.append("icon", icon);
            }
            if (banner) {
                formData.append("banner", banner);
            }

            const response: AxiosResponse = await api.post(
                "/communities/create",
                formData,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "multipart/form-data",
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to create community");
            }

            const { community_id } = response.data;

            return {
                communityId: community_id || "",
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to create community"
                );
            }
            throw new Error("Failed to create community");
        }
    });

    return result;
}

// Existing listCommunities function (assuming it exists or needs to be added)
export async function listCommunities(
    userId?: string,
    type?: string,
    page: number = 1,
    pageSize: number = 25,
    searchQuery?: string,
    categoryIds?: string[]
): Promise<ListCommunitiesResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: Record<string, string | string[]> = {
                page: page.toString(),
                page_size: pageSize.toString(),
            };
            if (userId) params.user_id = userId;
            if (type) params.type = type;
            if (searchQuery) params.search = searchQuery;
            if (categoryIds && categoryIds.length > 0) {
                params["category_ids[]"] = categoryIds; // Send array directly
            }

            const response: AxiosResponse = await api.get("/communities", {
                headers: {
                    Authorization: `Bearer ${accessToken}`,
                },
                params,
            });

            if (response.status !== 200) {
                throw new Error("Failed to fetch communities");
            }

            const data = response.data;
            const communities = data.communities || []; // Default to empty array if missing
            const pagination = data.pagination;

            return {
                communities: communities.map((comm: Community) => ({
                    id: comm.id || "",
                    name: comm.name || "",
                    description: comm.description || "",
                    iconUrl: comm.iconUrl || "",
                    bannerUrl: comm.bannerUrl || "",
                    rules: comm.rules || "",
                    creatorId: comm.creatorId || "",
                    createdAt: comm.createdAt || "",
                    status: comm.status || "",
                    categories:
                        comm.categories.map((cat: CommunityCategory) => ({
                            id: cat.id || "",
                            name: cat.name || "",
                            description: cat.description || "",
                        })) || [],
                    memberCount: comm.memberCount || 0,
                    userStatus: comm.userStatus || {
                        is_member: false,
                        is_pending: false,
                    },
                })),
                pagination: {
                    page: pagination.page,
                    page_size: pagination.pageSize,
                    total_pages: pagination.totalPages,
                    total_items: pagination.totalItems,
                },
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch communities"
                );
            }
            throw new Error("Failed to fetch communities");
        }
    });

    return result;
}

// Function to fetch unapproved (pending) communities for admin review
export async function listUnapprovedCommunities(
    page: number = 1,
    pageSize: number = 25
): Promise<ListCommunitiesResponse> {
    const response = await listCommunities(
        undefined,
        "PENDING",
        page,
        pageSize
    );
    if (!response.communities || !response.pagination) {
        throw new Error("Invalid response from server");
    }
    return response;
}

// Function to fetch approved communities
export async function listApprovedCommunities(
    page: number = 1,
    pageSize: number = 25
): Promise<ListCommunitiesResponse> {
    return listCommunities(undefined, "APPROVED", page, pageSize);
}

// Function to fetch communities a user is a member of
export async function listUserCommunities(
    userId: string,
    page: number = 1,
    pageSize: number = 25
): Promise<ListCommunitiesResponse> {
    return listCommunities(userId, "JOINED", page, pageSize);
}

export async function updateCommunityStatus(
    communityId: string,
    status: string
): Promise<void> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse = await api.post(
                `/communities/${communityId}/status`,
                { status },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to update community status");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to update community status"
                );
            }
            throw new Error("Failed to update community status");
        }
    });

    return result;
}

// Add this function below the existing ones in communities.ts
export async function requestToJoinCommunity(
    communityId: string,
    userId: string
): Promise<void> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse = await api.post(
                `/communities/${communityId}/join/${userId}`,
                {},
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to request to join community");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to request to join community"
                );
            }
            throw new Error("Failed to request to join community");
        }
    });

    return result;
}

export async function getCommunity(
    communityId: string,
    userId?: string
): Promise<GetCommunityResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: Record<string, string> = {};
            if (userId) params.user_id = userId;
            const response: AxiosResponse = await api.get(
                `/communities/${communityId}`,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    params,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch community");
            }

            const data = response.data;
            const community: Community = {
                id: data.community.id || "",
                name: data.community.name || "",
                description: data.community.description || "",
                iconUrl: data.community.iconUrl || "",
                bannerUrl: data.community.bannerUrl || "",
                rules: data.community.rules || "",
                creatorId: data.community.creatorId || "",
                createdAt: data.community.createdAt || "",
                status: data.community.status || "",
                categories:
                    data.community.categories.map((cat: CommunityCategory) => ({
                        id: cat.id || "",
                        name: cat.name || "",
                        description: cat.description || "",
                    })) || [],
                memberCount: data.community.memberCount || 0,
                userStatus: data.community.userStatus,
            };

            return {
                community,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error || "Failed to fetch community"
                );
            }
            throw new Error("Failed to fetch community");
        }
    });

    return result;
}

// Function to list community members with role filtering and pagination
export async function listCommunityMembers(
    communityId: string,
    role?: string,
    page: number = 1,
    pageSize: number = 25
): Promise<ListCommunityMembersResponse> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: Record<string, string> = {
                page: page.toString(),
                page_size: pageSize.toString(),
            };
            if (role) params.role = role; // Add role filter if provided

            const response: AxiosResponse = await api.get(
                `/communities/${communityId}/members`,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    params,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch community members");
            }

            const data = response.data;
            if (data.members) {
                const members: Member[] = data.members.map(
                    (member: RawMember) => ({
                        id: member.id || "",
                        userId: member.user_id || "",
                        role: member.role,
                        joinedAt: member.joined_at || "",
                    })
                );
                const pagination: PaginationResponse = {
                    page: data.pagination.page,
                    page_size: data.pagination.page_size,
                    total_pages: data.pagination.total_pages,
                    total_items: data.pagination.total_items,
                };

                return {
                    members,
                    pagination,
                };
            } else {
                const members: Member[] = [];
                const pagination: PaginationResponse = {
                    page: data.pagination.page,
                    page_size: data.pagination.page_size,
                    total_pages: data.pagination.total_pages,
                    total_items: data.pagination.total_items,
                };

                return {
                    members,
                    pagination,
                };
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch community members"
                );
            }
            throw new Error("Failed to fetch community members");
        }
    });

    return result;
}

export async function updateMemberRole(
    communityId: string,
    userId: string,
    newRole: "MODERATOR" | "MEMBER"
): Promise<void> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse = await api.post(
                `/communities/${communityId}/members/${userId}/role`,
                { role: newRole },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "application/json",
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to update member role");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to update member role"
                );
            }
            throw new Error("Failed to update member role");
        }
    });

    return result;
}

// Replace the existing listJoinRequests function
export async function listJoinRequests(
    communityId: string,
    page: number = 1,
    pageSize: number = 25
): Promise<{
    joinRequests: CommunityJoinRequest[];
    pagination: {
        page: number;
        page_size: number;
        total_pages: number;
        total_items: number;
    };
}> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const params: Record<string, string> = {
                page: page.toString(),
                page_size: pageSize.toString(),
            };

            const response: AxiosResponse = await api.get(
                `/communities/${communityId}/join-requests`,
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                    },
                    params,
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to fetch join requests");
            }

            const data = response.data;
            return {
                joinRequests: data.join_requests.map(
                    (jr: RawCommunityJoinRequest) => ({
                        id: jr.id,
                        communityId: jr.community_id,
                        userId: jr.user_id,
                        requestedAt: jr.requested_at,
                        status: jr.status,
                    })
                ),
                pagination: data.pagination,
            };
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to fetch join requests"
                );
            }
            throw new Error("Failed to fetch join requests");
        }
    });

    return result;
}

// Replace the existing updateJoinRequest function
export async function updateJoinRequest(
    communityId: string,
    joinRequestId: string,
    status: "APPROVED" | "REJECTED"
): Promise<void> {
    const result = await makeAuthenticatedRequest(async (accessToken) => {
        try {
            const response: AxiosResponse = await api.post(
                `/communities/${communityId}/join-requests/${joinRequestId}`,
                { status },
                {
                    headers: {
                        Authorization: `Bearer ${accessToken}`,
                        "Content-Type": "application/json",
                    },
                }
            );

            if (response.status !== 200) {
                throw new Error("Failed to update join request");
            }
        } catch (error: unknown) {
            if (error instanceof AxiosError) {
                throw new Error(
                    error.response?.data?.error ||
                        "Failed to update join request"
                );
            }
            throw new Error("Failed to update join request");
        }
    });

    return result;
}
